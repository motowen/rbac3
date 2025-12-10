package mocks

import (
	"context"
	"rbac5/internal/domain"

	"github.com/stretchr/testify/mock"
)

type RBACService struct {
	mock.Mock
}

func (m *RBACService) BatchCreateUserRoles(ctx context.Context, req *domain.BatchUserRoleRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *RBACService) BatchDeleteUserRoles(ctx context.Context, req *domain.BatchUserRoleRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *RBACService) GetUserRoles(ctx context.Context, resourceType, resourceID string) ([]*domain.UserRole, error) {
	args := m.Called(ctx, resourceType, resourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.UserRole), args.Error(1)
}

func (m *RBACService) CheckPermission(ctx context.Context, req *domain.CheckPermissionRequest) (bool, error) {
	args := m.Called(ctx, req)
	return args.Bool(0), args.Error(1)
}
