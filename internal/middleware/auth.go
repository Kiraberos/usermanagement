package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/pkg/jwt"
)

type JWTService interface {
	ValidateToken(token string) (*jwt.Claims, error)
}

type contextKey string

const (
	UserIDKey    contextKey = "userID"
	UserRoleKey  contextKey = "userRole"
	BearerPrefix            = "Bearer "
)

func JWTAuth(jwtService JWTService, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				tokenParam := r.URL.Query().Get("token")
				if tokenParam != "" {
					processToken(tokenParam, jwtService, logger, next, w, r)
					return
				}

				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			tokenString := authHeader
			if strings.HasPrefix(authHeader, BearerPrefix) {
				tokenString = authHeader[len(BearerPrefix):]
			}

			processToken(tokenString, jwtService, logger, next, w, r)
		})
	}
}

func processToken(tokenString string, jwtService JWTService, logger *slog.Logger, next http.Handler, w http.ResponseWriter, r *http.Request) {
	claims, err := jwtService.ValidateToken(tokenString)
	if err != nil {
		if errors.Is(err, jwt.ErrExpiredToken) {
			http.Error(w, "Token expired", http.StatusUnauthorized)
		} else {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
		}
		logger.WarnContext(r.Context(), "Token validation failed", "error", err)
		return
	}

	ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
	ctx = context.WithValue(ctx, UserRoleKey, claims.Role)

	next.ServeHTTP(w, r.WithContext(ctx))
}

func GetUserID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(UserIDKey).(string)
	return id, ok
}

func GetUserRole(ctx context.Context) (models.Role, bool) {
	role, ok := ctx.Value(UserRoleKey).(models.Role)
	return role, ok
}

func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger.InfoContext(r.Context(), "Request",
				"method", r.Method,
				"path", r.URL.Path,
				"remote_addr", r.RemoteAddr,
				"user_agent", r.UserAgent(),
			)
			next.ServeHTTP(w, r)
		})
	}
}
