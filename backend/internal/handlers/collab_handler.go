package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/repository"
	"github.com/qamqor/backend/internal/service"
	"github.com/qamqor/backend/internal/validators"
)

type MessagesHandler struct {
	messages *service.MessageService
	cases    *service.CaseService
	users    *repository.UsersRepo
}

func NewMessagesHandler(messages *service.MessageService, cases *service.CaseService, users *repository.UsersRepo) *MessagesHandler {
	return &MessagesHandler{messages: messages, cases: cases, users: users}
}

type sendMessageRequest struct {
	Body string `json:"body" validate:"required,min=1,max=5000"`
}

func (h *MessagesHandler) Send(c *gin.Context) {
	user, caseID, result, ok := h.authorizeWithCase(c)
	if !ok {
		return
	}

	// The lawyer must claim the case before using the thread at all - a
	// lawyer who only looked at an unassigned case in the pool shouldn't be
	// able to message the client.
	if user.Role == models.RoleLawyer {
		if result.LawyerID == nil || *result.LawyerID != user.ID {
			httpx.Fail(c, httpx.NewError(http.StatusForbidden, "not_assigned", "Сначала возьмите дело в работу, чтобы писать сообщения"))
			return
		}
	}
	// The client can only reply, never start the conversation - the thread
	// becomes writable for them only after the lawyer has sent something.
	if user.Role == models.RoleClient {
		hasAny, err := h.messages.HasAnyMessage(c.Request.Context(), caseID)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		if !hasAny {
			httpx.Fail(c, httpx.NewError(http.StatusForbidden, "lawyer_not_started", "Дождитесь первого сообщения от юриста"))
			return
		}
	}

	var req sendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}
	msg, err := h.messages.Send(c.Request.Context(), caseID, user.ID, req.Body)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, msg)
}

func (h *MessagesHandler) List(c *gin.Context) {
	user, caseID, ok := h.authorize(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 50
	}
	msgs, total, err := h.messages.List(c.Request.Context(), caseID, size, (page-1)*size)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	// Opening the thread marks the other party's messages as read.
	_ = h.messages.MarkRead(c.Request.Context(), caseID, user.ID)
	httpx.OKMeta(c, msgs, gin.H{"page": page, "page_size": size, "total_items": total})
}

// UnreadCount returns how many unread messages the current user has across
// all of their cases - used for the sidebar badge.
func (h *MessagesHandler) UnreadCount(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	n, err := h.messages.CountUnreadForUser(c.Request.Context(), user.ID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"unread_count": n})
}

// UnreadCountForCase returns how many unread messages this specific case has
// for the current user - used for the "Сообщения" tab badge inside the case.
func (h *MessagesHandler) UnreadCountForCase(c *gin.Context) {
	user, caseID, ok := h.authorize(c)
	if !ok {
		return
	}
	n, err := h.messages.CountUnreadForCase(c.Request.Context(), caseID, user.ID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"unread_count": n})
}

// Inbox returns the current user's message inbox - one entry per case that
// already has a message thread, for the sidebar "Сообщения" section.
func (h *MessagesHandler) Inbox(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	rows, err := h.messages.Inbox(c.Request.Context(), user.ID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, rows)
}

func (h *MessagesHandler) authorize(c *gin.Context) (*models.User, uuid.UUID, bool) {
	user, caseID, _, ok := h.authorizeWithCase(c)
	return user, caseID, ok
}

// authorizeWithCase is authorize plus the case itself, for handlers that
// need to look at it (e.g. Send needs to know who the assigned lawyer is).
func (h *MessagesHandler) authorizeWithCase(c *gin.Context) (*models.User, uuid.UUID, *models.CaseWithRelations, bool) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return nil, uuid.UUID{}, nil, false
	}
	caseID, ok := paramUUID(c, "id")
	if !ok {
		return nil, uuid.UUID{}, nil, false
	}
	result, err := h.cases.Get(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return nil, uuid.UUID{}, nil, false
	}
	if !h.cases.CanAccess(*user, result.Case) {
		httpx.Fail(c, httpx.ErrForbidden)
		return nil, uuid.UUID{}, nil, false
	}
	return user, caseID, result, true
}

type TasksHandler struct {
	tasks *service.TaskService
	cases *service.CaseService
	users *repository.UsersRepo
}

func NewTasksHandler(tasks *service.TaskService, cases *service.CaseService, users *repository.UsersRepo) *TasksHandler {
	return &TasksHandler{tasks: tasks, cases: cases, users: users}
}

type createTaskRequest struct {
	Title       string  `json:"title" validate:"required,min=2,max=200"`
	Description string  `json:"description"`
	DueDate     *string `json:"due_date"`
}

func (h *TasksHandler) Create(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	caseID, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	result, err := h.cases.Get(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.cases.CanAccess(*user, result.Case) {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}

	var req createTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}

	task := &models.CaseTask{CaseID: caseID, CreatedBy: user.ID, Title: req.Title, Description: req.Description}
	if req.DueDate != nil && *req.DueDate != "" {
		if d, err := time.Parse("2006-01-02", *req.DueDate); err == nil {
			task.DueDate = &d
		} else {
			httpx.Fail(c, httpx.ValidationError(map[string]string{"due_date": "must be YYYY-MM-DD"}))
			return
		}
	}

	created, err := h.tasks.Create(c.Request.Context(), task)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, created)
}

func (h *TasksHandler) ListForCase(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	caseID, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	result, err := h.cases.Get(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.cases.CanAccess(*user, result.Case) {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}
	tasks, err := h.tasks.List(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, tasks)
}

type setTaskStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=open in_progress done"`
}

func (h *TasksHandler) SetStatus(c *gin.Context) {
	if _, ok := requireUser(c, h.users); !ok {
		return
	}
	taskID, ok := paramUUID(c, "taskId")
	if !ok {
		return
	}
	var req setTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Invalid JSON body"))
		return
	}
	if verr := validators.Bind(req); verr != nil {
		httpx.Fail(c, verr)
		return
	}
	if err := h.tasks.SetStatus(c.Request.Context(), taskID, models.TaskStatus(req.Status)); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *TasksHandler) Delete(c *gin.Context) {
	if _, ok := requireUser(c, h.users); !ok {
		return
	}
	taskID, ok := paramUUID(c, "taskId")
	if !ok {
		return
	}
	if err := h.tasks.Delete(c.Request.Context(), taskID); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
