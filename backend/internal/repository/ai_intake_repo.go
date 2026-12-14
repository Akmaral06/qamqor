package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/models"
)

type AIIntakeRepo struct{ db *sqlx.DB }

func NewAIIntakeRepo(db *sqlx.DB) *AIIntakeRepo { return &AIIntakeRepo{db: db} }

func (r *AIIntakeRepo) Append(ctx context.Context, m *models.AIIntakeMessage) error {
	const q = `
		INSERT INTO ai_intake_messages (case_id, role, body, step_order)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`
	row := r.db.QueryRowxContext(ctx, q, m.CaseID, m.Role, m.Body, m.StepOrder)
	return row.Scan(&m.ID, &m.CreatedAt)
}

func (r *AIIntakeRepo) ListByCase(ctx context.Context, caseID uuid.UUID) ([]models.AIIntakeMessage, error) {
	var msgs []models.AIIntakeMessage
	const q = `SELECT * FROM ai_intake_messages WHERE case_id = $1 ORDER BY step_order ASC`
	if err := r.db.SelectContext(ctx, &msgs, q, caseID); err != nil {
		return nil, err
	}
	return msgs, nil
}

func (r *AIIntakeRepo) NextStepOrder(ctx context.Context, caseID uuid.UUID) (int, error) {
	var max int
	const q = `SELECT COALESCE(MAX(step_order), 0) FROM ai_intake_messages WHERE case_id = $1`
	if err := r.db.GetContext(ctx, &max, q, caseID); err != nil {
		return 0, err
	}
	return max + 1, nil
}

type CaseGapsRepo struct{ db *sqlx.DB }

func NewCaseGapsRepo(db *sqlx.DB) *CaseGapsRepo { return &CaseGapsRepo{db: db} }

func (r *CaseGapsRepo) Create(ctx context.Context, g *models.CaseGap) error {
	const q = `INSERT INTO case_gaps (case_id, description) VALUES ($1, $2) RETURNING id, resolved, created_at`
	row := r.db.QueryRowxContext(ctx, q, g.CaseID, g.Description)
	return row.Scan(&g.ID, &g.Resolved, &g.CreatedAt)
}

func (r *CaseGapsRepo) ListByCase(ctx context.Context, caseID uuid.UUID) ([]models.CaseGap, error) {
	var gaps []models.CaseGap
	const q = `SELECT * FROM case_gaps WHERE case_id = $1 ORDER BY resolved ASC, created_at DESC`
	if err := r.db.SelectContext(ctx, &gaps, q, caseID); err != nil {
		return nil, err
	}
	return gaps, nil
}

func (r *CaseGapsRepo) SetResolved(ctx context.Context, id uuid.UUID, resolved bool) error {
	const q = `UPDATE case_gaps SET resolved = $2 WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, resolved)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

type CategoriesRepo struct{ db *sqlx.DB }

func NewCategoriesRepo(db *sqlx.DB) *CategoriesRepo { return &CategoriesRepo{db: db} }

func (r *CategoriesRepo) List(ctx context.Context) ([]models.LegalCategory, error) {
	var cats []models.LegalCategory
	if err := r.db.SelectContext(ctx, &cats, `SELECT * FROM legal_categories ORDER BY name_ru`); err != nil {
		return nil, err
	}
	return cats, nil
}

func (r *CategoriesRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.LegalCategory, error) {
	var c models.LegalCategory
	if err := r.db.GetContext(ctx, &c, `SELECT * FROM legal_categories WHERE id = $1`, id); err != nil {
		return nil, translateNotFound(err)
	}
	return &c, nil
}

func (r *CategoriesRepo) GetByCode(ctx context.Context, code string) (*models.LegalCategory, error) {
	var c models.LegalCategory
	if err := r.db.GetContext(ctx, &c, `SELECT * FROM legal_categories WHERE code = $1`, code); err != nil {
		return nil, translateNotFound(err)
	}
	return &c, nil
}

type AuditRepo struct{ db *sqlx.DB }

func NewAuditRepo(db *sqlx.DB) *AuditRepo { return &AuditRepo{db: db} }

func (r *AuditRepo) Log(ctx context.Context, a *models.AuditLog) error {
	const q = `
		INSERT INTO audit_logs (user_id, action, entity, entity_id, metadata)
		VALUES ($1, $2, $3, $4, COALESCE($5, '{}'::jsonb))`
	_, err := r.db.ExecContext(ctx, q, a.UserID, a.Action, a.Entity, a.EntityID, a.Metadata)
	return err
}

func (r *AuditRepo) ListRecent(ctx context.Context, limit int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	const q = `SELECT * FROM audit_logs ORDER BY created_at DESC LIMIT $1`
	if err := r.db.SelectContext(ctx, &logs, q, limit); err != nil {
		return nil, err
	}
	return logs, nil
}
