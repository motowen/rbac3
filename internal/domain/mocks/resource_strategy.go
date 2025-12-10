package mocks

import (
	"context"
	"rbac5/internal/domain"

	"github.com/stretchr/testify/mock"
)

type ResourceStrategy struct {
	mock.Mock
}

func (m *ResourceStrategy) ValidateAssignment(ctx context.Context, repo domain.UserRoleRepository, ur *domain.UserRole) error {
	args := m.Called(ctx, repo, ur)
	return args.Error(0)
}

func (m *ResourceStrategy) OnPreAssign(ctx context.Context, repo domain.UserRoleRepository, ur *domain.UserRole) error {
	args := m.Called(ctx, repo, ur)
	return args.Error(0)
}
