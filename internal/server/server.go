package server

import (
	"context"
	"log/slog"
	"net/http"
	"task-4.1-user-management/internal/config"
	"task-4.1-user-management/internal/router"
)

type Server struct {
	server *http.Server
	logger *slog.Logger
}

func New(router *router.Router, cfg config.ServerConfig, logger *slog.Logger) *Server {
	r := router.Setup()

	return &Server{
		server: &http.Server{
			Addr:         ":" + cfg.Port,
			Handler:      r,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
		},
		logger: logger,
	}
}

func (s *Server) Start() error {
	s.logger.Info("Server listening", "addr", s.server.Addr)
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down server...")
	return s.server.Shutdown(ctx)
}
