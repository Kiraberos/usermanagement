package service

import (
	"context"
	"errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"log/slog"
	"os"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/repository"
	"testing"
	"time"
)

// mockVoteRepository is a mock implementation of the VoteRepository interface
type mockVoteRepository struct {
	mock.Mock
}

type mockUserRepository struct {
	mock.Mock
}

// mockCacheService is a mock implementation of the VoteCacheService interface
type mockCacheService struct {
	mock.Mock
}

func (m *mockVoteRepository) Vote(ctx context.Context, userID, targetID primitive.ObjectID, value models.VoteValue) error {
	args := m.Called(ctx, userID, targetID, value)
	return args.Error(0)
}

func (m *mockVoteRepository) Withdraw(ctx context.Context, userID, targetID primitive.ObjectID) error {
	args := m.Called(ctx, userID, targetID)
	return args.Error(0)
}

func (m *mockVoteRepository) GetRating(ctx context.Context, targetID primitive.ObjectID) (int, error) {
	args := m.Called(ctx, targetID)
	return args.Int(0), args.Error(1)
}

func (m *mockVoteRepository) GetVote(ctx context.Context, userID, targetID primitive.ObjectID) (*models.Vote, error) {
	args := m.Called(ctx, userID, targetID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Vote), args.Error(1)
}

func (m *mockVoteRepository) CreateVote(ctx context.Context, vote *models.Vote) error {
	args := m.Called(ctx, vote)
	return args.Error(0)
}

func (m *mockVoteRepository) UpdateVote(ctx context.Context, userID, targetID primitive.ObjectID, value models.VoteValue, lastVote time.Time) error {
	args := m.Called(ctx, userID, targetID, value, lastVote)
	return args.Error(0)
}

func (m *mockVoteRepository) DeleteVote(ctx context.Context, userID, targetID primitive.ObjectID) error {
	args := m.Called(ctx, userID, targetID)
	return args.Error(0)
}

func (m *mockUserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *mockUserRepository) Create(ctx context.Context, user *models.User) error {
	return nil
}
func (m *mockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return nil, nil
}
func (m *mockUserRepository) Update(ctx context.Context, id string, user *models.User) error {
	return nil
}
func (m *mockUserRepository) Delete(ctx context.Context, id string) error {
	return nil
}
func (m *mockUserRepository) List(ctx context.Context, params models.PaginationParams) (*models.PaginatedUsers, error) {
	return nil, nil
}
func (m *mockUserRepository) UpdateUserRole(ctx context.Context, id string, role models.Role) error {
	return nil
}
func (m *mockUserRepository) UpsertAdminUser(ctx context.Context, user *models.User) error {
	return nil
}

func (m *mockCacheService) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *mockCacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	args := m.Called(ctx, key, value, expiration)
	return args.Error(0)
}

