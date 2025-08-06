package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"task-4.1-user-management/internal/api/response"
	"task-4.1-user-management/internal/middleware"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/service"
	"task-4.1-user-management/pkg/validator"
)

type UserService interface {
	CreateUser(ctx context.Context, input models.UserCreate) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	UpdateUser(ctx context.Context, id string, input models.UserUpdate) (*models.User, error)
	DeleteUser(ctx context.Context, id string, actorID string, actorRole models.Role) error
	ListUsers(ctx context.Context, page, pageSize int64) (*models.PaginatedUsers, error)
	UpdatePassword(ctx context.Context, id string, input models.UserPasswordUpdate) error
	UpdateUserRole(ctx context.Context, id string, role models.Role, actorRole models.Role) error
	Login(ctx context.Context, email, password string) (string, error)
}

type RatingService interface {
	GetRating(ctx context.Context, targetID string) (int, error)
}

type UserCacheService interface {
	middleware.CacheService
}

type UserHandler struct {
	userService   UserService
	ratingService RatingService
	logger        *slog.Logger
	validator     *validator.Validator
	responder     *response.Handler
	cacheService  UserCacheService
}

func NewUserHandler(userService UserService, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
		validator:   validator.New(),
		responder:   response.New(logger),
	}
}

func (h *UserHandler) WithRatingService(ratingService RatingService) *UserHandler {
	h.ratingService = ratingService
	return h
}

func (h *UserHandler) WithCacheService(cacheService UserCacheService) *UserHandler {
	h.cacheService = cacheService
	return h
}

func (h *UserHandler) RegisterRoutes(r *mux.Router, authMiddleware mux.MiddlewareFunc) {
	// Cache configurations
	userCacheConfig := middleware.CacheConfig{
		Duration: time.Minute,
		Enabled:  true,
	}

	listCacheConfig := middleware.CacheConfig{
		Duration: time.Minute,
		Enabled:  true,
	}

	// Register cached routes
	routeCache := middleware.NewRouteCache(h.cacheService, h.logger)

	// GET /users/{id} - cached user profile
	routeCache.RegisterCachedRoute(r, middleware.RouteConfig{
		Path:        "/users/{id}",
		Handler:     h.GetUser,
		Methods:     []string{"GET"},
		CacheConfig: userCacheConfig,
	})

	// GET /users - cached user list
	routeCache.RegisterCachedRoute(r, middleware.RouteConfig{
		Path:        "/users",
		Handler:     h.ListUsers,
		Methods:     []string{"GET"},
		CacheConfig: listCacheConfig,
	})

	r.HandleFunc("/users", h.CreateUser).Methods("POST")
	r.HandleFunc("/login", h.Login).Methods("POST")

	protected := r.NewRoute().Subrouter()
	protected.Use(authMiddleware)
	protected.HandleFunc("/users/{id}", h.UpdateUser).Methods("PUT")
	protected.HandleFunc("/users/{id}/password", h.UpdatePassword).Methods("PUT")
	protected.HandleFunc("/users/{id}", h.DeleteUser).Methods("DELETE")

	protected.HandleFunc("/users/{id}/role", h.UpdateUserRole).Methods("PATCH")
}

// Login authenticates a user and returns a JWT token
// @Summary Login user
// @Description Authenticates a user and returns a JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body models.LoginRequest true "Login credentials"
// @Success 200 {object} models.LoginResponse
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Invalid credentials"
// @Failure 500 {object} map[string]string "Server error"
// @Router /login [post]
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if errors.Is(err, io.EOF) {
			h.responder.WithError(w, http.StatusBadRequest, "Request body is required")
			return
		}
		h.responder.WithError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := h.validator.Validate(req); err != nil {
		h.responder.WithError(w, http.StatusBadRequest, err.Error())
		return
	}

	token, err := h.userService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			h.responder.WithError(w, http.StatusUnauthorized, "Invalid email or password")
			return
		}
		h.logger.ErrorContext(r.Context(), "Login failed", "error", err, "email", req.Email)
		h.responder.WithError(w, http.StatusInternalServerError, "Authentication failed")
		return
	}

	h.responder.WithJSON(w, http.StatusOK, models.LoginResponse{Token: token})
}

