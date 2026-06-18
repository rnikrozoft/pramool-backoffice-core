package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/uptrace/bun"
)

type SuspendUserResult struct {
	ClosedWithoutBids         int
	ClosedWithRefunds         int
	RefundedBidderCount       int
	RefundedBidderBaht        int64
	RefundedSellerListingBaht int64
	ClosedAuctionIDs          []string
}

type activeSellerAuctionRow struct {
	AuctionID            string
	SellerID             string
	TotalBids            int64
	StartPrice           int64
	EarlyCloseHoldAmount int64
}

type bidHoldRow struct {
	UserID     string
	HeldAmount int64
}

func (r *Repository) SuspendUser(ctx context.Context, userID string, adminID int, reason string) (*SuspendUserResult, error) {
	userID = strings.TrimSpace(userID)
	reason = strings.TrimSpace(reason)
	result := &SuspendUserResult{}

	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var suspendedAt sql.NullTime
		err := tx.QueryRowContext(ctx, `SELECT suspended_at FROM users WHERE user_id = ? FOR UPDATE`, userID).Scan(&suspendedAt)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if suspendedAt.Valid {
			return errors.New("user already suspended")
		}

		auctions, err := listActiveSellerAuctionsForUpdate(ctx, tx, userID)
		if err != nil {
			return err
		}
		for _, a := range auctions {
			if a.TotalBids <= 0 {
				sellerRefund, err := closeActiveAuctionNoBids(ctx, tx, a)
				if err != nil {
					return err
				}
				result.ClosedWithoutBids++
				result.RefundedSellerListingBaht += sellerRefund
			} else {
				n, baht, sellerRefund, err := closeActiveAuctionRefundAllBidders(ctx, tx, a, "คืนเงินจากการระงับบัญชีผู้ขาย")
				if err != nil {
					return err
				}
				result.ClosedWithRefunds++
				result.RefundedBidderCount += n
				result.RefundedBidderBaht += baht
				result.RefundedSellerListingBaht += sellerRefund
			}
			result.ClosedAuctionIDs = append(result.ClosedAuctionIDs, a.AuctionID)
		}

		res, err := tx.NewUpdate().TableExpr("users").
			Set("suspended_at = NOW()").
			Set("suspended_reason = ?", reason).
			Set("suspended_by_admin_id = ?", adminID).
			Set("updated_at = NOW()").
			Where("user_id = ?", userID).
			Where("suspended_at IS NULL").
			Exec(ctx)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return errors.New("user already suspended")
		}
		meta, _ := json.Marshal(map[string]any{
			"user_id":            userID,
			"closed_auction_ids": result.ClosedAuctionIDs,
			"closed_count":       len(result.ClosedAuctionIDs),
		})
		summary := fmt.Sprintf("ระงับบัญชี %s ปิดประมูล %d รายการ", userID, len(result.ClosedAuctionIDs))
		return insertModerationActionTx(ctx, tx, adminID, ModActionUserSuspend, "user", userID, summary, reason, meta)
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func listActiveSellerAuctionsForUpdate(ctx context.Context, tx bun.Tx, sellerID string) ([]activeSellerAuctionRow, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT auction_id, seller_id, total_bids, start_price, COALESCE(early_close_hold_amount, 0)
		FROM auctions
		WHERE seller_id = ? AND status = 'active' AND end_at > NOW()
		ORDER BY created_at ASC
		FOR UPDATE
	`, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []activeSellerAuctionRow
	for rows.Next() {
		var a activeSellerAuctionRow
		if err := rows.Scan(&a.AuctionID, &a.SellerID, &a.TotalBids, &a.StartPrice, &a.EarlyCloseHoldAmount); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func closeActiveAuctionNoBids(ctx context.Context, tx bun.Tx, a activeSellerAuctionRow) (int64, error) {
	var sellerRefund int64
	if a.StartPrice > 0 {
		if err := addSellerListingDepositRefund(ctx, tx, a.SellerID, a.AuctionID, a.StartPrice); err != nil {
			return 0, err
		}
		sellerRefund += a.StartPrice
	}
	if err := closeAuctionAdminBan(ctx, tx, a.AuctionID); err != nil {
		return 0, err
	}
	if err := clearAuctionBidsLive(ctx, tx, a.AuctionID); err != nil {
		return 0, err
	}
	early, err := refundEarlyCloseHoldIfAny(ctx, tx, a.SellerID, a.AuctionID, a.EarlyCloseHoldAmount)
	return sellerRefund + early, err
}

func closeActiveAuctionRefundAllBidders(ctx context.Context, tx bun.Tx, a activeSellerAuctionRow, refundNote string) (int, int64, int64, error) {
	if strings.TrimSpace(refundNote) == "" {
		refundNote = "คืนเงินจากการระงับบัญชีผู้ขาย"
	}
	holds, err := selectRefundableBidHolds(ctx, tx, a.AuctionID)
	if err != nil {
		return 0, 0, 0, err
	}
	var count int
	var total int64
	for _, h := range holds {
		if h.HeldAmount <= 0 {
			continue
		}
		before, err := lockUserCreditTx(ctx, tx, h.UserID)
		if err != nil {
			return 0, 0, 0, err
		}
		after := before + h.HeldAmount
		if err := setUserCreditTx(ctx, tx, h.UserID, after); err != nil {
			return 0, 0, 0, err
		}
		if err := insertBidRefundTx(ctx, tx, h.UserID, a.AuctionID, h.HeldAmount, before, after, refundNote); err != nil {
			return 0, 0, 0, err
		}
		count++
		total += h.HeldAmount
	}
	if err := releaseAllBidHolds(ctx, tx, a.AuctionID); err != nil {
		return 0, 0, 0, err
	}
	var sellerRefund int64
	if a.StartPrice > 0 {
		if err := addSellerListingDepositRefund(ctx, tx, a.SellerID, a.AuctionID, a.StartPrice); err != nil {
			return 0, 0, 0, err
		}
		sellerRefund += a.StartPrice
	}
	if err := closeAuctionAdminBan(ctx, tx, a.AuctionID); err != nil {
		return 0, 0, 0, err
	}
	if err := clearAuctionBidsLive(ctx, tx, a.AuctionID); err != nil {
		return 0, 0, 0, err
	}
	early, err := refundEarlyCloseHoldIfAny(ctx, tx, a.SellerID, a.AuctionID, a.EarlyCloseHoldAmount)
	if err != nil {
		return 0, 0, 0, err
	}
	return count, total, sellerRefund + early, nil
}

func selectRefundableBidHolds(ctx context.Context, tx bun.Tx, auctionID string) ([]bidHoldRow, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT user_id, held_amount
		FROM auction_bid_holds
		WHERE auction_id = ? AND hold_status IN ('held', 'escrow')
	`, auctionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []bidHoldRow
	for rows.Next() {
		var h bidHoldRow
		if err := rows.Scan(&h.UserID, &h.HeldAmount); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func releaseAllBidHolds(ctx context.Context, tx bun.Tx, auctionID string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE auction_bid_holds
		SET hold_status = 'released', released_at = NOW(), updated_at = NOW()
		WHERE auction_id = ? AND hold_status IN ('held', 'escrow')
	`, auctionID)
	return err
}

func closeAuctionAdminBan(ctx context.Context, tx bun.Tx, auctionID string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE auctions
		SET status = 'closed', end_at = NOW(), settled_at = NOW(), updated_at = NOW(),
		    seller_close_pause_bids_until = NULL
		WHERE auction_id = ?
	`, auctionID)
	return err
}

func clearAuctionBidsLive(ctx context.Context, tx bun.Tx, auctionID string) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM auction_bids WHERE auction_id = ?`, auctionID)
	return err
}

func addSellerListingDepositRefund(ctx context.Context, tx bun.Tx, sellerID, auctionID string, amount int64) error {
	before, err := lockUserCreditTx(ctx, tx, sellerID)
	if err != nil {
		return err
	}
	after := before + amount
	if err := setUserCreditTx(ctx, tx, sellerID, after); err != nil {
		return err
	}
	return insertCreditLedgerTx(ctx, tx, sellerID, auctionID, "listing_deposit_refund", amount, before, after, "คืนมัดจำประกาศ (ระงับบัญชีผู้ขาย)")
}

func refundEarlyCloseHoldIfAny(ctx context.Context, tx bun.Tx, sellerID, auctionID string, amount int64) (int64, error) {
	if amount <= 0 {
		return 0, nil
	}
	before, err := lockUserCreditTx(ctx, tx, sellerID)
	if err != nil {
		return 0, err
	}
	after := before + amount
	if err := setUserCreditTx(ctx, tx, sellerID, after); err != nil {
		return 0, err
	}
	if err := insertCreditLedgerTx(ctx, tx, sellerID, auctionID, "early_close_hold_refund", amount, before, after, "คืนมัดจำปิดประมูลก่อนเวลา (ระงับบัญชีผู้ขาย)"); err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE auctions SET early_close_hold_amount = 0, updated_at = NOW() WHERE auction_id = ?`, auctionID)
	return amount, err
}

