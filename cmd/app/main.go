package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	loggerSetup "task-4.1-user-management/internal/logger"
	"time"

	_ "task-4.1-user-management/docs"
	"task-4.1-user-management/internal/api"
	"task-4.1-user-management/internal/config"
	"task-4.1-user-management/internal/db"
	"task-4.1-user-management/internal/repository"
	"task-4.1-user-management/internal/router"
	"task-4.1-user-management/internal/server"
	"task-4.1-user-management/internal/service"
	"task-4.1-user-management/pkg/jwt"
)

// @title User Management API
// @version 1.0
// @description REST API for user management with MongoDB backend
// @BasePath /api
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT token authentication. Use format: Bearer {token}
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	logger := loggerSetup.New(cfg.Logger)
	logger.Info("Starting user management service")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongodb, err := db.Connect(ctx, cfg.Database)
	if err != nil {
		logger.Error("Failed to connect to MongoDB", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := mongodb.Close(context.Background()); err != nil {
			logger.Error("Failed to close MongoDB connection", "error", err)
		}
	}()
	logger.Info("Connected to MongoDB")

	jwtService := jwt.New(cfg.JWT.Secret, cfg.JWT.TTL)

	userRepo := repository.NewMongoUserRepository(mongodb.Database, cfg.Database.CollectionUsers)

	userService := service.NewUserService(userRepo, logger, jwtService)

	userHandler := api.NewUserHandler(userService, logger)

	r := router.New(userHandler, jwtService, logger)

	adminConfig := service.AdminConfig{
		Email:     cfg.Admin.Email,
		Password:  cfg.Admin.Password,
		FirstName: cfg.Admin.FirstName,
		LastName:  cfg.Admin.LastName,
	}

	if err := userService.InitializeAdmin(ctx, adminConfig); err != nil {
		logger.Error("Failed to initialize admin user", "error", err)
	} else {
		logger.Info("Admin user initialized successfully", "email", cfg.Admin.Email)
	}

	srv := server.New(r, cfg.Server, logger)

	go func() {
		if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	logger.Info("Server stopped")
}
