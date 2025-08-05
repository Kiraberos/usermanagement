package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type CacheService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
}

type CacheConfig struct {
	Duration time.Duration
	Enabled  bool
}

type RouteConfig struct {
	Path        string
	Handler     http.HandlerFunc
	Methods     []string
	CacheConfig CacheConfig
}

type RouteCache struct {
	cacheService CacheService
	logger       *slog.Logger
}

func NewRouteCache(cacheService CacheService, logger *slog.Logger) *RouteCache {
	return &RouteCache{
		cacheService: cacheService,
		logger:       logger,
	}
}

type responseWriter struct {
	http.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		body:           &bytes.Buffer{},
		statusCode:     http.StatusOK,
	}
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body.Write(b)
	return rw.ResponseWriter.Write(b)
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func CacheMiddlewareWithConfig(cacheService CacheService, config CacheConfig, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				next.ServeHTTP(w, r)
				return
			}

			if !config.Enabled {
				next.ServeHTTP(w, r)
				return
			}

			vars := mux.Vars(r)
			id := vars["id"]
			if id == "" {
				logger.InfoContext(r.Context(), "No ID in request", "path", r.URL.Path)
			}
			logger.DebugContext(r.Context(), "Cache ID", "id", id)

			cacheKey := id
			if cacheKey == "" {
				logger.DebugContext(r.Context(), "No cache key generated, skipping cache", "path", r.URL.Path)
				next.ServeHTTP(w, r)
				return
			}

			logger.DebugContext(r.Context(), "Cache key generated", "key", cacheKey)

			cachedResponse, err := cacheService.Get(r.Context(), cacheKey)
			if err == nil && cachedResponse != "" {
				logger.DebugContext(r.Context(), "Cache hit", "key", cacheKey)
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Cache-Status", "HIT")
				w.WriteHeader(http.StatusOK)
				_, err := w.Write([]byte(cachedResponse))
				if err != nil {
					return
				}
				return
			}

			logger.DebugContext(r.Context(), "Cache miss", "key", cacheKey, "error", err)

			rw := newResponseWriter(w)

			next.ServeHTTP(rw, r)

			if rw.statusCode >= 200 && rw.statusCode < 300 && rw.body.Len() > 0 {
				if err := cacheService.Set(r.Context(), cacheKey, rw.body.String(), config.Duration); err != nil {
					logger.ErrorContext(r.Context(), "Failed to cache response", "key", cacheKey, "error", err)
				} else {
					logger.DebugContext(r.Context(), "Response cached", "key", cacheKey, "duration", config.Duration)
				}
			}

			rw.Header().Set("X-Cache-Status", "MISS")
		})
	}
}

func InvalidateUserCache(cacheService CacheService, userID string, logger *slog.Logger) {
	ctx := context.Background()

	if err := cacheService.Delete(ctx, userID); err != nil {
		logger.Error("Failed to invalidate cache", "key", userID, "error", err)
	} else {
		logger.Debug("Cache invalidated", "key", userID)
	}
}

func (rc *RouteCache) RegisterCachedRoute(r *mux.Router, route RouteConfig) *mux.Route {
	cachedHandler := rc.CachedHandlerFunc(route.Handler, route.CacheConfig)
	return r.HandleFunc(route.Path, cachedHandler).Methods(route.Methods...)
}

func (rc *RouteCache) CachedHandlerFunc(handler http.HandlerFunc, config CacheConfig) http.HandlerFunc {
	middleware := CacheMiddlewareWithConfig(rc.cacheService, config, rc.logger)
	return middleware(handler).ServeHTTP
}
