package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/middleware"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/repository"
	"github.com/qamqor/backend/internal/service"
	"github.com/qamqor/backend/internal/validators"
)

type AuthHandler struct {
	auth  *service.AuthService
	users *repository.UsersRepo
}

func NewAuthHandler(auth *service.AuthService, users *repository.UsersRepo) *AuthHandler {
	return &AuthHandler{auth: auth, users: users}
}

type registerRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	FullName string `json:"full_name" validate:"required,min=2"`
	Role     string `json:"role" validate:"required,oneof=client lawyer"`
	Phone    string `json:"phone"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}

	var phone *string
	if req.Phone != "" {
		phone = &req.Phone
	}

	user, tokens, err := h.auth.Register(c.Request.Context(), service.RegisterInput{
		Email: req.Email, Password: req.Password, FullName: req.FullName,
		Role: models.UserRole(req.Role), Phone: phone,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, gin.H{"user": user, "tokens": tokens})
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}

	user, tokens, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"user": user, "tokens": tokens})
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	tokens, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"tokens": tokens})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if err := h.auth.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	user, err := h.users.GetByID(c.Request.Context(), userID)
	if err != nil {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	httpx.OK(c, user)
}
