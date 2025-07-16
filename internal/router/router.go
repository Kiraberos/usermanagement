package router

import (
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
	"log/slog"
	"task-4.1-user-management/internal/api"
	"task-4.1-user-management/internal/middleware"
)

type Router struct {
	userHandler *api.UserHandler
	userService middleware.UserService
	logger      *slog.Logger
}

func New(userHandler *api.UserHandler, userService middleware.UserService, logger *slog.Logger) *Router {
	return &Router{
		userHandler: userHandler,
		userService: userService,
		logger:      logger,
	}
}

func (r *Router) Setup() *mux.Router {
	router := mux.NewRouter()
	router.Use(middleware.RequestLogger(r.logger))

	apiRouter := router.PathPrefix("/api").Subrouter()
	r.userHandler.RegisterRoutes(apiRouter, middleware.BasicAuth(r.userService, r.logger))

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	r.logger.Info("Swagger UI available at /swagger/index.html")

	return router
}
