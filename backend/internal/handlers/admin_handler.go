package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/middleware"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/pagination"
	"github.com/qamqor/backend/internal/service"
	"github.com/qamqor/backend/internal/validators"
)

type AdminHandler struct {
	admin *service.AdminService
}

func NewAdminHandler(admin *service.AdminService) *AdminHandler {
	return &AdminHandler{admin: admin}
}

var userSortColumns = map[string]string{
	"created_at": "created_at",
	"email":      "email",
	"full_name":  "full_name",
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	params := pagination.FromQuery(c, userSortColumns, "created_at DESC")
	var role *models.UserRole
	if raw := c.Query("role"); raw != "" {
		r := models.UserRole(raw)
		role = &r
	}
	users, total, err := h.admin.ListUsers(c.Request.Context(), service.ListUsersInput{Role: role, Search: params.Search, Page: params})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OKMeta(c, users, pagination.BuildMeta(params, total))
}

type setActiveRequest struct {
	Active bool `json:"active"`
}

func (h *AdminHandler) SetUserActive(c *gin.Context) {
	actorID, _ := middleware.CurrentUserID(c)
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req setActiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if err := h.admin.SetUserActive(c.Request.Context(), actorID, id, req.Active); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

type setRoleRequest struct {
	Role string `json:"role" validate:"required,oneof=client lawyer admin"`
}

func (h *AdminHandler) SetUserRole(c *gin.Context) {
	actorID, _ := middleware.CurrentUserID(c)
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req setRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}
	if err := h.admin.SetUserRole(c.Request.Context(), actorID, id, models.UserRole(req.Role)); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *AdminHandler) Stats(c *gin.Context) {
	stats, err := h.admin.Stats(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, stats)
}

func (h *AdminHandler) AuditLog(c *gin.Context) {
	logs, err := h.admin.RecentAuditLogs(c.Request.Context(), 200)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, logs)
}
