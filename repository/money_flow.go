package repository

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type MoneyFlowRow struct {
	EntryType    string    `bun:"entry_type"`
	UserID       *string   `bun:"user_id"`
	UserName     *string   `bun:"user_name"`
	CreatedAt    time.Time `bun:"created_at"`
	ChargeID     *string   `bun:"charge_id"`
	TopupAmount  *int64    `bun:"topup_amount"`
	TopupPaid    *int64    `bun:"topup_paid"`
	TopupFee     *int64    `bun:"topup_fee"`
	Status       *string   `bun:"status"`
	Paid         *bool     `bun:"paid"`
	Credited     *bool     `bun:"credited"`
	BidTxID      *int64    `bun:"bid_tx_id"`
	WithdrawalID *int64    `bun:"withdrawal_id"`
	AuctionID    *string   `bun:"auction_id"`
	AuctionTitle *string   `bun:"auction_title"`
	LedgerAmount *int64    `bun:"ledger_amount"`
	BidAmount    *int64    `bun:"bid_amount"`
	Note         *string   `bun:"note"`
}

type MoneyFlowSummary struct {
	TotalUserCreditBaht        int64 `bun:"total_user_credit"`
	TotalTopupCreditedBaht     int64 `bun:"total_topup"`
	TotalWithdrawCompletedBaht int64 `bun:"total_withdraw"`
	EscrowHeldBaht             int64 `bun:"escrow_held"`
	PlatformRevenueBaht        int64 `bun:"platform_revenue"`
	PlatformWithdrawnBaht      int64 `bun:"platform_withdrawn"`
}

func moneyFlowPattern(q string) string {
	q = strings.TrimSpace(q)
	if q == "" {
		return ""
	}
	return "%" + q + "%"
}

func appendSearch(base string, args []interface{}, alias string, cols []string, pattern string) (string, []interface{}) {
	if pattern == "" {
		return base, args
	}
	parts := make([]string, len(cols))
	for i, col := range cols {
		parts[i] = fmt.Sprintf("COALESCE(%s.%s, '') ILIKE ?", alias, col)
		args = append(args, pattern)
	}
	return base + " AND (" + strings.Join(parts, " OR ") + ")", args
}

func appendUserFilter(base string, args []interface{}, alias, column, userID string) (string, []interface{}) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return base, args
	}
	return base + fmt.Sprintf(" AND %s.%s = ?", alias, column), append(args, userID)
}

