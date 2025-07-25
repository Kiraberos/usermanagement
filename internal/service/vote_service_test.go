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
)

// mockVoteRepository is a mock implementation of the VoteRepository interface
type mockVoteRepository struct {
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

// mockUserRepository is a simplified mock implementation of the UserRepository interface
type mockUserRepository struct {
	mock.Mock
}

func (m *mockUserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

// Implement other required methods of UserRepository interface with empty implementations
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

func TestVoteService_Vote(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	validUserID := primitive.NewObjectID()
	validTargetID := primitive.NewObjectID()
	validUserIDStr := validUserID.Hex()
	validTargetIDStr := validTargetID.Hex()

	tests := []struct {
		name          string
		userID        string
		targetID      string
		vote          models.VoteValue
		setupMocks    func(*mockVoteRepository, *mockUserRepository)
		expectedError error
	}{
		{
			name:     "Successful upvote",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			vote:     models.Upvote,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository) {
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(&models.User{
					ID: validTargetID,
				}, nil)
				vr.On("Vote", mock.Anything, validUserID, validTargetID, models.Upvote).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:     "Successful downvote",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			vote:     models.Downvote,
			setupMocks: func(vr *mockVoteRepository, ur *mockUserRepository) {
				ur.On("GetByID", mock.Anything, validTargetIDStr).Return(&models.User{
					ID: validTargetID,
				}, nil)
				vr.On("Vote", mock.Anything, validUserID, validTargetID, models.Downvote).Return(nil)
			},
			expectedError: nil,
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
				vr.On("Vote", mock.Anything, validUserID, validTargetID, models.Upvote).Return(repository.ErrRateLimited)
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
				vr.On("Withdraw", mock.Anything, validUserID, validTargetID).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:     "Vote not found",
			userID:   validUserIDStr,
			targetID: validTargetIDStr,
			setupMocks: func(vr *mockVoteRepository) {
				vr.On("Withdraw", mock.Anything, validUserID, validTargetID).Return(repository.ErrVoteNotFound)
			},
			expectedError: ErrVoteNotFound,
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
