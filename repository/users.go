package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rnikrozoft/pramool-backoffice-core/internal/nationalid"
	"github.com/uptrace/bun"
)

type userListRow struct {
	UserID      string     `bun:"user_id"`
	Tel         string     `bun:"tel"`
	FirstName   string     `bun:"first_name"`
	LastName    string     `bun:"last_name"`
	Email       string     `bun:"email"`
	Credit      int64      `bun:"credit"`
	CreatedAt   time.Time  `bun:"created_at"`
	SuspendedAt *time.Time `bun:"suspended_at"`
}

type UserDetailRow struct {
	UserID              string     `bun:"user_id"`
	NationalIDEnc       *string    `bun:"national_id_enc"`
	Tel                 string     `bun:"tel"`
	FirstName           string     `bun:"first_name"`
	LastName            string     `bun:"last_name"`
	Email               string     `bun:"email"`
	Facebook            string     `bun:"facebook"`
	Credit              int64      `bun:"credit"`
	AddressPrimary      string     `bun:"address_primary"`
	Address             string     `bun:"address"`
	Soi                 string     `bun:"soi"`
	Road                string     `bun:"road"`
	SubDistrict         string     `bun:"sub_district"`
	District            string     `bun:"district"`
	Province            string     `bun:"province"`
	ZipCode             string     `bun:"zip_code"`
	BankID              *int64     `bun:"bank_id"`
	BankCode            *string    `bun:"bank_code"`
	BankNameTH          *string    `bun:"bank_name_th"`
	BankAccountName     *string    `bun:"bank_account_name"`
	BankAccountNumber   *string    `bun:"bank_account_number"`
	OmiseRecipientID    *string    `bun:"omise_recipient_id"`
	ReputationPoints    int64      `bun:"reputation_points"`
	SellerReviewCount   int        `bun:"seller_review_count"`
	SellerNoShipCount   int        `bun:"seller_no_ship_count"`
	SuspendedAt         *time.Time `bun:"suspended_at"`
	SuspendedReason     *string    `bun:"suspended_reason"`
	SuspendedByAdminID  *int       `bun:"suspended_by_admin_id"`
	CreatedAt           time.Time  `bun:"created_at"`
	UpdatedAt           time.Time  `bun:"updated_at"`
	ActiveSellerAuctions int64     `bun:"active_seller_auctions"`
	ActiveBidAuctions    int64     `bun:"active_bid_auctions"`
	TotalAuctionsListed  int64     `bun:"total_auctions_listed"`
	PendingSellerShip    int64     `bun:"pending_seller_ship"`
	PendingBuyerConfirm  int64     `bun:"pending_buyer_confirm"`
	RestrictedUntil         *time.Time `bun:"restricted_until"`
	RestrictedReason        *string    `bun:"restricted_reason"`
	PostingRestrictedUntil  *time.Time `bun:"posting_restricted_until"`
	PostingRestrictedReason *string    `bun:"posting_restricted_reason"`
	DeletedAt               *time.Time `bun:"deleted_at"`
	AnonymizedAt            *time.Time `bun:"anonymized_at"`
}

func (r *Repository) ListUsers(ctx context.Context, q string, limit, offset int, sort ListSort, creditDebtOnly bool) ([]userListRow, int64, error) {
	sel := r.db.NewSelect().TableExpr("users AS u")
	if creditDebtOnly {
		sel = sel.Where("u.credit < 0")
	}
	if t := strings.TrimSpace(q); t != "" {
		pattern := "%" + t + "%"
		sel = sel.Where(`(
			u.user_id::text ILIKE ? OR u.tel ILIKE ? OR u.first_name ILIKE ? OR u.last_name ILIKE ? OR u.email ILIKE ?
			OR u.national_id_hash = ?
		)`, pattern, pattern, pattern, pattern, pattern, nationalSearchHash(q))
	}
	total, err := sel.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []userListRow
	err = sel.
		Column("u.user_id", "u.tel", "u.first_name", "u.last_name", "u.email", "u.credit", "u.created_at", "u.suspended_at").
		OrderExpr(sort.SQL()).
		Limit(limit).
		Offset(offset).
		Scan(ctx, &rows)
	return rows, int64(total), err
}

func nationalSearchHash(q string) string {
	q = strings.TrimSpace(q)
	if len(q) != 13 {
		return ""
	}
	return nationalid.Hash(q)
}