func (r *Repository) moneyFlowUnion(filter, pattern, userID string) (string, []interface{}) {
	var parts []string
	var args []interface{}
	userID = strings.TrimSpace(userID)
	userScoped := userID != ""

	addTopup := filter == "all" || filter == "topup"
	addAuction := filter == "all" || filter == "auction"
	addWithdraw := filter == "all" || filter == "withdraw"
	addPlatform := filter == "all" || filter == "platform"

	if addTopup {
		q := `
SELECT 'topup'::text AS entry_type, t.user_id::text AS user_id,
  TRIM(CONCAT(u.first_name, ' ', u.last_name)) AS user_name,
  t.created_at, t.charge_id,
  t.credit_amount AS topup_amount, t.amount AS topup_paid, t.fee_amount AS topup_fee,
  t.status, t.paid, t.credited,
  NULL::bigint AS bid_tx_id, NULL::bigint AS withdrawal_id,
  NULL::text AS auction_id, NULL::text AS auction_title,
  NULL::bigint AS ledger_amount, NULL::bigint AS bid_amount, NULL::text AS note
FROM transactions t
LEFT JOIN users u ON u.user_id = t.user_id
WHERE 1=1`
		q, args = appendSearch(q, args, "t", []string{"user_id::text", "charge_id"}, pattern)
		q, args = appendUserFilter(q, args, "t", "user_id", userID)
		parts = append(parts, q)
	}

	if addAuction {
		q := `
SELECT bt.tx_type::text AS entry_type, bt.user_id::text AS user_id,
  TRIM(CONCAT(u.first_name, ' ', u.last_name)) AS user_name,
  bt.created_at, NULL::text AS charge_id,
  NULL::bigint AS topup_amount, NULL::bigint AS topup_paid, NULL::bigint AS topup_fee,
  NULL::text AS status, NULL::bool AS paid, NULL::bool AS credited,
  bt.bid_tx_id, NULL::bigint AS withdrawal_id,
  bt.auction_id::text AS auction_id, COALESCE(a.title, '') AS auction_title,
  bt.amount AS ledger_amount, bt.bid_amount, bt.note
FROM bid_transactions bt
LEFT JOIN users u ON u.user_id = bt.user_id
LEFT JOIN auctions a ON a.auction_id = bt.auction_id
WHERE 1=1`
		q, args = appendSearch(q, args, "bt", []string{"user_id::text", "auction_id"}, pattern)
		q, args = appendUserFilter(q, args, "bt", "user_id", userID)
		parts = append(parts, q)
	}

	if addWithdraw {
		q := `
SELECT 'withdraw'::text AS entry_type, w.user_id::text AS user_id,
  TRIM(CONCAT(u.first_name, ' ', u.last_name)) AS user_name,
  w.created_at, NULL::text AS charge_id,
  NULL::bigint AS topup_amount, NULL::bigint AS topup_paid, NULL::bigint AS topup_fee,
  w.status, NULL::bool AS paid, NULL::bool AS credited,
  NULL::bigint AS bid_tx_id, w.withdrawal_id,
  NULL::text AS auction_id, NULL::text AS auction_title,
  -w.amount AS ledger_amount, NULL::bigint AS bid_amount,
  CONCAT(
    'ถอนเครดิต ', w.amount::text, ' บาท · ค่าธรรมเนียม ', w.fee_amount::text,
    ' บาท · รับเข้าบัญชีประมาณ ', w.transfer_amount::text, ' บาท'
  ) AS note
FROM withdrawals w
LEFT JOIN users u ON u.user_id = w.user_id
WHERE 1=1`
		q, args = appendSearch(q, args, "w", []string{"user_id::text"}, pattern)
		q, args = appendUserFilter(q, args, "w", "user_id", userID)
		parts = append(parts, q)
	}

	if addPlatform {
		q := `
SELECT 'platform_fee'::text AS entry_type, psf.seller_id::text AS user_id,
  TRIM(CONCAT(u.first_name, ' ', u.last_name)) AS user_name,
  psf.created_at, NULL::text AS charge_id,
  NULL::bigint AS topup_amount, NULL::bigint AS topup_paid, NULL::bigint AS topup_fee,
  NULL::text AS status, NULL::bool AS paid, NULL::bool AS credited,
  psf.platform_sale_fee_id AS bid_tx_id, NULL::bigint AS withdrawal_id,
  psf.auction_id::text AS auction_id, COALESCE(a.title, '') AS auction_title,
  psf.platform_fee_amount AS ledger_amount, psf.winner_escrow_amount AS bid_amount,
  CONCAT('ค่าธรรมเนียมแพลตฟอร์มจากประมูล · ผู้ขายได้ ', psf.seller_share_amount::text, ' บาท') AS note
FROM platform_sale_fees psf
LEFT JOIN users u ON u.user_id = psf.seller_id
LEFT JOIN auctions a ON a.auction_id = psf.auction_id
WHERE 1=1`
		q, args = appendSearch(q, args, "psf", []string{"seller_id::text", "auction_id"}, pattern)
		q, args = appendUserFilter(q, args, "psf", "seller_id", userID)
		parts = append(parts, q)

		if !userScoped {
			q2 := `
SELECT 'platform_withdraw'::text AS entry_type, NULL::text AS user_id,
  COALESCE(au.display_name, au.email, '') AS user_name,
  pw.created_at, NULL::text AS charge_id,
  NULL::bigint AS topup_amount, NULL::bigint AS topup_paid, NULL::bigint AS topup_fee,
  pw.status, NULL::bool AS paid, NULL::bool AS credited,
  NULL::bigint AS bid_tx_id, pw.withdrawal_id,
  NULL::text AS auction_id, NULL::text AS auction_title,
  -pw.amount_baht AS ledger_amount, NULL::bigint AS bid_amount,
  CONCAT('ถอนรายได้แพลตฟอร์ม · Omise ', COALESCE(pw.omise_transfer_id, '')) AS note
FROM platform_withdrawals pw
LEFT JOIN admin_users au ON au.admin_id = pw.admin_id
WHERE 1=1`
			if pattern != "" {
				q2 += ` AND (COALESCE(pw.omise_transfer_id, '') ILIKE ? OR COALESCE(au.email, '') ILIKE ? OR COALESCE(au.display_name, '') ILIKE ?)`
				args = append(args, pattern, pattern, pattern)
			}
			parts = append(parts, q2)
		}
	}

	return strings.Join(parts, " UNION ALL "), args
}

