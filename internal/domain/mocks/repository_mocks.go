package mocks

import (
	"context"
	"rbac5/internal/domain"

	"github.com/stretchr/testify/mock"
)

type UserRoleRepository struct {
	mock.Mock
}

func (m *UserRoleRepository) Create(ctx context.Context, ur *domain.UserRole) error {
	args := m.Called(ctx, ur)
	return args.Error(0)
}

func (m *UserRoleRepository) CreateBatch(ctx context.Context, urs []*domain.UserRole) error {
	args := m.Called(ctx, urs)
	return args.Error(0)
}

func (m *UserRoleRepository) DeleteBatch(ctx context.Context, filter map[string]interface{}) error {
	args := m.Called(ctx, filter)
	return args.Error(0)
}

func (m *UserRoleRepository) Find(ctx context.Context, filter map[string]interface{}) ([]*domain.UserRole, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.UserRole), args.Error(1)
}

func (m *UserRoleRepository) FindOne(ctx context.Context, filter map[string]interface{}) (*domain.UserRole, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.UserRole), args.Error(1)
}

func (m *UserRoleRepository) Update(ctx context.Context, filter map[string]interface{}, update map[string]interface{}) error {
	args := m.Called(ctx, filter, update)
	return args.Error(0)
}

type MetadataRepository struct {
	mock.Mock
}

func (m *MetadataRepository) GetResourceRoles(ctx context.Context, resourceType string) ([]string, error) {
	args := m.Called(ctx, resourceType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MetadataRepository) GetRolePermissions(ctx context.Context, role string) ([]string, error) {
	args := m.Called(ctx, role)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}
