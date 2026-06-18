package repository

import (
	"context"
	"time"
)

type InboxSummaryRow struct {
	PendingReports      int64 `bun:"pending_reports"`
	PendingAppeals      int64 `bun:"pending_appeals"`
	PendingShip         int64 `bun:"pending_ship"`
	PendingConfirm      int64 `bun:"pending_confirm"`
	StuckWithdrawals    int64 `bun:"stuck_withdrawals"`
	ActiveAuctions      int64 `bun:"active_auctions"`
}

type InboxItemRow struct {
	Kind        string    `bun:"kind"`
	ID          string    `bun:"id"`
	Title       string    `bun:"title"`
	Subtitle    string    `bun:"subtitle"`
	LinkPath    string    `bun:"link_path"`
	Priority    int       `bun:"priority"`
	OccurredAt  time.Time `bun:"occurred_at"`
}

func (r *Repository) GetInboxSummary(ctx context.Context) (*InboxSummaryRow, error) {
	row := new(InboxSummaryRow)
	err := r.db.NewRaw(`
		SELECT
			(SELECT COUNT(*)::bigint FROM auction_reports WHERE status = 'pending') AS pending_reports,
			(SELECT COUNT(*)::bigint FROM user_restriction_appeals WHERE status = 'pending') AS pending_appeals,
			(SELECT COUNT(*)::bigint FROM auctions
			 WHERE status IN ('closed', 'ended') AND winner_id IS NOT NULL
			   AND seller_shipped_at IS NULL AND buyer_escrow_refunded_at IS NULL
			   AND seller_payout_at IS NULL) AS pending_ship,
			(SELECT COUNT(*)::bigint FROM auctions
			 WHERE seller_shipped_at IS NOT NULL AND buyer_received_at IS NULL
			   AND seller_payout_at IS NULL AND buyer_escrow_refunded_at IS NULL) AS pending_confirm,
			(SELECT COUNT(*)::bigint FROM withdrawals
			 WHERE status IN ('pending_review', 'processing')
			   AND created_at < NOW() - INTERVAL '1 hour') AS stuck_withdrawals,
			(SELECT COUNT(*)::bigint FROM auctions WHERE status = 'active' AND end_at > NOW()) AS active_auctions
	`).Scan(ctx, row)
	return row, err
}

func (r *Repository) ListInboxItems(ctx context.Context, limit int) ([]InboxItemRow, error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}
	var rows []InboxItemRow
	err := r.db.NewRaw(`
		SELECT kind, id, title, subtitle, link_path, priority, occurred_at FROM (
			SELECT 'report'::text AS kind,
				r.report_id::text AS id,
				COALESCE(a.title, r.auction_id) AS title,
				COALESCE(r.reason, '') AS subtitle,
				'/reports' AS link_path,
				1 AS priority,
				r.created_at AS occurred_at
			FROM auction_reports r
			LEFT JOIN auctions a ON a.auction_id = r.auction_id
			WHERE r.status = 'pending'
			UNION ALL
			SELECT 'appeal'::text,
				ap.appeal_id::text,
				COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), ap.user_id::text),
				COALESCE(ap.reason, ''),
				'/appeals',
				2,
				ap.created_at
			FROM user_restriction_appeals ap
			JOIN users u ON u.user_id = ap.user_id
			WHERE ap.status = 'pending'
			UNION ALL
			SELECT 'pending_ship'::text,
				a.auction_id,
				a.title,
				COALESCE(NULLIF(TRIM(su.first_name || ' ' || su.last_name), ''), a.seller_id::text),
				'/pending-ship',
				3,
				COALESCE(a.settled_at, a.end_at, a.updated_at)
			FROM auctions a
			LEFT JOIN users su ON su.user_id = a.seller_id
			WHERE a.status IN ('closed', 'ended') AND a.winner_id IS NOT NULL
			  AND a.seller_shipped_at IS NULL AND a.buyer_escrow_refunded_at IS NULL
			  AND a.seller_payout_at IS NULL
			UNION ALL
			SELECT 'pending_confirm'::text,
				a.auction_id,
				a.title,
				COALESCE(wu.first_name || ' ' || wu.last_name, a.winner_id::text),
				'/pending-confirm',
				4,
				COALESCE(a.seller_shipped_at, a.updated_at)
			FROM auctions a
			LEFT JOIN users wu ON wu.user_id = a.winner_id
			WHERE a.seller_shipped_at IS NOT NULL AND a.buyer_received_at IS NULL
			  AND a.seller_payout_at IS NULL AND a.buyer_escrow_refunded_at IS NULL
			UNION ALL
			SELECT 'stuck_withdrawal'::text,
				w.withdrawal_id::text,
				COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), w.user_id::text),
				w.status || ' · ' || w.amount::text || ' บาท',
				'/user-withdrawals',
				5,
				w.created_at
			FROM withdrawals w
			JOIN users u ON u.user_id = w.user_id
			WHERE w.status IN ('pending_review', 'processing')
			  AND w.created_at < NOW() - INTERVAL '1 hour'
		) x
		ORDER BY priority ASC, occurred_at ASC
		LIMIT ?
	`, limit).Scan(ctx, &rows)
	return rows, err
}