func normalizeMoneyFlowFilter(filter string) string {
	switch strings.ToLower(strings.TrimSpace(filter)) {
	case "topup", "auction", "withdraw", "platform":
		return strings.ToLower(strings.TrimSpace(filter))
	default:
		return "all"
	}
}

func (r *Repository) CountMoneyFlow(ctx context.Context, q, filter, userID string) (int64, error) {
	filter = normalizeMoneyFlowFilter(filter)
	union, args := r.moneyFlowUnion(filter, moneyFlowPattern(q), userID)
	if union == "" {
		return 0, nil
	}
	query := fmt.Sprintf(`SELECT COUNT(*)::bigint FROM (%s) sub`, union)
	var n int64
	err := r.db.NewRaw(query, args...).Scan(ctx, &n)
	return n, err
}

func (r *Repository) ListMoneyFlow(ctx context.Context, q, filter, userID string, limit, offset int, sort ListSort) ([]MoneyFlowRow, error) {
	filter = normalizeMoneyFlowFilter(filter)
	union, args := r.moneyFlowUnion(filter, moneyFlowPattern(q), userID)
	if union == "" {
		return nil, nil
	}
	query := fmt.Sprintf(`
SELECT * FROM (%s) sub
ORDER BY %s
LIMIT ? OFFSET ?
`, union, sort.SQL())
	args = append(args, limit, offset)
	var rows []MoneyFlowRow
	err := r.db.NewRaw(query, args...).Scan(ctx, &rows)
	return rows, err
}

func (r *Repository) MoneyFlowSummary(ctx context.Context) (*MoneyFlowSummary, error) {
	summary := new(MoneyFlowSummary)
	err := r.db.NewRaw(`
SELECT
  (SELECT COALESCE(SUM(credit), 0)::bigint FROM users) AS total_user_credit,
  (SELECT COALESCE(SUM(credit_amount), 0)::bigint FROM transactions WHERE credited = true) AS total_topup,
  (SELECT COALESCE(SUM(amount), 0)::bigint FROM withdrawals WHERE status IN ('completed', 'paid')) AS total_withdraw,
  (SELECT COALESCE(SUM(held_amount), 0)::bigint FROM auction_bid_holds WHERE hold_status IN ('held', 'escrow')) AS escrow_held,
  (SELECT COALESCE(SUM(platform_fee_amount), 0)::bigint FROM platform_sale_fees) AS platform_revenue,
  (SELECT COALESCE(SUM(amount_baht), 0)::bigint FROM platform_withdrawals WHERE status IN ('completed', 'pending')) AS platform_withdrawn
`).Scan(ctx, summary)
	return summary, err
}

type MoneyFlowMonthAggRow struct {
	Month  string `bun:"month"`
	Amount int64  `bun:"amount"`
	Count  int64  `bun:"count"`
}

func (r *Repository) aggMoneyFlowByMonth(ctx context.Context, start, end time.Time, query string) ([]MoneyFlowMonthAggRow, error) {
	var rows []MoneyFlowMonthAggRow
	err := r.db.NewRaw(query, start, end).Scan(ctx, &rows)
	return rows, err
}

func (r *Repository) TopupByMonth(ctx context.Context, start, end time.Time) ([]MoneyFlowMonthAggRow, error) {
	return r.aggMoneyFlowByMonth(ctx, start, end, `
SELECT
  to_char(date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok'), 'YYYY-MM') AS month,
  COALESCE(SUM(credit_amount), 0)::bigint AS amount,
  COUNT(*)::bigint AS count
FROM transactions
WHERE credited = true AND created_at >= ? AND created_at < ?
GROUP BY 1
ORDER BY 1
`)
}

func (r *Repository) TopupFeeByMonth(ctx context.Context, start, end time.Time) ([]MoneyFlowMonthAggRow, error) {
	return r.aggMoneyFlowByMonth(ctx, start, end, `
SELECT
  to_char(date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok'), 'YYYY-MM') AS month,
  COALESCE(SUM(fee_amount), 0)::bigint AS amount,
  0::bigint AS count
FROM transactions
WHERE credited = true AND created_at >= ? AND created_at < ?
GROUP BY 1
ORDER BY 1
`)
}

