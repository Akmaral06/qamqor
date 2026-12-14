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

type CaseService struct {
	cases      *repository.CasesRepo
	events     *repository.CaseEventsRepo
	gaps       *repository.CaseGapsRepo
	intake     *repository.AIIntakeRepo
	docs       *repository.DocumentsRepo
	categories *repository.CategoriesRepo
	users      *repository.UsersRepo
	audit      *repository.AuditRepo
	ai         AIEngine
}

func NewCaseService(
	cases *repository.CasesRepo,
	events *repository.CaseEventsRepo,
	gaps *repository.CaseGapsRepo,
	intake *repository.AIIntakeRepo,
	docs *repository.DocumentsRepo,
	categories *repository.CategoriesRepo,
	users *repository.UsersRepo,
	audit *repository.AuditRepo,
	ai AIEngine,
) *CaseService {
	return &CaseService{cases, events, gaps, intake, docs, categories, users, audit, ai}
}

type CreateCaseInput struct {
	ClientID    uuid.UUID
	Title       string
	Description string
}

func (s *CaseService) CreateDraft(ctx context.Context, in CreateCaseInput) (*models.Case, error) {
	code, _ := s.ai.ClassifyProblem(in.Description)
	cat, err := s.categories.GetByCode(ctx, code)
	if err != nil {
		cat, err = s.categories.GetByCode(ctx, "other")
		if err != nil {
			return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load categories", err)
		}
	}

	c := &models.Case{
		ClientID:    in.ClientID,
		Title:       in.Title,
		Category:    cat.NameRu,
		CategoryID:  &cat.ID,
		Description: in.Description,
		Status:      models.CaseDraft,
	}
	if err := s.cases.Create(ctx, c); err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not create case", err)
	}

	for _, ev := range s.ai.ExtractEvents(in.Description) {
		_ = s.events.Create(ctx, &models.CaseEvent{
			CaseID: c.ID, EventDate: ev.Date, Title: ev.Title, Description: ev.Description, Source: models.EventSourceAI,
		})
	}

	for _, doc := range s.ai.ExpectedDocuments(cat.Code) {
		_ = s.gaps.Create(ctx, &models.CaseGap{CaseID: c.ID, Description: "Ожидается документ: " + doc})
	}

	intakeCtx := IntakeContext{KnownText: in.Description}
	if q, done := s.ai.NextQuestion(cat.Code, intakeCtx); !done {
		_ = s.intake.Append(ctx, &models.AIIntakeMessage{CaseID: c.ID, Role: models.IntakeRoleAI, Body: q, StepOrder: 1})
	} else {
		advice := s.ai.Advice(cat.Code, intakeCtx)
		_ = s.intake.Append(ctx, &models.AIIntakeMessage{CaseID: c.ID, Role: models.IntakeRoleAI, Body: advice, StepOrder: 1})
	}

	_ = s.audit.Log(ctx, &models.AuditLog{UserID: &in.ClientID, Action: "case.create", Entity: "case", EntityID: &c.ID})
	return c, nil
}

func (s *CaseService) Get(ctx context.Context, id uuid.UUID) (*models.CaseWithRelations, error) {
	c, err := s.cases.GetWithRelations(ctx, id)
	if err != nil {
		return nil, notFoundOr500(err, "case")
	}
	return c, nil
}

type ListCasesInput struct {
	Viewer   models.User
	Status   *models.CaseStatus
	Category string

	Pool bool
	Page pagination.Params
}

func (s *CaseService) List(ctx context.Context, in ListCasesInput) ([]models.CaseWithRelations, int64, error) {
	f := repository.ListCasesFilter{
		Status:   in.Status,
		Category: in.Category,
		Search:   in.Page.Search,
		Limit:    in.Page.Limit(),
		Offset:   in.Page.Offset(),
		Sort:     mapCaseSort(in.Page.Sort),
	}

	switch in.Viewer.Role {
	case models.RoleClient:
		f.ClientID = &in.Viewer.ID
	case models.RoleLawyer:
		if in.Pool {
			f.Unassigned = true
		} else {
			f.LawyerID = &in.Viewer.ID
		}
	case models.RoleAdmin:

	}

	rows, total, err := s.cases.List(ctx, f)
	if err != nil {
		return nil, 0, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not list cases", err)
	}
	return rows, total, nil
}

func mapCaseSort(raw string) string {
	switch raw {
	case "", "created_at DESC":
		return "c.created_at DESC"
	default:
		return "c." + raw
	}
}

