package service

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/qamqor/backend/internal/auth"
	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/repository"
)

type AuthService struct {
	users  *repository.UsersRepo
	tokens *repository.RefreshTokensRepo
	audit  *repository.AuditRepo
	tm     *auth.TokenManager
}

func NewAuthService(users *repository.UsersRepo, tokens *repository.RefreshTokensRepo, audit *repository.AuditRepo, tm *auth.TokenManager) *AuthService {
	return &AuthService{users: users, tokens: tokens, audit: audit, tm: tm}
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
	Role     models.UserRole
	Phone    *string
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*models.User, *TokenPair, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))

	if in.Role != models.RoleClient && in.Role != models.RoleLawyer {
		return nil, nil, httpx.NewError(http.StatusBadRequest, "invalid_role", "Self-registration is only allowed as client or lawyer")
	}

	exists, err := s.users.EmailExists(ctx, in.Email)
	if err != nil {
		return nil, nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not check email", err)
	}
	if exists {
		return nil, nil, httpx.NewError(http.StatusConflict, "email_taken", "An account with this email already exists")
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not hash password", err)
	}

	user := &models.User{
		Email:        in.Email,
		PasswordHash: hash,
		FullName:     in.FullName,
		Role:         in.Role,
		Phone:        in.Phone,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not create user", err)
	}

	_ = s.audit.Log(ctx, &models.AuditLog{UserID: &user.ID, Action: "register", Entity: "user", EntityID: &user.ID})

	pair, err := s.issueTokenPair(ctx, *user)
	if err != nil {
		return nil, nil, err
	}
	return user, pair, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*models.User, *TokenPair, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, invalidCredentials()
		}
		return nil, nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Login failed", err)
	}

	if !auth.CheckPassword(user.PasswordHash, password) {
		return nil, nil, invalidCredentials()
	}
	if !user.IsActive {
		return nil, nil, httpx.NewError(http.StatusForbidden, "account_disabled", "This account has been disabled")
	}

	_ = s.audit.Log(ctx, &models.AuditLog{UserID: &user.ID, Action: "login", Entity: "user", EntityID: &user.ID})

	pair, err := s.issueTokenPair(ctx, *user)
	if err != nil {
		return nil, nil, err
	}
	return user, pair, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	hash := auth.HashToken(refreshToken)
	stored, err := s.tokens.GetValidByHash(ctx, hash)
	if err != nil {
		return nil, httpx.NewError(http.StatusUnauthorized, "invalid_refresh_token", "Refresh token is invalid or expired")
	}

	user, err := s.users.GetByID(ctx, stored.UserID)
	if err != nil {
		return nil, httpx.NewError(http.StatusUnauthorized, "invalid_refresh_token", "Refresh token is invalid or expired")
	}
	if !user.IsActive {
		return nil, httpx.NewError(http.StatusForbidden, "account_disabled", "This account has been disabled")
	}

	_ = s.tokens.Revoke(ctx, hash)
	return s.issueTokenPair(ctx, *user)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.tokens.Revoke(ctx, auth.HashToken(refreshToken))
}

func (s *AuthService) issueTokenPair(ctx context.Context, user models.User) (*TokenPair, error) {
	access, expiresAt, err := s.tm.IssueAccessToken(user)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not issue token", err)
	}
	refreshPlain, refreshHash, refreshExpiry, err := s.tm.IssueRefreshToken()
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not issue token", err)
	}
	if err := s.tokens.Create(ctx, user.ID, refreshHash, refreshExpiry); err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not persist refresh token", err)
	}

	return &TokenPair{
		AccessToken:  access,
		RefreshToken: refreshPlain,
		ExpiresIn:    int64(expiresAt.Unix() - nowUnix()),
		TokenType:    "Bearer",
	}, nil
}

func invalidCredentials() error {
	return httpx.NewError(http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect")
}
