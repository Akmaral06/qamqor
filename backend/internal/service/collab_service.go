package service

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/repository"
)

type MessageService struct {
	messages *repository.CaseMessagesRepo
}

func NewMessageService(messages *repository.CaseMessagesRepo) *MessageService {
	return &MessageService{messages: messages}
}

func (s *MessageService) Send(ctx context.Context, caseID, senderID uuid.UUID, body string) (*models.CaseMessage, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, httpx.ValidationError(map[string]string{"body": "is required"})
	}
	m := &models.CaseMessage{CaseID: caseID, SenderID: senderID, Body: body}
	if err := s.messages.Create(ctx, m); err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not send message", err)
	}
	return m, nil
}

func (s *MessageService) List(ctx context.Context, caseID uuid.UUID, limit, offset int) ([]models.CaseMessage, int64, error) {
	msgs, total, err := s.messages.ListByCase(ctx, caseID, limit, offset)
	if err != nil {
		return nil, 0, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load messages", err)
	}
	return msgs, total, nil
}

// MarkRead marks the other party's messages in this case as read by viewerID.
// Called whenever the viewer opens/refreshes the thread.
func (s *MessageService) MarkRead(ctx context.Context, caseID, viewerID uuid.UUID) error {
	if err := s.messages.MarkRead(ctx, caseID, viewerID); err != nil {
		return httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not mark messages read", err)
	}
	return nil
}

// CountUnreadForUser returns the total unread-message count across all of
// the user's cases, for the sidebar badge.
func (s *MessageService) CountUnreadForUser(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := s.messages.CountUnreadForUser(ctx, userID)
	if err != nil {
		return 0, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not count unread messages", err)
	}
	return n, nil
}

// HasAnyMessage reports whether the case already has at least one message -
// used to enforce that the lawyer must send the first message before the
// client is allowed to reply.
func (s *MessageService) HasAnyMessage(ctx context.Context, caseID uuid.UUID) (bool, error) {
	ok, err := s.messages.ExistsAny(ctx, caseID)
	if err != nil {
		return false, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not check messages", err)
	}
	return ok, nil
}

// CountUnreadForCase returns how many unread messages a specific case has
// for viewerID - used for the "Сообщения" tab badge inside that case.
func (s *MessageService) CountUnreadForCase(ctx context.Context, caseID, viewerID uuid.UUID) (int, error) {
	n, err := s.messages.CountUnreadForCase(ctx, caseID, viewerID)
	if err != nil {
		return 0, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not count unread messages", err)
	}
	return n, nil
}

// CountUnreadByCase returns per-case unread counts for the user, for badges
// on individual case cards.
func (s *MessageService) CountUnreadByCase(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]int, error) {
	m, err := s.messages.CountUnreadByCase(ctx, userID)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not count unread messages", err)
	}
	return m, nil
}

// Inbox returns the user's message inbox - one entry per case that already
// has a message thread, newest first - for the sidebar "Сообщения" section.
func (s *MessageService) Inbox(ctx context.Context, userID uuid.UUID) ([]models.MessageInboxItem, error) {
	rows, err := s.messages.ListInboxForUser(ctx, userID)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load message inbox", err)
	}
	return rows, nil
}

type TaskService struct {
	tasks *repository.CaseTasksRepo
}

func NewTaskService(tasks *repository.CaseTasksRepo) *TaskService {
	return &TaskService{tasks: tasks}
}

type CreateTaskInput struct {
	CaseID      uuid.UUID
	CreatedBy   uuid.UUID
	Title       string
	Description string
	DueDate     *string
}

func (s *TaskService) Create(ctx context.Context, t *models.CaseTask) (*models.CaseTask, error) {
	if strings.TrimSpace(t.Title) == "" {
		return nil, httpx.ValidationError(map[string]string{"title": "is required"})
	}
	if err := s.tasks.Create(ctx, t); err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not create task", err)
	}
	return t, nil
}

func (s *TaskService) List(ctx context.Context, caseID uuid.UUID) ([]models.CaseTask, error) {
	tasks, err := s.tasks.ListByCase(ctx, caseID)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load tasks", err)
	}
	return tasks, nil
}

func (s *TaskService) SetStatus(ctx context.Context, id uuid.UUID, status models.TaskStatus) error {
	if err := s.tasks.SetStatus(ctx, id, status); err != nil {
		return notFoundOr500(err, "task")
	}
	return nil
}

func (s *TaskService) Get(ctx context.Context, id uuid.UUID) (*models.CaseTask, error) {
	t, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, notFoundOr500(err, "task")
	}
	return t, nil
}

func (s *TaskService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.tasks.Delete(ctx, id); err != nil {
		return notFoundOr500(err, "task")
	}
	return nil
}
