package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/models"
)

type CaseMessagesRepo struct{ db *sqlx.DB }

func NewCaseMessagesRepo(db *sqlx.DB) *CaseMessagesRepo { return &CaseMessagesRepo{db: db} }

func (r *CaseMessagesRepo) Create(ctx context.Context, m *models.CaseMessage) error {
	const q = `
		INSERT INTO case_messages (case_id, sender_id, body)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`
	row := r.db.QueryRowxContext(ctx, q, m.CaseID, m.SenderID, m.Body)
	return row.Scan(&m.ID, &m.CreatedAt)
}

func (r *CaseMessagesRepo) ListByCase(ctx context.Context, caseID uuid.UUID, limit, offset int) ([]models.CaseMessage, int64, error) {
	var msgs []models.CaseMessage
	const q = `SELECT * FROM case_messages WHERE case_id = $1 ORDER BY created_at ASC LIMIT $2 OFFSET $3`
	if err := r.db.SelectContext(ctx, &msgs, q, caseID, limit, offset); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM case_messages WHERE case_id = $1`, caseID); err != nil {
		return nil, 0, err
	}
	return msgs, total, nil
}

// MarkRead marks every message in the case that was NOT sent by viewerID as
// read - called when the viewer opens the thread.
func (r *CaseMessagesRepo) MarkRead(ctx context.Context, caseID, viewerID uuid.UUID) error {
	const q = `
		UPDATE case_messages
		SET read_at = now()
		WHERE case_id = $1 AND sender_id <> $2 AND read_at IS NULL`
	_, err := r.db.ExecContext(ctx, q, caseID, viewerID)
	return err
}

// CountUnreadForUser returns how many messages across all of the user's cases
// (as client or lawyer) are unread and were not sent by the user themself -
// used for the sidebar unread badge.
func (r *CaseMessagesRepo) CountUnreadForUser(ctx context.Context, userID uuid.UUID) (int, error) {
	const q = `
		SELECT COUNT(*)
		FROM case_messages m
		JOIN cases c ON c.id = m.case_id
		WHERE m.read_at IS NULL
		  AND m.sender_id <> $1
		  AND (c.client_id = $1 OR c.lawyer_id = $1)`
	var n int
	if err := r.db.GetContext(ctx, &n, q, userID); err != nil {
		return 0, err
	}
	return n, nil
}

// ExistsAny reports whether the case has any message at all - used to
// enforce "the lawyer writes first": a client cannot send a message until
// at least one (necessarily the lawyer's) already exists.
func (r *CaseMessagesRepo) ExistsAny(ctx context.Context, caseID uuid.UUID) (bool, error) {
	var exists bool
	const q = `SELECT EXISTS(SELECT 1 FROM case_messages WHERE case_id = $1)`
	if err := r.db.GetContext(ctx, &exists, q, caseID); err != nil {
		return false, err
	}
	return exists, nil
}

// CountUnreadForCase returns how many unread messages a specific case has
// for viewerID - used for the "Сообщения" tab badge inside that case.
func (r *CaseMessagesRepo) CountUnreadForCase(ctx context.Context, caseID, viewerID uuid.UUID) (int, error) {
	const q = `
		SELECT COUNT(*)
		FROM case_messages
		WHERE case_id = $1 AND sender_id <> $2 AND read_at IS NULL`
	var n int
	if err := r.db.GetContext(ctx, &n, q, caseID, viewerID); err != nil {
		return 0, err
	}
	return n, nil
}

// ListInboxForUser returns one row per case that already has at least one
// message and that the user (as client or lawyer) is party to, newest last
// message first - the data behind the sidebar "Сообщения" inbox, so the user
// can see who wrote and whether it's unread without opening every case.
func (r *CaseMessagesRepo) ListInboxForUser(ctx context.Context, userID uuid.UUID) ([]models.MessageInboxItem, error) {
	const q = `
		SELECT
			c.id AS case_id,
			c.title AS case_title,
			CASE WHEN c.client_id = $1 THEN COALESCE(lu.full_name, '') ELSE cu.full_name END AS counterpart_name,
			lm.body AS last_message,
			lm.created_at AS last_message_at,
			lm.sender_id AS last_sender_id,
			COALESCE(uc.unread_count, 0) AS unread_count
		FROM cases c
		JOIN users cu ON cu.id = c.client_id
		LEFT JOIN users lu ON lu.id = c.lawyer_id
		JOIN LATERAL (
			SELECT body, created_at, sender_id
			FROM case_messages m
			WHERE m.case_id = c.id
			ORDER BY m.created_at DESC
			LIMIT 1
		) lm ON true
		LEFT JOIN (
			SELECT case_id, COUNT(*) AS unread_count
			FROM case_messages
			WHERE sender_id <> $1 AND read_at IS NULL
			GROUP BY case_id
		) uc ON uc.case_id = c.id
		WHERE c.client_id = $1 OR c.lawyer_id = $1
		ORDER BY lm.created_at DESC`

	var rows []models.MessageInboxItem
	if err := r.db.SelectContext(ctx, &rows, q, userID); err != nil {
		return nil, err
	}
	return rows, nil
}

// CountUnreadByCase returns a map of case_id -> unread count for every case
// the user can see, so a case card can show its own badge.
func (r *CaseMessagesRepo) CountUnreadByCase(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]int, error) {
	const q = `
		SELECT m.case_id, COUNT(*) AS n
		FROM case_messages m
		JOIN cases c ON c.id = m.case_id
		WHERE m.read_at IS NULL
		  AND m.sender_id <> $1
		  AND (c.client_id = $1 OR c.lawyer_id = $1)
		GROUP BY m.case_id`
	rows, err := r.db.QueryxContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[uuid.UUID]int{}
	for rows.Next() {
		var caseID uuid.UUID
		var n int
		if err := rows.Scan(&caseID, &n); err != nil {
			return nil, err
		}
		out[caseID] = n
	}
	return out, rows.Err()
}
