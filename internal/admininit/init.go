package admininit

import (
	"context"
	"log/slog"
	"task-4.1-user-management/internal/config"
	"task-4.1-user-management/internal/service"
)

func InitializeAdminFromConfig(ctx context.Context, cfg *config.Config, userService *service.UserService, logger *slog.Logger) {
	adminConfig := service.AdminConfig{
		Email:     cfg.Admin.Email,
		Password:  cfg.Admin.Password,
		FirstName: cfg.Admin.FirstName,
		LastName:  cfg.Admin.LastName,
	}

	if err := userService.InitializeAdmin(ctx, adminConfig); err != nil {
		logger.Error("Failed to initialize admin user", "error", err)
	} else {
		logger.Info("Admin user initialized successfully", "email", cfg.Admin.Email)
	}
}
