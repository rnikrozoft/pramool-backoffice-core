package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/uptrace/bun"
)

var (
	ErrAppealNotFound        = errors.New("appeal not found")
	ErrAppealAlreadyResolved = errors.New("appeal already resolved")
)

type RestrictionAppealListRow struct {
	AppealID         int64      `bun:"appeal_id"`
	UserID           string     `bun:"user_id"`
	UserFirst        string     `bun:"user_first"`
	UserLast         string     `bun:"user_last"`
	UserTel          string     `bun:"user_tel"`
	Reason           string     `bun:"reason"`
	Status           string     `bun:"status"`
	AdminID          *int       `bun:"admin_id"`
	AdminNote        *string    `bun:"admin_note"`
	CreatedAt        time.Time  `bun:"created_at"`
	ResolvedAt       *time.Time `bun:"resolved_at"`
	RestrictedUntil  *time.Time `bun:"restricted_until"`
	RestrictedReason string     `bun:"restricted_reason"`
	ReputationPoints int64      `bun:"reputation_points"`
}

func (r *Repository) ListRestrictionAppeals(ctx context.Context, status, q string, limit, offset int, sort ListSort) ([]RestrictionAppealListRow, int64, error) {
	status = strings.TrimSpace(status)
	if status == "" {
		status = "pending"
	}
	sel := r.db.NewSelect().
		TableExpr("user_restriction_appeals AS a").
		Join("JOIN users AS u ON u.user_id = a.user_id").
		Where("a.status = ?", status)
	q = strings.TrimSpace(q)
	if q != "" {
		pattern := "%" + q + "%"
		sel = sel.Where(`(
			a.user_id ILIKE ? OR u.tel ILIKE ? OR a.reason ILIKE ? OR
			u.first_name ILIKE ? OR u.last_name ILIKE ?
		)`, pattern, pattern, pattern, pattern, pattern)
	}
	total, err := sel.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []RestrictionAppealListRow
	err = sel.
		Column(
			"a.appeal_id", "a.user_id", "a.reason", "a.status",
			"a.admin_id", "a.admin_note", "a.created_at", "a.resolved_at",
		).
		ColumnExpr("u.first_name AS user_first").
		ColumnExpr("u.last_name AS user_last").
		ColumnExpr("u.tel AS user_tel").
		ColumnExpr("u.restricted_until AS restricted_until").
		ColumnExpr("COALESCE(u.restricted_reason, '') AS restricted_reason").
		ColumnExpr("COALESCE(u.reputation_points, 0) AS reputation_points").
		OrderExpr(sort.SQL()).
		Limit(limit).
		Offset(offset).
		Scan(ctx, &rows)
	return rows, int64(total), err
}

func (r *Repository) AcceptRestrictionAppeal(ctx context.Context, appealID int64, adminID int, adminNote string) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var userID, status string
		err := tx.QueryRowContext(ctx, `
			SELECT user_id, status FROM user_restriction_appeals WHERE appeal_id = ? FOR UPDATE
		`, appealID).Scan(&userID, &status)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrAppealNotFound
			}
			return err
		}
		if status != "pending" {
			return ErrAppealAlreadyResolved
		}
		adminNote = strings.TrimSpace(adminNote)
		var adminNoteVal interface{}
		if adminNote != "" {
			adminNoteVal = adminNote
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE users
			SET restricted_until = NULL,
			    restricted_reason = NULL,
			    posting_restricted_until = NULL,
			    posting_restricted_reason = NULL,
			    updated_at = NOW()
			WHERE user_id = ?
		`, userID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE user_restriction_appeals
			SET status = 'accepted', admin_id = ?, admin_note = ?, resolved_at = NOW()
			WHERE appeal_id = ?
		`, adminID, adminNoteVal, appealID)
		if err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{
			"appeal_id": appealID,
			"user_id":   userID,
		})
		summary := fmt.Sprintf("อนุมัติอุทธรณ์ ปลดข้อจำกัดผู้ใช้ %s", userID)
		return insertModerationActionTx(ctx, tx, adminID, ModActionAppealAccept, "appeal", strconv.FormatInt(appealID, 10), summary, adminNote, meta)
	})
}

func (r *Repository) RejectRestrictionAppeal(ctx context.Context, appealID int64, adminID int, adminNote string) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var userID, status string
		err := tx.QueryRowContext(ctx, `
			SELECT user_id, status FROM user_restriction_appeals WHERE appeal_id = ? FOR UPDATE
		`, appealID).Scan(&userID, &status)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrAppealNotFound
			}
			return err
		}
		if status != "pending" {
			return ErrAppealAlreadyResolved
		}
		adminNote = strings.TrimSpace(adminNote)
		var adminNoteVal interface{}
		if adminNote != "" {
			adminNoteVal = adminNote
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE user_restriction_appeals
			SET status = 'rejected', admin_id = ?, admin_note = ?, resolved_at = NOW()
			WHERE appeal_id = ?
		`, adminID, adminNoteVal, appealID)
		if err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{
			"appeal_id": appealID,
			"user_id":   userID,
		})
		summary := fmt.Sprintf("ปฏิเสธอุทธรณ์ ผู้ใช้ %s", userID)
		return insertModerationActionTx(ctx, tx, adminID, ModActionAppealReject, "appeal", strconv.FormatInt(appealID, 10), summary, adminNote, meta)
	})
}
