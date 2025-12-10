package service

import (
	"context"
	"errors"
	"testing"

	"rbac5/internal/domain"
	"rbac5/internal/domain/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDashboardStrategy_OnPreAssign(t *testing.T) {
	mockURRepo := new(mocks.UserRoleRepository)
	strategy := NewDashboardStrategy() // We haven't created this factory yet
	ctx := context.Background()

	t.Run("Demote Existing Owner", func(t *testing.T) {
		newOwner := &domain.UserRole{
			UserID:       "u_new",
			Role:         "owner",
			ResourceType: "dashboard",
			ResourceID:   "d1",
		}

		existingOwner := &domain.UserRole{
			UserID:       "u_old",
			Role:         "owner",
			ResourceID:   "d1",
			ResourceType: "dashboard",
		}

		// 1. Find existing owner
		mockURRepo.On("FindOne", ctx, map[string]interface{}{
			"resource_type": "dashboard",
			"resource_id":   "d1",
			"role":          "owner",
		}).Return(existingOwner, nil).Once()

		// 2. Expect Update on existing owner
		mockURRepo.On("Update", ctx,
			map[string]interface{}{"user_id": "u_old", "resource_id": "d1", "resource_type": "dashboard"},
			mock.MatchedBy(func(u map[string]interface{}) bool {
				return u["role"] == "admin" // Ignore updated_at check for now
			}),
		).Return(nil).Once()

		err := strategy.OnPreAssign(ctx, mockURRepo, newOwner)
		assert.NoError(t, err)
	})

	t.Run("No Existing Owner", func(t *testing.T) {
		newOwner := &domain.UserRole{
			UserID:       "u_new",
			Role:         "owner",
			ResourceType: "dashboard",
			ResourceID:   "d1",
		}

		mockURRepo.On("FindOne", ctx, mock.Anything).Return((*domain.UserRole)(nil), errors.New("not found")).Once()

		err := strategy.OnPreAssign(ctx, mockURRepo, newOwner)
		assert.NoError(t, err) // Should not error, just do nothing
	})
}
