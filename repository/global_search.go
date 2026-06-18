package repository

import (
	"context"
	"strings"
	"time"
)

type GlobalSearchHit struct {
	Kind      string `bun:"kind"`
	ID        string `bun:"id"`
	Title     string `bun:"title"`
	Subtitle  string `bun:"subtitle"`
	LinkPath  string `bun:"link_path"`
}

func (r *Repository) GlobalSearch(ctx context.Context, q string, limit int) ([]GlobalSearchHit, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, nil
	}
	if limit < 1 || limit > 30 {
		limit = 15
	}
	pattern := "%" + q + "%"
	var rows []GlobalSearchHit
	err := r.db.NewRaw(`
		SELECT kind, id, title, subtitle, link_path FROM (
			SELECT 'user'::text AS kind, u.user_id::text AS id,
				COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), u.user_id::text) AS title,
				COALESCE(u.tel, '') || ' · ' || COALESCE(u.email, '') AS subtitle,
				'/users/' || u.user_id::text AS link_path,
				u.created_at AS sort_at
			FROM users u
			WHERE u.user_id::text ILIKE ? OR u.tel ILIKE ? OR u.first_name ILIKE ? OR u.last_name ILIKE ? OR u.email ILIKE ?
			UNION ALL
			SELECT 'auction'::text, a.auction_id,
				a.title,
				a.status || ' · ' || a.current_bid::text || ' บาท',
				'/auctions/' || a.auction_id,
				a.created_at
			FROM auctions a
			WHERE a.auction_id ILIKE ? OR a.title ILIKE ? OR a.tracking_number ILIKE ?
			UNION ALL
			SELECT 'withdrawal'::text, w.withdrawal_id::text,
				w.user_id::text,
				w.status || ' · ' || w.amount::text || ' บาท',
				'/user-withdrawals?q=' || w.withdrawal_id::text,
				w.created_at
			FROM withdrawals w
			WHERE w.withdrawal_id::text ILIKE ? OR w.user_id::text ILIKE ? OR COALESCE(w.omise_transfer_id, '') ILIKE ?
		) hits
		ORDER BY sort_at DESC
		LIMIT ?
	`, pattern, pattern, pattern, pattern, pattern,
		pattern, pattern, pattern,
		pattern, pattern, pattern,
		limit).Scan(ctx, &rows)
	return rows, err
}

type SuspiciousBidRow struct {
	AuctionID    string    `bun:"auction_id"`
	AuctionTitle string    `bun:"auction_title"`
	SellerID     string    `bun:"seller_id"`
	BidderID     string    `bun:"bidder_id"`
	BidderName   string    `bun:"bidder_name"`
	BidCount     int64     `bun:"bid_count"`
	LastBidAt    time.Time `bun:"last_bid_at"`
	FlagReason   string    `bun:"flag_reason"`
}

func (r *Repository) ListSuspiciousBids(ctx context.Context, limit, offset int) ([]SuspiciousBidRow, int64, error) {
	if limit < 1 {
		limit = 20
	}
	var total int64
	_ = r.db.NewRaw(`
		SELECT COUNT(*)::bigint FROM (
			SELECT 1 FROM auction_bids ab
			JOIN auctions a ON a.auction_id = ab.auction_id
			WHERE ab.bidder_user_id = a.seller_id
			UNION ALL
			SELECT 1 FROM auction_bids ab
			GROUP BY ab.auction_id, ab.bidder_user_id
			HAVING COUNT(*) >= 15
		) x
	`).Scan(ctx, &total)

	var rows []SuspiciousBidRow
	err := r.db.NewRaw(`
		SELECT auction_id, auction_title, seller_id, bidder_id, bidder_name, bid_count, last_bid_at, flag_reason FROM (
			SELECT a.auction_id, a.title AS auction_title, a.seller_id,
				ab.bidder_user_id AS bidder_id,
				COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), ab.bidder_user_id::text) AS bidder_name,
				COUNT(*)::bigint AS bid_count,
				MAX(ab.created_at) AS last_bid_at,
				'ผู้ขายบิดประมูลตัวเอง'::text AS flag_reason
			FROM auction_bids ab
			JOIN auctions a ON a.auction_id = ab.auction_id
			LEFT JOIN users u ON u.user_id = ab.bidder_user_id
			WHERE ab.bidder_user_id = a.seller_id
			GROUP BY a.auction_id, a.title, a.seller_id, ab.bidder_user_id, u.first_name, u.last_name
			UNION ALL
			SELECT a.auction_id, a.title, a.seller_id,
				ab.bidder_user_id,
				COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), ab.bidder_user_id::text),
				COUNT(*)::bigint,
				MAX(ab.created_at),
				'บิดถี่ผิดปกติ (≥15 ครั้ง)'::text
			FROM auction_bids ab
			JOIN auctions a ON a.auction_id = ab.auction_id
			LEFT JOIN users u ON u.user_id = ab.bidder_user_id
			WHERE ab.bidder_user_id <> a.seller_id
			GROUP BY a.auction_id, a.title, a.seller_id, ab.bidder_user_id, u.first_name, u.last_name
			HAVING COUNT(*) >= 15
		) flags
		ORDER BY last_bid_at DESC
		LIMIT ? OFFSET ?
	`, limit, offset).Scan(ctx, &rows)
	return rows, total, err
}
