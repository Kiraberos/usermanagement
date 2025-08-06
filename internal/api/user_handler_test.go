package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"log/slog"
	"os"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"task-4.1-user-management/internal/api"
	"task-4.1-user-management/internal/middleware"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/service"
)

type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) UpdateUserRole(ctx context.Context, id string, role models.Role, actorRole models.Role) error {
	args := m.Called(ctx, id, role, actorRole)
	return args.Error(0)
}

func (m *MockUserService) Login(ctx context.Context, email, password string) (string, error) {
	args := m.Called(ctx, email, password)
	if args.Get(0) == nil {
		return "", args.Error(1)
	}
	return args.Get(0).(string), args.Error(1)
}

func (m *MockUserService) CreateUser(ctx context.Context, input models.UserCreate) (*models.User, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) UpdateUser(ctx context.Context, id string, input models.UserUpdate) (*models.User, error) {
	args := m.Called(ctx, id, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) DeleteUser(ctx context.Context, id string, actorID string, actorRole models.Role) error {
	args := m.Called(ctx, id, actorID, actorRole)
	return args.Error(0)
}

func (m *MockUserService) UpdatePassword(ctx context.Context, id string, input models.UserPasswordUpdate) error {
	args := m.Called(ctx, id, input)
	return args.Error(0)
}

func (m *MockUserService) ListUsers(ctx context.Context, page, pageSize int64) (*models.PaginatedUsers, error) {
	args := m.Called(ctx, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PaginatedUsers), args.Error(1)
}

func (m *MockUserService) AuthenticateUser(ctx context.Context, email, password string) (*models.User, error) {
	args := m.Called(ctx, email, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func setupTest() (*MockUserService, *api.UserHandler, *slog.Logger) {
	mockService := new(MockUserService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	handler := api.NewUserHandler(mockService, logger)
	return mockService, handler, logger
}

func strPtr(s string) *string {
	return &s
}

func addAuthToContext(r *http.Request, userID string) *http.Request {
	ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
	ctx = context.WithValue(ctx, middleware.UserRoleKey, models.RoleUser)
	return r.WithContext(ctx)
}

func addAuthToContextWithRole(r *http.Request, userID string, role models.Role) *http.Request {
	ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
	ctx = context.WithValue(ctx, middleware.UserRoleKey, role)
	return r.WithContext(ctx)
}

func TestListUsers(t *testing.T) {
	mockService, handler, _ := setupTest()

	t.Run("Success with default pagination", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users", nil)
		require.NoError(t, err)

		users := []models.User{
			{
				ID:        primitive.NewObjectID(),
				Email:     "user1@example.com",
				FirstName: "User",
				LastName:  "One",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			{
				ID:        primitive.NewObjectID(),
				Email:     "user2@example.com",
				FirstName: "User",
				LastName:  "Two",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		}

		expectedResponse := &models.PaginatedUsers{
			Users:      users,
			TotalCount: 2,
			Page:       1,
			PageSize:   10,
			TotalPages: 1,
		}

		mockService.On("ListUsers", mock.Anything, int64(1), int64(10)).Return(expectedResponse, nil).Once()

		rr := httptest.NewRecorder()
		handler.ListUsers(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var actualResponse models.PaginatedUsers
		err = json.Unmarshal(rr.Body.Bytes(), &actualResponse)
		require.NoError(t, err)

		assert.Equal(t, expectedResponse.TotalCount, actualResponse.TotalCount)
		assert.Equal(t, expectedResponse.Page, actualResponse.Page)
		assert.Equal(t, expectedResponse.PageSize, actualResponse.PageSize)
		assert.Len(t, actualResponse.Users, len(expectedResponse.Users))
	})

	t.Run("Success with custom pagination", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users?page=2&pageSize=5", nil)
		require.NoError(t, err)

		expectedResponse := &models.PaginatedUsers{
			Users:      []models.User{},
			TotalCount: 10,
			Page:       2,
			PageSize:   5,
			TotalPages: 2,
		}

		mockService.On("ListUsers", mock.Anything, int64(2), int64(5)).Return(expectedResponse, nil).Once()

		rr := httptest.NewRecorder()
		handler.ListUsers(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var actualResponse models.PaginatedUsers
		err = json.Unmarshal(rr.Body.Bytes(), &actualResponse)
		require.NoError(t, err)

		assert.Equal(t, expectedResponse.Page, actualResponse.Page)
		assert.Equal(t, expectedResponse.PageSize, actualResponse.PageSize)
	})

	t.Run("Invalid page parameter", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users?page=invalid", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		handler.ListUsers(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]string
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "Invalid page parameter", response["error"])
	})

	t.Run("Invalid pageSize parameter", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users?pageSize=invalid", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		handler.ListUsers(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]string
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "Invalid pageSize parameter (must be between 1 and 100)", response["error"])
	})

	t.Run("Service error", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users", nil)
		require.NoError(t, err)

		mockService.On("ListUsers", mock.Anything, int64(1), int64(10)).Return(nil, errors.New("service error")).Once()

		rr := httptest.NewRecorder()
		handler.ListUsers(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]string
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "Failed to retrieve users", response["error"])
	})
}