func (s *CaseService) CanAccess(viewer models.User, c models.Case) bool {
	switch viewer.Role {
	case models.RoleAdmin:
		return true
	case models.RoleClient:
		return c.ClientID == viewer.ID
	case models.RoleLawyer:
		return c.LawyerID == nil || *c.LawyerID == viewer.ID
	}
	return false
}

type IntakeState struct {
	Messages []models.AIIntakeMessage `json:"messages"`
	Done     bool                     `json:"done"`
}

func (s *CaseService) GetIntake(ctx context.Context, caseID uuid.UUID) (*IntakeState, error) {
	msgs, err := s.intake.ListByCase(ctx, caseID)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load intake", err)
	}
	c, err := s.cases.GetByID(ctx, caseID)
	if err != nil {
		return nil, notFoundOr500(err, "case")
	}
	// Done is driven by the case's own status, not by asking the AI again -
	// the case leaves "draft" exactly once, in AnswerIntake below, when the
	// dialogue actually completes. Recomputing it here on every page load
	// used to cause the dialogue to appear "finished" before the client had
	// answered the last question.
	done := c.Status != models.CaseDraft
	return &IntakeState{Messages: msgs, Done: done}, nil
}

func (s *CaseService) AnswerIntake(ctx context.Context, caseID uuid.UUID, answer string) (*IntakeState, error) {
	c, err := s.cases.GetByID(ctx, caseID)
	if err != nil {
		return nil, notFoundOr500(err, "case")
	}

	msgs, err := s.intake.ListByCase(ctx, caseID)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load intake", err)
	}
	nextStep, err := s.intake.NextStepOrder(ctx, caseID)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load intake", err)
	}

	answer = strings.TrimSpace(answer)
	if answer == "" {
		return nil, httpx.ValidationError(map[string]string{"answer": "is required"})
	}

	cat, _ := s.categoryForCase(ctx, *c)
	categoryCode := "other"
	if cat != nil {
		categoryCode = cat.Code
	}

	// Once the structured intake dialogue is finished (the case has already
	// left "draft"), further client messages are free-form follow-up
	// questions to the AI, not scripted answers - this lets the client keep
	// asking things after the advice instead of being locked out of the chat.
	if c.Status != models.CaseDraft {
		return s.answerFollowUpQuestion(ctx, caseID, categoryCode, c.Description, msgs, nextStep, answer)
	}

	if err := s.intake.Append(ctx, &models.AIIntakeMessage{CaseID: caseID, Role: models.IntakeRoleClient, Body: answer, StepOrder: nextStep}); err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not save answer", err)
	}
	msgs = append(msgs, models.AIIntakeMessage{Role: models.IntakeRoleClient, Body: answer, StepOrder: nextStep})

	// Re-extract the whole timeline from everything said so far (not just
	// this one answer): a relative date like "вчера" only makes sense next
	// to the question it answered, and recomputing from scratch each turn
	// avoids piling up duplicate/stale events as the dialogue continues.
	_ = s.events.DeleteBySource(ctx, caseID, models.EventSourceAI)
	for _, ev := range s.ai.ExtractEvents(buildDialogueTranscript(c.Description, msgs)) {
		_ = s.events.Create(ctx, &models.CaseEvent{CaseID: caseID, EventDate: ev.Date, Title: ev.Title, Description: ev.Description, Source: models.EventSourceAI})
	}

	intakeCtx := buildIntakeContext(c.Description, msgs)
	question, done := s.ai.NextQuestion(categoryCode, intakeCtx)
	if !done {
		if err := s.intake.Append(ctx, &models.AIIntakeMessage{CaseID: caseID, Role: models.IntakeRoleAI, Body: question, StepOrder: nextStep + 1}); err != nil {
			return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not queue next question", err)
		}
		msgs = append(msgs, models.AIIntakeMessage{Role: models.IntakeRoleAI, Body: question, StepOrder: nextStep + 1})
	} else {
		advice := s.ai.Advice(categoryCode, intakeCtx)
		if err := s.intake.Append(ctx, &models.AIIntakeMessage{CaseID: caseID, Role: models.IntakeRoleAI, Body: advice, StepOrder: nextStep + 1}); err != nil {
			return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not save advice", err)
		}
		msgs = append(msgs, models.AIIntakeMessage{Role: models.IntakeRoleAI, Body: advice, StepOrder: nextStep + 1})

		if err := s.RegenerateAnalysis(ctx, caseID); err != nil {
			return nil, err
		}
		_ = s.cases.SetStatus(ctx, caseID, models.CaseInReview)
	}

	return &IntakeState{Messages: msgs, Done: done}, nil
}

