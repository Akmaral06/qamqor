package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/models"
)

type CaseTasksRepo struct{ db *sqlx.DB }

func NewCaseTasksRepo(db *sqlx.DB) *CaseTasksRepo { return &CaseTasksRepo{db: db} }

func (r *CaseTasksRepo) Create(ctx context.Context, t *models.CaseTask) error {
	const q = `
		INSERT INTO case_tasks (case_id, created_by, title, description, due_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, status, created_at, updated_at`
	row := r.db.QueryRowxContext(ctx, q, t.CaseID, t.CreatedBy, t.Title, t.Description, t.DueDate)
	return row.Scan(&t.ID, &t.Status, &t.CreatedAt, &t.UpdatedAt)
}

func (r *CaseTasksRepo) ListByCase(ctx context.Context, caseID uuid.UUID) ([]models.CaseTask, error) {
	var tasks []models.CaseTask
	const q = `SELECT * FROM case_tasks WHERE case_id = $1 ORDER BY (status = 'done'), due_date NULLS LAST, created_at`
	if err := r.db.SelectContext(ctx, &tasks, q, caseID); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *CaseTasksRepo) SetStatus(ctx context.Context, id uuid.UUID, status models.TaskStatus) error {
	const q = `UPDATE case_tasks SET status = $2 WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, status)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *CaseTasksRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.CaseTask, error) {
	var t models.CaseTask
	if err := r.db.GetContext(ctx, &t, `SELECT * FROM case_tasks WHERE id = $1`, id); err != nil {
		return nil, translateNotFound(err)
	}
	return &t, nil
}

func (r *CaseTasksRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM case_tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}