func (m *mockCacheService) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func TestVoteService_Vote(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	validUserID := primitive.NewObjectID()
	validTargetID := primitive.NewObjectID()
	validUserIDStr := validUserID.Hex()
	validTargetIDStr := validTargetID.Hex()
	now := time.Now()

	tests := []struct {
		name          string
		userID        string
		targetID      string
		vote          models.VoteValue
		setupMocks    func(*mockVoteRepository, *mockUserRepository)
		expectedError error
	}{
		{
			name:     "Successful first upvote",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			vote:     models.Upvote,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository) {
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(&models.User{ID: validTargetID}, nil)
				vr.On("GetVote", mock.Anything, validUserID, validTargetID).Return(nil, repository.ErrVoteNotFound)
				vr.On("CreateVote", mock.Anything, mock.MatchedBy(func(vote *models.Vote) bool {
					return vote.UserID == validUserID && vote.TargetID == validTargetID && vote.Value == models.Upvote
				})).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:     "Update existing vote with different value",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			vote:     models.Downvote,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository) {
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(&models.User{ID: validTargetID}, nil)
				vr.On("GetVote", mock.Anything, validUserID, validTargetID).Return(&models.Vote{
					UserID:   validUserID,
					TargetID: validTargetID,
					Value:    models.Upvote,
					LastVote: now.Add(-2 * time.Minute),
				}, nil)
				vr.On("UpdateVote", mock.Anything, validUserID, validTargetID, models.Downvote, mock.AnythingOfType("time.Time")).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:     "Rate limited - too soon to vote again",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			vote:     models.Upvote,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository) {
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(&models.User{ID: validTargetID}, nil)
				vr.On("GetVote", mock.Anything, validUserID, validTargetID).Return(&models.Vote{
					UserID:   validUserID,
					TargetID: validTargetID,
					Value:    models.Downvote,
					LastVote: now.Add(-30 * time.Second),
				}, nil)
			},
			expectedError: ErrRateLimited,
		},
		{
			name:     "Cannot vote same value twice",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			vote:     models.Upvote,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository) {
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(&models.User{ID: validTargetID}, nil)
				vr.On("GetVote", mock.Anything, validUserID, validTargetID).Return(&models.Vote{
					UserID:   validUserID,
					TargetID: validTargetID,
					Value:    models.Upvote,
					LastVote: now.Add(-2 * time.Minute),
				}, nil)
			},
			expectedError: ErrVoteAlreadyExists,
		},
		{
			name:     "Self vote not allowed",
			userID:   validUserIDStr,
			targetID: validUserIDStr, // Same as userID
			vote:     models.Upvote,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository) {
				// No mocks setup needed as it should fail before repository calls
			},
			expectedError: ErrSelfVote,
		},
		{
			name:     "Invalid vote value",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			vote:     2, // Invalid vote value
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository) {
				// No mocks setup needed as it should fail before repository calls
			},
			expectedError: ErrInvalidVoteValue,
		},
		{
			name:     "Rate limited",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			vote:     models.Upvote,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository) {
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(&models.User{
					ID: validTargetID,
				}, nil)
				vr.On("GetVote", mock.Anything, validUserID, validTargetID).Return(&models.Vote{
					UserID:   validUserID,
					TargetID: validTargetID,
					Value:    models.Downvote,
					LastVote: now.Add(-30 * time.Second),
				}, nil)
			},
			expectedError: ErrRateLimited,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			voteRepo := new(mockVoteRepository)
			userRepo := new(mockUserRepository)
			tt.setupMocks(voteRepo, userRepo)

			svc := NewVoteService(voteRepo, userRepo, logger)
			err := svc.Vote(context.Background(), tt.userID, tt.targetID, tt.vote)

			if tt.expectedError != nil {
				assert.True(t, errors.Is(err, tt.expectedError), "Expected error %v, got %v", tt.expectedError, err)
			} else {
				assert.NoError(t, err)
			}

			voteRepo.AssertExpectations(t)
			userRepo.AssertExpectations(t)
		})
	}
}

func TestVoteService_Withdraw(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	validUserID := primitive.NewObjectID()
	validTargetID := primitive.NewObjectID()
	validUserIDStr := validUserID.Hex()
	validTargetIDStr := validTargetID.Hex()

	tests := []struct {
		name          string
		userID        string
		targetID      string
		setupMocks    func(*mockVoteRepository)
		expectedError error
	}{
		{
			name:     "Successful withdraw",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			setupMocks: func(vr *mockVoteRepository) {
				vr.On("DeleteVote", mock.Anything, validUserID, validTargetID).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:     "Vote not found",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			setupMocks: func(vr *mockVoteRepository) {
				vr.On("DeleteVote", mock.Anything, validUserID, validTargetID).Return(repository.ErrVoteNotFound)
			},
			expectedError: ErrVoteNotFound,
		},
		{
			name:     "Invalid user ID format",
			userID:   "invalid-id",
			targetID: validTargetIDStr,
			setupMocks: func(vr *mockVoteRepository) {
				// No mocks needed, should fail on ID parsing
			},
			expectedError: primitive.ErrInvalidHex,
		},
		{
			name:     "Invalid target ID format",
			userID:   validUserIDStr,
			targetID: "invalid-id",
			setupMocks: func(vr *mockVoteRepository) {
				// No mocks needed, should fail on ID parsing
			},
			expectedError: primitive.ErrInvalidHex,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			voteRepo := new(mockVoteRepository)
			userRepo := new(mockUserRepository)
			tt.setupMocks(voteRepo)

			svc := NewVoteService(voteRepo, userRepo, logger)
			err := svc.Withdraw(context.Background(), tt.userID, tt.targetID)

			if tt.expectedError != nil {
				assert.True(t, errors.Is(err, tt.expectedError), "Expected error %v, got %v", tt.expectedError, err)
			} else {
				assert.NoError(t, err)
			}

			voteRepo.AssertExpectations(t)
		})
	}
}

