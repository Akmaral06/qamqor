package service

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/pagination"
	"github.com/qamqor/backend/internal/repository"
)

// ArticleService backs the public legal knowledge base: any signed-in user
// (client, lawyer or admin) can list, search and read articles; only an
// admin can create, edit or delete one.
type ArticleService struct {
	articles *repository.ArticlesRepo
	audit    *repository.AuditRepo
}

func NewArticleService(articles *repository.ArticlesRepo, audit *repository.AuditRepo) *ArticleService {
	return &ArticleService{articles: articles, audit: audit}
}

type ListArticlesInput struct {
	CategoryID *uuid.UUID
	Search     string
	Page       pagination.Params
}

func (s *ArticleService) List(ctx context.Context, in ListArticlesInput) ([]models.ArticleWithRelations, int64, error) {
	rows, total, err := s.articles.List(ctx, repository.ListArticlesFilter{
		CategoryID: in.CategoryID, Search: in.Search, Limit: in.Page.Limit(), Offset: in.Page.Offset(), Sort: in.Page.Sort,
	})
	if err != nil {
		return nil, 0, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not list articles", err)
	}
	return rows, total, nil
}

func (s *ArticleService) Get(ctx context.Context, id uuid.UUID) (*models.ArticleWithRelations, error) {
	a, err := s.articles.GetByID(ctx, id)
	if err != nil {
		return nil, notFoundOr500(err, "article")
	}
	return a, nil
}

type ArticleInput struct {
	Title      string
	CategoryID *uuid.UUID
	Summary    string
	Body       string
	Source     string
}

func (s *ArticleService) Create(ctx context.Context, authorID uuid.UUID, in ArticleInput) (*models.Article, error) {
	a := &models.Article{
		Title:      strings.TrimSpace(in.Title),
		CategoryID: in.CategoryID,
		Summary:    strings.TrimSpace(in.Summary),
		Body:       strings.TrimSpace(in.Body),
		Source:     strings.TrimSpace(in.Source),
		AuthorID:   &authorID,
	}
	if err := s.articles.Create(ctx, a); err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not create article", err)
	}
	_ = s.audit.Log(ctx, &models.AuditLog{UserID: &authorID, Action: "admin.article.create", Entity: "article", EntityID: &a.ID})
	return a, nil
}

func (s *ArticleService) Update(ctx context.Context, actorID, id uuid.UUID, in ArticleInput) (*models.Article, error) {
	a := &models.Article{
		ID:         id,
		Title:      strings.TrimSpace(in.Title),
		CategoryID: in.CategoryID,
		Summary:    strings.TrimSpace(in.Summary),
		Body:       strings.TrimSpace(in.Body),
		Source:     strings.TrimSpace(in.Source),
	}
	if err := s.articles.Update(ctx, a); err != nil {
		return nil, notFoundOr500(err, "article")
	}
	_ = s.audit.Log(ctx, &models.AuditLog{UserID: &actorID, Action: "admin.article.update", Entity: "article", EntityID: &id})
	return a, nil
}

func (s *ArticleService) Delete(ctx context.Context, actorID, id uuid.UUID) error {
	if err := s.articles.Delete(ctx, id); err != nil {
		return notFoundOr500(err, "article")
	}
	_ = s.audit.Log(ctx, &models.AuditLog{UserID: &actorID, Action: "admin.article.delete", Entity: "article", EntityID: &id})
	return nil
}
