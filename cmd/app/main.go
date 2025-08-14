package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"task-4.1-user-management/pkg/cache"

	loggerSetup "task-4.1-user-management/internal/logger"

	_ "task-4.1-user-management/docs"
	"task-4.1-user-management/internal/admin"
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

	redisClient, err := cache.NewRedisClient(cfg.Redis, logger)
	if err != nil {
		logger.Error("Failed to connect to Redis", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Error("Failed to close Redis connection", "error", err)
		}
	}()

	jwtService := jwt.New(cfg.JWT.Secret, cfg.JWT.TTL)

	userRepo := repository.NewMongoUserRepository(
		mongodb.Database,
		cfg.Database.CollectionUsers)

	voteRepo := repository.NewMongoVoteRepository(
		mongodb.Database,
		cfg.Database.CollectionVotes,
	)

	userService := service.NewUserService(userRepo, logger, jwtService)

	voteService := service.NewVoteService(voteRepo, userRepo, logger)

	userHandler := api.NewUserHandler(userService, logger).WithRatingService(voteService).WithCacheService(redisClient)

	voteHandler := api.NewVoteHandler(voteService, logger)

	r := router.New(userHandler, voteHandler, jwtService, redisClient, logger)

	admin.InitializeAdminFromConfig(ctx, cfg, userService, logger)

	serverDeps := &server.Dependencies{
		Router:        r,
		UserService:   userService,
		RatingService: voteService,
	}

	srv := server.New(serverDeps, cfg.Server, logger)

	go func() {
		if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("Services started successfully",
		"http_port", cfg.Server.Port,
		"grpc_port", srv.GetGRPCPort())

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
