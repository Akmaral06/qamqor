package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/models"
)

type DocumentsRepo struct{ db *sqlx.DB }

func NewDocumentsRepo(db *sqlx.DB) *DocumentsRepo { return &DocumentsRepo{db: db} }

func (r *DocumentsRepo) Create(ctx context.Context, d *models.Document) error {
	const q = `
		INSERT INTO documents (case_id, uploaded_by, file_name, storage_path, mime_type, size_bytes, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, ai_notes, created_at`
	row := r.db.QueryRowxContext(ctx, q, d.CaseID, d.UploadedBy, d.FileName, d.StoragePath, d.MimeType, d.SizeBytes, d.Status)
	return row.Scan(&d.ID, &d.AINotes, &d.CreatedAt)
}

func (r *DocumentsRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Document, error) {
	var d models.Document
	if err := r.db.GetContext(ctx, &d, `SELECT * FROM documents WHERE id = $1`, id); err != nil {
		return nil, translateNotFound(err)
	}
	return &d, nil
}

type ListDocumentsFilter struct {
	CaseID uuid.UUID
	Status *models.DocumentStatus
	Limit  int
	Offset int
}

func (r *DocumentsRepo) ListByCase(ctx context.Context, f ListDocumentsFilter) ([]models.Document, int64, error) {
	const where = `WHERE case_id = $1 AND ($2::document_status IS NULL OR status = $2)`
	var docs []models.Document
	q := `SELECT * FROM documents ` + where + ` ORDER BY created_at DESC LIMIT $3 OFFSET $4`
	if err := r.db.SelectContext(ctx, &docs, q, f.CaseID, f.Status, f.Limit, f.Offset); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM documents `+where, f.CaseID, f.Status); err != nil {
		return nil, 0, err
	}
	return docs, total, nil
}

func (r *DocumentsRepo) SetStatusAndNotes(ctx context.Context, id uuid.UUID, status models.DocumentStatus, notes string) error {
	const q = `UPDATE documents SET status = $2, ai_notes = $3 WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, status, notes)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *DocumentsRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM documents WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}
