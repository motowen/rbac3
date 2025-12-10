package service

import (
	"context"
	"testing"

	"rbac5/internal/domain"
	"rbac5/internal/domain/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCheckPermission(t *testing.T) {
	mockURRepo := new(mocks.UserRoleRepository)
	mockMetaRepo := new(mocks.MetadataRepository)
	mockStrategy := new(mocks.ResourceStrategy)

	strategies := map[string]domain.ResourceStrategy{
		"dashboard": mockStrategy,
	}

	svc := NewRBACService(mockURRepo, mockMetaRepo, strategies, nil)
	ctx := context.Background()

	t.Run("Valid Permission", func(t *testing.T) {
		req := &domain.CheckPermissionRequest{
			UserID:       "u1",
			UserType:     "member",
			ResourceID:   "r1",
			ResourceType: "dashboard",
			Permission:   "create",
		}

		// Mock: Find user role
		mockURRepo.On("FindOne", ctx, mock.Anything).Return(&domain.UserRole{
			UserID: "u1",
			Role:   "owner",
		}, nil).Once()

		// Mock: Get permissions for role
		mockMetaRepo.On("GetRolePermissions", ctx, "owner").Return([]string{"create", "delete"}, nil).Once()

		allowed, err := svc.CheckPermission(ctx, req)
		assert.NoError(t, err)
		assert.True(t, allowed)
	})

	t.Run("Invalid Permission", func(t *testing.T) {
		req := &domain.CheckPermissionRequest{
			UserID:       "u1",
			UserType:     "member",
			ResourceID:   "r1",
			ResourceType: "dashboard",
			Permission:   "update",
		}

		mockURRepo.On("FindOne", ctx, mock.Anything).Return(&domain.UserRole{
			UserID: "u1",
			Role:   "viewer",
		}, nil).Once()

		mockMetaRepo.On("GetRolePermissions", ctx, "viewer").Return([]string{"read"}, nil).Once()

		allowed, err := svc.CheckPermission(ctx, req)
		assert.NoError(t, err)
		assert.False(t, allowed)
	})

	t.Run("No Role Found", func(t *testing.T) {
		req := &domain.CheckPermissionRequest{
			UserID:       "u2",
			ResourceType: "dashboard",
			Permission:   "read",
		}

		// Return specific error for not found, or nil doc + error
		mockURRepo.On("FindOne", ctx, mock.Anything).Return((*domain.UserRole)(nil), assert.AnError).Once()

		allowed, err := svc.CheckPermission(ctx, req)
		// Depending on implementation, might return error or just false
		// Usually CheckPermission returns false if no role.
		// Let's assume we handle 'not found' as false.
		// But here I mocked it returning an error.
		assert.Error(t, err)
		assert.False(t, allowed)
	})

	t.Run("Check Cache Hit", func(t *testing.T) {
		mockCache := new(mocks.CacheRepository)
		svcWithCache := NewRBACService(mockURRepo, mockMetaRepo, strategies, mockCache)

		req := &domain.CheckPermissionRequest{
			UserID: "u1", Permission: "create", ResourceID: "r1", ResourceType: "dashboard", UserType: "member",
		}

		// Cache Hit
		mockCache.On("Get", ctx, "rbac:u1:r1:create").Return("true", nil).Once()

		allowed, err := svcWithCache.CheckPermission(ctx, req)
		assert.NoError(t, err)
		assert.True(t, allowed)

		// Ensure Repo NOT called
		mockURRepo.AssertNotCalled(t, "FindOne")
	})
}

