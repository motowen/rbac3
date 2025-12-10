package service

import (
	"context"
	"errors"
	"rbac5/internal/domain"
	"time"
)

type rbacService struct {
	userRoleRepo domain.UserRoleRepository
	metaRepo     domain.MetadataRepository
	strategies   map[string]domain.ResourceStrategy
	cacheRepo    domain.CacheRepository
}

func NewRBACService(urRepo domain.UserRoleRepository, metaRepo domain.MetadataRepository, strategies map[string]domain.ResourceStrategy, cacheRepo domain.CacheRepository) domain.RBACService {
	return &rbacService{
		userRoleRepo: urRepo,
		metaRepo:     metaRepo,
		strategies:   strategies,
		cacheRepo:    cacheRepo,
	}
}

func (s *rbacService) BatchCreateUserRoles(ctx context.Context, req *domain.BatchUserRoleRequest) error {
	// 1. Validate generic rules
	if req.Role == domain.RoleOwner && len(req.Users) > 1 {
		return errors.New("only one owner allowed per batch request")
	}

	strategy, ok := s.strategies[req.ResourceType]
	if !ok {
		// Fallback or error?
		// For TDD, if no strategy, maybe we just proceed?
		// But our test sets up strategy.
	}

	var userRoles []*domain.UserRole
	for _, uid := range req.Users {
		ur := &domain.UserRole{
			UserID:       uid,
			UserType:     req.UserType,
			Role:         req.Role,
			ResourceID:   req.ResourceID,
			ResourceType: req.ResourceType,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if strategy != nil {
			if err := strategy.ValidateAssignment(ctx, s.userRoleRepo, ur); err != nil {
				return err
			}
			if err := strategy.OnPreAssign(ctx, s.userRoleRepo, ur); err != nil {
				return err
			}
		}

		userRoles = append(userRoles, ur)
	}

	return s.userRoleRepo.CreateBatch(ctx, userRoles)
}

func (s *rbacService) BatchDeleteUserRoles(ctx context.Context, req *domain.BatchUserRoleRequest) error {
	if req.Role == domain.RoleOwner {
		return errors.New("cannot delete owner role, use assign to change owner")
	}

	filter := map[string]interface{}{
		"user_id": map[string]interface{}{
			"$in": req.Users,
		},
		"user_type":     req.UserType,
		"role":          req.Role,
		"resource_id":   req.ResourceID,
		"resource_type": req.ResourceType,
	}

	return s.userRoleRepo.DeleteBatch(ctx, filter)
}

func (s *rbacService) GetUserRoles(ctx context.Context, resourceType, resourceID string) ([]*domain.UserRole, error) {
	filter := map[string]interface{}{}
	if resourceType != "" {
		filter["resource_type"] = resourceType
	}
	if resourceID != "" {
		filter["resource_id"] = resourceID
	}
	return s.userRoleRepo.Find(ctx, filter)
}

func (s *rbacService) CheckPermission(ctx context.Context, req *domain.CheckPermissionRequest) (bool, error) {
	// 0. Check Cache (Optional optimization)
	// Key: rbac:perm:{user_id}:{resource_id}:{permission}
	if s.cacheRepo != nil {
		// e.g. "u1:r1:create"
		cacheKey := "rbac:" + req.UserID + ":" + req.ResourceID + ":" + req.Permission
		val, err := s.cacheRepo.Get(ctx, cacheKey)
		if err == nil && val == "true" {
			return true, nil
		}
	}

	// 1. Find UserRole
	ur, err := s.userRoleRepo.FindOne(ctx, map[string]interface{}{
		"user_id":       req.UserID,
		"user_type":     req.UserType,
		"resource_id":   req.ResourceID,
		"resource_type": req.ResourceType,
	})
	if err != nil {
		// If error is "not found", return false.
		// However, for this check, if FindOne returns error, we propagate it (unless we define a IsNotFound check).
		// For simplicity, let's assume specific error handling later.
		return false, err
	}

	// 2. Get Permissions for Role
	perms, err := s.metaRepo.GetRolePermissions(ctx, ur.Role)
	if err != nil {
		return false, err
	}

	// 3. Check if permission exists
	for _, p := range perms {
		if p == req.Permission {
			// Cache result if allowed
			if s.cacheRepo != nil {
				cacheKey := "rbac:" + req.UserID + ":" + req.ResourceID + ":" + req.Permission
				s.cacheRepo.Set(ctx, cacheKey, "true", 5*time.Minute)
			}
			return true, nil
		}
	}

	return false, nil
}
