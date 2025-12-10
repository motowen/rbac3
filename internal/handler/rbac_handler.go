package handler

import (
	"net/http"
	"rbac5/internal/domain"

	"github.com/labstack/echo/v4"
)

type RBACHandler struct {
	service domain.RBACService
}

func NewRBACHandler(e *echo.Group, service domain.RBACService) *RBACHandler {
	h := &RBACHandler{
		service: service,
	}
	e.POST("/user_roles", h.BatchCreateUserRoles)
	e.POST("/user_roles/batch_delete", h.BatchDeleteUserRoles)
	e.GET("/user_roles", h.GetUserRoles)
	e.POST("/permissions/check", h.CheckPermission)
	return h
}

func (h *RBACHandler) BatchCreateUserRoles(c echo.Context) error {
	var req domain.BatchUserRoleRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.service.BatchCreateUserRoles(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "success"})
}

func (h *RBACHandler) BatchDeleteUserRoles(c echo.Context) error {
	var req domain.BatchUserRoleRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.service.BatchDeleteUserRoles(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "success"})
}

func (h *RBACHandler) GetUserRoles(c echo.Context) error {
	resourceType := c.QueryParam("resource_type")
	resourceID := c.QueryParam("resource_id")

	if resourceType == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "resource_type is required"})
	}

	roles, err := h.service.GetUserRoles(c.Request().Context(), resourceType, resourceID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, roles)
}

func (h *RBACHandler) CheckPermission(c echo.Context) error {
	var req domain.CheckPermissionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	allowed, err := h.service.CheckPermission(c.Request().Context(), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]bool{"allowed": allowed})
}
