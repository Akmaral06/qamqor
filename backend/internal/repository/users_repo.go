package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/models"
)

var ErrNotFound = errors.New("record not found")

type UsersRepo struct {
	db *sqlx.DB
}

func NewUsersRepo(db *sqlx.DB) *UsersRepo { return &UsersRepo{db: db} }

func (r *UsersRepo) Create(ctx context.Context, u *models.User) error {
	const q = `
		INSERT INTO users (email, password_hash, full_name, role, phone)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, is_active, created_at, updated_at`
	row := r.db.QueryRowxContext(ctx, q, u.Email, u.PasswordHash, u.FullName, u.Role, u.Phone)
	return row.Scan(&u.ID, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
}

func (r *UsersRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	const q = `SELECT * FROM users WHERE email = $1`
	if err := r.db.GetContext(ctx, &u, q, email); err != nil {
		return nil, translateNotFound(err)
	}
	return &u, nil
}

func (r *UsersRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var u models.User
	const q = `SELECT * FROM users WHERE id = $1`
	if err := r.db.GetContext(ctx, &u, q, id); err != nil {
		return nil, translateNotFound(err)
	}
	return &u, nil
}

func (r *UsersRepo) EmailExists(ctx context.Context, email string) (bool, error) {
	var exists bool
	const q = `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	err := r.db.GetContext(ctx, &exists, q, email)
	return exists, err
}

type ListUsersFilter struct {
	Role   *models.UserRole
	Search string
	Limit  int
	Offset int
	Sort   string
}

func (r *UsersRepo) List(ctx context.Context, f ListUsersFilter) ([]models.User, int64, error) {
	where := `WHERE ($1::user_role IS NULL OR role = $1)
	          AND ($2 = '' OR email ILIKE '%'||$2||'%' OR full_name ILIKE '%'||$2||'%')`
	sort := f.Sort
	if sort == "" {
		sort = "created_at DESC"
	}

	var users []models.User
	q := `SELECT * FROM users ` + where + ` ORDER BY ` + sort + ` LIMIT $3 OFFSET $4`
	if err := r.db.SelectContext(ctx, &users, q, f.Role, f.Search, f.Limit, f.Offset); err != nil {
		return nil, 0, err
	}

	var total int64
	countQ := `SELECT COUNT(*) FROM users ` + where
	if err := r.db.GetContext(ctx, &total, countQ, f.Role, f.Search); err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (r *UsersRepo) SetActive(ctx context.Context, id uuid.UUID, active bool) error {
	const q = `UPDATE users SET is_active = $2 WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, active)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *UsersRepo) SetRole(ctx context.Context, id uuid.UUID, role models.UserRole) error {
	const q = `UPDATE users SET role = $2 WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, role)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *UsersRepo) CountByRole(ctx context.Context, role models.UserRole) (int64, error) {
	var n int64
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM users WHERE role = $1`, role)
	return n, err
}