func TestVoteService_GetRating(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	validTargetID := primitive.NewObjectID()
	validTargetIDStr := validTargetID.Hex()

	tests := []struct {
		name           string
		targetID       string
		setupMocks     func(*mockVoteRepository, *mockUserRepository, *mockCacheService)
		expectedRating int
		expectedError  error
	}{
		{
			name:     "Get rating from integer cache",
			targetID: validTargetIDStr,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository, cs *mockCacheService) {
				cs.On("Get", mock.Anything, validTargetIDStr).Return("5", nil)
			},
			expectedRating: 5,
			expectedError:  nil,
		},
		{
			name:     "Get rating from JSON cache",
			targetID: validTargetIDStr,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository, cs *mockCacheService) {
				cs.On("Get", mock.Anything, validTargetIDStr).Return(`{"id":"6877a3635511ee5441a04ec3","rating":2}`, nil)
			},
			expectedRating: 2,
			expectedError:  nil,
		},
		{
			name:     "Cache miss, get from database",
			targetID: validTargetIDStr,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository, cs *mockCacheService) {
				cs.On("Get", mock.Anything, validTargetIDStr).Return("", errors.New("cache miss"))
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(&models.User{ID: validTargetID}, nil)
				vr.On("GetRating", mock.Anything, validTargetID).Return(3, nil)
			},
			expectedRating: 3,
			expectedError:  nil,
		},
		{
			name:     "Invalid cache data",
			targetID: validTargetIDStr,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository, cs *mockCacheService) {
				cs.On("Get", mock.Anything, validTargetIDStr).Return("invalid", nil)
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(&models.User{ID: validTargetID}, nil)
				vr.On("GetRating", mock.Anything, validTargetID).Return(4, nil)
			},
			expectedRating: 4,
			expectedError:  nil,
		},
		{
			name:     "User not found",
			targetID: validTargetIDStr,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository, cs *mockCacheService) {
				cs.On("Get", mock.Anything, validTargetIDStr).Return("", errors.New("cache miss"))
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(nil, repository.ErrUserNotFound)
			},
			expectedRating: 0,
			expectedError:  ErrUserNotFound,
		},
		{
			name:     "Invalid target ID format",
			targetID: "invalid-id",
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository, cs *mockCacheService) {
				// No mocks needed, should fail on ID parsing
			},
			expectedRating: 0,
			expectedError:  primitive.ErrInvalidHex,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			voteRepo := new(mockVoteRepository)
			userRepo := new(mockUserRepository)
			cacheService := new(mockCacheService)
			tt.setupMocks(voteRepo, userRepo, cacheService)

			svc := NewVoteService(voteRepo, userRepo, logger).WithCacheService(cacheService)
			rating, err := svc.GetRating(context.Background(), tt.targetID)

			if tt.expectedError != nil {
				assert.True(t, errors.Is(err, tt.expectedError), "Expected error %v, got %v", tt.expectedError, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedRating, rating)
			}

			voteRepo.AssertExpectations(t)
			userRepo.AssertExpectations(t)
			cacheService.AssertExpectations(t)
		})
	}
}
