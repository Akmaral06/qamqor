package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/models"
)

type ArticlesRepo struct{ db *sqlx.DB }

func NewArticlesRepo(db *sqlx.DB) *ArticlesRepo { return &ArticlesRepo{db: db} }

func (r *ArticlesRepo) Create(ctx context.Context, a *models.Article) error {
	const q = `
		INSERT INTO articles (title, category_id, summary, body, source, author_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`
	row := r.db.QueryRowxContext(ctx, q, a.Title, a.CategoryID, a.Summary, a.Body, a.Source, a.AuthorID)
	return row.Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
}

func (r *ArticlesRepo) Update(ctx context.Context, a *models.Article) error {
	const q = `
		UPDATE articles SET title = $2, category_id = $3, summary = $4, body = $5, source = $6
		WHERE id = $1
		RETURNING updated_at`
	row := r.db.QueryRowxContext(ctx, q, a.ID, a.Title, a.CategoryID, a.Summary, a.Body, a.Source)
	return row.Scan(&a.UpdatedAt)
}

func (r *ArticlesRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM articles WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *ArticlesRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.ArticleWithRelations, error) {
	const q = `
		SELECT
			a.*,
			COALESCE(cat.name_ru, '') AS category_name,
			u.full_name AS author_name
		FROM articles a
		LEFT JOIN legal_categories cat ON cat.id = a.category_id
		LEFT JOIN users u ON u.id = a.author_id
		WHERE a.id = $1`
	var out models.ArticleWithRelations
	if err := r.db.GetContext(ctx, &out, q, id); err != nil {
		return nil, translateNotFound(err)
	}
	return &out, nil
}

type ListArticlesFilter struct {
	CategoryID *uuid.UUID
	Search     string
	Limit      int
	Offset     int
	Sort       string
}

func (r *ArticlesRepo) List(ctx context.Context, f ListArticlesFilter) ([]models.ArticleWithRelations, int64, error) {
	where := `
		WHERE ($1::uuid IS NULL OR a.category_id = $1)
		  AND ($2 = '' OR a.search_vector @@ plainto_tsquery('simple', $2))`

	sort := f.Sort
	if sort == "" {
		sort = "a.created_at DESC"
	}

	q := `
		SELECT
			a.*,
			COALESCE(cat.name_ru, '') AS category_name,
			u.full_name AS author_name
		FROM articles a
		LEFT JOIN legal_categories cat ON cat.id = a.category_id
		LEFT JOIN users u ON u.id = a.author_id
		` + where + `
		ORDER BY ` + sort + `
		LIMIT $3 OFFSET $4`

	var rows []models.ArticleWithRelations
	if err := r.db.SelectContext(ctx, &rows, q, f.CategoryID, f.Search, f.Limit, f.Offset); err != nil {
		return nil, 0, err
	}

	var total int64
	countQ := `SELECT COUNT(*) FROM articles a ` + where
	if err := r.db.GetContext(ctx, &total, countQ, f.CategoryID, f.Search); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}