func lockUserCreditTx(ctx context.Context, tx bun.Tx, userID string) (int64, error) {
	var credit int64
	err := tx.QueryRowContext(ctx, `SELECT credit FROM users WHERE user_id = ? FOR UPDATE`, userID).Scan(&credit)
	return credit, err
}

func setUserCreditTx(ctx context.Context, tx bun.Tx, userID string, credit int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE users SET credit = ?, updated_at = NOW() WHERE user_id = ?`, credit, userID)
	return err
}

func insertBidRefundTx(ctx context.Context, tx bun.Tx, userID, auctionID string, amount, balanceBefore, balanceAfter int64, note string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO bid_transactions (user_id, auction_id, tx_type, amount, balance_before, balance_after, note, bid_amount)
		VALUES (?, ?, 'bid_refund', ?, ?, ?, ?, ?)
	`, userID, auctionID, amount, balanceBefore, balanceAfter, note, amount)
	return err
}

func insertCreditLedgerTx(ctx context.Context, tx bun.Tx, userID, auctionID, txType string, amount, balanceBefore, balanceAfter int64, note string) error {
	var auctionIDVal interface{}
	if strings.TrimSpace(auctionID) != "" {
		auctionIDVal = auctionID
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO bid_transactions (user_id, auction_id, tx_type, amount, balance_before, balance_after, note, bid_amount)
		VALUES (?, ?, ?, ?, ?, ?, ?, NULL)
	`, userID, auctionIDVal, txType, amount, balanceBefore, balanceAfter, note)
	return err
}
