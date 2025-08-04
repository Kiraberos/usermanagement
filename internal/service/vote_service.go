package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"task-4.1-user-management/internal/middleware"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/repository"
)

var (
	ErrInvalidVoteValue  = errors.New("invalid vote value: must be -1 or 1")
	ErrSelfVote          = errors.New("cannot vote for yourself")
	ErrRateLimited       = errors.New("rate limited: can only vote once per minute")
	ErrVoteNotFound      = errors.New("vote not found")
	ErrVoteAlreadyExists = errors.New("cannot vote twice for the same profile with same value")
)

type VoteRepository interface {
	CreateVote(ctx context.Context, vote *models.Vote) error
	UpdateVote(ctx context.Context, userID, targetID primitive.ObjectID, value models.VoteValue, lastVote time.Time) error
	GetVote(ctx context.Context, userID, targetID primitive.ObjectID) (*models.Vote, error)
	DeleteVote(ctx context.Context, userID, targetID primitive.ObjectID) error
	GetRating(ctx context.Context, targetID primitive.ObjectID) (int, error)
}

type VoteService struct {
	voteRepo     VoteRepository
	userRepo     UserRepository
	logger       *slog.Logger
	cacheService VoteCacheService
}

type VoteCacheService interface {
	middleware.CacheService
}

func NewVoteService(voteRepo VoteRepository, userRepo UserRepository, logger *slog.Logger) *VoteService {
	return &VoteService{
		voteRepo:     voteRepo,
		userRepo:     userRepo,
		logger:       logger,
		cacheService: nil,
	}
}

func (s *VoteService) WithCacheService(cacheService VoteCacheService) *VoteService {
	s.cacheService = cacheService
	return s
}

func (s *VoteService) Vote(ctx context.Context, userID string, targetID string, value models.VoteValue) error {
	if value != models.Upvote && value != models.Downvote {
		return ErrInvalidVoteValue
	}

	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to parse user ID", "error", err, "userID", userID)
		return err
	}

	targetObjID, err := primitive.ObjectIDFromHex(targetID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to parse target user ID", "error", err, "targetID", targetID)
		return err
	}

	if userID == targetID {
		return ErrSelfVote
	}

	_, err = s.userRepo.GetByID(ctx, targetID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return ErrUserNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to get target user", "error", err, "targetID", targetID)
		return err
	}

	existingVote, err := s.voteRepo.GetVote(ctx, userObjID, targetObjID)
	if err != nil && !errors.Is(err, repository.ErrVoteNotFound) {
		s.logger.ErrorContext(ctx, "Failed to check existing vote", "error", err)
		return err
	}

	now := time.Now()

	if existingVote != nil {
		if now.Sub(existingVote.LastVote) < time.Minute {
			return ErrRateLimited
		}

		if existingVote.Value == value {
			return ErrVoteAlreadyExists
		}

		err = s.voteRepo.UpdateVote(ctx, userObjID, targetObjID, value, now)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to update vote", "error", err)
			return err
		}
	} else {
		vote := &models.Vote{
			UserID:    userObjID,
			TargetID:  targetObjID,
			Value:     value,
			CreatedAt: now,
			UpdatedAt: now,
			LastVote:  now,
		}

		err = s.voteRepo.CreateVote(ctx, vote)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to create vote", "error", err)
			return err
		}
	}

	if s.cacheService != nil {
		middleware.InvalidateUserCache(s.cacheService, targetID, s.logger)
	}

	s.logger.InfoContext(ctx, "Vote operation successful",
		"userID", userID,
		"targetID", targetID,
		"value", value,
		"operation", existingVote == nil)
	return nil
}

func (s *VoteService) Withdraw(ctx context.Context, userID string, targetID string) error {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to parse user ID", "error", err, "userID", userID)
		return err
	}

	targetObjID, err := primitive.ObjectIDFromHex(targetID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to parse target user ID", "error", err, "targetID", targetID)
		return err
	}

	err = s.voteRepo.DeleteVote(ctx, userObjID, targetObjID)
	if err != nil {
		if errors.Is(err, repository.ErrVoteNotFound) {
			return ErrVoteNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to withdraw vote", "error", err)
		return err
	}

	if s.cacheService != nil {
		middleware.InvalidateUserCache(s.cacheService, targetID, s.logger)
	}

	s.logger.InfoContext(ctx, "Vote withdrawn successfully", "userID", userID, "targetID", targetID)
	return nil
}

func (s *VoteService) GetRating(ctx context.Context, targetID string) (int, error) {
	targetObjID, err := primitive.ObjectIDFromHex(targetID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to parse target user ID", "error", err, "targetID", targetID)
		return 0, err
	}

	cacheKey := targetID
	cachedRating, err := s.cacheService.Get(ctx, cacheKey)
	if err == nil && cachedRating != "" {
		// First try direct integer conversion
		rating, err := strconv.Atoi(cachedRating)
		if err == nil {
			s.logger.InfoContext(ctx, "Vote rating from cache", "rating", rating, "targetID", targetID)
			return rating, nil
		}

		var userData struct {
			Rating int `json:"rating"`
		}
		if jsonErr := json.Unmarshal([]byte(cachedRating), &userData); jsonErr == nil {
			s.logger.InfoContext(ctx, "Vote rating from cached user object", "rating", userData.Rating, "targetID", targetID)
			return userData.Rating, nil
		}
		s.logger.WarnContext(ctx, "Failed to parse cached rating", "error", err, "targetID", targetID)
	}

	_, err = s.userRepo.GetByID(ctx, targetID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return 0, ErrUserNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to get user", "error", err, "targetID", targetID)
		return 0, err
	}

	rating, err := s.voteRepo.GetRating(ctx, targetObjID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get rating", "error", err, "targetID", targetID)
		return 0, err
	}

	return rating, nil
}
