package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"task-4.1-user-management/internal/api"
	"task-4.1-user-management/internal/middleware"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/service"
)

type MockVoteService struct {
	mock.Mock
}

func (m *MockVoteService) Vote(ctx context.Context, userID string, targetID string, vote models.VoteValue) error {
	args := m.Called(ctx, userID, targetID, vote)
	return args.Error(0)
}

func (m *MockVoteService) Withdraw(ctx context.Context, userID string, targetID string) error {
	args := m.Called(ctx, userID, targetID)
	return args.Error(0)
}

func (m *MockVoteService) GetRating(ctx context.Context, targetID string) (int, error) {
	args := m.Called(ctx, targetID)
	return args.Int(0), args.Error(1)
}

func setupVoteTest() (*MockVoteService, *api.VoteHandler) {
	mockService := new(MockVoteService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	handler := api.NewVoteHandler(mockService, logger)
	return mockService, handler
}

func TestVoteUser(t *testing.T) {
	mockService, handler := setupVoteTest()

	t.Run("Success upvote", func(t *testing.T) {
		input := models.VoteRequest{Vote: models.Upvote}
		voteData, err := json.Marshal(input)
		require.NoError(t, err)

		targetID := "target123"
		userID := "user123"

		req, err := http.NewRequest("POST", "/users/"+targetID+"/vote", bytes.NewBuffer(voteData))
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{"id": targetID})
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, userID))

		mockService.On("Vote", mock.Anything, userID, targetID, models.Upvote).Return(nil).Once()

		rr := httptest.NewRecorder()
		handler.VoteUser(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]string
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "Vote successful", response["message"])
	})

	t.Run("Invalid vote value", func(t *testing.T) {
		input := models.VoteRequest{Vote: 2} // Invalid vote value
		voteData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("POST", "/users/123/vote", bytes.NewBuffer(voteData))
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{"id": "123"})
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, "user123"))

		rr := httptest.NewRecorder()
		handler.VoteUser(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("Self vote", func(t *testing.T) {
		input := models.VoteRequest{Vote: models.Upvote}
		voteData, err := json.Marshal(input)
		require.NoError(t, err)

		userID := "user123"
		req, err := http.NewRequest("POST", "/users/"+userID+"/vote", bytes.NewBuffer(voteData))
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{"id": userID})
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, userID))

		mockService.On("Vote", mock.Anything, userID, userID, models.Upvote).
			Return(service.ErrSelfVote).Once()

		rr := httptest.NewRecorder()
		handler.VoteUser(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})

	t.Run("Rate limited", func(t *testing.T) {
		input := models.VoteRequest{Vote: models.Upvote}
		voteData, err := json.Marshal(input)
		require.NoError(t, err)

		targetID := "target123"
		userID := "user123"

		req, err := http.NewRequest("POST", "/users/"+targetID+"/vote", bytes.NewBuffer(voteData))
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{"id": targetID})
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, userID))

		mockService.On("Vote", mock.Anything, userID, targetID, models.Upvote).
			Return(service.ErrRateLimited).Once()

		rr := httptest.NewRecorder()
		handler.VoteUser(rr, req)

		assert.Equal(t, http.StatusTooManyRequests, rr.Code)
	})
}

func TestWithdrawVote(t *testing.T) {
	mockService, handler := setupVoteTest()

	t.Run("Success", func(t *testing.T) {
		targetID := "target123"
		userID := "user123"

		req, err := http.NewRequest("DELETE", "/users/"+targetID+"/vote", nil)
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{"id": targetID})
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, userID))

		mockService.On("Withdraw", mock.Anything, userID, targetID).Return(nil).Once()

		rr := httptest.NewRecorder()
		handler.WithdrawVote(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]string
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "Vote withdrawn successfully", response["message"])
	})

	t.Run("Vote not found", func(t *testing.T) {
		targetID := "target123"
		userID := "user123"

		req, err := http.NewRequest("DELETE", "/users/"+targetID+"/vote", nil)
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{"id": targetID})
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, userID))

		mockService.On("Withdraw", mock.Anything, userID, targetID).
			Return(service.ErrVoteNotFound).Once()

		rr := httptest.NewRecorder()
		handler.WithdrawVote(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("User not found", func(t *testing.T) {
		targetID := "target123"
		userID := "user123"

		req, err := http.NewRequest("DELETE", "/users/"+targetID+"/vote", nil)
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{"id": targetID})
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, userID))

		mockService.On("Withdraw", mock.Anything, userID, targetID).
			Return(service.ErrUserNotFound).Once()

		rr := httptest.NewRecorder()
		handler.WithdrawVote(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})
}
