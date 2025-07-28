package api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/gorilla/mux"
	"io"
	"log/slog"
	"net/http"
	"task-4.1-user-management/internal/middleware"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/service"
	"task-4.1-user-management/pkg/validator"
)

type VoteService interface {
	Vote(ctx context.Context, userID string, targetID string, vote models.VoteValue) error
	Withdraw(ctx context.Context, userID string, targetID string) error
	GetRating(ctx context.Context, targetID string) (int, error)
}

type VoteHandler struct {
	voteService VoteService
	logger      *slog.Logger
	validator   *validator.Validator
}

func NewVoteHandler(voteService VoteService, logger *slog.Logger) *VoteHandler {
	return &VoteHandler{
		voteService: voteService,
		logger:      logger,
		validator:   validator.New(),
	}
}

func (h *VoteHandler) RegisterRoutes(r *mux.Router, authMiddleware mux.MiddlewareFunc) {
	protected := r.NewRoute().Subrouter()
	protected.Use(authMiddleware)

	protected.HandleFunc("/users/{id}/vote", h.VoteUser).Methods("POST")
	protected.HandleFunc("/users/{id}/vote", h.WithdrawVote).Methods("DELETE")
}

// VoteUser allows an authenticated user to vote on another user's profile
// @Summary Vote on a user profile
// @Description Vote +1 or -1 on another user's profile
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param vote body models.VoteRequest true "Vote value (1 or -1)"
// @Security BearerAuth
// @Success 200 {object} map[string]string "Vote successful"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden (self-vote)"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 409 {object} map[string]string "Cannot vote for yourself"
// @Failure 429 {object} map[string]string "Rate limited"
// @Failure 500 {object} map[string]string "Server error"
// @Router /users/{id}/vote [post]
func (h *VoteHandler) VoteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	targetID := vars["id"]

	userID := r.Context().Value(middleware.UserIDKey).(string)

	var req models.VoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if errors.Is(err, io.EOF) {
			h.respondWithError(w, http.StatusBadRequest, "Request body is required")
			return
		}
		h.respondWithError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := h.validator.Validate(req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.Vote != models.Upvote && req.Vote != models.Downvote {
		h.respondWithError(w, http.StatusBadRequest, "Invalid vote value: must be 1 or -1")
		return
	}

	err := h.voteService.Vote(r.Context(), userID, targetID, req.Vote)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			h.respondWithError(w, http.StatusNotFound, "User not found")
		case errors.Is(err, service.ErrSelfVote):
			h.respondWithError(w, http.StatusForbidden, "Cannot vote for yourself")
		case errors.Is(err, service.ErrRateLimited):
			h.respondWithError(w, http.StatusTooManyRequests, "Rate limited: can only vote once per minute")
		case errors.Is(err, service.ErrInvalidVoteValue):
			h.respondWithError(w, http.StatusBadRequest, "Invalid vote value: must be 1 or -1")
		case errors.Is(err, service.ErrVoteAlreadyExists):
			h.respondWithError(w, http.StatusForbidden, "Cannot vote twice for the same profile")
		default:
			h.logger.ErrorContext(r.Context(), "Failed to vote", "error", err, "userID", userID, "targetID", targetID)
			h.respondWithError(w, http.StatusInternalServerError, "Failed to vote")
		}
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "Vote successful"})
}

// WithdrawVote allows a user to withdraw their vote from another user's profile
// @Summary Withdraw vote from a user profile
// @Description Remove your vote from another user's profile
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Security BearerAuth
// @Success 200 {object} map[string]string "Vote withdrawn successfully"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Vote not found"
// @Failure 500 {object} map[string]string "Server error"
// @Router /users/{id}/vote [delete]
func (h *VoteHandler) WithdrawVote(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	targetID := vars["id"]

	userID := r.Context().Value(middleware.UserIDKey).(string)

	err := h.voteService.Withdraw(r.Context(), userID, targetID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrVoteNotFound):
			h.respondWithError(w, http.StatusNotFound, "Vote not found")
		case errors.Is(err, service.ErrUserNotFound):
			h.respondWithError(w, http.StatusNotFound, "User not found")
		default:
			h.logger.ErrorContext(r.Context(), "Failed to withdraw vote", "error", err, "userID", userID, "targetID", targetID)
			h.respondWithError(w, http.StatusInternalServerError, "Failed to withdraw vote")
		}
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "Vote withdrawn successfully"})
}

func (h *VoteHandler) respondWithJSON(w http.ResponseWriter, status int, data interface{}) {
	response, err := json.Marshal(data)
	if err != nil {
		h.logger.ErrorContext(context.Background(), "Failed to marshal response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(response); err != nil {
		h.logger.ErrorContext(context.Background(), "Failed to write response", "error", err)
		return
	}
}

func (h *VoteHandler) respondWithError(w http.ResponseWriter, status int, message string) {
	h.respondWithJSON(w, status, map[string]string{"error": message})
}