// UpdateUserRole updates a user's role (admin-only)
// @Summary Update user role
// @Description Updates a user's role (admin-only)
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param role body models.UserRoleUpdate true "New role"
// @Success 200 {object} map[string]string "Role updated successfully"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Server error"
// @Router /users/{id}/role [patch]
func (h *UserHandler) UpdateUserRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	actorRole, ok := middleware.GetUserRole(r.Context())
	if !ok {
		h.responder.WithError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var roleUpdate models.UserRoleUpdate
	if err := json.NewDecoder(r.Body).Decode(&roleUpdate); err != nil {
		if errors.Is(err, io.EOF) {
			h.responder.WithError(w, http.StatusBadRequest, "Request body is required")
			return
		}
		h.responder.WithError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := h.validator.Validate(roleUpdate); err != nil {
		h.responder.WithError(w, http.StatusBadRequest, err.Error())
		return
	}

	err := h.userService.UpdateUserRole(r.Context(), id, roleUpdate.Role, actorRole)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			h.responder.WithError(w, http.StatusNotFound, "User not found")
		case errors.Is(err, service.ErrInsufficientRights):
			h.responder.WithError(w, http.StatusForbidden, "Only admin can update user roles")
		case errors.Is(err, service.ErrSameRole):
			h.responder.WithError(w, http.StatusBadRequest, "User already has this role")
		default:
			h.logger.ErrorContext(r.Context(), "Failed to update user role", "error", err, "userId", id)
			h.responder.WithError(w, http.StatusInternalServerError, "Failed to update user role")
		}
		return
	}

	middleware.InvalidateUserCache(h.cacheService, id, h.logger)

	h.responder.WithJSON(w, http.StatusOK, map[string]string{"message": "User role updated successfully"})
}

// DeleteUser deletes a user
// @Summary Delete user
// @Description Deletes a user
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} map[string]string "User deleted successfully"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Server error"
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	actorID, userOk := middleware.GetUserID(r.Context())
	actorRole, roleOk := middleware.GetUserRole(r.Context())

	if !userOk || !roleOk {
		h.responder.WithError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	err := h.userService.DeleteUser(r.Context(), id, actorID, actorRole)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			h.responder.WithError(w, http.StatusNotFound, "User not found")
		case errors.Is(err, service.ErrInsufficientRights):
			h.responder.WithError(w, http.StatusForbidden, "Insufficient rights to delete this user")
		default:
			h.logger.ErrorContext(r.Context(), "Failed to delete user", "error", err, "userId", id)
			h.responder.WithError(w, http.StatusInternalServerError, "Failed to delete user")
		}
		return
	}

	middleware.InvalidateUserCache(h.cacheService, id, h.logger)
	h.responder.WithJSON(w, http.StatusOK, map[string]string{"message": "User deleted successfully"})
}

// GetUser returns a single user by ID (cached version)
// @Summary Get user by ID
// @Description Returns a single user by ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} models.User
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Server error"
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		h.responder.WithError(w, http.StatusBadRequest, "Missing user ID")
		return
	}

	user, err := h.userService.GetUserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			h.responder.WithError(w, http.StatusNotFound, "User not found")
			return
		}
		h.logger.ErrorContext(r.Context(), "Failed to get user", "error", err, "userId", id)
		h.responder.WithError(w, http.StatusInternalServerError, "Failed to retrieve user")
		return
	}

	cacheableUser := user.ToCacheable()

	if h.ratingService != nil {
		rating, err := h.ratingService.GetRating(r.Context(), id)
		if err == nil {
			cacheableUser.Rating = rating
		} else {
			h.logger.ErrorContext(r.Context(), "Failed to get user rating", "error", err, "userId", id)
		}
	}

	h.responder.WithJSON(w, http.StatusOK, cacheableUser)
}