// buildIntakeContext gathers everything known about the case so far (initial
// description + every client answer) and every AI question already asked, so
// NextQuestion/Advice can look at the actual situation instead of a fixed
// script position.
func buildIntakeContext(description string, msgs []models.AIIntakeMessage) IntakeContext {
	var known strings.Builder
	known.WriteString(description)

	var asked []string
	for _, msg := range msgs {
		if msg.Role == models.IntakeRoleClient {
			known.WriteString("\n")
			known.WriteString(msg.Body)
		} else {
			asked = append(asked, msg.Body)
		}
	}

	return IntakeContext{KnownText: known.String(), Asked: asked}
}

// answerFollowUpQuestion handles a client message sent after the structured
// intake dialogue is already finished: it's treated as a free-form question
// to the AI (grounded in the whole case dialogue so far) rather than a
// scripted answer, and never changes the case's status.
func (s *CaseService) answerFollowUpQuestion(ctx context.Context, caseID uuid.UUID, categoryCode, description string, msgs []models.AIIntakeMessage, nextStep int, question string) (*IntakeState, error) {
	if err := s.intake.Append(ctx, &models.AIIntakeMessage{CaseID: caseID, Role: models.IntakeRoleClient, Body: question, StepOrder: nextStep}); err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not save question", err)
	}
	msgs = append(msgs, models.AIIntakeMessage{Role: models.IntakeRoleClient, Body: question, StepOrder: nextStep})

	// Ground the answer in the full transcript (including earlier follow-up
	// Q&A), not just the client's own words, so the AI stays consistent
	// across several follow-up questions.
	followUpCtx := IntakeContext{KnownText: buildDialogueTranscript(description, msgs)}
	answer := s.ai.AnswerFollowUp(categoryCode, followUpCtx, question)

	if err := s.intake.Append(ctx, &models.AIIntakeMessage{CaseID: caseID, Role: models.IntakeRoleAI, Body: answer, StepOrder: nextStep + 1}); err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not save answer", err)
	}
	msgs = append(msgs, models.AIIntakeMessage{Role: models.IntakeRoleAI, Body: answer, StepOrder: nextStep + 1})

	return &IntakeState{Messages: msgs, Done: true}, nil
}

// buildDialogueTranscript renders the full intake dialogue as a readable
// Q&A transcript, keeping each AI question attached to the answer that
// followed it - unlike buildIntakeContext's KnownText (which only keeps the
// client's own words), this lets event extraction work out what a short
// answer like "вчера" actually refers to.
func buildDialogueTranscript(description string, msgs []models.AIIntakeMessage) string {
	var b strings.Builder
	b.WriteString("Начальное описание клиента: ")
	b.WriteString(description)
	for _, msg := range msgs {
		b.WriteString("\n")
		if msg.Role == models.IntakeRoleAI {
			b.WriteString("Вопрос ИИ: ")
		} else {
			b.WriteString("Ответ клиента: ")
		}
		b.WriteString(msg.Body)
	}
	return b.String()
}

func (s *CaseService) categoryForCase(ctx context.Context, c models.Case) (*models.LegalCategory, error) {
	if c.CategoryID == nil {
		return s.categories.GetByCode(ctx, "other")
	}
	return s.categories.GetByID(ctx, *c.CategoryID)
}

func (s *CaseService) RegenerateAnalysis(ctx context.Context, caseID uuid.UUID) error {
	c, err := s.cases.GetByID(ctx, caseID)
	if err != nil {
		return notFoundOr500(err, "case")
	}
	cat, err := s.categoryForCase(ctx, *c)
	if err != nil {
		return httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load category", err)
	}

	events, err := s.events.ListByCase(ctx, caseID)
	if err != nil {
		return httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load events", err)
	}
	intake, err := s.intake.ListByCase(ctx, caseID)
	if err != nil {
		return httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load intake", err)
	}
	docs, _, err := s.docs.ListByCase(ctx, repository.ListDocumentsFilter{CaseID: caseID, Limit: 1000})
	if err != nil {
		return httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load documents", err)
	}

	missing := s.recomputeGaps(ctx, caseID, cat.Code, docs)

	summary := s.ai.Summarize(SummaryInput{
		Case: *c, CategoryName: cat.NameRu, IntakeAnswers: intake, Events: events, DocCount: len(docs), MissingDocs: missing,
	})
	if err := s.cases.UpdateSummary(ctx, caseID, summary); err != nil {
		return httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not save summary", err)
	}
	return nil
}

