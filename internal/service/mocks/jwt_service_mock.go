package mocks

import (
	"github.com/stretchr/testify/mock"
	"task-4.1-user-management/internal/models"
)

type MockJWTService struct {
	mock.Mock
}

func (m *MockJWTService) GenerateToken(userID, email string, role models.Role) (string, error) {
	args := m.Called(userID, email, role)
	return args.String(0), args.Error(1)
}
