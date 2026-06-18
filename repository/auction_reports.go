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

const (
	ReportPenaltySellerPoints = -10
	ReportPenaltyBidderPoints = -5
	ReportRestrictionDuration = 30 * 24 * time.Hour
	ReportReporterRewardBaht  = int64(1)
	ReportRefundNote          = "คืนเงินจากการลบรายการที่รายงanฝ่าฝืน"
	ReportRestrictionReason   = "รายการประมูลฝ่าฝืนกฎ (รายงานผู้ใช้)"
	ReportReporterRewardNote  = "รางวัลการร้องเรียนรายการที่ฝ่าฝืนกฎ"
	AdminRemoveRefundNote     = "คืนเงินจากการลบรายการโดยแอดมิน"
	AdminRemoveRestrictionReason = "รายการประมูลฝ่าฝืนกฎ (แอดมิน)"
)

type violatingAuctionRemovalParams struct {
	RefundNote            string
	RestrictionReason     string
	ResolvePendingReports bool
}

var (
	ErrReportNotFound         = errors.New("report not found")
	ErrReportAlreadyResolved  = errors.New("report already resolved")
	ErrReportDuplicatePending = errors.New("pending report already exists")
)

type AuctionReportRow struct {
	ReportID         int64      `bun:"report_id"`
	AuctionID        string     `bun:"auction_id"`
	ReportCount      int64      `bun:"report_count"`
	AuctionTitle     string     `bun:"auction_title"`
	SellerID         string     `bun:"seller_id"`
	SellerFirst      string     `bun:"seller_first"`
	SellerLast       string     `bun:"seller_last"`
	ReporterNames    string     `bun:"reporter_names"`
	Reason           string     `bun:"reason"`
	Status           string     `bun:"status"`
	AdminID          *int       `bun:"admin_id"`
	AdminNote        *string    `bun:"admin_note"`
	CreatedAt        time.Time  `bun:"created_at"`
	ResolvedAt       *time.Time `bun:"resolved_at"`
	AuctionStatus    string     `bun:"auction_status"`
	AuctionTotalBids int64      `bun:"auction_total_bids"`
}

type AcceptReportResult struct {
	AuctionID                 string
	RemovedAuctionIDs         []string
	RefundedBidderCount       int
	RefundedBidderBaht        int64
	RefundedSellerListingBaht int64
	PenalizedBidderCount      int
	RewardedReporterCount     int
	RewardedReporterBaht      int64
}

func (r *Repository) ListAuctionReports(ctx context.Context, status, q string, limit, offset int, sort ListSort) ([]AuctionReportRow, int64, error) {
	status = strings.TrimSpace(status)
	if status == "" {
		status = "pending"
	}
	q = strings.TrimSpace(q)

	args := []any{status}
	searchSQL := ""
	if q != "" {
		pattern := "%" + q + "%"
		searchSQL = ` AND (
			r.auction_id ILIKE ? OR COALESCE(a.title, '') ILIKE ? OR r.reporter_user_id ILIKE ? OR
			COALESCE(a.seller_id, r.seller_id, '') ILIKE ? OR r.reason ILIKE ? OR
			COALESCE(su.first_name, '') ILIKE ? OR COALESCE(su.last_name, '') ILIKE ? OR
			ru.first_name ILIKE ? OR ru.last_name ILIKE ?
		)`
		for i := 0; i < 9; i++ {
			args = append(args, pattern)
		}
	}

	countQuery := `
		SELECT COUNT(DISTINCT r.auction_id)
		FROM auction_reports AS r
		LEFT JOIN auctions AS a ON a.auction_id = r.auction_id
		LEFT JOIN users AS su ON su.user_id = COALESCE(a.seller_id, r.seller_id)
		JOIN users AS ru ON ru.user_id = r.reporter_user_id
		WHERE r.status = ?` + searchSQL

	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderSQL := auctionReportGroupSortSQL(sort)
	listArgs := append(append([]any{}, args...), limit, offset)
	listQuery := `
		WITH filtered AS (
			SELECT
				r.report_id,
				r.auction_id,
				r.reason,
				r.status,
				r.admin_id,
				r.admin_note,
				r.created_at,
				r.resolved_at,
				COALESCE(a.title, '(ลบแล้ว)') AS auction_title,
				COALESCE(a.seller_id, r.seller_id) AS seller_id,
				COALESCE(a.status, 'deleted') AS auction_status,
				COALESCE(a.total_bids, 0) AS auction_total_bids,
				COALESCE(su.first_name, '') AS seller_first,
				COALESCE(su.last_name, '') AS seller_last,
				TRIM(COALESCE(ru.first_name, '') || ' ' || COALESCE(ru.last_name, '')) AS reporter_name
			FROM auction_reports AS r
			LEFT JOIN auctions AS a ON a.auction_id = r.auction_id
			LEFT JOIN users AS su ON su.user_id = COALESCE(a.seller_id, r.seller_id)
			JOIN users AS ru ON ru.user_id = r.reporter_user_id
			WHERE r.status = ?` + searchSQL + `
		)
		SELECT
			MAX(report_id) AS report_id,
			auction_id,
			COUNT(*)::bigint AS report_count,
			MAX(auction_title) AS auction_title,
			MAX(seller_id) AS seller_id,
			MAX(seller_first) AS seller_first,
			MAX(seller_last) AS seller_last,
			MAX(auction_status) AS auction_status,
			MAX(auction_total_bids) AS auction_total_bids,
			MAX(status) AS status,
			MAX(admin_id) AS admin_id,
			MAX(admin_note) AS admin_note,
			MAX(created_at) AS created_at,
			MAX(resolved_at) AS resolved_at,
			(ARRAY_AGG(reason ORDER BY created_at DESC))[1] AS reason,
			STRING_AGG(DISTINCT reporter_name, ', ') AS reporter_names
		FROM filtered
		GROUP BY auction_id
		ORDER BY ` + orderSQL + `
		LIMIT ? OFFSET ?`

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []AuctionReportRow
	for rows.Next() {
		var row AuctionReportRow
		if err := rows.Scan(
			&row.ReportID, &row.AuctionID, &row.ReportCount, &row.AuctionTitle, &row.SellerID,
			&row.SellerFirst, &row.SellerLast, &row.AuctionStatus, &row.AuctionTotalBids,
			&row.Status, &row.AdminID, &row.AdminNote, &row.CreatedAt, &row.ResolvedAt,
			&row.Reason, &row.ReporterNames,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, row)
	}
	return out, total, rows.Err()
}

