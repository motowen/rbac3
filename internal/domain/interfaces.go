package domain

import (
	"context"
	"time"
)

// UserRoleRepository defines operations for user_roles collection.
type UserRoleRepository interface {
	Create(ctx context.Context, ur *UserRole) error
	CreateBatch(ctx context.Context, urs []*UserRole) error
	DeleteBatch(ctx context.Context, filter map[string]interface{}) error
	Find(ctx context.Context, filter map[string]interface{}) ([]*UserRole, error)
	FindOne(ctx context.Context, filter map[string]interface{}) (*UserRole, error)
	Update(ctx context.Context, filter map[string]interface{}, update map[string]interface{}) error
	// Transaction support might be needed, often handled by passing a transactional context
}

// MetadataRepository defines operations for static configs (ResourceRoles, RolePermissions).
type MetadataRepository interface {
	GetResourceRoles(ctx context.Context, resourceType string) ([]string, error)
	GetRolePermissions(ctx context.Context, role string) ([]string, error)
}

type CacheRepository interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
}

// RBACService defines the core business logic.
type RBACService interface {
	BatchCreateUserRoles(ctx context.Context, req *BatchUserRoleRequest) error
	BatchDeleteUserRoles(ctx context.Context, req *BatchUserRoleRequest) error
	GetUserRoles(ctx context.Context, resourceType, resourceID string) ([]*UserRole, error)
	CheckPermission(ctx context.Context, req *CheckPermissionRequest) (bool, error)
}

// ResourceStrategy defines resource-specific logic.
type ResourceStrategy interface {
	// ValidateAssignment checks if a user can be assigned a role on a resource (logic only).
	ValidateAssignment(ctx context.Context, repo UserRoleRepository, ur *UserRole) error

	// OnPreAssign is called before assignment to handle side effects (e.g., Owner Demotion).
	// It should return modified actions or handle the demotion itself.
	OnPreAssign(ctx context.Context, repo UserRoleRepository, ur *UserRole) error
}
