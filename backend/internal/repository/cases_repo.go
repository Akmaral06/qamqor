package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/models"
)

type CasesRepo struct{ db *sqlx.DB }

func NewCasesRepo(db *sqlx.DB) *CasesRepo { return &CasesRepo{db: db} }

func (r *CasesRepo) Create(ctx context.Context, c *models.Case) error {
	const q = `
		INSERT INTO cases (client_id, title, category, category_id, description, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, summary, consent_given_at, submitted_at, created_at, updated_at`
	row := r.db.QueryRowxContext(ctx, q, c.ClientID, c.Title, c.Category, c.CategoryID, c.Description, c.Status)
	return row.Scan(&c.ID, &c.Summary, &c.ConsentGivenAt, &c.SubmittedAt, &c.CreatedAt, &c.UpdatedAt)
}

func (r *CasesRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Case, error) {
	var c models.Case
	const q = `SELECT * FROM cases WHERE id = $1`
	if err := r.db.GetContext(ctx, &c, q, id); err != nil {
		return nil, translateNotFound(err)
	}
	return &c, nil
}

func (r *CasesRepo) GetWithRelations(ctx context.Context, id uuid.UUID) (*models.CaseWithRelations, error) {
	const q = `
		SELECT
			c.*,
			cu.full_name AS client_name,
			lu.full_name AS lawyer_name,
			(SELECT COUNT(*) FROM documents d WHERE d.case_id = c.id) AS doc_count,
			(SELECT COUNT(*) FROM case_gaps g WHERE g.case_id = c.id AND g.resolved = false) AS open_gaps
		FROM cases c
		JOIN users cu ON cu.id = c.client_id
		LEFT JOIN users lu ON lu.id = c.lawyer_id
		WHERE c.id = $1`
	var out models.CaseWithRelations
	if err := r.db.GetContext(ctx, &out, q, id); err != nil {
		return nil, translateNotFound(err)
	}
	return &out, nil
}

type ListCasesFilter struct {
	ClientID   *uuid.UUID
	LawyerID   *uuid.UUID
	Status     *models.CaseStatus
	Category   string
	Search     string
	Unassigned bool
	Limit      int
	Offset     int
	Sort       string
}

func (r *CasesRepo) List(ctx context.Context, f ListCasesFilter) ([]models.CaseWithRelations, int64, error) {
	where := `
		WHERE ($1::uuid IS NULL OR c.client_id = $1)
		  AND ($2::uuid IS NULL OR c.lawyer_id = $2)
		  AND ($3::case_status IS NULL OR c.status = $3)
		  AND ($4 = '' OR c.category = $4)
		  AND ($5 = '' OR c.search_vector @@ plainto_tsquery('simple', $5))
		  AND ($6::bool IS NOT TRUE OR (c.lawyer_id IS NULL AND c.status = 'submitted'))`

	sort := f.Sort
	if sort == "" {
		sort = "c.created_at DESC"
	}

	q := `
		SELECT
			c.*,
			cu.full_name AS client_name,
			lu.full_name AS lawyer_name,
			(SELECT COUNT(*) FROM documents d WHERE d.case_id = c.id) AS doc_count,
			(SELECT COUNT(*) FROM case_gaps g WHERE g.case_id = c.id AND g.resolved = false) AS open_gaps
		FROM cases c
		JOIN users cu ON cu.id = c.client_id
		LEFT JOIN users lu ON lu.id = c.lawyer_id
		` + where + `
		ORDER BY ` + sort + `
		LIMIT $7 OFFSET $8`

	var rows []models.CaseWithRelations
	if err := r.db.SelectContext(ctx, &rows, q,
		f.ClientID, f.LawyerID, f.Status, f.Category, f.Search, f.Unassigned, f.Limit, f.Offset); err != nil {
		return nil, 0, err
	}

	var total int64
	countQ := `SELECT COUNT(*) FROM cases c ` + where
	if err := r.db.GetContext(ctx, &total, countQ,
		f.ClientID, f.LawyerID, f.Status, f.Category, f.Search, f.Unassigned); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *CasesRepo) Update(ctx context.Context, c *models.Case) error {
	const q = `
		UPDATE cases SET
			title = $2, category = $3, category_id = $4, description = $5, summary = $6
		WHERE id = $1
		RETURNING updated_at`
	row := r.db.QueryRowxContext(ctx, q, c.ID, c.Title, c.Category, c.CategoryID, c.Description, c.Summary)
	return row.Scan(&c.UpdatedAt)
}

func (r *CasesRepo) UpdateSummary(ctx context.Context, id uuid.UUID, summary string) error {
	const q = `UPDATE cases SET summary = $2 WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, summary)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *CasesRepo) SetStatus(ctx context.Context, id uuid.UUID, status models.CaseStatus) error {
	const q = `UPDATE cases SET status = $2 WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, status)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *CasesRepo) MarkSubmitted(ctx context.Context, id uuid.UUID) error {
	const q = `UPDATE cases SET status = 'submitted', submitted_at = now() WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *CasesRepo) GiveConsentAndAssign(ctx context.Context, id uuid.UUID, lawyerID *uuid.UUID) error {
	const q = `
		UPDATE cases
		SET consent_given_at = now(), lawyer_id = COALESCE($2, lawyer_id), status = 'assigned'
		WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, lawyerID)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *CasesRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM cases WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}