func auctionReportGroupSortSQL(sort ListSort) string {
	col := sort.Column
	switch col {
	case "r.report_id", "report_id":
		col = "report_id"
	case "r.created_at", "created_at":
		col = "created_at"
	case "r.auction_id", "auction_id":
		col = "auction_id"
	case "a.title", "title", "auction_title":
		col = "auction_title"
	case "su.first_name", "seller", "seller_first":
		col = "seller_first"
	case "report_count":
		col = "report_count"
	case "r.status", "status":
		col = "status"
	default:
		col = "created_at"
	}
	if sort.Desc {
		return col + " DESC NULLS LAST"
	}
	return col + " ASC NULLS LAST"
}

func (r *Repository) AcceptAuctionReport(ctx context.Context, reportID int64, adminID int, adminNote string) (*AcceptReportResult, error) {
	result := &AcceptReportResult{}
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row, err := lockAuctionReportForUpdate(ctx, tx, reportID)
		if err != nil {
			return err
		}
		if row.Status != "pending" {
			return ErrReportAlreadyResolved
		}

		a, err := lockAuctionRowForReport(ctx, tx, row.AuctionID)
		if err != nil {
			return err
		}
		result.AuctionID = a.AuctionID

		return acceptReportedAuctionTx(ctx, tx, a, adminID, adminNote, violatingAuctionRemovalParams{
			RefundNote:            ReportRefundNote,
			RestrictionReason:     ReportRestrictionReason,
			ResolvePendingReports: true,
		}, result)
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *Repository) AdminRemoveActiveAuction(ctx context.Context, auctionID string, adminID int, adminNote string) (*AcceptReportResult, error) {
	auctionID = strings.TrimSpace(auctionID)
	result := &AcceptReportResult{}
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		a, err := lockActiveAuctionForAdminRemoval(ctx, tx, auctionID)
		if err != nil {
			return err
		}
		result.AuctionID = a.AuctionID
		return removeViolatingAuctionTx(ctx, tx, a, adminID, adminNote, violatingAuctionRemovalParams{
			RefundNote:            AdminRemoveRefundNote,
			RestrictionReason:     AdminRemoveRestrictionReason,
			ResolvePendingReports: true,
		}, result)
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// acceptReportedAuctionTx removes only the reported listing, refunds 100%, penalizes points,
// and restricts the seller from posting (not bidding/wallet) for 30 days.
func acceptReportedAuctionTx(
	ctx context.Context,
	tx bun.Tx,
	a activeSellerAuctionRow,
	adminID int,
	adminNote string,
	params violatingAuctionRemovalParams,
	result *AcceptReportResult,
) error {
	if err := ensureAuctionActiveForRemoval(ctx, tx, a.AuctionID); err != nil {
		return err
	}

	result.RemovedAuctionIDs = []string{a.AuctionID}

	var bidderIDs []string
	if a.TotalBids <= 0 {
		sellerRefund, err := closeActiveAuctionNoBids(ctx, tx, a)
		if err != nil {
			return err
		}
		result.RefundedSellerListingBaht += sellerRefund
	} else {
		n, baht, sellerRefund, err := closeActiveAuctionRefundAllBidders(ctx, tx, a, params.RefundNote)
		if err != nil {
			return err
		}
		result.RefundedBidderCount += n
		result.RefundedBidderBaht += baht
		result.RefundedSellerListingBaht += sellerRefund

		bidders, err := listAuctionBidderIDs(ctx, tx, a.AuctionID)
		if err != nil {
			return err
		}
		for _, bidderID := range bidders {
			if bidderID == a.SellerID {
				continue
			}
			if err := adjustReputationPointsTx(ctx, tx, bidderID, ReportPenaltyBidderPoints); err != nil {
				return err
			}
			bidderIDs = append(bidderIDs, bidderID)
			result.PenalizedBidderCount++
		}
	}

	if err := adjustReputationPointsTx(ctx, tx, a.SellerID, ReportPenaltySellerPoints); err != nil {
		return err
	}
	if err := applySellerPostingRestrictionTx(ctx, tx, a.SellerID, params.RestrictionReason); err != nil {
		return err
	}

	if params.ResolvePendingReports {
		reporters, err := listPendingReportReporterIDs(ctx, tx, a.AuctionID)
		if err != nil {
			return err
		}

		adminNote = strings.TrimSpace(adminNote)
		var adminNoteVal interface{}
		if adminNote != "" {
			adminNoteVal = adminNote
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE auction_reports
			SET status = 'accepted', admin_id = ?, admin_note = ?, resolved_at = NOW()
			WHERE status = 'pending' AND auction_id = ?
		`, adminID, adminNoteVal, a.AuctionID)
		if err != nil {
			return err
		}

		for _, reporterID := range reporters {
			if err := creditReportReporterRewardTx(ctx, tx, reporterID, a.AuctionID); err != nil {
				return err
			}
			result.RewardedReporterCount++
			result.RewardedReporterBaht += ReportReporterRewardBaht
		}
		if err := notifyReportAcceptedTx(ctx, tx, a.SellerID, a.AuctionID, bidderIDs, reporters, params.RestrictionReason); err != nil {
			return err
		}
	}

	meta, _ := json.Marshal(map[string]any{
		"auction_id":             a.AuctionID,
		"seller_id":              a.SellerID,
		"refunded_bidder_count":  result.RefundedBidderCount,
		"penalized_bidder_count": result.PenalizedBidderCount,
	})
	summary := fmt.Sprintf("รับร้องเรียน ลบรายการ %s ระงับการโพสต์ผู้ขาย 30 วัน", a.AuctionID)
	if err := insertModerationActionTx(ctx, tx, adminID, ModActionReportAccept, "auction", a.AuctionID, summary, adminNote, meta); err != nil {
		return err
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM auctions WHERE auction_id = ?`, a.AuctionID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func ensureAuctionActiveForRemoval(ctx context.Context, tx bun.Tx, auctionID string) error {
	var status string
	var endAt time.Time
	err := tx.QueryRowContext(ctx, `
		SELECT status, end_at FROM auctions WHERE auction_id = ?
	`, auctionID).Scan(&status, &endAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if status != "active" || !endAt.After(time.Now()) {
		return ErrAuctionNotActive
	}
	return nil
}

func removeViolatingAuctionTx(
	ctx context.Context,
	tx bun.Tx,
	trigger activeSellerAuctionRow,
	adminID int,
	adminNote string,
	params violatingAuctionRemovalParams,
	result *AcceptReportResult,
) error {
	auctions, err := listActiveSellerAuctionsForUpdate(ctx, tx, trigger.SellerID)
	if err != nil {
		return err
	}
	if len(auctions) == 0 {
		return ErrAuctionNotActive
	}

	auctionIDs := make([]string, 0, len(auctions))
	for _, a := range auctions {
		auctionIDs = append(auctionIDs, a.AuctionID)
	}
	result.RemovedAuctionIDs = auctionIDs

	bidderSeen := make(map[string]struct{})
	type reporterReward struct {
		userID    string
		auctionID string
	}
	var reporterRewards []reporterReward

	for _, a := range auctions {
		if a.TotalBids <= 0 {
			sellerRefund, err := closeActiveAuctionNoBids(ctx, tx, a)
			if err != nil {
				return err
			}
			result.RefundedSellerListingBaht += sellerRefund
		} else {
			n, baht, sellerRefund, err := closeActiveAuctionRefundAllBidders(ctx, tx, a, params.RefundNote)
			if err != nil {
				return err
			}
			result.RefundedBidderCount += n
			result.RefundedBidderBaht += baht
			result.RefundedSellerListingBaht += sellerRefund
		}

		bidders, err := listAuctionBidderIDs(ctx, tx, a.AuctionID)
		if err != nil {
			return err
		}
		for _, bidderID := range bidders {
			if bidderID == a.SellerID {
				continue
			}
			bidderSeen[bidderID] = struct{}{}
		}

		if params.ResolvePendingReports {
			reporters, err := listPendingReportReporterIDs(ctx, tx, a.AuctionID)
			if err != nil {
				return err
			}
			for _, reporterID := range reporters {
				reporterRewards = append(reporterRewards, reporterReward{userID: reporterID, auctionID: a.AuctionID})
			}
		}
	}

	if err := adjustReputationPointsTx(ctx, tx, trigger.SellerID, ReportPenaltySellerPoints); err != nil {
		return err
	}
	if err := applyUserReportRestrictionTx(ctx, tx, trigger.SellerID, params.RestrictionReason); err != nil {
		return err
	}

	for bidderID := range bidderSeen {
		if err := adjustReputationPointsTx(ctx, tx, bidderID, ReportPenaltyBidderPoints); err != nil {
			return err
		}
		if err := applyUserReportRestrictionTx(ctx, tx, bidderID, params.RestrictionReason); err != nil {
			return err
		}
		result.PenalizedBidderCount++
	}

	if params.ResolvePendingReports && len(auctionIDs) > 0 {
		adminNote = strings.TrimSpace(adminNote)
		var adminNoteVal interface{}
		if adminNote != "" {
			adminNoteVal = adminNote
		}
		args := make([]any, 0, 3+len(auctionIDs))
		args = append(args, adminID, adminNoteVal)
		for _, id := range auctionIDs {
			args = append(args, id)
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE auction_reports
			SET status = 'accepted', admin_id = ?, admin_note = ?, resolved_at = NOW()
			WHERE status = 'pending' AND auction_id IN (`+sqlPlaceholders(len(auctionIDs))+`)
		`, args...)
		if err != nil {
			return err
		}
	}

	for _, rw := range reporterRewards {
		if err := creditReportReporterRewardTx(ctx, tx, rw.userID, rw.auctionID); err != nil {
			return err
		}
		result.RewardedReporterCount++
		result.RewardedReporterBaht += ReportReporterRewardBaht
	}

	reporterIDs := make([]string, 0, len(reporterRewards))
	for _, rw := range reporterRewards {
		reporterIDs = append(reporterIDs, rw.userID)
	}
	if err := notifyViolatingAuctionRemovalTx(ctx, tx, trigger.SellerID, len(auctions), bidderSeen, reporterIDs, params.RestrictionReason); err != nil {
		return err
	}

	meta, _ := json.Marshal(map[string]any{
		"trigger_auction_id":  trigger.AuctionID,
		"seller_id":           trigger.SellerID,
		"removed_auction_ids": result.RemovedAuctionIDs,
		"removed_count":       len(auctions),
	})
	summary := fmt.Sprintf("ลบรายการประมูล %d รายการของผู้ขาย %s (เริ่มจาก %s)", len(auctions), trigger.SellerID, trigger.AuctionID)
	if err := insertModerationActionTx(ctx, tx, adminID, ModActionAdminRemoveAuction, "auction", trigger.AuctionID, summary, adminNote, meta); err != nil {
		return err
	}

	for _, a := range auctions {
		res, err := tx.ExecContext(ctx, `DELETE FROM auctions WHERE auction_id = ?`, a.AuctionID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return ErrNotFound
		}
	}
	return nil
}

func sqlPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func lockActiveAuctionForAdminRemoval(ctx context.Context, tx bun.Tx, auctionID string) (activeSellerAuctionRow, error) {
	var a activeSellerAuctionRow
	var status string
	var endAt time.Time
	err := tx.QueryRowContext(ctx, `
		SELECT auction_id, seller_id, total_bids, start_price, COALESCE(early_close_hold_amount, 0), status, end_at
		FROM auctions
		WHERE auction_id = ?
		FOR UPDATE
	`, auctionID).Scan(&a.AuctionID, &a.SellerID, &a.TotalBids, &a.StartPrice, &a.EarlyCloseHoldAmount, &status, &endAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return a, ErrNotFound
		}
		return a, err
	}
	if status != "active" || !endAt.After(time.Now()) {
		return a, ErrAuctionNotActive
	}
	return a, nil
}

func (r *Repository) RejectAuctionReport(ctx context.Context, reportID int64, adminID int, adminNote string) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row, err := lockAuctionReportForUpdate(ctx, tx, reportID)
		if err != nil {
			return err
		}
		if row.Status != "pending" {
			return ErrReportAlreadyResolved
		}
		adminNote = strings.TrimSpace(adminNote)
		var adminNoteVal interface{}
		if adminNote != "" {
			adminNoteVal = adminNote
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE auction_reports
			SET status = 'rejected', admin_id = ?, admin_note = ?, resolved_at = NOW()
			WHERE auction_id = ? AND status = 'pending'
		`, adminID, adminNoteVal, row.AuctionID)
		if err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{
			"report_id":  reportID,
			"auction_id": row.AuctionID,
		})
		summary := fmt.Sprintf("ปฏิเสธร้องเรียน รายการ %s", row.AuctionID)
		return insertModerationActionTx(ctx, tx, adminID, ModActionReportReject, "auction", row.AuctionID, summary, adminNote, meta)
	})
}

type lockedReportRow struct {
	ReportID  int64
	AuctionID string
	Status    string
}

func lockAuctionReportForUpdate(ctx context.Context, tx bun.Tx, reportID int64) (*lockedReportRow, error) {
	row := new(lockedReportRow)
	err := tx.QueryRowContext(ctx, `
		SELECT report_id, auction_id, status
		FROM auction_reports
		WHERE report_id = ?
		FOR UPDATE
	`, reportID).Scan(&row.ReportID, &row.AuctionID, &row.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrReportNotFound
		}
		return nil, err
	}
	return row, nil
}

func lockAuctionRowForReport(ctx context.Context, tx bun.Tx, auctionID string) (activeSellerAuctionRow, error) {
	var a activeSellerAuctionRow
	err := tx.QueryRowContext(ctx, `
		SELECT auction_id, seller_id, total_bids, start_price, COALESCE(early_close_hold_amount, 0)
		FROM auctions
		WHERE auction_id = ?
		FOR UPDATE
	`, auctionID).Scan(&a.AuctionID, &a.SellerID, &a.TotalBids, &a.StartPrice, &a.EarlyCloseHoldAmount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return a, ErrNotFound
		}
		return a, err
	}
	return a, nil
}

func listAuctionBidderIDs(ctx context.Context, tx bun.Tx, auctionID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT bidder_user_id FROM auction_bid_participants WHERE auction_id = ?
	`, auctionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func listPendingReportReporterIDs(ctx context.Context, tx bun.Tx, auctionID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT reporter_user_id
		FROM auction_reports
		WHERE auction_id = ? AND status = 'pending'
		ORDER BY reporter_user_id
	`, auctionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func creditReportReporterRewardTx(ctx context.Context, tx bun.Tx, userID, auctionID string) error {
	before, err := lockUserCreditTx(ctx, tx, userID)
	if err != nil {
		return err
	}
	after := before + ReportReporterRewardBaht
	if err := setUserCreditTx(ctx, tx, userID, after); err != nil {
		return err
	}
	note := ReportReporterRewardNote
	if strings.TrimSpace(auctionID) != "" {
		note = fmt.Sprintf("%s · %s", ReportReporterRewardNote, auctionID)
	}
	return insertCreditLedgerTx(ctx, tx, userID, "", "report_reward", ReportReporterRewardBaht, before, after, note)
}

func adjustReputationPointsTx(ctx context.Context, tx bun.Tx, userID string, delta int) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE users
		SET reputation_points = reputation_points + ?,
		    updated_at = NOW()
		WHERE user_id = ?
	`, delta, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func applySellerPostingRestrictionTx(ctx context.Context, tx bun.Tx, userID, reason string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE users
		SET posting_restricted_until = GREATEST(COALESCE(posting_restricted_until, TIMESTAMPTZ 'epoch'), NOW() + INTERVAL '30 days'),
		    posting_restricted_reason = ?,
		    updated_at = NOW()
		WHERE user_id = ?
	`, reason, userID)
	return err
}

func applyUserReportRestrictionTx(ctx context.Context, tx bun.Tx, userID, reason string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE users
		SET restricted_until = GREATEST(COALESCE(restricted_until, TIMESTAMPTZ 'epoch'), NOW() + INTERVAL '30 days'),
		    restricted_reason = ?,
		    updated_at = NOW()
		WHERE user_id = ?
	`, reason, userID)
	return err
}
