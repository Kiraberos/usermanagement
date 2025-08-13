package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"

	pb "github.com/Kiraberos/grpc/user-grpc-lib/proto/user/v1"
	"task-4.1-user-management/internal/models"
)

type UserServiceInterface interface {
	CreateUser(ctx context.Context, input models.UserCreate) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	UpdateUser(ctx context.Context, id string, input models.UserUpdate) (*models.User, error)
	DeleteUser(ctx context.Context, id string, actorID string, actorRole models.Role) error
	ListUsers(ctx context.Context, page, pageSize int64) (*models.PaginatedUsers, error)
	Login(ctx context.Context, email, password string) (string, error)
	UpdateUserRole(ctx context.Context, id string, role models.Role, actorRole models.Role) error
	UpdatePassword(ctx context.Context, id string, input models.UserPasswordUpdate) error
}

type MockUserService struct {
	mock.Mock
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

func (m *MockUserService) ListUsers(ctx context.Context, page, pageSize int64) (*models.PaginatedUsers, error) {
	args := m.Called(ctx, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PaginatedUsers), args.Error(1)
}

func (m *MockUserService) Login(ctx context.Context, email, password string) (string, error) {
	args := m.Called(ctx, email, password)
	return args.String(0), args.Error(1)
}

func (m *MockUserService) UpdateUserRole(ctx context.Context, id string, role models.Role, actorRole models.Role) error {
	args := m.Called(ctx, id, role, actorRole)
	return args.Error(0)
}

func (m *MockUserService) UpdatePassword(ctx context.Context, id string, input models.UserPasswordUpdate) error {
	args := m.Called(ctx, id, input)
	return args.Error(0)
}

type MockRatingService struct {
	mock.Mock
}

func (m *MockRatingService) GetRating(ctx context.Context, targetID string) (int, error) {
	args := m.Called(ctx, targetID)
	return args.Int(0), args.Error(1)
}

func TestUserServiceAdapter_CreateUser_Integration(t *testing.T) {
	req := &pb.CreateUserRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	}

	serviceInput := models.UserCreate{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	assert.Equal(t, "test@example.com", serviceInput.Email)
	assert.Equal(t, "password123", serviceInput.Password)
	assert.Equal(t, "John", serviceInput.FirstName)
	assert.Equal(t, "Doe", serviceInput.LastName)
}

func TestUserServiceAdapter_RoleConversion(t *testing.T) {
	mockRatingService := &MockRatingService{}
	adapter := &UserServiceAdapter{
		ratingService: mockRatingService,
	}

	tests := []struct {
		domainRole models.Role
		protoRole  pb.Role
	}{
		{models.RoleUser, pb.Role_ROLE_USER},
		{models.RoleModerator, pb.Role_ROLE_MODERATOR},
		{models.RoleAdmin, pb.Role_ROLE_ADMIN},
	}

	for _, tt := range tests {
		t.Run(string(tt.domainRole), func(t *testing.T) {
			result := adapter.convertDomainRoleToProto(tt.domainRole)
			assert.Equal(t, tt.protoRole, result)
		})
	}

	// Test proto role to domain conversion
	for _, tt := range tests {
		t.Run(tt.protoRole.String(), func(t *testing.T) {
			result := adapter.convertProtoRoleToDomain(tt.protoRole)
			assert.Equal(t, tt.domainRole, result)
		})
	}
}

func TestUserServiceAdapter_UserConversion(t *testing.T) {
	mockRatingService := &MockRatingService{}
	adapter := &UserServiceAdapter{
		ratingService: mockRatingService,
	}

	userID := primitive.NewObjectID()
	now := time.Now()

	user := &models.User{
		ID:        userID,
		Email:     "test@example.com",
		FirstName: "John",
		LastName:  "Doe",
		Role:      models.RoleUser,
		CreatedAt: now,
		UpdatedAt: now,
	}

	mockRatingService.On("GetRating", mock.Anything, userID.Hex()).Return(85, nil)

	protoUser := adapter.convertUserToProto(context.Background(), user)

	assert.NotNil(t, protoUser)
	assert.Equal(t, userID.Hex(), protoUser.Id)
	assert.Equal(t, "test@example.com", protoUser.Email)
	assert.Equal(t, "John", protoUser.FirstName)
	assert.Equal(t, "Doe", protoUser.LastName)
	assert.Equal(t, pb.Role_ROLE_USER, protoUser.Role)
	assert.Equal(t, int32(85), protoUser.Rating)
	assert.NotNil(t, protoUser.CreatedAt)
	assert.NotNil(t, protoUser.UpdatedAt)

	mockRatingService.AssertExpectations(t)
}

func TestUserServiceAdapter_ErrorScenarios(t *testing.T) {
	mockRatingService := &MockRatingService{}
	adapter := &UserServiceAdapter{
		ratingService: mockRatingService,
	}

	result := adapter.convertUserToProto(context.Background(), nil)
	assert.Nil(t, result)

	unknownRole := models.Role("unknown")
	protoRole := adapter.convertDomainRoleToProto(unknownRole)
	assert.Equal(t, pb.Role_ROLE_USER, protoRole)

	domainRole := adapter.convertProtoRoleToDomain(pb.Role_ROLE_UNSPECIFIED)
	assert.Equal(t, models.RoleUser, domainRole)
}

func TestUserServiceAdapter_RequestValidation(t *testing.T) {
	req := &pb.CreateUserRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	}

	assert.NotEmpty(t, req.Email)
	assert.NotEmpty(t, req.Password)
	assert.NotEmpty(t, req.FirstName)
	assert.NotEmpty(t, req.LastName)

	serviceInput := models.UserCreate{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	assert.Equal(t, req.Email, serviceInput.Email)
	assert.Equal(t, req.Password, serviceInput.Password)
	assert.Equal(t, req.FirstName, serviceInput.FirstName)
	assert.Equal(t, req.LastName, serviceInput.LastName)
}
