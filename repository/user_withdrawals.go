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

type UserWithdrawalRow struct {
	WithdrawalID    int64      `bun:"withdrawal_id"`
	UserID          string     `bun:"user_id"`
	UserName        string     `bun:"user_name"`
	Amount          int64      `bun:"amount"`
	FeeAmount       int64      `bun:"fee_amount"`
	TransferAmount  int64      `bun:"transfer_amount"`
	Status          string     `bun:"status"`
	OmiseTransferID *string    `bun:"omise_transfer_id"`
	FailureReason   *string    `bun:"failure_reason"`
	CreatedAt       time.Time  `bun:"created_at"`
	UpdatedAt       time.Time  `bun:"updated_at"`
}

func (r *Repository) ListUserWithdrawals(ctx context.Context, status, q string, limit, offset int, sort ListSort) ([]UserWithdrawalRow, int64, error) {
	sel := r.db.NewSelect().
		TableExpr("withdrawals AS w").
		Join("JOIN users AS u ON u.user_id = w.user_id")
	status = strings.TrimSpace(status)
	if status != "" && status != "all" {
		sel = sel.Where("w.status = ?", status)
	}
	if t := strings.TrimSpace(q); t != "" {
		pattern := "%" + t + "%"
		sel = sel.Where(`(
			w.user_id::text ILIKE ? OR u.first_name ILIKE ? OR u.last_name ILIKE ?
			OR w.withdrawal_id::text ILIKE ? OR COALESCE(w.omise_transfer_id, '') ILIKE ?
		)`, pattern, pattern, pattern, pattern, pattern)
	}
	total, err := sel.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []UserWithdrawalRow
	err = sel.
		Column("w.withdrawal_id", "w.user_id", "w.amount", "w.fee_amount", "w.transfer_amount",
			"w.status", "w.omise_transfer_id", "w.failure_reason", "w.created_at", "w.updated_at").
		ColumnExpr("COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), w.user_id::text) AS user_name").
		OrderExpr(sort.SQL()).
		Limit(limit).
		Offset(offset).
		Scan(ctx, &rows)
	return rows, int64(total), err
}

func (r *Repository) AdminRefundWithdrawal(ctx context.Context, withdrawalID int64, adminID int, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "แอดมินคืนเครดิต"
	}
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var userID string
		var amount int64
		var status string
		err := tx.QueryRowContext(ctx, `
			SELECT user_id, amount, status FROM withdrawals WHERE withdrawal_id = ? FOR UPDATE
		`, withdrawalID).Scan(&userID, &amount, &status)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if status == "failed" || status == "completed" || status == "paid" {
			return fmt.Errorf("withdrawal status %s cannot be refunded", status)
		}
		before, err := lockUserCreditTx(ctx, tx, userID)
		if err != nil {
			return err
		}
		after := before + amount
		if err := setUserCreditTx(ctx, tx, userID, after); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE withdrawals SET status = 'failed', failure_reason = ?, updated_at = NOW() WHERE withdrawal_id = ?
		`, reason, withdrawalID)
		if err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{"withdrawal_id": withdrawalID, "user_id": userID, "amount": amount})
		summary := fmt.Sprintf("คืนเครดิตถอนเงิน #%d จำนวน %d บาท", withdrawalID, amount)
		return insertModerationActionTx(ctx, tx, adminID, ModActionWithdrawRefund, "withdrawal", fmt.Sprintf("%d", withdrawalID), summary, reason, meta)
	})
}
