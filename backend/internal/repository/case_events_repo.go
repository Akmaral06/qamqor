package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/models"
)

type CaseEventsRepo struct{ db *sqlx.DB }

func NewCaseEventsRepo(db *sqlx.DB) *CaseEventsRepo { return &CaseEventsRepo{db: db} }

func (r *CaseEventsRepo) Create(ctx context.Context, e *models.CaseEvent) error {
	const q = `
		INSERT INTO case_events (case_id, event_date, title, description, source)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	row := r.db.QueryRowxContext(ctx, q, e.CaseID, e.EventDate, e.Title, e.Description, e.Source)
	return row.Scan(&e.ID, &e.CreatedAt)
}

func (r *CaseEventsRepo) ListByCase(ctx context.Context, caseID uuid.UUID) ([]models.CaseEvent, error) {
	var events []models.CaseEvent
	const q = `SELECT * FROM case_events WHERE case_id = $1 ORDER BY event_date ASC, created_at ASC`
	if err := r.db.SelectContext(ctx, &events, q, caseID); err != nil {
		return nil, err
	}
	return events, nil
}

func (r *CaseEventsRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM case_events WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

// DeleteBySource removes every event of the given source for a case - used
// before re-running AI event extraction so the timeline reflects the whole
// dialogue instead of accumulating duplicates turn after turn.
func (r *CaseEventsRepo) DeleteBySource(ctx context.Context, caseID uuid.UUID, source models.EventSource) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM case_events WHERE case_id = $1 AND source = $2`, caseID, source)
	return err
}
