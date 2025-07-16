package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"task-4.1-user-management/internal/middleware"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/service"
	"task-4.1-user-management/pkg/validator"
)

type UserService interface {
	CreateUser(ctx context.Context, input models.UserCreate) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	UpdateUser(ctx context.Context, id string, input models.UserUpdate) (*models.User, error)
	DeleteUser(ctx context.Context, id string) error
	ListUsers(ctx context.Context, page, pageSize int64) (*models.PaginatedUsers, error)
	UpdatePassword(ctx context.Context, id string, input models.UserPasswordUpdate) error
}

type UserHandler struct {
	userService UserService
	logger      *slog.Logger
	validator   *validator.Validator
}

func NewUserHandler(userService UserService, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
		validator:   validator.New(),
	}
}

func (h *UserHandler) RegisterRoutes(r *mux.Router, authMiddleware mux.MiddlewareFunc) {
	r.HandleFunc("/users", h.ListUsers).Methods("GET")
	r.HandleFunc("/users/{id}", h.GetUser).Methods("GET")
	r.HandleFunc("/users", h.CreateUser).Methods("POST")

	protected := r.NewRoute().Subrouter()
	protected.Use(authMiddleware)
	protected.HandleFunc("/users/{id}", h.UpdateUser).Methods("PUT")
	protected.HandleFunc("/users/{id}/password", h.UpdatePassword).Methods("PUT")
	protected.HandleFunc("/users/{id}", h.DeleteUser).Methods("DELETE")
}

// ListUsers returns a paginated list of users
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
			h.respondWithError(w, http.StatusBadRequest, "Invalid page parameter")
			return
		}
	}

	if pageSizeStr != "" {
		var err error
		pageSize, err = strconv.ParseInt(pageSizeStr, 10, 64)
		if err != nil || pageSize < 1 || pageSize > 100 {
			h.respondWithError(w, http.StatusBadRequest, "Invalid pageSize parameter (must be between 1 and 100)")
			return
		}
	}

	result, err := h.userService.ListUsers(r.Context(), page, pageSize)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "Failed to list users", "error", err)
		h.respondWithError(w, http.StatusInternalServerError, "Failed to retrieve users")
		return
	}

	h.respondWithJSON(w, http.StatusOK, result)
}

// GetUser returns a single user by ID
// @Summary Get user by ID
// @Description Returns a single user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} models.User
// @Failure 400 {object} map[string]string "error message"
// @Failure 404 {object} map[string]string "error message"
// @Failure 500 {object} map[string]string "error message"
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, ok := vars["id"]
	if !ok {
		h.respondWithError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	user, err := h.userService.GetUserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			h.respondWithError(w, http.StatusNotFound, "User not found")
		} else {
			h.logger.ErrorContext(r.Context(), "Failed to get user", "error", err, "userId", id)
			h.respondWithError(w, http.StatusInternalServerError, "Failed to retrieve user")
		}
		return
	}

	h.respondWithJSON(w, http.StatusOK, user)
}

// CreateUser creates a new user
// @Summary Create a new user
// @Description Creates a new user with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.UserCreate true "User creation data"
// @Success 201 {object} models.User
// @Failure 400 {object} map[string]string "error message"
// @Failure 409 {object} map[string]string "error message"
// @Failure 500 {object} map[string]string "error message"
// @Router /users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input models.UserCreate
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			h.logger.ErrorContext(r.Context(), "Failed to close request body", "error", err)
		}
	}(r.Body)

	if err := h.validator.Validate(input); err != nil {
		h.logger.ErrorContext(r.Context(), "Validation failed", "error", err)
		h.respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	user, err := h.userService.CreateUser(r.Context(), input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			h.respondWithError(w, http.StatusBadRequest, "Invalid credentials")
		} else if errors.Is(err, service.ErrUserAlreadyExists) {
			h.respondWithError(w, http.StatusConflict, "User with this email already exists")
		} else {
			h.logger.ErrorContext(r.Context(), "Failed to create user", "error", err)
			h.respondWithError(w, http.StatusInternalServerError, "Failed to create user")
		}
		return
	}

	h.respondWithJSON(w, http.StatusCreated, user)
}

