package service_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/repository"
	"task-4.1-user-management/internal/repository/mocks"
	"task-4.1-user-management/internal/service"
	"task-4.1-user-management/pkg/hasher"
)

func TestUserService_CreateUser(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger)

	input := models.UserCreate{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
	}

	t.Run("Successful user creation", func(t *testing.T) {
		mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(user *models.User) bool {
			assert.Equal(t, input.Email, user.Email)
			assert.Equal(t, input.FirstName, user.FirstName)
			assert.Equal(t, input.LastName, user.LastName)
			assert.NotEqual(t, input.Password, user.Password)
			return true
		})).Return(nil).Once()

		user, err := userService.CreateUser(context.Background(), input)

		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, input.Email, user.Email)
		assert.Equal(t, input.FirstName, user.FirstName)
		assert.Equal(t, input.LastName, user.LastName)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Repository error", func(t *testing.T) {
		mockRepo.On("Create", mock.Anything, mock.Anything).Return(errors.New("database error")).Once()

		user, err := userService.CreateUser(context.Background(), input)

		assert.Error(t, err)
		assert.Nil(t, user)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_GetUserByID(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger)

	userID := primitive.NewObjectID().Hex()

	t.Run("User found", func(t *testing.T) {
		objID, err := primitive.ObjectIDFromHex(userID)
		assert.NoError(t, err)

		expectedUser := &models.User{
			ID:        objID,
			Email:     "test@example.com",
			Password:  "hashedpassword",
			FirstName: "Test",
			LastName:  "User",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mockRepo.On("GetByID", mock.Anything, userID).Return(expectedUser, nil).Once()

		user, err := userService.GetUserByID(context.Background(), userID)

		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, userID, user.ID.Hex())
		assert.Equal(t, expectedUser.Email, user.Email)
		mockRepo.AssertExpectations(t)
	})

	t.Run("User not found", func(t *testing.T) {
		mockRepo.On("GetByID", mock.Anything, userID).Return(nil, repository.ErrUserNotFound).Once()

		user, err := userService.GetUserByID(context.Background(), userID)

		assert.ErrorIs(t, err, service.ErrUserNotFound)
		assert.Nil(t, user)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_AuthenticateUser(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger)

	email := "test@example.com"
	password := "password123"
	hashedPassword, _ := hasher.HashPassword(password)

	t.Run("Successful authentication", func(t *testing.T) {
		expectedUser := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     email,
			Password:  hashedPassword,
			FirstName: "Test",
			LastName:  "User",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mockRepo.On("GetByEmail", mock.Anything, email).Return(expectedUser, nil).Once()

		user, err := userService.AuthenticateUser(context.Background(), email, password)

		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, email, user.Email)
		mockRepo.AssertExpectations(t)
	})

	t.Run("User not found", func(t *testing.T) {
		mockRepo.On("GetByEmail", mock.Anything, email).Return(nil, repository.ErrUserNotFound).Once()

		user, err := userService.AuthenticateUser(context.Background(), email, password)

		assert.ErrorIs(t, err, service.ErrInvalidCredentials)
		assert.Nil(t, user)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Invalid password", func(t *testing.T) {
		differentHashedPassword, _ := hasher.HashPassword("differentpassword")

		user := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     email,
			Password:  differentHashedPassword,
			FirstName: "Test",
			LastName:  "User",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mockRepo.On("GetByEmail", mock.Anything, email).Return(user, nil).Once()

		authenticatedUser, err := userService.AuthenticateUser(context.Background(), email, password)

		assert.ErrorIs(t, err, service.ErrInvalidCredentials)
		assert.Nil(t, authenticatedUser)
		mockRepo.AssertExpectations(t)
	})
}
