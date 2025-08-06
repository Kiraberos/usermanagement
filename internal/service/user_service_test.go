package service_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/repository"
	"task-4.1-user-management/internal/repository/mocks"
	"task-4.1-user-management/internal/service"
	serviceMocks "task-4.1-user-management/internal/service/mocks"
	"task-4.1-user-management/pkg/hasher"
)

type mockCacheService struct {
	mock.Mock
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

func setupUserService() (*service.UserService, *mocks.MockUserRepository, *serviceMocks.MockJWTService, *mockCacheService) {
	mockRepo := new(mocks.MockUserRepository)
	mockJWTService := new(serviceMocks.MockJWTService)
	mockCacheService := new(mockCacheService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger, mockJWTService)
	return userService, mockRepo, mockJWTService, mockCacheService
}

func TestUserService_CreateUser(t *testing.T) {
	userService, mockRepo, _, _ := setupUserService()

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
	userService, mockRepo, _, _ := setupUserService()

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
	userService, mockRepo, _, _ := setupUserService()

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

func TestUserService_Login(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockJWTService := new(serviceMocks.MockJWTService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger, mockJWTService)

	email := "test@example.com"
	password := "password123"
	hashedPassword, _ := hasher.HashPassword(password)
	userID := primitive.NewObjectID()
	expectedToken := "jwt.token.example"

	t.Run("Successful login", func(t *testing.T) {
		user := &models.User{
			ID:        userID,
			Email:     email,
			Password:  hashedPassword,
			FirstName: "Test",
			LastName:  "User",
			Role:      models.RoleUser,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mockRepo.On("GetByEmail", mock.Anything, email).Return(user, nil).Once()

		mockJWTService.On("GenerateToken", userID.Hex(), email, models.RoleUser).Return(expectedToken, nil).Once()

		token, err := userService.Login(context.Background(), email, password)

		assert.NoError(t, err)
		assert.Equal(t, expectedToken, token)
		mockRepo.AssertExpectations(t)
		mockJWTService.AssertExpectations(t)
	})

	t.Run("User not found", func(t *testing.T) {
		// Mock repository to return not found error
		mockRepo.On("GetByEmail", mock.Anything, email).Return(nil, repository.ErrUserNotFound).Once()

		// Call login method
		token, err := userService.Login(context.Background(), email, password)

		// Verify error is returned
		assert.ErrorIs(t, err, service.ErrInvalidCredentials)
		assert.Empty(t, token)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Invalid password", func(t *testing.T) {
		// Setup user with incorrect password
		differentHashedPassword, _ := hasher.HashPassword("differentpassword")
		user := &models.User{
			ID:        userID,
			Email:     email,
			Password:  differentHashedPassword,
			FirstName: "Test",
			LastName:  "User",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByEmail", mock.Anything, email).Return(user, nil).Once()

		// Call login method
		token, err := userService.Login(context.Background(), email, password)

		// Verify error is returned
		assert.ErrorIs(t, err, service.ErrInvalidCredentials)
		assert.Empty(t, token)
		mockRepo.AssertExpectations(t)
	})

	t.Run("JWT generation error", func(t *testing.T) {
		// Setup user with correct password
		user := &models.User{
			ID:        userID,
			Email:     email,
			Password:  hashedPassword,
			FirstName: "Test",
			LastName:  "User",
			Role:      models.RoleUser,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByEmail", mock.Anything, email).Return(user, nil).Once()

		// Mock JWT service to return an error
		mockJWTService.On("GenerateToken", userID.Hex(), email, models.RoleUser).
			Return("", errors.New("jwt generation failed")).Once()

		// Call login method
		token, err := userService.Login(context.Background(), email, password)

		// Verify error is returned
		assert.Error(t, err)
		assert.Empty(t, token)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Empty credentials", func(t *testing.T) {
		token, err := userService.Login(context.Background(), "", "")

		assert.ErrorIs(t, err, service.ErrInvalidCredentials)
		assert.Empty(t, token)
	})
}

func TestUserService_UpdateUserRole(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockJWTService := new(serviceMocks.MockJWTService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger, mockJWTService)

	userID := primitive.NewObjectID().Hex()

	t.Run("Successful role update by admin", func(t *testing.T) {
		// Setup user with user role
		user := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "user@example.com",
			Role:      models.RoleUser,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByID", mock.Anything, userID).Return(user, nil).Once()

		// Mock repository update role
		mockRepo.On("UpdateUserRole", mock.Anything, userID, models.RoleModerator).Return(nil).Once()

		// Call update role method as admin
		err := userService.UpdateUserRole(context.Background(), userID, models.RoleModerator, models.RoleAdmin)

		// Verify results
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Non-admin tries to update role", func(t *testing.T) {
		// Call update role method as regular user (should fail without even checking the repo)
		err := userService.UpdateUserRole(context.Background(), userID, models.RoleModerator, models.RoleUser)

		// Verify error is returned for insufficient rights
		assert.ErrorIs(t, err, service.ErrInsufficientRights)
		// No repo calls should happen
		mockRepo.AssertNotCalled(t, "GetByID")
		mockRepo.AssertNotCalled(t, "UpdateUserRole")
	})

	t.Run("User not found", func(t *testing.T) {
		// Mock repository to return not found error
		mockRepo.On("GetByID", mock.Anything, userID).Return(nil, repository.ErrUserNotFound).Once()

		// Call update role method as admin
		err := userService.UpdateUserRole(context.Background(), userID, models.RoleModerator, models.RoleAdmin)

		// Verify error is returned
		assert.ErrorIs(t, err, service.ErrUserNotFound)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "UpdateUserRole")
	})

	t.Run("Same role update attempt", func(t *testing.T) {
		// Setup user with moderator role already
		user := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "mod@example.com",
			Role:      models.RoleModerator,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByID", mock.Anything, userID).Return(user, nil).Once()

		// Call update role method as admin with the same role
		err := userService.UpdateUserRole(context.Background(), userID, models.RoleModerator, models.RoleAdmin)

		// Verify error is returned for same role
		assert.ErrorIs(t, err, service.ErrSameRole)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "UpdateUserRole")
	})

	t.Run("Database error during role update", func(t *testing.T) {
		// Setup user with user role
		user := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "user@example.com",
			Role:      models.RoleUser,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByID", mock.Anything, userID).Return(user, nil).Once()

		// Mock repository update role with error
		dbError := errors.New("database error")
		mockRepo.On("UpdateUserRole", mock.Anything, userID, models.RoleModerator).Return(dbError).Once()

		// Call update role method as admin
		err := userService.UpdateUserRole(context.Background(), userID, models.RoleModerator, models.RoleAdmin)

		// Verify database error is returned
		assert.ErrorIs(t, err, dbError)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_DeleteUser(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockJWTService := new(serviceMocks.MockJWTService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger, mockJWTService)

	userID := primitive.NewObjectID().Hex()
	actorID := primitive.NewObjectID().Hex()

	t.Run("Admin deletes any user", func(t *testing.T) {
		// Mock repository delete success
		mockRepo.On("Delete", mock.Anything, userID).Return(nil).Once()

		// Admin can delete any user without additional checks
		err := userService.DeleteUser(context.Background(), userID, actorID, models.RoleAdmin)

		// Verify results
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("User deletes themselves", func(t *testing.T) {
		// User can only delete themselves
		selfID := primitive.NewObjectID().Hex()

		// Mock repository delete success
		mockRepo.On("Delete", mock.Anything, selfID).Return(nil).Once()

		// User deletes their own account
		err := userService.DeleteUser(context.Background(), selfID, selfID, models.RoleUser)

		// Verify results
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("User cannot delete another user", func(t *testing.T) {
		// User tries to delete another user's account
		err := userService.DeleteUser(context.Background(), userID, actorID, models.RoleUser)

		// Verify error is returned for insufficient rights
		assert.ErrorIs(t, err, service.ErrInsufficientRights)
		mockRepo.AssertNotCalled(t, "Delete")
	})

	t.Run("Moderator can delete regular user", func(t *testing.T) {
		// Setup regular user
		regularUser := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "user@example.com",
			Role:      models.RoleUser,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByID", mock.Anything, userID).Return(regularUser, nil).Once()

		// Mock repository delete success
		mockRepo.On("Delete", mock.Anything, userID).Return(nil).Once()

		// Moderator deletes a regular user
		err := userService.DeleteUser(context.Background(), userID, actorID, models.RoleModerator)

		// Verify results
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Moderator cannot delete admin or moderator", func(t *testing.T) {
		// Setup moderator user
		modUser := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "mod@example.com",
			Role:      models.RoleModerator,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByID", mock.Anything, userID).Return(modUser, nil).Once()

		// Moderator tries to delete another moderator
		err := userService.DeleteUser(context.Background(), userID, actorID, models.RoleModerator)

		// Verify error is returned for insufficient rights
		assert.ErrorIs(t, err, service.ErrInsufficientRights)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "Delete")
	})

	t.Run("User not found for moderator check", func(t *testing.T) {
		// Mock repository to return not found error
		mockRepo.On("GetByID", mock.Anything, userID).Return(nil, repository.ErrUserNotFound).Once()

		// Moderator tries to delete non-existent user
		err := userService.DeleteUser(context.Background(), userID, actorID, models.RoleModerator)

		// Verify error is returned
		assert.ErrorIs(t, err, service.ErrUserNotFound)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "Delete")
	})

	t.Run("User not found during deletion", func(t *testing.T) {
		// Mock repository delete with not found error
		mockRepo.On("Delete", mock.Anything, userID).Return(repository.ErrUserNotFound).Once()

		// Admin tries to delete non-existent user
		err := userService.DeleteUser(context.Background(), userID, actorID, models.RoleAdmin)

		// Verify error is returned
		assert.ErrorIs(t, err, service.ErrUserNotFound)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Database error during deletion", func(t *testing.T) {
		// Mock repository delete with error
		dbError := errors.New("database error")
		mockRepo.On("Delete", mock.Anything, userID).Return(dbError).Once()

		// Admin tries to delete user but database error occurs
		err := userService.DeleteUser(context.Background(), userID, actorID, models.RoleAdmin)

		// Verify database error is returned
		assert.ErrorIs(t, err, dbError)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_UpdatePassword(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockJWTService := new(serviceMocks.MockJWTService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger, mockJWTService)

	userID := primitive.NewObjectID().Hex()
	currentPassword := "currentPassword123"
	hashedCurrentPassword, _ := hasher.HashPassword(currentPassword)
	newPassword := "newPassword456"

	input := models.UserPasswordUpdate{
		CurrentPassword: currentPassword,
		NewPassword:     newPassword,
	}

	t.Run("Successful password update", func(t *testing.T) {
		// Setup user with the current password
		user := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "user@example.com",
			Password:  hashedCurrentPassword,
			FirstName: "Test",
			LastName:  "User",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByID", mock.Anything, userID).Return(user, nil).Once()

		// Mock repository update with new password
		mockRepo.On("Update", mock.Anything, userID, mock.MatchedBy(func(u *models.User) bool {
			// Verify the password was hashed and changed
			isCorrect := hasher.CheckPassword(newPassword, u.Password)
			return isCorrect && u.Password != hashedCurrentPassword
		})).Return(nil).Once()

		// Call update password method
		err := userService.UpdatePassword(context.Background(), userID, input)

		// Verify results
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("User not found", func(t *testing.T) {
		// Mock repository to return not found error
		mockRepo.On("GetByID", mock.Anything, userID).Return(nil, repository.ErrUserNotFound).Once()

		// Call update password method
		err := userService.UpdatePassword(context.Background(), userID, input)

		// Verify error is returned
		assert.ErrorIs(t, err, service.ErrUserNotFound)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "Update")
	})

	t.Run("Invalid current password", func(t *testing.T) {
		// Setup user with different password than provided
		differentHashedPassword, _ := hasher.HashPassword("differentPassword")
		user := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "user@example.com",
			Password:  differentHashedPassword, // Different from the current password provided
			FirstName: "Test",
			LastName:  "User",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByID", mock.Anything, userID).Return(user, nil).Once()

		// Call update password method
		err := userService.UpdatePassword(context.Background(), userID, input)

		// Verify invalid credentials error is returned
		assert.ErrorIs(t, err, service.ErrInvalidCredentials)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "Update")
	})

	t.Run("Database error during user fetch", func(t *testing.T) {
		// Mock repository to return database error
		dbError := errors.New("database error")
		mockRepo.On("GetByID", mock.Anything, userID).Return(nil, dbError).Once()

		// Call update password method
		err := userService.UpdatePassword(context.Background(), userID, input)

		// Verify database error is returned
		assert.ErrorIs(t, err, dbError)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "Update")
	})

	t.Run("Database error during password update", func(t *testing.T) {
		// Setup user with the current password
		user := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "user@example.com",
			Password:  hashedCurrentPassword,
			FirstName: "Test",
			LastName:  "User",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Mock repository to return the user
		mockRepo.On("GetByID", mock.Anything, userID).Return(user, nil).Once()

		// Mock repository update with error
		dbError := errors.New("database error")
		mockRepo.On("Update", mock.Anything, userID, mock.Anything).Return(dbError).Once()

		// Call update password method
		err := userService.UpdatePassword(context.Background(), userID, input)

		// Verify database error is returned
		assert.ErrorIs(t, err, dbError)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Empty current password", func(t *testing.T) {
		// Create input with empty current password
		emptyInput := models.UserPasswordUpdate{
			CurrentPassword: "",
			NewPassword:     newPassword,
		}

		// Call update password method - this should still try to authenticate
		// but will fail at the password check step
		user := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "user@example.com",
			Password:  hashedCurrentPassword,
			FirstName: "Test",
			LastName:  "User",
		}
		mockRepo.On("GetByID", mock.Anything, userID).Return(user, nil).Once()

		err := userService.UpdatePassword(context.Background(), userID, emptyInput)

		// Verify invalid credentials error is returned
		assert.ErrorIs(t, err, service.ErrInvalidCredentials)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "Update")
	})

	t.Run("Empty new password", func(t *testing.T) {
		// Create input with empty new password
		emptyInput := models.UserPasswordUpdate{
			CurrentPassword: currentPassword,
			NewPassword:     "",
		}

		// Setup user with the current password
		user := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     "user@example.com",
			Password:  hashedCurrentPassword,
			FirstName: "Test",
			LastName:  "User",
		}

		// Mock repository to return the user
		mockRepo.On("GetByID", mock.Anything, userID).Return(user, nil).Once()

		// Even with valid current password, empty new password should not be allowed
		// but since this is handled by the validator in the handler, we need to test
		// the service behavior when this happens
		mockRepo.On("Update", mock.Anything, userID, mock.Anything).Return(nil).Once()

		// Call update password method
		err := userService.UpdatePassword(context.Background(), userID, emptyInput)

		// The service itself doesn't validate the new password content
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_UpdateUser(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockJWTService := new(serviceMocks.MockJWTService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger, mockJWTService)

	userID := primitive.NewObjectID().Hex()
	objID, err := primitive.ObjectIDFromHex(userID)
	require.NoError(t, err)

	originalFirstName := "Original"
	originalLastName := "User"

	t.Run("Update both fields", func(t *testing.T) {
		// Original user
		originalUser := &models.User{
			ID:        objID,
			Email:     "user@example.com",
			FirstName: originalFirstName,
			LastName:  originalLastName,
			Role:      models.RoleUser,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Update input with both fields
		newFirstName := "Updated"
		newLastName := "Name"
		input := models.UserUpdate{
			FirstName: &newFirstName,
			LastName:  &newLastName,
		}

		// Mock repository to return the original user
		mockRepo.On("GetByID", mock.Anything, userID).Return(originalUser, nil).Once()

		// Mock repository update
		mockRepo.On("Update", mock.Anything, userID, mock.MatchedBy(func(u *models.User) bool {
			// Verify both fields were updated
			return u.FirstName == newFirstName && u.LastName == newLastName
		})).Return(nil).Once()

		// Call update user method
		updatedUser, err := userService.UpdateUser(context.Background(), userID, input)

		// Verify results
		assert.NoError(t, err)
		assert.NotNil(t, updatedUser)
		assert.Equal(t, newFirstName, updatedUser.FirstName)
		assert.Equal(t, newLastName, updatedUser.LastName)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Update only first name", func(t *testing.T) {
		// Original user
		originalUser := &models.User{
			ID:        objID,
			Email:     "user@example.com",
			FirstName: originalFirstName,
			LastName:  originalLastName,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Update input with only first name
		newFirstName := "UpdatedFirst"
		input := models.UserUpdate{
			FirstName: &newFirstName,
			LastName:  nil, // Don't update last name
		}

		// Mock repository to return the original user
		mockRepo.On("GetByID", mock.Anything, userID).Return(originalUser, nil).Once()

		// Mock repository update
		mockRepo.On("Update", mock.Anything, userID, mock.MatchedBy(func(u *models.User) bool {
			// Verify only first name was updated
			return u.FirstName == newFirstName && u.LastName == originalLastName
		})).Return(nil).Once()

		// Call update user method
		updatedUser, err := userService.UpdateUser(context.Background(), userID, input)

		// Verify results
		assert.NoError(t, err)
		assert.NotNil(t, updatedUser)
		assert.Equal(t, newFirstName, updatedUser.FirstName)
		assert.Equal(t, originalLastName, updatedUser.LastName)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Update only last name", func(t *testing.T) {
		// Original user
		originalUser := &models.User{
			ID:        objID,
			Email:     "user@example.com",
			FirstName: originalFirstName,
			LastName:  originalLastName,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Update input with only last name
		newLastName := "UpdatedLast"
		input := models.UserUpdate{
			FirstName: nil, // Don't update first name
			LastName:  &newLastName,
		}

		// Mock repository to return the original user
		mockRepo.On("GetByID", mock.Anything, userID).Return(originalUser, nil).Once()

		// Mock repository update
		mockRepo.On("Update", mock.Anything, userID, mock.MatchedBy(func(u *models.User) bool {
			// Verify only last name was updated
			return u.FirstName == originalFirstName && u.LastName == newLastName
		})).Return(nil).Once()

		// Call update user method
		updatedUser, err := userService.UpdateUser(context.Background(), userID, input)

		// Verify results
		assert.NoError(t, err)
		assert.NotNil(t, updatedUser)
		assert.Equal(t, originalFirstName, updatedUser.FirstName)
		assert.Equal(t, newLastName, updatedUser.LastName)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Empty update input", func(t *testing.T) {
		// Original user
		originalUser := &models.User{
			ID:        objID,
			Email:     "user@example.com",
			FirstName: originalFirstName,
			LastName:  originalLastName,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Empty update input (no changes)
		input := models.UserUpdate{
			FirstName: nil,
			LastName:  nil,
		}

		// Mock repository to return the original user
		mockRepo.On("GetByID", mock.Anything, userID).Return(originalUser, nil).Once()

		// Mock repository update
		mockRepo.On("Update", mock.Anything, userID, mock.MatchedBy(func(u *models.User) bool {
			// Verify no fields were updated
			return u.FirstName == originalFirstName && u.LastName == originalLastName
		})).Return(nil).Once()

		// Call update user method
		updatedUser, err := userService.UpdateUser(context.Background(), userID, input)

		// Verify results
		assert.NoError(t, err)
		assert.NotNil(t, updatedUser)
		assert.Equal(t, originalFirstName, updatedUser.FirstName)
		assert.Equal(t, originalLastName, updatedUser.LastName)
		mockRepo.AssertExpectations(t)
	})

	t.Run("User not found", func(t *testing.T) {
		// Update input
		newFirstName := "Updated"
		input := models.UserUpdate{
			FirstName: &newFirstName,
		}

		// Mock repository to return not found error
		mockRepo.On("GetByID", mock.Anything, userID).Return(nil, repository.ErrUserNotFound).Once()

		// Call update user method
		updatedUser, err := userService.UpdateUser(context.Background(), userID, input)

		// Verify error is returned
		assert.ErrorIs(t, err, service.ErrUserNotFound)
		assert.Nil(t, updatedUser)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "Update")
	})

	t.Run("Database error during user fetch", func(t *testing.T) {
		// Update input
		newFirstName := "Updated"
		input := models.UserUpdate{
			FirstName: &newFirstName,
		}

		// Mock repository to return database error
		dbError := errors.New("database error")
		mockRepo.On("GetByID", mock.Anything, userID).Return(nil, dbError).Once()

		// Call update user method
		updatedUser, err := userService.UpdateUser(context.Background(), userID, input)

		// Verify database error is returned
		assert.ErrorIs(t, err, dbError)
		assert.Nil(t, updatedUser)
		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "Update")
	})

	t.Run("Database error during update", func(t *testing.T) {
		// Original user
		originalUser := &models.User{
			ID:        objID,
			Email:     "user@example.com",
			FirstName: originalFirstName,
			LastName:  originalLastName,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Update input
		newFirstName := "Updated"
		input := models.UserUpdate{
			FirstName: &newFirstName,
		}

		// Mock repository to return the original user
		mockRepo.On("GetByID", mock.Anything, userID).Return(originalUser, nil).Once()

		// Mock repository update with error
		dbError := errors.New("database error")
		mockRepo.On("Update", mock.Anything, userID, mock.Anything).Return(dbError).Once()

		// Call update user method
		updatedUser, err := userService.UpdateUser(context.Background(), userID, input)

		// Verify database error is returned
		assert.ErrorIs(t, err, dbError)
		assert.Nil(t, updatedUser)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Empty string values", func(t *testing.T) {
		// Original user
		originalUser := &models.User{
			ID:        objID,
			Email:     "user@example.com",
			FirstName: originalFirstName,
			LastName:  originalLastName,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Update with empty string values
		emptyFirstName := ""
		emptyLastName := ""
		input := models.UserUpdate{
			FirstName: &emptyFirstName,
			LastName:  &emptyLastName,
		}

		// Mock repository to return the original user
		mockRepo.On("GetByID", mock.Anything, userID).Return(originalUser, nil).Once()

		// Mock repository update
		mockRepo.On("Update", mock.Anything, userID, mock.MatchedBy(func(u *models.User) bool {
			// Verify empty strings were set (service doesn't validate)
			return u.FirstName == "" && u.LastName == ""
		})).Return(nil).Once()

		// Call update user method
		updatedUser, err := userService.UpdateUser(context.Background(), userID, input)

		// Verify results - the service doesn't validate empty strings
		assert.NoError(t, err)
		assert.NotNil(t, updatedUser)
		assert.Empty(t, updatedUser.FirstName)
		assert.Empty(t, updatedUser.LastName)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_ListUsers(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockJWTService := new(serviceMocks.MockJWTService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger, mockJWTService)

	t.Run("Successful listing with default pagination", func(t *testing.T) {
		// Create expected users list
		users := []models.User{
			{
				ID:        primitive.NewObjectID(),
				Email:     "user1@example.com",
				FirstName: "User",
				LastName:  "One",
				Role:      models.RoleUser,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			{
				ID:        primitive.NewObjectID(),
				Email:     "user2@example.com",
				FirstName: "User",
				LastName:  "Two",
				Role:      models.RoleUser,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		}

		expectedResult := &models.PaginatedUsers{
			Users:      users,
			TotalCount: 2,
			Page:       1,
			PageSize:   10,
			TotalPages: 1,
		}

		// Default pagination should use page 1 and pageSize 10
		mockRepo.On("List", mock.Anything, models.PaginationParams{
			Page:     1,
			PageSize: 10,
		}).Return(expectedResult, nil).Once()

		// Call list users with default pagination (0 values)
		result, err := userService.ListUsers(context.Background(), 0, 0)

		// Verify results
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, expectedResult.TotalCount, result.TotalCount)
		assert.Equal(t, int64(1), result.Page)
		assert.Equal(t, int64(10), result.PageSize)
		assert.Equal(t, len(expectedResult.Users), len(result.Users))
		mockRepo.AssertExpectations(t)
	})

	t.Run("Successful listing with custom pagination", func(t *testing.T) {
		page := int64(2)
		pageSize := int64(5)

		// Create expected users list (empty for this test)
		expectedResult := &models.PaginatedUsers{
			Users:      []models.User{}, // Empty result for page 2
			TotalCount: 7,               // Total 7 users in the system
			Page:       page,
			PageSize:   pageSize,
			TotalPages: 2, // With pageSize 5, we need 2 pages for 7 users
		}

		// Custom pagination should use specified values
		mockRepo.On("List", mock.Anything, models.PaginationParams{
			Page:     page,
			PageSize: pageSize,
		}).Return(expectedResult, nil).Once()

		// Call list users with custom pagination
		result, err := userService.ListUsers(context.Background(), page, pageSize)

		// Verify results
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, expectedResult.TotalCount, result.TotalCount)
		assert.Equal(t, page, result.Page)
		assert.Equal(t, pageSize, result.PageSize)
		assert.Equal(t, int64(2), result.TotalPages)
		assert.Empty(t, result.Users)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative page number", func(t *testing.T) {
		page := int64(-1)
		pageSize := int64(10)

		// Create expected users list
		users := []models.User{
			{
				ID:        primitive.NewObjectID(),
				Email:     "user1@example.com",
				FirstName: "User",
				LastName:  "One",
			},
		}

		expectedResult := &models.PaginatedUsers{
			Users:      users,
			TotalCount: 1,
			Page:       1, // Negative page should be corrected to 1
			PageSize:   10,
			TotalPages: 1,
		}

		// Negative page should be corrected to 1
		mockRepo.On("List", mock.Anything, models.PaginationParams{
			Page:     1, // Service should correct this to 1
			PageSize: pageSize,
		}).Return(expectedResult, nil).Once()

		// Call list users with negative page
		result, err := userService.ListUsers(context.Background(), page, pageSize)

		// Verify results
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, int64(1), result.Page)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative page size", func(t *testing.T) {
		page := int64(1)
		pageSize := int64(-5)

		// Create expected users list
		users := []models.User{
			{
				ID:        primitive.NewObjectID(),
				Email:     "user1@example.com",
				FirstName: "User",
				LastName:  "One",
			},
		}

		expectedResult := &models.PaginatedUsers{
			Users:      users,
			TotalCount: 1,
			Page:       1,
			PageSize:   10, // Negative pageSize should be corrected to 10
			TotalPages: 1,
		}

		// Negative pageSize should be corrected to 10
		mockRepo.On("List", mock.Anything, models.PaginationParams{
			Page:     page,
			PageSize: 10, // Service should correct this to 10
		}).Return(expectedResult, nil).Once()

		// Call list users with negative pageSize
		result, err := userService.ListUsers(context.Background(), page, pageSize)

		// Verify results
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, int64(10), result.PageSize)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Database error during listing", func(t *testing.T) {
		page := int64(1)
		pageSize := int64(10)

		// Mock repository to return database error
		dbError := errors.New("database error")
		mockRepo.On("List", mock.Anything, models.PaginationParams{
			Page:     page,
			PageSize: pageSize,
		}).Return(nil, dbError).Once()

		// Call list users
		result, err := userService.ListUsers(context.Background(), page, pageSize)

		// Verify database error is returned
		assert.ErrorIs(t, err, dbError)
		assert.Nil(t, result)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Empty result set", func(t *testing.T) {
		page := int64(1)
		pageSize := int64(10)

		// Create empty result set
		expectedResult := &models.PaginatedUsers{
			Users:      []models.User{}, // No users in the system
			TotalCount: 0,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: 0,
		}

		mockRepo.On("List", mock.Anything, models.PaginationParams{
			Page:     page,
			PageSize: pageSize,
		}).Return(expectedResult, nil).Once()

		// Call list users
		result, err := userService.ListUsers(context.Background(), page, pageSize)

		// Verify empty result is returned correctly
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, int64(0), result.TotalCount)
		assert.Empty(t, result.Users)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_InitializeAdmin(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockJWTService := new(serviceMocks.MockJWTService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger, mockJWTService)

	validConfig := service.AdminConfig{
		Email:     "admin@example.com",
		Password:  "adminPass123",
		FirstName: "Admin",
		LastName:  "User",
	}

	t.Run("Successful admin initialization", func(t *testing.T) {
		mockRepo.On("UpsertAdminUser", mock.Anything, mock.MatchedBy(func(u *models.User) bool {
			// Verify admin role and other fields
			return u.Email == validConfig.Email &&
				u.FirstName == validConfig.FirstName &&
				u.LastName == validConfig.LastName &&
				u.Role == models.RoleAdmin &&
				hasher.CheckPassword(validConfig.Password, u.Password)
		})).Return(nil).Once()

		err := userService.InitializeAdmin(context.Background(), validConfig)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Empty admin credentials", func(t *testing.T) {
		emptyConfig := service.AdminConfig{
			Email:     "",
			Password:  "",
			FirstName: "",
			LastName:  "",
		}

		// Service should still try to create admin with empty values
		mockRepo.On("UpsertAdminUser", mock.Anything, mock.MatchedBy(func(u *models.User) bool {
			return u.Email == "" && u.FirstName == "" && u.LastName == "" && u.Role == models.RoleAdmin
		})).Return(nil).Once()

		err := userService.InitializeAdmin(context.Background(), emptyConfig)

		assert.NoError(t, err) // Service doesn't validate admin config
		mockRepo.AssertExpectations(t)
	})

	t.Run("Database error", func(t *testing.T) {
		dbError := errors.New("database error")
		mockRepo.On("UpsertAdminUser", mock.Anything, mock.Anything).Return(dbError).Once()

		err := userService.InitializeAdmin(context.Background(), validConfig)

		assert.ErrorIs(t, err, dbError)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_InitializeAdmin_EdgeCases(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockJWTService := new(serviceMocks.MockJWTService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	userService := service.NewUserService(mockRepo, logger, mockJWTService)

	t.Run("Very long credentials", func(t *testing.T) {
		// Create config with very long strings
		longString := strings.Repeat("a", 1000)
		config := service.AdminConfig{
			Email:     longString + "@example.com",
			Password:  longString,
			FirstName: longString,
			LastName:  longString,
		}

		err := userService.InitializeAdmin(context.Background(), config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "password length exceeds maximum")
	})

	t.Run("Special characters in credentials", func(t *testing.T) {
		config := service.AdminConfig{
			Email:     "admin+test@example.com",
			Password:  "pass!@#$%^&*()",
			FirstName: "First-Name",
			LastName:  "O'Last-Name",
		}

		mockRepo.On("UpsertAdminUser", mock.Anything, mock.MatchedBy(func(u *models.User) bool {
			return u.Email == config.Email &&
				u.FirstName == config.FirstName &&
				u.LastName == config.LastName &&
				u.Role == models.RoleAdmin &&
				hasher.CheckPassword(config.Password, u.Password)
		})).Return(nil).Once()

		err := userService.InitializeAdmin(context.Background(), config)
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Concurrent admin initialization", func(t *testing.T) {
		config := service.AdminConfig{
			Email:     "admin@example.com",
			Password:  "password123",
			FirstName: "Admin",
			LastName:  "User",
		}

		// Simulate concurrent calls by having the repository simulate a race condition
		// First call blocks, second call succeeds, then first call fails
		var wg sync.WaitGroup
		wg.Add(2)

		mockRepo.On("UpsertAdminUser", mock.Anything, mock.MatchedBy(func(u *models.User) bool {
			return u.Email == config.Email &&
				u.FirstName == config.FirstName &&
				u.LastName == config.LastName &&
				u.Role == models.RoleAdmin &&
				hasher.CheckPassword(config.Password, u.Password)
		})).Return(nil).Once()

		mockRepo.On("UpsertAdminUser", mock.Anything, mock.MatchedBy(func(u *models.User) bool {
			return u.Email == config.Email &&
				u.FirstName == config.FirstName &&
				u.LastName == config.LastName &&
				u.Role == models.RoleAdmin &&
				hasher.CheckPassword(config.Password, u.Password)
		})).Return(errors.New("concurrent initialization error")).Once()

		// Launch multiple goroutines trying to initialize admin
		results := make(chan error, 2)

		for i := 0; i < 2; i++ {
			go func() {
				defer wg.Done()
				results <- userService.InitializeAdmin(context.Background(), config)
			}()
		}

		// Wait for all goroutines to complete
		wg.Wait()
		close(results)

		// Collect results
		var successCount, errorCount int
		for err := range results {
			if err == nil {
				successCount++
			} else {
				errorCount++
			}
		}

		assert.Equal(t, 1, successCount, "Expected exactly one successful admin initialization")
		assert.Equal(t, 1, errorCount, "Expected exactly one failed admin initialization")
		mockRepo.AssertExpectations(t)
	})
}