func TestGetUser(t *testing.T) {
	mockService, handler, _ := setupTest()

	t.Run("Success", func(t *testing.T) {
		userID := primitive.NewObjectID()
		req, err := http.NewRequest("GET", "/users/"+userID.Hex(), nil)
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{
			"id": userID.Hex(),
		})

		expectedUser := &models.User{
			ID:        userID,
			Email:     "user@example.com",
			FirstName: "Test",
			LastName:  "User",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mockService.On("GetUserByID", mock.Anything, userID.Hex()).Return(expectedUser, nil).Once()

		rr := httptest.NewRecorder()
		handler.GetUser(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var actualUser models.CacheableUser
		err = json.Unmarshal(rr.Body.Bytes(), &actualUser)
		require.NoError(t, err)

		assert.Equal(t, userID, actualUser.ID)
		assert.Equal(t, expectedUser.FirstName, actualUser.FirstName)
		assert.Equal(t, expectedUser.LastName, actualUser.LastName)
	})

	t.Run("User not found", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		req, err := http.NewRequest("GET", "/users/"+userID, nil)
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{
			"id": userID,
		})

		mockService.On("GetUserByID", mock.Anything, userID).
			Return(nil, service.ErrUserNotFound).Once()

		rr := httptest.NewRecorder()
		handler.GetUser(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("Service error", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		req, err := http.NewRequest("GET", "/users/"+userID, nil)
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{
			"id": userID,
		})

		mockService.On("GetUserByID", mock.Anything, userID).
			Return(nil, errors.New("service error")).Once()

		rr := httptest.NewRecorder()
		handler.GetUser(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	})

	t.Run("Missing ID parameter", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users/", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		handler.GetUser(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestCreateUser(t *testing.T) {
	mockService, handler, _ := setupTest()

	t.Run("Success", func(t *testing.T) {
		input := models.UserCreate{
			Email:     "new@example.com",
			Password:  "password123",
			FirstName: "New",
			LastName:  "User",
		}

		userData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("POST", "/users", bytes.NewBuffer(userData))
		require.NoError(t, err)

		createdUser := &models.User{
			ID:        primitive.NewObjectID(),
			Email:     input.Email,
			FirstName: input.FirstName,
			LastName:  input.LastName,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mockService.On("CreateUser", mock.Anything, mock.MatchedBy(func(arg models.UserCreate) bool {
			return arg.Email == input.Email &&
				arg.Password == input.Password &&
				arg.FirstName == input.FirstName &&
				arg.LastName == input.LastName
		})).Return(createdUser, nil).Once()

		rr := httptest.NewRecorder()
		handler.CreateUser(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)

		var responseUser models.User
		err = json.Unmarshal(rr.Body.Bytes(), &responseUser)
		require.NoError(t, err)

		assert.Equal(t, createdUser.ID, responseUser.ID)
		assert.Equal(t, input.Email, responseUser.Email)
		assert.Equal(t, input.FirstName, responseUser.FirstName)
		assert.Equal(t, input.LastName, responseUser.LastName)
		assert.Empty(t, responseUser.Password)
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		req, err := http.NewRequest("POST", "/users", bytes.NewBufferString("invalid json"))
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		handler.CreateUser(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("Service error", func(t *testing.T) {
		input := models.UserCreate{
			Email:     "new@example.com",
			Password:  "password123",
			FirstName: "New",
			LastName:  "User",
		}

		userData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("POST", "/users", bytes.NewBuffer(userData))
		require.NoError(t, err)

		mockService.On("CreateUser", mock.Anything, mock.MatchedBy(func(arg models.UserCreate) bool {
			return arg.Email == input.Email
		})).Return(nil, errors.New("service error")).Once()

		rr := httptest.NewRecorder()
		handler.CreateUser(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	})

	t.Run("User already exists", func(t *testing.T) {
		input := models.UserCreate{
			Email:     "existing@example.com",
			Password:  "password123",
			FirstName: "Existing",
			LastName:  "User",
		}

		userData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("POST", "/users", bytes.NewBuffer(userData))
		require.NoError(t, err)

		mockService.On("CreateUser", mock.Anything, mock.MatchedBy(func(arg models.UserCreate) bool {
			return arg.Email == input.Email
		})).Return(nil, service.ErrUserAlreadyExists).Once()

		rr := httptest.NewRecorder()
		handler.CreateUser(rr, req)

		assert.Equal(t, http.StatusConflict, rr.Code)
	})
}

func TestUpdateUser(t *testing.T) {
	mockService, handler, _ := setupTest()

	t.Run("Success", func(t *testing.T) {
		userID := primitive.NewObjectID()
		input := models.UserUpdate{
			FirstName: strPtr("Updated"),
			LastName:  strPtr("User"),
		}

		userData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("PUT", "/users/"+userID.Hex(), bytes.NewBuffer(userData))
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{
			"id": userID.Hex(),
		})

		req = addAuthToContext(req, userID.Hex())

		updatedUser := &models.User{
			ID:        userID,
			Email:     "user@example.com",
			FirstName: *input.FirstName,
			LastName:  *input.LastName,
			UpdatedAt: time.Now(),
		}

		mockService.On("UpdateUser", mock.Anything, userID.Hex(), input).
			Return(updatedUser, nil).Once()

		rr := httptest.NewRecorder()
		handler.UpdateUser(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var responseUser models.User
		err = json.Unmarshal(rr.Body.Bytes(), &responseUser)
		require.NoError(t, err)

		assert.Equal(t, updatedUser.ID, responseUser.ID)
		assert.Equal(t, *input.FirstName, responseUser.FirstName)
		assert.Equal(t, *input.LastName, responseUser.LastName)
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()

		req, err := http.NewRequest("PUT", "/users/"+userID, bytes.NewBufferString("invalid json"))
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{
			"id": userID,
		})

		req = addAuthToContext(req, userID)

		rr := httptest.NewRecorder()
		handler.UpdateUser(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("User not found", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		input := models.UserUpdate{
			FirstName: strPtr("Updated"),
			LastName:  strPtr("User"),
		}

		userData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("PUT", "/users/"+userID, bytes.NewBuffer(userData))
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{
			"id": userID,
		})

		req = addAuthToContext(req, userID)

		mockService.On("UpdateUser", mock.Anything, userID, input).
			Return(nil, service.ErrUserNotFound).Once()

		rr := httptest.NewRecorder()
		handler.UpdateUser(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})
}

func TestUpdatePassword(t *testing.T) {
	mockService, handler, _ := setupTest()

	t.Run("Success", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		input := models.UserPasswordUpdate{
			CurrentPassword: "oldpass123",
			NewPassword:     "newpass123",
		}

		userData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("PUT", "/users/"+userID+"/password", bytes.NewBuffer(userData))
		require.NoError(t, err)
		req = mux.SetURLVars(req, map[string]string{"id": userID})
		req = addAuthToContext(req, userID)

		mockService.On("UpdatePassword", mock.Anything, userID, input).Return(nil).Once()

		rr := httptest.NewRecorder()
		handler.UpdatePassword(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("Unauthorized", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		differentUserID := primitive.NewObjectID().Hex()
		input := models.UserPasswordUpdate{
			CurrentPassword: "oldpass123",
			NewPassword:     "newpass123",
		}

		userData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("PUT", "/users/"+userID+"/password", bytes.NewBuffer(userData))
		require.NoError(t, err)
		req = mux.SetURLVars(req, map[string]string{"id": userID})
		req = addAuthToContext(req, differentUserID)

		rr := httptest.NewRecorder()
		handler.UpdatePassword(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		req, err := http.NewRequest("PUT", "/users/"+userID+"/password", bytes.NewBufferString("invalid json"))
		require.NoError(t, err)
		req = mux.SetURLVars(req, map[string]string{"id": userID})
		req = addAuthToContext(req, userID)

		rr := httptest.NewRecorder()
		handler.UpdatePassword(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestDeleteUser(t *testing.T) {
	mockService, handler, _ := setupTest()

	t.Run("Success", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()

		req, err := http.NewRequest("DELETE", "/users/"+userID, nil)
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{
			"id": userID,
		})

		req = addAuthToContext(req, userID)

		mockService.On("DeleteUser", mock.Anything, userID, userID, models.RoleUser).Return(nil).Once()

		rr := httptest.NewRecorder()
		handler.DeleteUser(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("User not found", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()

		req, err := http.NewRequest("DELETE", "/users/"+userID, nil)
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{
			"id": userID,
		})

		req = addAuthToContext(req, userID)

		mockService.On("DeleteUser", mock.Anything, userID, userID, models.RoleUser).
			Return(service.ErrUserNotFound).Once()

		rr := httptest.NewRecorder()
		handler.DeleteUser(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("Service error", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()

		req, err := http.NewRequest("DELETE", "/users/"+userID, nil)
		require.NoError(t, err)

		req = mux.SetURLVars(req, map[string]string{
			"id": userID,
		})

		req = addAuthToContext(req, userID)

		mockService.On("DeleteUser", mock.Anything, userID, userID, models.RoleUser).
			Return(errors.New("service error")).Once()

		rr := httptest.NewRecorder()
		handler.DeleteUser(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	})
}

func TestUpdateUserRole(t *testing.T) {
	mockService, handler, _ := setupTest()

	t.Run("Success", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		adminID := primitive.NewObjectID().Hex()
		input := struct {
			Role models.Role `json:"role"`
		}{
			Role: models.RoleModerator,
		}

		roleData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("PUT", "/users/"+userID+"/role", bytes.NewBuffer(roleData))
		require.NoError(t, err)
		req = mux.SetURLVars(req, map[string]string{"id": userID})
		req = addAuthToContext(req, adminID)
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserRoleKey, models.RoleAdmin))

		mockService.On("UpdateUserRole", mock.Anything, userID, input.Role, models.RoleAdmin).Return(nil).Once()

		rr := httptest.NewRecorder()
		handler.UpdateUserRole(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("Unauthorized", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		input := struct {
			Role models.Role `json:"role"`
		}{
			Role: models.RoleModerator,
		}

		roleData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("PUT", "/users/"+userID+"/role", bytes.NewBuffer(roleData))
		require.NoError(t, err)
		req = mux.SetURLVars(req, map[string]string{"id": userID})

		rr := httptest.NewRecorder()
		handler.UpdateUserRole(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
		mockService.AssertNotCalled(t, "UpdateUserRole")
	})

	t.Run("Forbidden for non-admin", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		regularUserID := primitive.NewObjectID().Hex()
		input := struct {
			Role models.Role `json:"role"`
		}{
			Role: models.RoleModerator,
		}

		roleData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("PUT", "/users/"+userID+"/role", bytes.NewBuffer(roleData))
		require.NoError(t, err)
		req = mux.SetURLVars(req, map[string]string{"id": userID})
		req = addAuthToContextWithRole(req, regularUserID, models.RoleUser)

		mockService.On("UpdateUserRole", mock.Anything, userID, input.Role, models.RoleUser).
			Return(service.ErrInsufficientRights).Once()

		rr := httptest.NewRecorder()
		handler.UpdateUserRole(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("Invalid role", func(t *testing.T) {
		userID := primitive.NewObjectID().Hex()
		adminID := primitive.NewObjectID().Hex()
		input := struct {
			Role models.Role `json:"role"`
		}{
			Role: "invalid_role",
		}

		roleData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("PUT", "/users/"+userID+"/role", bytes.NewBuffer(roleData))
		require.NoError(t, err)
		req = mux.SetURLVars(req, map[string]string{"id": userID})
		req = addAuthToContext(req, adminID)
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserRoleKey, models.RoleAdmin))

		rr := httptest.NewRecorder()
		handler.UpdateUserRole(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestLogin(t *testing.T) {
	mockService, handler, _ := setupTest()

	t.Run("Success", func(t *testing.T) {
		input := struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}{
			Email:    "user@example.com",
			Password: "password123",
		}

		loginData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("POST", "/login", bytes.NewBuffer(loginData))
		require.NoError(t, err)

		expectedToken := "jwt.token.here"
		mockService.On("Login", mock.Anything, input.Email, input.Password).Return(expectedToken, nil).Once()

		rr := httptest.NewRecorder()
		handler.Login(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var response struct {
			Token string `json:"token"`
		}
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, expectedToken, response.Token)
	})

	t.Run("Invalid credentials", func(t *testing.T) {
		input := struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}{
			Email:    "wrong@example.com",
			Password: "wrongpass",
		}

		loginData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("POST", "/login", bytes.NewBuffer(loginData))
		require.NoError(t, err)

		mockService.On("Login", mock.Anything, input.Email, input.Password).
			Return("", service.ErrInvalidCredentials).Once()

		rr := httptest.NewRecorder()
		handler.Login(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		req, err := http.NewRequest("POST", "/login", bytes.NewBufferString("invalid json"))
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		handler.Login(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("Service error", func(t *testing.T) {
		input := struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}{
			Email:    "user@example.com",
			Password: "password123",
		}

		loginData, err := json.Marshal(input)
		require.NoError(t, err)

		req, err := http.NewRequest("POST", "/login", bytes.NewBuffer(loginData))
		require.NoError(t, err)

		mockService.On("Login", mock.Anything, input.Email, input.Password).
			Return("", errors.New("service error")).Once()

		rr := httptest.NewRecorder()
		handler.Login(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	})
}
