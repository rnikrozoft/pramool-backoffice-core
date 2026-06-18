package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/uptrace/bun"
)

type BusinessAnalyticsMonthRow struct {
	Month              string `bun:"month"`
	GMVBaht            int64  `bun:"gmv_baht"`
	ClosedAuctions     int64  `bun:"closed_auctions"`
	OpenedAuctions     int64  `bun:"opened_auctions"`
	ReportsCount       int64  `bun:"reports_count"`
	NoShipRefunds      int64  `bun:"no_ship_refunds"`
}

type CategoryAnalyticsRow struct {
	CategoryName   string `bun:"category_name"`
	AuctionCount   int64  `bun:"auction_count"`
	ClosedCount    int64  `bun:"closed_count"`
	GMVBaht        int64  `bun:"gmv_baht"`
	ReportCount    int64  `bun:"report_count"`
}

func (r *Repository) BusinessAnalyticsByMonth(ctx context.Context, start, end time.Time) ([]BusinessAnalyticsMonthRow, error) {
	var rows []BusinessAnalyticsMonthRow
	err := r.db.NewRaw(`
		SELECT
			to_char(m.month, 'YYYY-MM') AS month,
			COALESCE(g.gmv, 0) AS gmv_baht,
			COALESCE(c.closed_count, 0) AS closed_auctions,
			COALESCE(o.opened_count, 0) AS opened_auctions,
			COALESCE(rep.report_count, 0) AS reports_count,
			COALESCE(ns.no_ship_refunds, 0) AS no_ship_refunds
		FROM generate_series(?::date, (?::date - INTERVAL '1 day')::date, '1 month') AS m(month)
		LEFT JOIN (
			SELECT date_trunc('month', a.seller_payout_at AT TIME ZONE 'Asia/Bangkok') AS month,
				SUM(psf.winner_escrow_amount)::bigint AS gmv
			FROM platform_sale_fees psf
			JOIN auctions a ON a.auction_id = psf.auction_id
			WHERE a.seller_payout_at >= ? AND a.seller_payout_at < ?
			GROUP BY 1
		) g ON g.month = m.month
		LEFT JOIN (
			SELECT date_trunc('month', settled_at AT TIME ZONE 'Asia/Bangkok') AS month,
				COUNT(*)::bigint AS closed_count
			FROM auctions WHERE settled_at >= ? AND settled_at < ? AND winner_id IS NOT NULL
			GROUP BY 1
		) c ON c.month = m.month
		LEFT JOIN (
			SELECT date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok') AS month,
				COUNT(*)::bigint AS opened_count
			FROM auctions WHERE created_at >= ? AND created_at < ?
			GROUP BY 1
		) o ON o.month = m.month
		LEFT JOIN (
			SELECT date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok') AS month,
				COUNT(*)::bigint AS report_count
			FROM auction_reports WHERE created_at >= ? AND created_at < ?
			GROUP BY 1
		) rep ON rep.month = m.month
		LEFT JOIN (
			SELECT date_trunc('month', buyer_escrow_refunded_at AT TIME ZONE 'Asia/Bangkok') AS month,
				COUNT(*)::bigint AS no_ship_refunds
			FROM auctions
			WHERE buyer_escrow_refunded_at >= ? AND buyer_escrow_refunded_at < ?
			  AND seller_shipped_at IS NULL
			GROUP BY 1
		) ns ON ns.month = m.month
		ORDER BY m.month ASC
	`, start, end, start, end, start, end, start, end, start, end, start, end).Scan(ctx, &rows)
	return rows, err
}