func (s *CaseService) recomputeGaps(ctx context.Context, caseID uuid.UUID, categoryCode string, docs []models.Document) []string {
	expected := s.ai.ExpectedDocuments(categoryCode)
	satisfied := map[string]bool{}
	for _, d := range docs {
		analysis := s.ai.AnalyzeDocument(d.FileName, d.MimeType, d.SizeBytes)
		if analysis.SatisfiesDocument != "" {
			satisfied[analysis.SatisfiesDocument] = true
		}
	}

	existing, _ := s.gaps.ListByCase(ctx, caseID)
	byDesc := map[string]models.CaseGap{}
	for _, g := range existing {
		byDesc[g.Description] = g
	}

	var missing []string
	for _, doc := range expected {
		desc := "Ожидается документ: " + doc
		if satisfied[doc] {
			if g, ok := byDesc[desc]; ok && !g.Resolved {
				_ = s.gaps.SetResolved(ctx, g.ID, true)
			}
			continue
		}
		missing = append(missing, doc)
		if g, ok := byDesc[desc]; ok {
			if g.Resolved {
				_ = s.gaps.SetResolved(ctx, g.ID, false)
			}
		} else {
			_ = s.gaps.Create(ctx, &models.CaseGap{CaseID: caseID, Description: desc})
		}
	}
	return missing
}

func (s *CaseService) SubmitAndConsent(ctx context.Context, caseID uuid.UUID, preferredLawyerID *uuid.UUID) error {
	if err := s.cases.MarkSubmitted(ctx, caseID); err != nil {
		return notFoundOr500(err, "case")
	}
	if preferredLawyerID != nil {
		if err := s.cases.GiveConsentAndAssign(ctx, caseID, preferredLawyerID); err != nil {
			return notFoundOr500(err, "case")
		}
	} else {
		if err := s.cases.GiveConsentAndAssign(ctx, caseID, nil); err != nil {
			return notFoundOr500(err, "case")
		}
		_ = s.cases.SetStatus(ctx, caseID, models.CaseSubmitted)
	}
	_ = s.audit.Log(ctx, &models.AuditLog{Action: "case.consent_given", Entity: "case", EntityID: &caseID})
	return nil
}

func (s *CaseService) ClaimCase(ctx context.Context, caseID, lawyerID uuid.UUID) error {
	c, err := s.cases.GetByID(ctx, caseID)
	if err != nil {
		return notFoundOr500(err, "case")
	}
	if c.LawyerID != nil {
		return httpx.NewError(http.StatusConflict, "already_assigned", "This case has already been claimed by another lawyer")
	}
	if err := s.cases.GiveConsentAndAssign(ctx, caseID, &lawyerID); err != nil {
		return notFoundOr500(err, "case")
	}
	return s.cases.SetStatus(ctx, caseID, models.CaseAssigned)
}

func (s *CaseService) SetStatus(ctx context.Context, caseID uuid.UUID, status models.CaseStatus) error {
	if err := s.cases.SetStatus(ctx, caseID, status); err != nil {
		return notFoundOr500(err, "case")
	}
	return nil
}

func (s *CaseService) Delete(ctx context.Context, caseID uuid.UUID) error {
	if err := s.cases.Delete(ctx, caseID); err != nil {
		return notFoundOr500(err, "case")
	}
	return nil
}

func (s *CaseService) Timeline(ctx context.Context, caseID uuid.UUID) ([]models.CaseEvent, error) {
	events, err := s.events.ListByCase(ctx, caseID)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load timeline", err)
	}
	return events, nil
}

func (s *CaseService) Gaps(ctx context.Context, caseID uuid.UUID) ([]models.CaseGap, error) {
	gaps, err := s.gaps.ListByCase(ctx, caseID)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load gaps", err)
	}
	return gaps, nil
}

func (s *CaseService) Categories(ctx context.Context) ([]models.LegalCategory, error) {
	cats, err := s.categories.List(ctx)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not load categories", err)
	}
	return cats, nil
}

func notFoundOr500(err error, what string) error {
	if err == repository.ErrNotFound {
		return httpx.NewError(http.StatusNotFound, "not_found", strings.Title(what)+" not found")
	}
	return httpx.Wrap(http.StatusInternalServerError, "internal_error", "Operation failed", err)
}
