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

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
	_ "task-4.1-user-management/docs"
	"task-4.1-user-management/internal/api"
	"task-4.1-user-management/internal/config"
	"task-4.1-user-management/internal/db"
	"task-4.1-user-management/internal/middleware"
	"task-4.1-user-management/internal/repository"
	"task-4.1-user-management/internal/service"
)

// @title User Management API
// @version 1.0
// @description REST API for user management with MongoDB backend
// @BasePath /api
// @schemes http
// @securityDefinitions.basic BasicAuth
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

	userRepo := repository.NewMongoUserRepository(mongodb.Database, cfg.Database.CollectionUsers)

	userService := service.NewUserService(userRepo, logger)

	userHandler := api.NewUserHandler(userService, logger)

	router := mux.NewRouter()
	router.Use(middleware.RequestLogger(logger))

	apiRouter := router.PathPrefix("/api").Subrouter()
	userHandler.RegisterRoutes(apiRouter, middleware.BasicAuth(userService, logger))

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	logger.Info("Swagger UI available at /swagger/index.html")

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		logger.Info("Server listening", "port", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	logger.Info("Server stopped")
}