func (r *Repository) CategoryAnalytics(ctx context.Context, limit int) ([]CategoryAnalyticsRow, error) {
	if limit < 1 {
		limit = 20
	}
	var rows []CategoryAnalyticsRow
	err := r.db.NewRaw(`
		WITH cats AS (
			SELECT auction_id, COALESCE(NULLIF(TRIM(split_part(category, '|', 1)), ''), 'ไม่ระบุ') AS cat
			FROM auctions
		)
		SELECT
			c.cat AS category_name,
			COUNT(*)::bigint AS auction_count,
			COUNT(*) FILTER (WHERE a.seller_payout_at IS NOT NULL)::bigint AS closed_count,
			COALESCE(SUM(psf.winner_escrow_amount), 0)::bigint AS gmv_baht,
			(SELECT COUNT(*)::bigint FROM auction_reports ar
			 JOIN cats c2 ON c2.auction_id = ar.auction_id WHERE c2.cat = c.cat) AS report_count
		FROM cats c
		JOIN auctions a ON a.auction_id = c.auction_id
		LEFT JOIN platform_sale_fees psf ON psf.auction_id = a.auction_id
		GROUP BY c.cat
		ORDER BY auction_count DESC
		LIMIT ?
	`, limit).Scan(ctx, &rows)
	return rows, err
}

type PlatformSettingRow struct {
	SettingKey  string          `bun:"setting_key"`
	SettingValue json.RawMessage `bun:"setting_value"`
	UpdatedAt   time.Time       `bun:"updated_at"`
}

func (r *Repository) GetPlatformSettings(ctx context.Context) (map[string]json.RawMessage, error) {
	var rows []PlatformSettingRow
	err := r.db.NewSelect().TableExpr("platform_settings").
		Column("setting_key", "setting_value", "updated_at").
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := make(map[string]json.RawMessage, len(rows))
	for _, row := range rows {
		out[row.SettingKey] = row.SettingValue
	}
	return out, nil
}

func (r *Repository) UpsertPlatformSetting(ctx context.Context, key string, value json.RawMessage, adminID int) error {
	var adminVal interface{}
	if adminID > 0 {
		adminVal = adminID
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO platform_settings (setting_key, setting_value, updated_at, updated_by_admin_id)
		VALUES (?, ?::jsonb, NOW(), ?)
		ON CONFLICT (setting_key) DO UPDATE SET
			setting_value = EXCLUDED.setting_value,
			updated_at = NOW(),
			updated_by_admin_id = COALESCE(EXCLUDED.updated_by_admin_id, platform_settings.updated_by_admin_id)
	`, key, string(value), adminVal)
	return err
}

type AnnouncementRow struct {
	bun.BaseModel  `bun:"table:site_announcements"`
	AnnouncementID int64      `bun:"announcement_id,pk,autoincrement"`
	Title          string     `bun:"title"`
	Body           string     `bun:"body"`
	LinkURL        *string    `bun:"link_url"`
	Severity       string     `bun:"severity"`
	IsActive       bool       `bun:"is_active"`
	StartsAt       time.Time  `bun:"starts_at"`
	EndsAt         *time.Time `bun:"ends_at"`
	CreatedAt      time.Time  `bun:"created_at"`
	UpdatedAt      time.Time  `bun:"updated_at"`
	CreatedByAdminID int      `bun:"created_by_admin_id"`
}

func (r *Repository) ListAnnouncements(ctx context.Context, activeOnly bool) ([]AnnouncementRow, error) {
	sel := r.db.NewSelect().TableExpr("site_announcements").
		Column("announcement_id", "title", "body", "link_url", "severity", "is_active", "starts_at", "ends_at", "created_at", "updated_at").
		OrderExpr("starts_at DESC")
	if activeOnly {
		sel = sel.Where("is_active = TRUE AND starts_at <= NOW() AND (ends_at IS NULL OR ends_at > NOW())")
	}
	var rows []AnnouncementRow
	err := sel.Scan(ctx, &rows)
	return rows, err
}

func (r *Repository) CreateAnnouncement(ctx context.Context, row *AnnouncementRow, adminID int) error {
	row.CreatedByAdminID = adminID
	row.CreatedAt = time.Now()
	row.UpdatedAt = time.Now()
	_, err := r.db.NewInsert().Model(row).Returning("announcement_id").Exec(ctx)
	return err
}

func (r *Repository) UpdateAnnouncement(ctx context.Context, id int64, row *AnnouncementRow) error {
	res, err := r.db.NewUpdate().Model(row).
		Column("title", "body", "link_url", "severity", "is_active", "starts_at", "ends_at", "updated_at").
		Where("announcement_id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) DeleteAnnouncement(ctx context.Context, id int64) error {
	res, err := r.db.NewDelete().TableExpr("site_announcements").Where("announcement_id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