func (r *Repository) WithdrawByMonth(ctx context.Context, start, end time.Time) ([]MoneyFlowMonthAggRow, error) {
	return r.aggMoneyFlowByMonth(ctx, start, end, `
SELECT
  to_char(date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok'), 'YYYY-MM') AS month,
  COALESCE(SUM(amount), 0)::bigint AS amount,
  COUNT(*)::bigint AS count
FROM withdrawals
WHERE status IN ('completed', 'paid') AND created_at >= ? AND created_at < ?
GROUP BY 1
ORDER BY 1
`)
}

func (r *Repository) PlatformFeeByMonth(ctx context.Context, start, end time.Time) ([]MoneyFlowMonthAggRow, error) {
	return r.aggMoneyFlowByMonth(ctx, start, end, `
SELECT
  to_char(date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok'), 'YYYY-MM') AS month,
  COALESCE(SUM(platform_fee_amount), 0)::bigint AS amount,
  COUNT(*)::bigint AS count
FROM platform_sale_fees
WHERE created_at >= ? AND created_at < ?
GROUP BY 1
ORDER BY 1
`)
}

func (r *Repository) PlatformWithdrawByMonth(ctx context.Context, start, end time.Time) ([]MoneyFlowMonthAggRow, error) {
	return r.aggMoneyFlowByMonth(ctx, start, end, `
SELECT
  to_char(date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok'), 'YYYY-MM') AS month,
  COALESCE(SUM(amount_baht), 0)::bigint AS amount,
  COUNT(*)::bigint AS count
FROM platform_withdrawals
WHERE status IN ('completed', 'pending') AND created_at >= ? AND created_at < ?
GROUP BY 1
ORDER BY 1
`)
}

func (r *Repository) SellerPayoutByMonth(ctx context.Context, start, end time.Time) ([]MoneyFlowMonthAggRow, error) {
	return r.aggMoneyFlowByMonth(ctx, start, end, `
SELECT
  to_char(date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok'), 'YYYY-MM') AS month,
  COALESCE(SUM(amount), 0)::bigint AS amount,
  COUNT(*)::bigint AS count
FROM bid_transactions
WHERE tx_type = 'seller_sale_share' AND created_at >= ? AND created_at < ?
GROUP BY 1
ORDER BY 1
`)
}

func (r *Repository) AuctionTxByMonth(ctx context.Context, start, end time.Time) ([]MoneyFlowMonthAggRow, error) {
	return r.aggMoneyFlowByMonth(ctx, start, end, `
SELECT
  to_char(date_trunc('month', created_at AT TIME ZONE 'Asia/Bangkok'), 'YYYY-MM') AS month,
  0::bigint AS amount,
  COUNT(*)::bigint AS count
FROM bid_transactions
WHERE created_at >= ? AND created_at < ?
GROUP BY 1
ORDER BY 1
`)
}

type MoneyFlowMonthlyReportData struct {
	Topup            []MoneyFlowMonthAggRow
	TopupFee         []MoneyFlowMonthAggRow
	Withdraw         []MoneyFlowMonthAggRow
	PlatformFee      []MoneyFlowMonthAggRow
	PlatformWithdraw []MoneyFlowMonthAggRow
	SellerPayout     []MoneyFlowMonthAggRow
	AuctionTx        []MoneyFlowMonthAggRow
}

func (r *Repository) MoneyFlowMonthlyReportData(ctx context.Context, start, end time.Time) (*MoneyFlowMonthlyReportData, error) {
	topup, err := r.TopupByMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}
	topupFee, err := r.TopupFeeByMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}
	withdraw, err := r.WithdrawByMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}
	platformFee, err := r.PlatformFeeByMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}
	platformWithdraw, err := r.PlatformWithdrawByMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}
	sellerPayout, err := r.SellerPayoutByMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}
	auctionTx, err := r.AuctionTxByMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}
	return &MoneyFlowMonthlyReportData{
		Topup:            topup,
		TopupFee:         topupFee,
		Withdraw:         withdraw,
		PlatformFee:      platformFee,
		PlatformWithdraw: platformWithdraw,
		SellerPayout:     sellerPayout,
		AuctionTx:        auctionTx,
	}, nil
}
