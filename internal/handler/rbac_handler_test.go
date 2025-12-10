package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"rbac5/internal/domain"
	"rbac5/internal/domain/mocks"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRBACHandler_CheckPermission(t *testing.T) {
	e := echo.New()
	mockService := new(mocks.RBACService)
	// We don't need NewRBACHandler to mount routes to test the method directly,
	// but to test the routing we can use it.
	// For unit testing methods:
	handler := &RBACHandler{service: mockService}

	t.Run("Allowed", func(t *testing.T) {
		reqBody := `{"user_id":"u1","user_type":"member","permission":"create","resource_type":"dashboard"}`
		req := httptest.NewRequest(http.MethodPost, "/permissions/check", strings.NewReader(reqBody))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		mockService.On("CheckPermission", mock.Anything, mock.MatchedBy(func(r *domain.CheckPermissionRequest) bool {
			return r.UserID == "u1" && r.Permission == "create"
		})).Return(true, nil).Once()

		if assert.NoError(t, handler.CheckPermission(c)) {
			assert.Equal(t, http.StatusOK, rec.Code)
			var resp map[string]bool
			json.Unmarshal(rec.Body.Bytes(), &resp)
			assert.True(t, resp["allowed"])
		}
	})
}

func TestRBACHandler_GetUserRoles(t *testing.T) {
	e := echo.New()
	mockService := new(mocks.RBACService)
	handler := &RBACHandler{service: mockService}

	t.Run("Success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/user_roles?resource_type=dashboard&resource_id=r1", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		expected := []*domain.UserRole{{UserID: "u1"}}
		mockService.On("GetUserRoles", mock.Anything, "dashboard", "r1").Return(expected, nil).Once()

		if assert.NoError(t, handler.GetUserRoles(c)) {
			assert.Equal(t, http.StatusOK, rec.Code)
		}
	})

	t.Run("Missing ResourceType", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/user_roles?resource_id=r1", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		if assert.NoError(t, handler.GetUserRoles(c)) {
			assert.Equal(t, http.StatusBadRequest, rec.Code)
		}
	})
}
