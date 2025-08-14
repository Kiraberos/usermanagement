package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "github.com/Kiraberos/grpc/user-grpc-lib/proto/user/v1"
	"task-4.1-user-management/internal/config"
	grpcAdapter "task-4.1-user-management/internal/grpc"
	"task-4.1-user-management/internal/router"
	"task-4.1-user-management/internal/service"
)

type Server struct {
	httpServer *http.Server
	grpcServer *grpc.Server
	logger     *slog.Logger
	grpcPort   string
}

type Dependencies struct {
	Router        *router.Router
	UserService   *service.UserService
	RatingService grpcAdapter.RatingService
}

func New(deps *Dependencies, cfg config.ServerConfig, logger *slog.Logger) *Server {
	r := deps.Router.Setup()

	grpcServer := grpc.NewServer()

	userServiceAdapter := grpcAdapter.NewUserServiceAdapter(deps.UserService, deps.RatingService)

	// Register gRPC service directly with the adapter
	pb.RegisterUserServiceServer(grpcServer, userServiceAdapter)

	// Enable gRPC reflection for debugging
	reflection.Register(grpcServer)

	// Calculate gRPC port (HTTP port + 1000)
	grpcPort := fmt.Sprintf("%d", parsePort(cfg.Port)+1000)

	return &Server{
		httpServer: &http.Server{
			Addr:         ":" + cfg.Port,
			Handler:      r,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
		},
		grpcServer: grpcServer,
		grpcPort:   grpcPort,
		logger:     logger,
	}
}

func (s *Server) Start() error {
	var wg sync.WaitGroup
	errChan := make(chan error, 2)

	// Start HTTP server
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.logger.Info("HTTP server listening", "addr", s.httpServer.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- fmt.Errorf("HTTP server error: %w", err)
		}
	}()

	// Start gRPC server
	wg.Add(1)
	go func() {
		defer wg.Done()

		lis, err := net.Listen("tcp", ":"+s.grpcPort)
		if err != nil {
			errChan <- fmt.Errorf("failed to listen for gRPC: %w", err)
			return
		}

		s.logger.Info("gRPC server listening", "addr", lis.Addr().String())
		if err := s.grpcServer.Serve(lis); err != nil {
			errChan <- fmt.Errorf("gRPC server error: %w", err)
		}
	}()

	go func() {
		wg.Wait()
		close(errChan)
	}()

	return <-errChan
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down servers...")

	var wg sync.WaitGroup
	errChan := make(chan error, 2)

	// Shutdown HTTP server
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.httpServer.Shutdown(ctx); err != nil {
			errChan <- fmt.Errorf("HTTP server shutdown error: %w", err)
		}
	}()

	// Shutdown gRPC server
	wg.Add(1)
	go func() {
		defer wg.Done()

		done := make(chan struct{})
		go func() {
			s.grpcServer.GracefulStop()
			close(done)
		}()

		select {
		case <-done:
			s.logger.Info("gRPC server stopped gracefully")
		case <-ctx.Done():
			s.logger.Warn("gRPC server force stop due to timeout")
			s.grpcServer.Stop()
		}
	}()

	// Wait for both servers to shut down
	go func() {
		wg.Wait()
		close(errChan)
	}()

	// Collect any errors
	var errs []error
	for err := range errChan {
		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errs[0]
	}

	s.logger.Info("All servers stopped successfully")
	return nil
}

func (s *Server) GetGRPCPort() string {
	return s.grpcPort
}

// parsePort extracts port number from string
func parsePort(portStr string) int {
	switch portStr {
	case "8080":
		return 8080
	case "8000":
		return 8000
	case "3000":
		return 3000
	default:
		return 8080
	}
}
