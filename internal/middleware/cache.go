package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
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
	return rw.body.Write(b)
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
}

func (rw *responseWriter) Header() http.Header {
	return rw.ResponseWriter.Header()
}

func (rw *responseWriter) Flush() {
	body := rw.body.Bytes()

	h := rw.ResponseWriter.Header()

	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "public,max-age=60")
	h.Set("Content-Length", strconv.Itoa(len(body)))
	h.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	h.Set("X-Cache-Status", "MISS")

	rw.ResponseWriter.WriteHeader(rw.statusCode)

	if len(body) > 0 {
		_, err := rw.ResponseWriter.Write(body)
		if err != nil {
			return
		}
	}
}

func generateCacheKey(r *http.Request) string {
	key := r.URL.Path
	query := r.URL.Query()
	if len(query) > 0 {
		params := make([]string, 0, len(query))
		for k, v := range query {
			sort.Strings(v)
			params = append(params, k+"="+strings.Join(v, ","))
		}
		sort.Strings(params)
		key += "?" + strings.Join(params, "&")
	}
	return key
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

			cacheKey := generateCacheKey(r)
			logger.InfoContext(r.Context(), "Cache key generated", "key", cacheKey)

			cachedResponse, err := cacheService.Get(r.Context(), cacheKey)
			logger.InfoContext(r.Context(), "Cache lookup result", "key", cacheKey, "error", err, "hasData", cachedResponse != "", "dataLength", len(cachedResponse))

			if err == nil && cachedResponse != "" {
				logger.InfoContext(r.Context(), "Cache hit - serving from cache", "key", cacheKey, "dataSize", len(cachedResponse))
				headers := w.Header()
				headers.Set("Content-Type", "application/json")
				headers.Set("Cache-Control", "public,max-age=60")
				headers.Set("Content-Length", strconv.Itoa(len(cachedResponse)))
				headers.Set("Date", time.Now().UTC().Format(http.TimeFormat))
				headers.Set("X-Cache-Status", "HIT")

				w.WriteHeader(http.StatusOK)
				_, err := w.Write([]byte(cachedResponse))
				if err != nil {
					logger.Error("Cache write error", "key", cacheKey, "error", err)
					return
				}
				return
			}

			logger.InfoContext(r.Context(), "Cache miss", "key", cacheKey)
			rw := newResponseWriter(w)

			next.ServeHTTP(rw, r)

			if rw.statusCode >= 200 && rw.statusCode < 300 && rw.body.Len() > 0 {
				responseBody := rw.body.String()
				logger.InfoContext(r.Context(), "Attempting to cache response", "key", cacheKey, "statusCode", rw.statusCode, "bodyLength", len(responseBody), "duration", config.Duration)
				if err := cacheService.Set(r.Context(), cacheKey, responseBody, config.Duration); err != nil {
					logger.Error("Failed to cache response", "key", cacheKey, "error", err)
				} else {
					logger.InfoContext(r.Context(), "Response cached successfully", "key", cacheKey, "duration", config.Duration)
				}
			} else {
				logger.InfoContext(r.Context(), "Not caching response", "key", cacheKey, "statusCode", rw.statusCode, "bodyLength", rw.body.Len())
			}

			rw.Flush()
		})
	}
}

func InvalidateUserCache(cacheService CacheService, userID string, logger *slog.Logger) {
	if cacheService == nil {
		return
	}

	ctx := context.Background()

	if err := cacheService.Delete(ctx, userID); err != nil {
		logger.Error("Failed to invalidate user cache", "key", userID, "error", err)
	}

	ratingKey := "rating:" + userID
	if err := cacheService.Delete(ctx, ratingKey); err != nil {
		logger.Error("Failed to invalidate rating cache", "key", ratingKey, "error", err)
	}

	listKey := "/users*"
	if err := cacheService.Delete(ctx, listKey); err != nil {
		logger.Error("Failed to invalidate user lists cache", "key", listKey, "error", err)
	}

	logger.Debug("Cache invalidated", "userId", userID)
}

func (rc *RouteCache) RegisterCachedRoute(r *mux.Router, route RouteConfig) *mux.Route {
	cachedHandler := rc.CachedHandlerFunc(route.Handler, route.CacheConfig)
	return r.HandleFunc(route.Path, cachedHandler).Methods(route.Methods...)
}

func (rc *RouteCache) CachedHandlerFunc(handler http.HandlerFunc, config CacheConfig) http.HandlerFunc {
	middleware := CacheMiddlewareWithConfig(rc.cacheService, config, rc.logger)
	return middleware(handler).ServeHTTP
}
