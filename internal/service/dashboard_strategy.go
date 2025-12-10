package service

import (
	"context"
	"rbac5/internal/domain"
	"time"
)

type dashboardStrategy struct{}

func NewDashboardStrategy() domain.ResourceStrategy {
	return &dashboardStrategy{}
}

func (s *dashboardStrategy) ValidateAssignment(ctx context.Context, repo domain.UserRoleRepository, ur *domain.UserRole) error {
	// Simple validation of roles could happen here.
	// For now, allow all roles defined in domain constants.
	return nil
}

func (s *dashboardStrategy) OnPreAssign(ctx context.Context, repo domain.UserRoleRepository, ur *domain.UserRole) error {
	// Logic: If assigning 'owner', demote existing owner to 'admin'.
	if ur.Role == domain.RoleOwner {
		// Find existing owner
		filter := map[string]interface{}{
			"resource_type": ur.ResourceType,
			"resource_id":   ur.ResourceID,
			"role":          domain.RoleOwner,
		}

		existing, err := repo.FindOne(ctx, filter)
		if err != nil {
			// If not found, that's fine (first owner).
			// We assume FindOne returns error if not found.
			return nil
		}

		if existing != nil {
			// Demote to admin
			updateFilter := map[string]interface{}{
				"user_id":       existing.UserID,
				"resource_id":   existing.ResourceID,
				"resource_type": existing.ResourceType,
			}
			update := map[string]interface{}{
				"role":       domain.RoleAdmin,
				"updated_at": time.Now(), // We'll ignore the exact time in test match
			}

			if err := repo.Update(ctx, updateFilter, update); err != nil {
				return err
			}
		}
	}
	return nil
}