func (r *Repository) GetUserDetail(ctx context.Context, userID string) (*UserDetailRow, error) {
	row := new(UserDetailRow)
	err := r.db.NewRaw(`
SELECT
  u.user_id, u.national_id_enc, u.tel, u.first_name, u.last_name, u.email, u.facebook, u.credit,
  u.address_primary, u.address, u.soi, u.road, u.sub_district, u.district, u.province, u.zip_code,
  u.bank_id, b.bank_code, b.bank_name_th,
  u.bank_account_name, u.bank_account_number, u.omise_recipient_id,
  COALESCE(u.reputation_points, 0) AS reputation_points, u.seller_review_count, COALESCE(u.seller_no_ship_count, 0) AS seller_no_ship_count,
  u.restricted_until, u.restricted_reason, u.posting_restricted_until, u.posting_restricted_reason,
  u.suspended_at, u.suspended_reason, u.suspended_by_admin_id,
  u.deleted_at, u.anonymized_at,
  u.created_at, u.updated_at,
  (SELECT COUNT(*)::bigint FROM auctions a WHERE a.seller_id = u.user_id AND a.status = 'active' AND a.end_at > NOW()) AS active_seller_auctions,
  (SELECT COUNT(DISTINCT abp.auction_id)::bigint FROM auction_bid_participants abp
     JOIN auctions a ON a.auction_id = abp.auction_id
     WHERE abp.bidder_user_id = u.user_id AND a.status = 'active' AND a.end_at > NOW()) AS active_bid_auctions,
  (SELECT COUNT(*)::bigint FROM auctions a WHERE a.seller_id = u.user_id) AS total_auctions_listed,
  (SELECT COUNT(*)::bigint FROM auctions a
     WHERE a.seller_id = u.user_id AND a.status = 'closed' AND a.seller_payout_at IS NULL
       AND a.winner_id IS NOT NULL AND a.seller_shipped_at IS NULL
       AND a.buyer_escrow_refunded_at IS NULL) AS pending_seller_ship,
  (SELECT COUNT(*)::bigint FROM auctions a
     WHERE a.seller_id = u.user_id AND a.status = 'closed' AND a.seller_payout_at IS NULL
       AND a.winner_id IS NOT NULL AND a.seller_shipped_at IS NOT NULL) AS pending_buyer_confirm
FROM users u
LEFT JOIN banks b ON b.bank_id = u.bank_id
WHERE u.user_id = ?
`, userID).Scan(ctx, row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return row, nil
}

func (r *Repository) UnsuspendUser(ctx context.Context, userID string, adminID int) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().TableExpr("users").
			Set("suspended_at = NULL").
			Set("suspended_reason = NULL").
			Set("suspended_by_admin_id = NULL").
			Set("updated_at = NOW()").
			Where("user_id = ?", userID).
			Where("suspended_at IS NOT NULL").
			Exec(ctx)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			var exists bool
			_ = tx.NewRaw(`SELECT EXISTS(SELECT 1 FROM users WHERE user_id = ?)`, userID).Scan(ctx, &exists)
			if !exists {
				return ErrNotFound
			}
			return errors.New("user is not suspended")
		}
		meta, _ := json.Marshal(map[string]any{"user_id": userID})
		summary := fmt.Sprintf("ปลดระงับบัญชี %s", userID)
		return insertModerationActionTx(ctx, tx, adminID, ModActionUserUnsuspend, "user", userID, summary, "", meta)
	})
}

type UserRegistrationMonthRow struct {
	Month string `bun:"month"`
	Count int64  `bun:"count"`
}

func (r *Repository) CountUsersByRegistrationMonth(ctx context.Context, start, end time.Time) ([]UserRegistrationMonthRow, error) {
	var rows []UserRegistrationMonthRow
	err := r.db.NewRaw(`
		SELECT
			to_char(date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok'), 'YYYY-MM') AS month,
			COUNT(*)::bigint AS count
		FROM users
		WHERE created_at >= ?
		  AND created_at < ?
		GROUP BY 1
		ORDER BY 1 ASC
	`, start, end).Scan(ctx, &rows)
	return rows, err
}

func (r *Repository) IsUserSuspended(ctx context.Context, subject string) (bool, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return false, nil
	}
	var suspended bool
	err := r.db.NewRaw(`
		SELECT (suspended_at IS NOT NULL)
		FROM users
		WHERE user_id = ? OR tel = ?
		LIMIT 1
	`, subject, subject).Scan(ctx, &suspended)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return suspended, err
}
