package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uptrace/bun"
)

type UserRestrictionRow struct {
	RestrictedUntil          *time.Time `bun:"restricted_until"`
	RestrictedReason         *string    `bun:"restricted_reason"`
	PostingRestrictedUntil   *time.Time `bun:"posting_restricted_until"`
	PostingRestrictedReason  *string    `bun:"posting_restricted_reason"`
	ReputationPoints         int64      `bun:"reputation_points"`
}

func (r *Repository) GetUserRestrictions(ctx context.Context, userID string) (*UserRestrictionRow, error) {
	row := new(UserRestrictionRow)
	err := r.db.NewRaw(`
		SELECT restricted_until, restricted_reason,
			posting_restricted_until, posting_restricted_reason,
			COALESCE(reputation_points, 0) AS reputation_points
		FROM users WHERE user_id = ?
	`, userID).Scan(ctx, row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return row, nil
}

func (r *Repository) ApplyPostingBan(ctx context.Context, userID string, adminID int, days int, reason string) error {
	if days < 1 || days > 365 {
		return errors.New("days must be 1-365")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return errors.New("reason required")
	}
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE users
			SET posting_restricted_until = GREATEST(COALESCE(posting_restricted_until, TIMESTAMPTZ 'epoch'), NOW() + (? * INTERVAL '1 day')),
			    posting_restricted_reason = ?,
			    updated_at = NOW()
			WHERE user_id = ?
		`, days, reason, userID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return ErrNotFound
		}
		meta, _ := json.Marshal(map[string]any{"user_id": userID, "days": days})
		summary := fmt.Sprintf("ห้ามโพส %d วัน — %s", days, userID)
		return insertModerationActionTx(ctx, tx, adminID, ModActionPostingBan, "user", userID, summary, reason, meta)
	})
}

func (r *Repository) ClearPostingBan(ctx context.Context, userID string, adminID int, note string) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().TableExpr("users").
			Set("posting_restricted_until = NULL").
			Set("posting_restricted_reason = NULL").
			Set("updated_at = NOW()").
			Where("user_id = ?", userID).
			Where("(posting_restricted_until IS NOT NULL AND posting_restricted_until > NOW()) OR posting_restricted_reason IS NOT NULL").
			Exec(ctx)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return errors.New("user has no active posting ban")
		}
		meta, _ := json.Marshal(map[string]any{"user_id": userID})
		summary := fmt.Sprintf("ปลดห้ามโพส — %s", userID)
		return insertModerationActionTx(ctx, tx, adminID, ModActionPostingUnban, "user", userID, summary, note, meta)
	})
}

func (r *Repository) AdjustUserReputation(ctx context.Context, userID string, adminID int, delta int64, note string) error {
	note = strings.TrimSpace(note)
	if note == "" {
		return errors.New("note required")
	}
	if delta == 0 {
		return errors.New("delta required")
	}
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var exists bool
		if err := tx.NewRaw(`SELECT EXISTS(SELECT 1 FROM users WHERE user_id = ?)`, userID).Scan(ctx, &exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		_, err := tx.ExecContext(ctx, `
			UPDATE users SET reputation_points = reputation_points + ?, updated_at = NOW() WHERE user_id = ?
		`, delta, userID)
		if err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{"user_id": userID, "delta": delta})
		summary := fmt.Sprintf("ปรับคะแนน %s (%+d)", userID, delta)
		return insertModerationActionTx(ctx, tx, adminID, ModActionAdjustReputation, "user", userID, summary, note, meta)
	})
}

func (r *Repository) ListUserModerationHistory(ctx context.Context, userID string, limit int) ([]ModerationActionRow, error) {
	if limit < 1 {
		limit = 20
	}
	var rows []ModerationActionRow
	err := r.db.NewSelect().
		ColumnExpr("m.action_id, m.admin_id, COALESCE(au.display_name, '') AS admin_name").
		ColumnExpr("m.action_type, m.target_type, m.target_id, m.summary, m.note, m.metadata, m.created_at").
		TableExpr("admin_moderation_actions AS m").
		Join("LEFT JOIN admin_users AS au ON au.admin_id = m.admin_id").
		Where("m.target_type = 'user' AND m.target_id = ?", userID).
		OrderExpr("m.created_at DESC").
		Limit(limit).
		Scan(ctx, &rows)
	return rows, err
}
