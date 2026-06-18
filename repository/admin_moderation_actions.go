package repository

import (
	"context"
	"strings"
	"time"

	"github.com/uptrace/bun"
)

const (
	ModActionReportAccept       = "report_accept"
	ModActionReportReject       = "report_reject"
	ModActionAdminRemoveAuction = "admin_remove_auction"
	ModActionAppealAccept       = "appeal_accept"
	ModActionAppealReject       = "appeal_reject"
	ModActionUserSuspend        = "user_suspend"
	ModActionUserUnsuspend      = "user_unsuspend"
)

type ModerationActionRow struct {
	ActionID   int64     `bun:"action_id"`
	AdminID    int       `bun:"admin_id"`
	AdminName  string    `bun:"admin_name"`
	ActionType string    `bun:"action_type"`
	TargetType string    `bun:"target_type"`
	TargetID   string    `bun:"target_id"`
	Summary    string    `bun:"summary"`
	Note       *string   `bun:"note"`
	Metadata   []byte    `bun:"metadata"`
	CreatedAt  time.Time `bun:"created_at"`
}

type ModerationMonthAggRow struct {
	Month      string `bun:"month"`
	ActionType string `bun:"action_type"`
	Count      int64  `bun:"count"`
}

func insertModerationActionTx(ctx context.Context, tx bun.Tx, adminID int, actionType, targetType, targetID, summary, note string, metadata []byte) error {
	note = strings.TrimSpace(note)
	var noteVal, metaVal interface{}
	if note != "" {
		noteVal = note
	}
	if len(metadata) > 0 {
		metaVal = string(metadata)
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO admin_moderation_actions (admin_id, action_type, target_type, target_id, summary, note, metadata, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?::jsonb, NOW())
	`, adminID, actionType, targetType, targetID, summary, noteVal, metaVal)
	return err
}

func (r *Repository) ListModerationActions(ctx context.Context, actionType, q string, limit, offset int, sort ListSort) ([]ModerationActionRow, int64, error) {
	actionType = strings.TrimSpace(actionType)
	sel := r.db.NewSelect().
		TableExpr("admin_moderation_actions AS m").
		Join("JOIN admin_users AS au ON au.admin_id = m.admin_id")
	if actionType != "" && actionType != "all" {
		sel = sel.Where("m.action_type = ?", actionType)
	}
	q = strings.TrimSpace(q)
	if q != "" {
		pattern := "%" + q + "%"
		sel = sel.Where(`(
			m.summary ILIKE ? OR m.target_id ILIKE ? OR m.note ILIKE ? OR
			au.display_name ILIKE ? OR au.email ILIKE ?
		)`, pattern, pattern, pattern, pattern, pattern)
	}
	total, err := sel.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []ModerationActionRow
	err = sel.
		Column(
			"m.action_id", "m.admin_id", "m.action_type", "m.target_type",
			"m.target_id", "m.summary", "m.note", "m.metadata", "m.created_at",
		).
		ColumnExpr("COALESCE(au.display_name, au.email, '') AS admin_name").
		OrderExpr(sort.SQL()).
		Limit(limit).
		Offset(offset).
		Scan(ctx, &rows)
	return rows, int64(total), err
}

func (r *Repository) ModerationActionsByMonth(ctx context.Context, start, end time.Time) ([]ModerationMonthAggRow, error) {
	var rows []ModerationMonthAggRow
	err := r.db.NewRaw(`
		SELECT
			to_char(date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok'), 'YYYY-MM') AS month,
			action_type,
			COUNT(*)::bigint AS count
		FROM admin_moderation_actions
		WHERE created_at >= ? AND created_at < ?
		GROUP BY 1, 2
		ORDER BY 1, 2
	`, start, end).Scan(ctx, &rows)
	return rows, err
}
