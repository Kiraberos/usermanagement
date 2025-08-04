package router

import (
	"log/slog"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
	"task-4.1-user-management/internal/api"
	"task-4.1-user-management/internal/middleware"
)

type CacheService interface {
	middleware.CacheService
}

type Router struct {
	userHandler  *api.UserHandler
	voteHandler  *api.VoteHandler
	jwtService   middleware.JWTService
	cacheService CacheService
	logger       *slog.Logger
}

func New(userHandler *api.UserHandler, voteHandler *api.VoteHandler, jwtService middleware.JWTService, cacheService CacheService, logger *slog.Logger) *Router {
	return &Router{
		userHandler:  userHandler,
		voteHandler:  voteHandler,
		jwtService:   jwtService,
		cacheService: cacheService,
		logger:       logger,
	}
}

func (r *Router) Setup() *mux.Router {
	router := mux.NewRouter()
	router.Use(middleware.RequestLogger(r.logger))
	router.Use(middleware.CacheMiddleware(r.cacheService, r.logger))

	apiRouter := router.PathPrefix("/api").Subrouter()

	jwtAuth := middleware.JWTAuth(r.jwtService, r.logger)
	r.userHandler.RegisterRoutes(apiRouter, jwtAuth)
	r.voteHandler.RegisterRoutes(apiRouter, jwtAuth)

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	r.logger.Info("Swagger UI available at /swagger/index.html")

	return router
}
