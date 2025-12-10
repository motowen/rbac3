package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Constants for Roles
const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleViewer = "viewer"
)

// Constants for Permissions
const (
	PermissionCreate = "create"
	PermissionUpdate = "update"
	PermissionDelete = "delete"
	PermissionRead   = "read"
)

// Constants for Resource Types
const (
	ResourceDashboard = "dashboard"
	ResourceWidget    = "widget"
)

// UserRole represents the mapping between a user, a role, and a resource.
type UserRole struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID       string             `bson:"user_id" json:"user_id"`
	UserType     string             `bson:"user_type" json:"user_type"`
	Role         string             `bson:"role" json:"role"`
	ResourceID   string             `bson:"resource_id" json:"resource_id"`
	ResourceType string             `bson:"resource_type" json:"resource_type"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

// ResourceRoleDef defines which roles are valid for a resource type.
type ResourceRoleDef struct {
	ResourceType string   `bson:"resource_type" json:"resource_type"`
	Roles        []string `bson:"roles" json:"roles"`
}

// RolePermissionDef defines which permissions a role has.
type RolePermissionDef struct {
	Role        string   `bson:"role" json:"role"`
	Permissions []string `bson:"permissions" json:"permissions"`
}

// CheckPermissionRequest is the payload for checking permissions.
type CheckPermissionRequest struct {
	UserID       string `json:"user_id" validate:"required"`
	UserType     string `json:"user_type" validate:"required"`
	Permission   string `json:"permission" validate:"required"`
	ResourceID   string `json:"resource_id"`
	ResourceType string `json:"resource_type" validate:"required"`
}

// BatchUserRoleRequest is the payload for batch creation/deletion.
type BatchUserRoleRequest struct {
	Users        []string `json:"users" validate:"required"`
	UserType     string   `json:"user_type" validate:"required"`
	Role         string   `json:"role" validate:"required"`
	ResourceID   string   `json:"resource_id" validate:"required"`
	ResourceType string   `json:"resource_type" validate:"required"`
}
