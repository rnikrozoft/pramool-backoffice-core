package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type AuctionDetailRow struct {
	AuctionID              string     `bun:"auction_id"`
	Title                  string     `bun:"title"`
	Description            string     `bun:"description"`
	Category               string     `bun:"category"`
	SellerID               string     `bun:"seller_id"`
	SellerName             string     `bun:"seller_name"`
	WinnerID               string     `bun:"winner_id"`
	WinnerName             string     `bun:"winner_name"`
	Status                 string     `bun:"status"`
	CurrentBid             int64      `bun:"current_bid"`
	StartPrice             int64      `bun:"start_price"`
	TotalBids              int64      `bun:"total_bids"`
	EndAt                  time.Time  `bun:"end_at"`
	SettledAt              *time.Time `bun:"settled_at"`
	SellerShippedAt        *time.Time `bun:"seller_shipped_at"`
	BuyerReceivedAt        *time.Time `bun:"buyer_received_at"`
	SellerPayoutAt         *time.Time `bun:"seller_payout_at"`
	BuyerEscrowRefundedAt  *time.Time `bun:"buyer_escrow_refunded_at"`
	ShipmentStatus         string     `bun:"shipment_status"`
	CarrierName            string     `bun:"carrier_name"`
	TrackingNumber         string     `bun:"tracking_number"`
	AdminShipDeadlineAt    *time.Time `bun:"admin_ship_deadline_at"`
	AdminConfirmDeadlineAt *time.Time `bun:"admin_confirm_deadline_at"`
	CreatedAt              time.Time  `bun:"created_at"`
	UpdatedAt              time.Time  `bun:"updated_at"`
}

type AuctionBidHistoryRow struct {
	BidderID   string    `bun:"bidder_user_id"`
	BidderName string    `bun:"bidder_name"`
	Amount     int64     `bun:"amount"`
	CreatedAt  time.Time `bun:"created_at"`
}

type AuctionReportBriefRow struct {
	ReportID  int64     `bun:"report_id"`
	Reason    string    `bun:"reason"`
	Status    string    `bun:"status"`
	CreatedAt time.Time `bun:"created_at"`
}

type AuctionModerationBriefRow struct {
	ActionID   int64     `bun:"action_id"`
	ActionType string    `bun:"action_type"`
	Summary    string    `bun:"summary"`
	AdminName  string    `bun:"admin_name"`
	CreatedAt  time.Time `bun:"created_at"`
}

func (r *Repository) GetAuctionDetail(ctx context.Context, auctionID string) (*AuctionDetailRow, error) {
	row := new(AuctionDetailRow)
	err := r.db.NewRaw(`
		SELECT a.auction_id, a.title,
			COALESCE(a.description, '') AS description,
			COALESCE(a.category, '') AS category,
			a.seller_id,
			COALESCE(NULLIF(TRIM(su.first_name || ' ' || su.last_name), ''), a.seller_id::text) AS seller_name,
			COALESCE(a.winner_id::text, '') AS winner_id,
			COALESCE(NULLIF(TRIM(wu.first_name || ' ' || wu.last_name), ''), COALESCE(a.winner_id::text, '')) AS winner_name,
			a.status, a.current_bid, a.start_price, COALESCE(a.total_bids, 0) AS total_bids,
			a.end_at, a.settled_at, a.seller_shipped_at, a.buyer_received_at, a.seller_payout_at,
			a.buyer_escrow_refunded_at,
			COALESCE(a.shipment_status, 'pending') AS shipment_status,
			COALESCE(a.carrier_name, '') AS carrier_name,
			COALESCE(a.tracking_number, '') AS tracking_number,
			a.admin_ship_deadline_at, a.admin_confirm_deadline_at,
			a.created_at, a.updated_at
		FROM auctions a
		LEFT JOIN users su ON su.user_id = a.seller_id
		LEFT JOIN users wu ON wu.user_id = a.winner_id
		WHERE a.auction_id = ?
	`, auctionID).Scan(ctx, row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return row, nil
}

func (r *Repository) ListAuctionBidHistory(ctx context.Context, auctionID string, limit int) ([]AuctionBidHistoryRow, error) {
	if limit < 1 {
		limit = 50
	}
	var rows []AuctionBidHistoryRow
	err := r.db.NewRaw(`
		SELECT ab.bidder_user_id,
			COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), ab.bidder_user_id::text) AS bidder_name,
			ab.amount, ab.created_at
		FROM auction_bids ab
		LEFT JOIN users u ON u.user_id = ab.bidder_user_id
		WHERE ab.auction_id = ?
		ORDER BY ab.created_at DESC
		LIMIT ?
	`, auctionID, limit).Scan(ctx, &rows)
	return rows, err
}

func (r *Repository) ListAuctionReportsBrief(ctx context.Context, auctionID string) ([]AuctionReportBriefRow, error) {
	var rows []AuctionReportBriefRow
	err := r.db.NewSelect().
		TableExpr("auction_reports").
		Column("report_id", "reason", "status", "created_at").
		Where("auction_id = ?", auctionID).
		OrderExpr("created_at DESC").
		Scan(ctx, &rows)
	return rows, err
}

func (r *Repository) ListAuctionModerationBrief(ctx context.Context, auctionID string) ([]AuctionModerationBriefRow, error) {
	var rows []AuctionModerationBriefRow
	err := r.db.NewRaw(`
		SELECT m.action_id, m.action_type, m.summary, COALESCE(au.display_name, '') AS admin_name, m.created_at
		FROM admin_moderation_actions m
		LEFT JOIN admin_users au ON au.admin_id = m.admin_id
		WHERE m.target_type = 'auction' AND m.target_id = ?
		ORDER BY m.created_at DESC
		LIMIT 20
	`, auctionID).Scan(ctx, &rows)
	return rows, err
}
