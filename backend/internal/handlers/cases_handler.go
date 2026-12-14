package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/pagination"
	"github.com/qamqor/backend/internal/repository"
	"github.com/qamqor/backend/internal/service"
	"github.com/qamqor/backend/internal/validators"
)

type CasesHandler struct {
	cases *service.CaseService
	users *repository.UsersRepo
}

func NewCasesHandler(cases *service.CaseService, users *repository.UsersRepo) *CasesHandler {
	return &CasesHandler{cases: cases, users: users}
}

var caseSortColumns = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"title":      "title",
	"status":     "status",
}

type createCaseRequest struct {
	Title       string `json:"title" validate:"required,min=3,max=200"`
	Description string `json:"description" validate:"required,min=10"`
}

func (h *CasesHandler) Create(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	var req createCaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}

	result, err := h.cases.CreateDraft(c.Request.Context(), service.CreateCaseInput{
		ClientID: user.ID, Title: req.Title, Description: req.Description,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, result)
}

func (h *CasesHandler) List(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	params := pagination.FromQuery(c, caseSortColumns, "created_at DESC")

	var status *models.CaseStatus
	if raw := c.Query("status"); raw != "" {
		s := models.CaseStatus(raw)
		status = &s
	}

	rows, total, err := h.cases.List(c.Request.Context(), service.ListCasesInput{
		Viewer: *user, Status: status, Category: c.Query("category"), Pool: c.Query("pool") == "true", Page: params,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OKMeta(c, rows, pagination.BuildMeta(params, total))
}

func (h *CasesHandler) Get(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	result, err := h.cases.Get(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.cases.CanAccess(*user, result.Case) {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}
	httpx.OK(c, result)
}

type answerIntakeRequest struct {
	Answer string `json:"answer" validate:"required"`
}

func (h *CasesHandler) GetIntake(c *gin.Context) {
	caseID, ok := h.authorizedCaseID(c)
	if !ok {
		return
	}
	state, err := h.cases.GetIntake(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, state)
}

func (h *CasesHandler) AnswerIntake(c *gin.Context) {
	caseID, ok := h.authorizedCaseID(c)
	if !ok {
		return
	}
	var req answerIntakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}
	state, err := h.cases.AnswerIntake(c.Request.Context(), caseID, req.Answer)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, state)
}

func (h *CasesHandler) Timeline(c *gin.Context) {
	caseID, ok := h.authorizedCaseID(c)
	if !ok {
		return
	}
	events, err := h.cases.Timeline(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, events)
}

func (h *CasesHandler) Gaps(c *gin.Context) {
	caseID, ok := h.authorizedCaseID(c)
	if !ok {
		return
	}
	gaps, err := h.cases.Gaps(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gaps)
}

type submitRequest struct {
	LawyerID *string `json:"lawyer_id"`
}

func (h *CasesHandler) Submit(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	result, err := h.cases.Get(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if result.ClientID != user.ID {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}

	var req submitRequest
	_ = c.ShouldBindJSON(&req)
	var lawyerID *uuid.UUID
	if req.LawyerID != nil && *req.LawyerID != "" {
		parsed, err := uuid.Parse(*req.LawyerID)
		if err != nil {
			httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid lawyer_id"))
			return
		}
		lawyerID = &parsed
	}

	if err := h.cases.SubmitAndConsent(c.Request.Context(), id, lawyerID); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *CasesHandler) Claim(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	if err := h.cases.ClaimCase(c.Request.Context(), id, user.ID); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

type setStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=draft submitted in_review assigned in_progress resolved closed"`
}

func (h *CasesHandler) SetStatus(c *gin.Context) {
	caseID, ok := h.authorizedCaseID(c)
	if !ok {
		return
	}
	var req setStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}
	if err := h.cases.SetStatus(c.Request.Context(), caseID, models.CaseStatus(req.Status)); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *CasesHandler) Delete(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	result, err := h.cases.Get(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.cases.CanAccess(*user, result.Case) && user.Role != models.RoleAdmin {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}
	if err := h.cases.Delete(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *CasesHandler) Categories(c *gin.Context) {
	cats, err := h.cases.Categories(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, cats)
}

func (h *CasesHandler) authorizedCaseID(c *gin.Context) (uuid.UUID, bool) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return uuid.UUID{}, false
	}
	id, ok := paramUUID(c, "id")
	if !ok {
		return uuid.UUID{}, false
	}
	result, err := h.cases.Get(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return uuid.UUID{}, false
	}
	if !h.cases.CanAccess(*user, result.Case) {
		httpx.Fail(c, httpx.ErrForbidden)
		return uuid.UUID{}, false
	}
	return id, true
}