// UpdateUser updates a user's information
// @Summary Update user
// @Description Updates user information
// @Tags users
// @Security BasicAuth
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param user body models.UserUpdate true "User update data"
// @Success 200 {object} models.User
// @Failure 400 {object} map[string]string "error message"
// @Failure 401 {object} map[string]string "error message"
// @Failure 403 {object} map[string]string "error message"
// @Failure 404 {object} map[string]string "error message"
// @Failure 500 {object} map[string]string "error message"
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, ok := vars["id"]
	if !ok {
		h.respondWithError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	authUserID, ok := middleware.GetUserID(r.Context())
	if !ok || authUserID != id {
		h.respondWithError(w, http.StatusForbidden, "You can only update your own profile")
		return
	}

	var input models.UserUpdate
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			h.logger.ErrorContext(r.Context(), "Failed to close request body", "error", err)
		}
	}(r.Body)

	if err := h.validator.Validate(input); err != nil {
		h.logger.ErrorContext(r.Context(), "Validation failed", "error", err)
		h.respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	user, err := h.userService.UpdateUser(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			h.respondWithError(w, http.StatusNotFound, "User not found")
		} else {
			h.logger.ErrorContext(r.Context(), "Failed to update user", "error", err, "userId", id)
			h.respondWithError(w, http.StatusInternalServerError, "Failed to update user")
		}
		return
	}

	h.respondWithJSON(w, http.StatusOK, user)
}

// UpdatePassword updates a user's password
// @Summary Update password
// @Description Updates user password
// @Tags users
// @Security BasicAuth
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param passwordUpdate body models.UserPasswordUpdate true "Password update data"
// @Success 200 {object} map[string]string "success message"
// @Failure 400 {object} map[string]string "error message"
// @Failure 401 {object} map[string]string "error message"
// @Failure 403 {object} map[string]string "error message"
// @Failure 404 {object} map[string]string "error message"
// @Failure 500 {object} map[string]string "error message"
// @Router /users/{id}/password [put]
func (h *UserHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, ok := vars["id"]
	if !ok {
		h.respondWithError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	authUserID, ok := middleware.GetUserID(r.Context())
	if !ok || authUserID != id {
		h.respondWithError(w, http.StatusForbidden, "You can only update your own password")
		return
	}

	var input models.UserPasswordUpdate
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			h.logger.ErrorContext(r.Context(), "Failed to close request body", "error", err)
		}
	}(r.Body)

	if err := h.validator.Validate(input); err != nil {
		h.logger.ErrorContext(r.Context(), "Validation failed", "error", err)
		h.respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	err := h.userService.UpdatePassword(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			h.respondWithError(w, http.StatusNotFound, "User not found")
		} else if errors.Is(err, service.ErrInvalidCredentials) {
			h.respondWithError(w, http.StatusBadRequest, "Current password is incorrect")
		} else {
			h.logger.ErrorContext(r.Context(), "Failed to update password", "error", err, "userId", id)
			h.respondWithError(w, http.StatusInternalServerError, "Failed to update password")
		}
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "Password updated successfully"})
}

// DeleteUser soft-deletes a user
// @Summary Delete user
// @Description Soft deletes a user by setting the deleted_at timestamp
// @Tags users
// @Security BasicAuth
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} map[string]string "success message"
// @Failure 400 {object} map[string]string "error message"
// @Failure 401 {object} map[string]string "error message"
// @Failure 403 {object} map[string]string "error message"
// @Failure 404 {object} map[string]string "error message"
// @Failure 500 {object} map[string]string "error message"
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, ok := vars["id"]
	if !ok {
		h.respondWithError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	authUserID, ok := middleware.GetUserID(r.Context())
	if !ok || authUserID != id {
		h.respondWithError(w, http.StatusForbidden, "You can only delete your own profile")
		return
	}

	err := h.userService.DeleteUser(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			h.respondWithError(w, http.StatusNotFound, "User not found")
		} else {
			h.logger.ErrorContext(r.Context(), "Failed to delete user", "error", err, "userId", id)
			h.respondWithError(w, http.StatusInternalServerError, "Failed to delete user")
		}
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "User deleted successfully"})
}

func (h *UserHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		h.logger.ErrorContext(context.Background(), "Failed to marshal JSON response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, err = w.Write(response)
	if err != nil {
		return
	}
}

func (h *UserHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}
