package service

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/pagination"
	"github.com/qamqor/backend/internal/repository"
)

type AdminService struct {
	users *repository.UsersRepo
	cases *repository.CasesRepo
	audit *repository.AuditRepo
}

func NewAdminService(users *repository.UsersRepo, cases *repository.CasesRepo, audit *repository.AuditRepo) *AdminService {
	return &AdminService{users: users, cases: cases, audit: audit}
}

type ListUsersInput struct {
	Role   *models.UserRole
	Search string
	Page   pagination.Params
}

func (s *AdminService) ListUsers(ctx context.Context, in ListUsersInput) ([]models.User, int64, error) {
	users, total, err := s.users.List(ctx, repository.ListUsersFilter{
		Role: in.Role, Search: in.Search, Limit: in.Page.Limit(), Offset: in.Page.Offset(), Sort: in.Page.Sort,
	})
	if err != nil {
		return nil, 0, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not list users", err)
	}
	return users, total, nil
}

func (s *AdminService) SetUserActive(ctx context.Context, actorID, id uuid.UUID, active bool) error {
	if err := s.users.SetActive(ctx, id, active); err != nil {
		return notFoundOr500(err, "user")
	}
	action := "admin.user.deactivate"
	if active {
		action = "admin.user.activate"
	}
	_ = s.audit.Log(ctx, &models.AuditLog{UserID: &actorID, Action: action, Entity: "user", EntityID: &id})
	return nil
}

func (s *AdminService) SetUserRole(ctx context.Context, actorID, id uuid.UUID, role models.UserRole) error {
	if !role.Valid() {
		return httpx.NewError(http.StatusBadRequest, "invalid_role", "Unknown role")
	}
	if err := s.users.SetRole(ctx, id, role); err != nil {
		return notFoundOr500(err, "user")
	}
	_ = s.audit.Log(ctx, &models.AuditLog{UserID: &actorID, Action: "admin.user.set_role", Entity: "user", EntityID: &id})
	return nil
}

type SystemStats struct {
	TotalClients int64            `json:"total_clients"`
	TotalLawyers int64            `json:"total_lawyers"`
	TotalAdmins  int64            `json:"total_admins"`
	Cases        CaseStatusCounts `json:"cases"`
}

type CaseStatusCounts struct {
	Draft      int64 `json:"draft"`
	Submitted  int64 `json:"submitted"`
	InReview   int64 `json:"in_review"`
	Assigned   int64 `json:"assigned"`
	InProgress int64 `json:"in_progress"`
	Resolved   int64 `json:"resolved"`
	Closed     int64 `json:"closed"`
}

func (s *AdminService) Stats(ctx context.Context) (*SystemStats, error) {
	clients, err := s.users.CountByRole(ctx, models.RoleClient)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load stats", err)
	}
	lawyers, err := s.users.CountByRole(ctx, models.RoleLawyer)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load stats", err)
	}
	admins, err := s.users.CountByRole(ctx, models.RoleAdmin)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load stats", err)
	}

	counts := CaseStatusCounts{}
	statuses := []struct {
		status models.CaseStatus
		target *int64
	}{
		{models.CaseDraft, &counts.Draft},
		{models.CaseSubmitted, &counts.Submitted},
		{models.CaseInReview, &counts.InReview},
		{models.CaseAssigned, &counts.Assigned},
		{models.CaseInProgress, &counts.InProgress},
		{models.CaseResolved, &counts.Resolved},
		{models.CaseClosed, &counts.Closed},
	}
	for _, st := range statuses {
		status := st.status
		_, total, err := s.cases.List(ctx, repository.ListCasesFilter{Status: &status, Limit: 1})
		if err != nil {
			return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load stats", err)
		}
		*st.target = total
	}

	return &SystemStats{TotalClients: clients, TotalLawyers: lawyers, TotalAdmins: admins, Cases: counts}, nil
}

func (s *AdminService) RecentAuditLogs(ctx context.Context, limit int) ([]models.AuditLog, error) {
	logs, err := s.audit.ListRecent(ctx, limit)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load audit logs", err)
	}
	return logs, nil
}
