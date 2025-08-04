package middleware

import (
	"bytes"
	"context"
	"github.com/gorilla/mux"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type CacheService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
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

func CacheMiddleware(cacheService CacheService, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				next.ServeHTTP(w, r)
				return
			}

			if shouldSkipCache(r.URL.Path) {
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

			cachedData, err := cacheService.Get(r.Context(), cacheKey)
			if err != nil {
				logger.Error("Cache get error", "key", cacheKey, "error", err)
				next.ServeHTTP(w, r)
				return
			}

			if cachedData != "" {
				logger.Debug("Cache hit", "key", cacheKey)
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Cache-Status", "HIT")
				_, err := w.Write([]byte(cachedData))
				if err != nil {
					return
				}
				logger.InfoContext(r.Context(), "Response served from cache", "key", cacheKey)
				return
			}

			logger.Debug("Cache miss", "key", cacheKey)

			rw := newResponseWriter(w)

			next.ServeHTTP(rw, r)

			if rw.statusCode >= 200 && rw.statusCode < 300 && rw.body.Len() > 0 {
				if err := cacheService.Set(r.Context(), id, rw.body.String(), time.Minute); err != nil {
					logger.Error("Cache set error", "key", cacheKey, "error", err)
				} else {
					logger.DebugContext(r.Context(), "Response cached", "key", cacheKey)
				}
			}

			rw.Header().Set("X-Cache-Status", "MISS")
		})
	}
}

func shouldSkipCache(path string) bool {
	skipPaths := []string{
		"/api/login",
		"/swagger/",
		"/health",
	}

	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}

	if strings.Contains(path, "/password") || strings.Contains(path, "/role") {
		return true
	}

	return false
}

func InvalidateUserCache(cacheService CacheService, userID string, logger *slog.Logger) {
	ctx := context.Background()

	if err := cacheService.Delete(ctx, userID); err != nil {
		logger.Error("Failed to invalidate cache", "key", userID, "error", err)
	} else {
		logger.Debug("Cache invalidated", "key", userID)
	}
}
