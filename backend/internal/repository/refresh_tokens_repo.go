package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/models"
)

type RefreshTokensRepo struct{ db *sqlx.DB }

func NewRefreshTokensRepo(db *sqlx.DB) *RefreshTokensRepo { return &RefreshTokensRepo{db: db} }

func (r *RefreshTokensRepo) Create(ctx context.Context, userID uuid.UUID, hash string, expiresAt time.Time) error {
	const q = `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`
	_, err := r.db.ExecContext(ctx, q, userID, hash, expiresAt)
	return err
}

func (r *RefreshTokensRepo) GetValidByHash(ctx context.Context, hash string) (*models.RefreshToken, error) {
	var t models.RefreshToken
	const q = `
		SELECT * FROM refresh_tokens
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()`
	if err := r.db.GetContext(ctx, &t, q, hash); err != nil {
		return nil, translateNotFound(err)
	}
	return &t, nil
}

func (r *RefreshTokensRepo) Revoke(ctx context.Context, hash string) error {
	const q = `UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`
	_, err := r.db.ExecContext(ctx, q, hash)
	return err
}

func (r *RefreshTokensRepo) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	const q = `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`
	_, err := r.db.ExecContext(ctx, q, userID)
	return err
}