func TestBatchDeleteUserRoles(t *testing.T) {
	mockURRepo := new(mocks.UserRoleRepository)
	mockMetaRepo := new(mocks.MetadataRepository)
	strategies := map[string]domain.ResourceStrategy{} // No specific strategy constraint needed for delete unless defined

	svc := NewRBACService(mockURRepo, mockMetaRepo, strategies, nil)
	ctx := context.Background()

	t.Run("Delete Viewers", func(t *testing.T) {
		req := &domain.BatchUserRoleRequest{
			Users:        []string{"u1", "u2"},
			UserType:     "member",
			Role:         "viewer",
			ResourceID:   "r1",
			ResourceType: "dashboard",
		}

		mockURRepo.On("DeleteBatch", ctx, mock.MatchedBy(func(filter map[string]interface{}) bool {
			_, ok := filter["user_id"].(map[string]interface{}) // $in query likely
			if !ok {
				return false
			}
			return filter["role"] == "viewer"
		})).Return(nil).Once()

		// For simplicity in test assumption, I'll expect Service to construct a filter.
		// The Service implementation should map req -> filter.
		// I will update the mock expectation to be loose or specific after I decide implementation.
		// Let's use mock.Anything for filter matching first to avoid strict map matching failures.

		// Actually, I can implementation simple filter:
		// { "user_id": { "$in": req.Users }, "role": req.Role, "resource_id": ..., ... }

		err := svc.BatchDeleteUserRoles(ctx, req)
		assert.NoError(t, err)
	})

	t.Run("Delete Owner Forbidden", func(t *testing.T) {
		req := &domain.BatchUserRoleRequest{
			Users:        []string{"u1"},
			Role:         "owner",
			ResourceID:   "r1",
			ResourceType: "dashboard",
		}

		err := svc.BatchDeleteUserRoles(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot delete owner")
	})
}

func TestBatchCreateUserRoles(t *testing.T) {
	mockURRepo := new(mocks.UserRoleRepository)
	mockMetaRepo := new(mocks.MetadataRepository)
	mockStrategy := new(mocks.ResourceStrategy)

	strategies := map[string]domain.ResourceStrategy{
		"dashboard": mockStrategy,
	}

	svc := NewRBACService(mockURRepo, mockMetaRepo, strategies, nil)
	ctx := context.Background()

	t.Run("Create Viewers (Batch)", func(t *testing.T) {
		req := &domain.BatchUserRoleRequest{
			Users:        []string{"u1", "u2"},
			UserType:     "member",
			Role:         "viewer",
			ResourceID:   "r1",
			ResourceType: "dashboard",
		}

		mockStrategy.On("ValidateAssignment", ctx, mockURRepo, mock.AnythingOfType("*domain.UserRole")).Return(nil).Times(2)
		mockStrategy.On("OnPreAssign", ctx, mockURRepo, mock.AnythingOfType("*domain.UserRole")).Return(nil).Times(2)

		// Expect CreateBatch to be called with 2 items
		mockURRepo.On("CreateBatch", ctx, mock.MatchedBy(func(urs []*domain.UserRole) bool {
			return len(urs) == 2 && urs[0].Role == "viewer"
		})).Return(nil).Once()

		err := svc.BatchCreateUserRoles(ctx, req)
		assert.NoError(t, err)
	})

	t.Run("Assign Owner (First Time)", func(t *testing.T) {
		req := &domain.BatchUserRoleRequest{
			Users:        []string{"u3"},
			UserType:     "member",
			Role:         "owner",
			ResourceID:   "r2",
			ResourceType: "dashboard",
		}

		mockStrategy.On("ValidateAssignment", ctx, mockURRepo, mock.Anything).Return(nil).Once()
		mockStrategy.On("OnPreAssign", ctx, mockURRepo, mock.Anything).Return(nil).Once()

		mockURRepo.On("CreateBatch", ctx, mock.MatchedBy(func(urs []*domain.UserRole) bool {
			return len(urs) == 1 && urs[0].Role == "owner"
		})).Return(nil).Once()

		err := svc.BatchCreateUserRoles(ctx, req)
		assert.NoError(t, err)
	})

	t.Run("Assign Owner (Swap)", func(t *testing.T) {
		req := &domain.BatchUserRoleRequest{
			Users:        []string{"u4"}, // New Owner
			UserType:     "member",
			Role:         "owner",
			ResourceID:   "r1",
			ResourceType: "dashboard",
		}

		// Validate succeeds
		mockStrategy.On("ValidateAssignment", ctx, mockURRepo, mock.Anything).Return(nil).Once()

		// OnPreAssign logic: Strategy detects existing owner and demotes them.
		// However, PreAssign handles SIDE EFFECTS.
		mockStrategy.On("OnPreAssign", ctx, mockURRepo, mock.Anything).Return(nil).Once()

		mockURRepo.On("CreateBatch", ctx, mock.MatchedBy(func(urs []*domain.UserRole) bool {
			return len(urs) == 1 && urs[0].Role == "owner"
		})).Return(nil).Once()

		err := svc.BatchCreateUserRoles(ctx, req)
		assert.NoError(t, err)
	})

	t.Run("Owner Batch > 1 Error", func(t *testing.T) {
		req := &domain.BatchUserRoleRequest{
			Users:        []string{"u5", "u6"},
			UserType:     "member",
			Role:         "owner",
			ResourceID:   "r1",
			ResourceType: "dashboard",
		}

		err := svc.BatchCreateUserRoles(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "only one owner")
	})

}
