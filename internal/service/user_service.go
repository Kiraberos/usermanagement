package service

import (
	"context"
	"errors"
	"log/slog"

	"task-4.1-user-management/internal/middleware"
	"task-4.1-user-management/internal/models"
	"task-4.1-user-management/internal/repository"
	"task-4.1-user-management/pkg/hasher"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInsufficientRights = errors.New("insufficient rights to perform this operation")
	ErrSameRole           = errors.New("user already has this role")
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, id string, user *models.User) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, params models.PaginationParams) (*models.PaginatedUsers, error)
	UpdateUserRole(ctx context.Context, id string, role models.Role) error
	UpsertAdminUser(ctx context.Context, user *models.User) error
}

type JWTService interface {
	GenerateToken(userID, email string, role models.Role) (string, error)
}

type UserCacheService interface {
	middleware.CacheService
}

type UserService struct {
	repo         UserRepository
	logger       *slog.Logger
	jwtService   JWTService
	cacheService UserCacheService
}

func NewUserService(repo UserRepository, logger *slog.Logger, jwtService JWTService) *UserService {
	return &UserService{
		repo:         repo,
		logger:       logger,
		jwtService:   jwtService,
		cacheService: nil,
	}
}

func (s *UserService) WithCacheService(cacheService UserCacheService) *UserService {
	s.cacheService = cacheService
	return s
}

type AdminConfig struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
}

func (s *UserService) InitializeAdmin(ctx context.Context, adminConfig AdminConfig) error {
	if len(adminConfig.Password) > 72 {
		return errors.New("password length exceeds maximum allowed length of 72 bytes")
	}

	hashedPassword, err := hasher.HashPassword(adminConfig.Password)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to hash admin password", "error", err)
		return err
	}

	admin := &models.User{
		Email:     adminConfig.Email,
		Password:  hashedPassword,
		FirstName: adminConfig.FirstName,
		LastName:  adminConfig.LastName,
		Role:      models.RoleAdmin,
	}

	if err := s.repo.UpsertAdminUser(ctx, admin); err != nil {
		s.logger.ErrorContext(ctx, "Failed to upsert admin user", "error", err, "email", admin.Email)
		return err
	}

	s.logger.InfoContext(ctx, "Admin user created/updated successfully", "email", admin.Email)
	return nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, error) {
	if email == "" || password == "" {
		return "", ErrInvalidCredentials
	}

	user, err := s.AuthenticateUser(ctx, email, password)
	if err != nil {
		return "", err
	}

	token, err := s.jwtService.GenerateToken(user.ID.Hex(), user.Email, user.Role)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to generate JWT token", "error", err, "userId", user.ID.Hex())
		return "", err
	}

	return token, nil
}

func (s *UserService) UpdateUserRole(ctx context.Context, id string, role models.Role, actorRole models.Role) error {
	if actorRole != models.RoleAdmin {
		return ErrInsufficientRights
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return ErrUserNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to get user for role update", "error", err, "userId", id)
		return err
	}

	if user.Role == role {
		return ErrSameRole
	}

	if err := s.repo.UpdateUserRole(ctx, id, role); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update user role", "error", err, "userId", id)
		return err
	}

	s.logger.InfoContext(ctx, "User role updated", "userId", id, "oldRole", user.Role, "newRole", role)

	if s.cacheService != nil {
		middleware.InvalidateUserCache(s.cacheService, id, s.logger)
	}

	return nil
}

func (s *UserService) CreateUser(ctx context.Context, input models.UserCreate) (*models.User, error) {
	hashedPassword, err := hasher.HashPassword(input.Password)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to hash password", "error", err)
		return nil, err
	}

	user := &models.User{
		Email:     input.Email,
		Password:  hashedPassword,
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Role:      models.RoleUser,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			return nil, ErrUserAlreadyExists
		}
		s.logger.ErrorContext(ctx, "Failed to create user", "error", err, "email", input.Email)
		return nil, err
	}

	s.logger.InfoContext(ctx, "User created", "userId", user.ID)
	return user, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to get user", "error", err, "userId", id)
		return nil, err
	}
	return user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id string, input models.UserUpdate) (*models.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to get user for update", "error", err, "userId", id)
		return nil, err
	}

	if input.FirstName != nil {
		user.FirstName = *input.FirstName
	}
	if input.LastName != nil {
		user.LastName = *input.LastName
	}

	if err := s.repo.Update(ctx, id, user); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update user", "error", err, "userId", id)
		return nil, err
	}

	s.logger.InfoContext(ctx, "User updated", "userId", id)

	if s.cacheService != nil {
		middleware.InvalidateUserCache(s.cacheService, id, s.logger)
	}

	return user, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id string, actorID string, actorRole models.Role) error {
	if actorRole != models.RoleAdmin {
		if actorRole == models.RoleUser && id != actorID {
			return ErrInsufficientRights
		}

		if actorRole == models.RoleModerator {
			user, err := s.repo.GetByID(ctx, id)
			if err != nil {
				if errors.Is(err, repository.ErrUserNotFound) {
					return ErrUserNotFound
				}
				s.logger.ErrorContext(ctx, "Failed to get user for deletion check", "error", err, "userId", id)
				return err
			}

			if user.Role != models.RoleUser {
				return ErrInsufficientRights
			}
		}
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return ErrUserNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to delete user", "error", err, "userId", id)
		return err
	}

	s.logger.InfoContext(ctx, "User deleted", "userId", id, "by", actorID, "actorRole", actorRole)

	if s.cacheService != nil {
		middleware.InvalidateUserCache(s.cacheService, id, s.logger)
	}

	return nil
}

func (s *UserService) UpdatePassword(ctx context.Context, id string, input models.UserPasswordUpdate) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return ErrUserNotFound
		}
		s.logger.ErrorContext(ctx, "Failed to get user for password update", "error", err, "userId", id)
		return err
	}

	if !hasher.CheckPassword(input.CurrentPassword, user.Password) {
		return ErrInvalidCredentials
	}

	hashedPassword, err := hasher.HashPassword(input.NewPassword)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to hash new password", "error", err, "userId", id)
		return err
	}

	user.Password = hashedPassword
	if err := s.repo.Update(ctx, id, user); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update password", "error", err, "userId", id)
		return err
	}

	s.logger.InfoContext(ctx, "User password updated", "userId", id)
	return nil
}

func (s *UserService) AuthenticateUser(ctx context.Context, email, password string) (*models.User, error) {
	if email == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		s.logger.ErrorContext(ctx, "Failed to get user by email", "error", err, "email", email)
		return nil, err
	}

	if !hasher.CheckPassword(password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}

func (s *UserService) ListUsers(ctx context.Context, page, pageSize int64) (*models.PaginatedUsers, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	params := models.PaginationParams{
		Page:     page,
		PageSize: pageSize,
	}

	result, err := s.repo.List(ctx, params)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to list users", "error", err, "page", page, "pageSize", pageSize)
		return nil, err
	}

	return result, nil
}
