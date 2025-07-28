package service

import (
	"context"
	"errors"
	"log/slog"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/repository"
)

var (
	ErrInvalidVoteValue  = errors.New("invalid vote value: must be -1 or 1")
	ErrSelfVote          = errors.New("cannot vote for yourself")
	ErrRateLimited       = errors.New("rate limited: can only vote once per minute")
	ErrVoteNotFound      = errors.New("vote not found")
	ErrVoteAlreadyExists = errors.New("cannot vote twice for the same profile")
)

type VoteRepository interface {
	Vote(ctx context.Context, userID, targetID primitive.ObjectID, value models.VoteValue) error
	Withdraw(ctx context.Context, userID, targetID primitive.ObjectID) error
	GetRating(ctx context.Context, targetID primitive.ObjectID) (int, error)
}

type VoteService struct {
	voteRepo VoteRepository
	userRepo UserRepository
	logger   *slog.Logger
}

func NewVoteService(voteRepo VoteRepository, userRepo UserRepository, logger *slog.Logger) *VoteService {
	return &VoteService{
		voteRepo: voteRepo,
		userRepo: userRepo,
		logger:   logger,
	}
}

func (s *VoteService) Vote(ctx context.Context, userID string, targetID string, vote models.VoteValue) error {
	if vote != models.Upvote && vote != models.Downvote {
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

	err = s.voteRepo.Vote(ctx, userObjID, targetObjID, vote)
	if err != nil {
		if errors.Is(err, repository.ErrRateLimited) {
			return ErrRateLimited
		}
		if errors.Is(err, repository.ErrSelfVote) {
			return ErrSelfVote
		}
		if errors.Is(err, repository.ErrAlreadyVoted) {
			return ErrVoteAlreadyExists
		}
		s.logger.ErrorContext(ctx, "Failed to vote", "error", err, "userID", userID, "targetID", targetID, "vote", vote)
		return err
	}

	s.logger.InfoContext(ctx, "User voted successfully", "userID", userID, "targetID", targetID, "vote", vote)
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

	err = s.voteRepo.Withdraw(ctx, userObjID, targetObjID)
	if err != nil {
		if errors.Is(err, repository.ErrVoteNotFound) {
			return ErrVoteNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to withdraw vote", "error", err, "userID", userID, "targetID", targetID)
		return err
	}

	s.logger.InfoContext(ctx, "User withdrew vote successfully", "userID", userID, "targetID", targetID)
	return nil
}

func (s *VoteService) GetRating(ctx context.Context, targetID string) (int, error) {
	targetObjID, err := primitive.ObjectIDFromHex(targetID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to parse target user ID", "error", err, "targetID", targetID)
		return 0, err
	}

	rating, err := s.voteRepo.GetRating(ctx, targetObjID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return 0, ErrUserNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to get user rating", "error", err, "targetID", targetID)
		return 0, err
	}

	return rating, nil
}