// ListUsers returns a paginated list of users (cached version)
// @Summary List users
// @Description Returns a paginated list of users
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number (starting from 1)" default(1)
// @Param pageSize query int false "Number of items per page" default(10) minimum(1) maximum(100)
// @Success 200 {object} models.PaginatedUsers
// @Failure 500 {object} map[string]string "error message"
// @Router /users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("pageSize")

	page := int64(1)
	pageSize := int64(10)

	if pageStr != "" {
		var err error
		page, err = strconv.ParseInt(pageStr, 10, 64)
		if err != nil || page < 1 {
			h.responder.WithError(w, http.StatusBadRequest, "Invalid page parameter")
			return
		}
	}

	if pageSizeStr != "" {
		var err error
		pageSize, err = strconv.ParseInt(pageSizeStr, 10, 64)
		if err != nil || pageSize < 1 || pageSize > 100 {
			h.responder.WithError(w, http.StatusBadRequest, "Invalid pageSize parameter (must be between 1 and 100)")
			return
		}
	}

	result, err := h.userService.ListUsers(r.Context(), page, pageSize)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "Failed to list users", "error", err)
		h.responder.WithError(w, http.StatusInternalServerError, "Failed to retrieve users")
		return
	}

	cacheableList := result.ToCacheable()
	h.responder.WithJSON(w, http.StatusOK, cacheableList)
}

// CreateUser creates a new user
// @Summary Create user
// @Description Creates a new user
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.UserCreate true "User data"
// @Success 201 {object} models.User
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 409 {object} map[string]string "Email already exists"
// @Failure 500 {object} map[string]string "Server error"
// @Router /users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input models.UserCreate
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		if errors.Is(err, io.EOF) {
			h.responder.WithError(w, http.StatusBadRequest, "Request body is required")
			return
		}
		h.responder.WithError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := h.validator.Validate(input); err != nil {
		h.responder.WithError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.CreateUser(r.Context(), input)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadyExists) {
			h.responder.WithError(w, http.StatusConflict, "Email already exists")
			return
		}
		h.logger.ErrorContext(r.Context(), "Failed to create user", "error", err)
		h.responder.WithError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	h.responder.WithJSON(w, http.StatusCreated, user)
}

// UpdateUser updates a user
// @Summary Update user
// @Description Updates a user
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param user body models.UserUpdate true "User data"
// @Success 200 {object} models.User
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Server error"
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	actorID, userOk := middleware.GetUserID(r.Context())
	actorRole, roleOk := middleware.GetUserRole(r.Context())

	if !userOk || !roleOk {
		h.responder.WithError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if actorRole != models.RoleAdmin && actorRole != models.RoleModerator && actorID != id {
		h.responder.WithError(w, http.StatusForbidden, "You can only update your own profile")
		return
	}

	var input models.UserUpdate
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		if errors.Is(err, io.EOF) {
			h.responder.WithError(w, http.StatusBadRequest, "Request body is required")
			return
		}
		h.responder.WithError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := h.validator.Validate(input); err != nil {
		h.responder.WithError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.UpdateUser(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			h.responder.WithError(w, http.StatusNotFound, "User not found")
			return
		}
		h.logger.ErrorContext(r.Context(), "Failed to update user", "error", err, "userId", id)
		h.responder.WithError(w, http.StatusInternalServerError, "Failed to update user")
		return
	}

	middleware.InvalidateUserCache(h.cacheService, id, h.logger)

	h.responder.WithJSON(w, http.StatusOK, user)
}

// UpdatePassword updates a user's password
// @Summary Update password
// @Description Updates a user's password
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param password body models.UserPasswordUpdate true "Password data"
// @Success 200 {object} map[string]string "Password updated successfully"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Server error"
// @Router /users/{id}/password [put]
func (h *UserHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	actorID, ok := middleware.GetUserID(r.Context())
	if !ok || actorID != id {
		h.responder.WithError(w, http.StatusForbidden, "You can only update your own password")
		return
	}

	var input models.UserPasswordUpdate
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		if errors.Is(err, io.EOF) {
			h.responder.WithError(w, http.StatusBadRequest, "Request body is required")
			return
		}
		h.responder.WithError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := h.validator.Validate(input); err != nil {
		h.responder.WithError(w, http.StatusBadRequest, err.Error())
		return
	}

	err := h.userService.UpdatePassword(r.Context(), id, input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			h.responder.WithError(w, http.StatusNotFound, "User not found")
		case errors.Is(err, service.ErrInvalidCredentials):
			h.responder.WithError(w, http.StatusBadRequest, "Current password is incorrect")
		default:
			h.logger.ErrorContext(r.Context(), "Failed to update password", "error", err, "userId", id)
			h.responder.WithError(w, http.StatusInternalServerError, "Failed to update password")
		}
		return
	}

	h.responder.WithJSON(w, http.StatusOK, map[string]string{"message": "Password updated successfully"})
}
