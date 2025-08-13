package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/Kiraberos/grpc/user-grpc-lib/proto/user/v1"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/service"
)

// UserServiceAdapter adapts the existing HTTP user service to the gRPC interface
// This ensures we reuse all existing business logic without duplication
type UserServiceAdapter struct {
	pb.UnimplementedUserServiceServer
	userService   *service.UserService
	ratingService RatingService
}

type RatingService interface {
	GetRating(ctx context.Context, targetID string) (int, error)
}

func NewUserServiceAdapter(userService *service.UserService, ratingService RatingService) *UserServiceAdapter {
	return &UserServiceAdapter{
		userService:   userService,
		ratingService: ratingService,
	}
}

func (a *UserServiceAdapter) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	// Convert gRPC input to existing service input
	serviceInput := models.UserCreate{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	// Delegate to existing service
	user, err := a.userService.CreateUser(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	return &pb.CreateUserResponse{
		User: a.convertUserToProto(ctx, user),
	}, nil
}

func (a *UserServiceAdapter) GetUserByID(ctx context.Context, req *pb.GetUserByIDRequest) (*pb.GetUserByIDResponse, error) {
	user, err := a.userService.GetUserByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.GetUserByIDResponse{
		User: a.convertUserToProto(ctx, user),
	}, nil
}

func (a *UserServiceAdapter) GetUserByEmail(ctx context.Context, req *pb.GetUserByEmailRequest) (*pb.GetUserByEmailResponse, error) {
	user, err := a.userService.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	return &pb.GetUserByEmailResponse{
		User: a.convertUserToProto(ctx, user),
	}, nil
}

func (a *UserServiceAdapter) GetUsers(ctx context.Context, req *pb.GetUsersRequest) (*pb.GetUsersResponse, error) {
	// Delegate to existing service
	result, err := a.userService.ListUsers(ctx, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	protoUsers := make([]*pb.User, len(result.Users))
	for i, user := range result.Users {
		protoUsers[i] = a.convertUserToProto(ctx, &user)
	}

	return &pb.GetUsersResponse{
		Users:      protoUsers,
		Total:      result.TotalCount,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}, nil
}

// UpdateUser implements the gRPC interface
func (a *UserServiceAdapter) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	// Convert gRPC input to existing service input
	serviceInput := models.UserUpdate{}
	if req.FirstName != nil {
		serviceInput.FirstName = req.FirstName
	}
	if req.LastName != nil {
		serviceInput.LastName = req.LastName
	}

	// Delegate to existing service
	user, err := a.userService.UpdateUser(ctx, req.Id, serviceInput)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateUserResponse{
		User: a.convertUserToProto(ctx, user),
	}, nil
}

// DeleteUser implements the gRPC interface
func (a *UserServiceAdapter) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	// Convert gRPC role to domain role
	domainRole := a.convertProtoRoleToDomain(req.ActorRole)

	// Delegate to existing service
	err := a.userService.DeleteUser(ctx, req.Id, req.ActorId, domainRole)
	if err != nil {
		return nil, err
	}

	return &pb.DeleteUserResponse{
		Success: true,
	}, nil
}

func (a *UserServiceAdapter) convertUserToProto(ctx context.Context, user *models.User) *pb.User {
	if user == nil {
		return nil
	}

	// Get user rating if rating service is available
	var rating int32
	if a.ratingService != nil {
		if r, err := a.ratingService.GetRating(ctx, user.ID.Hex()); err == nil {
			rating = int32(r)
		}
	}

	protoUser := &pb.User{
		Id:        user.ID.Hex(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      a.convertDomainRoleToProto(user.Role),
		CreatedAt: timestamppb.New(user.CreatedAt),
		UpdatedAt: timestamppb.New(user.UpdatedAt),
		Rating:    rating,
	}

	if user.DeletedAt != nil {
		protoUser.DeletedAt = timestamppb.New(*user.DeletedAt)
	}

	return protoUser
}

// convertDomainRoleToProto converts domain role to protobuf role
func (a *UserServiceAdapter) convertDomainRoleToProto(role models.Role) pb.Role {
	switch role {
	case models.RoleUser:
		return pb.Role_ROLE_USER
	case models.RoleModerator:
		return pb.Role_ROLE_MODERATOR
	case models.RoleAdmin:
		return pb.Role_ROLE_ADMIN
	default:
		return pb.Role_ROLE_USER
	}
}

// convertProtoRoleToDomain converts protobuf role to domain role
func (a *UserServiceAdapter) convertProtoRoleToDomain(role pb.Role) models.Role {
	switch role {
	case pb.Role_ROLE_USER:
		return models.RoleUser
	case pb.Role_ROLE_MODERATOR:
		return models.RoleModerator
	case pb.Role_ROLE_ADMIN:
		return models.RoleAdmin
	default:
		return models.RoleUser
	}
}
