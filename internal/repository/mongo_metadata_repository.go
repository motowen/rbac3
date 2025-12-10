package repository

import (
	"context"
	"rbac5/internal/domain"

	"go.mongodb.org/mongo-driver/mongo"
)

type mongoMetadataRepository struct {
	resourceRoles   *mongo.Collection
	rolePermissions *mongo.Collection
}

func NewMongoMetadataRepository(db *mongo.Database) domain.MetadataRepository {
	return &mongoMetadataRepository{
		resourceRoles:   db.Collection("resource_roles"),
		rolePermissions: db.Collection("role_permissions"),
	}
}

func (r *mongoMetadataRepository) GetResourceRoles(ctx context.Context, resourceType string) ([]string, error) {
	var result domain.ResourceRoleDef
	err := r.resourceRoles.FindOne(ctx, map[string]interface{}{"resource_type": resourceType}).Decode(&result)
	if err != nil {
		return nil, err
	}
	return result.Roles, nil
}

func (r *mongoMetadataRepository) GetRolePermissions(ctx context.Context, role string) ([]string, error) {
	var result domain.RolePermissionDef
	err := r.rolePermissions.FindOne(ctx, map[string]interface{}{"role": role}).Decode(&result)
	if err != nil {
		return nil, err
	}
	return result.Permissions, nil
}
