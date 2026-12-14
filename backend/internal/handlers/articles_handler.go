package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/pagination"
	"github.com/qamqor/backend/internal/repository"
	"github.com/qamqor/backend/internal/service"
	"github.com/qamqor/backend/internal/validators"
)

type ArticlesHandler struct {
	articles *service.ArticleService
	users    *repository.UsersRepo
}

func NewArticlesHandler(articles *service.ArticleService, users *repository.UsersRepo) *ArticlesHandler {
	return &ArticlesHandler{articles: articles, users: users}
}

var articleSortColumns = map[string]string{
	"created_at": "a.created_at",
	"title":      "a.title",
}

// List lets any signed-in user browse and search the knowledge base, with
// optional ?category_id= and ?search= (full-text, same ILIKE-free tsvector
// search already used for cases).
func (h *ArticlesHandler) List(c *gin.Context) {
	params := pagination.FromQuery(c, articleSortColumns, "a.created_at DESC")

	var categoryID *uuid.UUID
	if raw := c.Query("category_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid category_id"))
			return
		}
		categoryID = &id
	}

	rows, total, err := h.articles.List(c.Request.Context(), service.ListArticlesInput{
		CategoryID: categoryID, Search: params.Search, Page: params,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OKMeta(c, rows, pagination.BuildMeta(params, total))
}

func (h *ArticlesHandler) Get(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	a, err := h.articles.Get(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, a)
}

type articleRequest struct {
	Title      string  `json:"title" validate:"required,min=3,max=200"`
	CategoryID *string `json:"category_id"`
	Summary    string  `json:"summary" validate:"max=500"`
	Body       string  `json:"body" validate:"required,min=10"`
	Source     string  `json:"source" validate:"max=300"`
}

func (req articleRequest) toInput() (service.ArticleInput, *httpx.AppError) {
	in := service.ArticleInput{Title: req.Title, Summary: req.Summary, Body: req.Body, Source: req.Source}
	if req.CategoryID != nil && *req.CategoryID != "" {
		id, err := uuid.Parse(*req.CategoryID)
		if err != nil {
			return service.ArticleInput{}, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid category_id")
		}
		in.CategoryID = &id
	}
	return in, nil
}

// Create and Update/Delete below are admin-only (gated in the router) - the
// knowledge base is read by everyone but written by the admin team.
func (h *ArticlesHandler) Create(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	var req articleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}
	in, convErr := req.toInput()
	if convErr != nil {
		httpx.Fail(c, convErr)
		return
	}
	a, err := h.articles.Create(c.Request.Context(), user.ID, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, a)
}

func (h *ArticlesHandler) Update(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req articleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}
	in, convErr := req.toInput()
	if convErr != nil {
		httpx.Fail(c, convErr)
		return
	}
	a, err := h.articles.Update(c.Request.Context(), user.ID, id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, a)
}

func (h *ArticlesHandler) Delete(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	if err := h.articles.Delete(c.Request.Context(), user.ID, id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
