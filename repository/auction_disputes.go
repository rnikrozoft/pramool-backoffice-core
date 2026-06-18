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
	ModActionDisputeRefundBuyer  = "dispute_refund_buyer"
	ModActionDisputePayoutSeller = "dispute_payout_seller"
	ModActionDisputeExtendShip   = "dispute_extend_ship"
	ModActionDisputeExtendConfirm = "dispute_extend_confirm"
	ModActionPostingBan          = "posting_ban"
	ModActionPostingUnban        = "posting_unban"
	ModActionAdjustReputation    = "adjust_reputation"
	ModActionWithdrawRefund      = "withdraw_refund"
)

type escrowAuctionLock struct {
	SellerID          string
	WinnerID          string
	StartPrice        int64
	PayoutEarlyClose  bool
	SellerShipped     bool
	PayoutDone        bool
	EscrowRefunded    bool
	SellerShippedAt   *time.Time
	SettledAt         *time.Time
}

func lockEscrowAuction(ctx context.Context, tx bun.Tx, auctionID string) (escrowAuctionLock, error) {
	var row escrowAuctionLock
	var shippedAt, settledAt sql.NullTime
	err := tx.QueryRowContext(ctx, `
		SELECT seller_id, COALESCE(winner_id::text, ''), start_price,
			COALESCE(payout_early_close, FALSE),
			(seller_shipped_at IS NOT NULL), (seller_payout_at IS NOT NULL),
			(buyer_escrow_refunded_at IS NOT NULL),
			seller_shipped_at, settled_at
		FROM auctions WHERE auction_id = ? FOR UPDATE
	`, auctionID).Scan(
		&row.SellerID, &row.WinnerID, &row.StartPrice, &row.PayoutEarlyClose,
		&row.SellerShipped, &row.PayoutDone, &row.EscrowRefunded,
		&shippedAt, &settledAt,
	)
	if shippedAt.Valid {
		t := shippedAt.Time
		row.SellerShippedAt = &t
	}
	if settledAt.Valid {
		t := settledAt.Time
		row.SettledAt = &t
	}
	return row, err
}

func getWinnerEscrowAmount(ctx context.Context, tx bun.Tx, auctionID, winnerID string) (int64, error) {
	var amt int64
	err := tx.QueryRowContext(ctx, `
		SELECT held_amount FROM auction_bid_holds
		WHERE auction_id = ? AND user_id = ? AND hold_status = 'escrow'
	`, auctionID, winnerID).Scan(&amt)
	return amt, err
}

func releaseEscrowHoldRefunded(ctx context.Context, tx bun.Tx, auctionID, winnerID string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE auction_bid_holds
		SET hold_status = 'released', released_at = NOW(), updated_at = NOW()
		WHERE auction_id = ? AND user_id = ? AND hold_status = 'escrow'
	`, auctionID, winnerID)
	return err
}

func settleEscrowHold(ctx context.Context, tx bun.Tx, auctionID, winnerID string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE auction_bid_holds
		SET hold_status = 'settled', settled_at = NOW(), updated_at = NOW()
		WHERE auction_id = ? AND user_id = ? AND hold_status = 'escrow'
	`, auctionID, winnerID)
	return err
}

func insertPlatformSaleFeeTx(ctx context.Context, tx bun.Tx, auctionID, sellerID, winnerID string, winnerEscrow, sellerShare, platformFee int64, earlyClose bool, keepPct int64) error {
	if winnerEscrow <= 0 {
		return fmt.Errorf("invalid escrow amount")
	}
	if sellerShare+platformFee != winnerEscrow {
		return fmt.Errorf("escrow split mismatch")
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO platform_sale_fees (
			auction_id, seller_id, winner_user_id,
			winner_escrow_amount, seller_share_amount, platform_fee_amount,
			payout_early_close, seller_keep_pct
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (auction_id) DO NOTHING
	`, auctionID, sellerID, winnerID, winnerEscrow, sellerShare, platformFee, earlyClose, keepPct)
	return err
}

func splitEscrow(winnerAmount, keepPct int64) (sellerShare, platformFee int64) {
	if keepPct < 0 {
		keepPct = 0
	}
	if keepPct > 100 {
		keepPct = 100
	}
	sellerShare = winnerAmount * keepPct / 100
	platformFee = winnerAmount - sellerShare
	return sellerShare, platformFee
}

func (r *Repository) AdminForceRefundBuyer(ctx context.Context, auctionID string, adminID int, note string, sellerKeepPct int64) error {
	auctionID = strings.TrimSpace(auctionID)
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		lock, err := lockEscrowAuction(ctx, tx, auctionID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if lock.PayoutDone || lock.EscrowRefunded {
			return errors.New("escrow already settled or refunded")
		}
		winnerID := strings.TrimSpace(lock.WinnerID)
		if winnerID == "" {
			return errors.New("no winner for this auction")
		}
		amount, err := getWinnerEscrowAmount(ctx, tx, auctionID, winnerID)
		if err != nil {
			return err
		}
		before, err := lockUserCreditTx(ctx, tx, winnerID)
		if err != nil {
			return err
		}
		after := before + amount
		if err := setUserCreditTx(ctx, tx, winnerID, after); err != nil {
			return err
		}
		refundNote := "คืนเงินประมูล (แอดมินบังคับคืนผู้ซื้อ)"
		if err := insertCreditLedgerTx(ctx, tx, winnerID, auctionID, "escrow_refund_admin", amount, before, after, refundNote); err != nil {
			return err
		}
		if err := releaseEscrowHoldRefunded(ctx, tx, auctionID, winnerID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE auctions SET buyer_escrow_refunded_at = NOW(), updated_at = NOW() WHERE auction_id = ?
		`, auctionID)
		if err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{"auction_id": auctionID, "winner_id": winnerID, "amount": amount})
		summary := fmt.Sprintf("บังคับคืน escrow %d บาท ให้ผู้ซื้อ %s (ประมูล %s)", amount, winnerID, auctionID)
		return insertModerationActionTx(ctx, tx, adminID, ModActionDisputeRefundBuyer, "auction", auctionID, summary, note, meta)
	})
}

func (r *Repository) AdminForcePayoutSeller(ctx context.Context, auctionID string, adminID int, note string, sellerKeepPct int64) error {
	if sellerKeepPct <= 0 {
		sellerKeepPct = 90
	}
	auctionID = strings.TrimSpace(auctionID)
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		lock, err := lockEscrowAuction(ctx, tx, auctionID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if lock.PayoutDone || lock.EscrowRefunded {
			return errors.New("escrow already settled or refunded")
		}
		winnerID := strings.TrimSpace(lock.WinnerID)
		if winnerID == "" {
			return errors.New("no winner for this auction")
		}
		winnerAmount, err := getWinnerEscrowAmount(ctx, tx, auctionID, winnerID)
		if err != nil {
			return err
		}
		sellerShare, platformFee := splitEscrow(winnerAmount, sellerKeepPct)
		if platformFee > 0 || sellerShare > 0 {
			if err := insertPlatformSaleFeeTx(ctx, tx, auctionID, lock.SellerID, winnerID, winnerAmount, sellerShare, platformFee, lock.PayoutEarlyClose, sellerKeepPct); err != nil {
				return err
			}
		}
		payoutNote := "ส่วนแบ่งจากการประมูล (แอดมินบังคับโอนผู้ขาย)"
		if sellerShare > 0 {
			before, err := lockUserCreditTx(ctx, tx, lock.SellerID)
			if err != nil {
				return err
			}
			after := before + sellerShare
			if err := setUserCreditTx(ctx, tx, lock.SellerID, after); err != nil {
				return err
			}
			if err := insertCreditLedgerTx(ctx, tx, lock.SellerID, auctionID, "seller_sale_share", sellerShare, before, after, payoutNote); err != nil {
				return err
			}
		}
		if lock.StartPrice > 0 {
			if err := addSellerListingDepositRefund(ctx, tx, lock.SellerID, auctionID, lock.StartPrice); err != nil {
				return err
			}
		}
		if err := settleEscrowHold(ctx, tx, auctionID, winnerID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE auctions
			SET seller_payout_at = NOW(), buyer_received_at = COALESCE(buyer_received_at, NOW()), updated_at = NOW()
			WHERE auction_id = ?
		`, auctionID)
		if err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{"auction_id": auctionID, "seller_id": lock.SellerID, "seller_share": sellerShare, "platform_fee": platformFee})
		summary := fmt.Sprintf("บังคับโอน escrow %d บาท ให้ผู้ขาย %s (ประมูล %s)", sellerShare, lock.SellerID, auctionID)
		return insertModerationActionTx(ctx, tx, adminID, ModActionDisputePayoutSeller, "auction", auctionID, summary, note, meta)
	})
}

func (r *Repository) AdminExtendShipDeadline(ctx context.Context, auctionID string, adminID int, extendDays int, note string) error {
	if extendDays < 1 || extendDays > 90 {
		return errors.New("extend_days must be 1-90")
	}
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var current sql.NullTime
		err := tx.QueryRowContext(ctx, `
			SELECT admin_ship_deadline_at FROM auctions WHERE auction_id = ? FOR UPDATE
		`, auctionID).Scan(&current)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		base := time.Now()
		if current.Valid && current.Time.After(base) {
			base = current.Time
		}
		newDeadline := base.AddDate(0, 0, extendDays)
		_, err = tx.ExecContext(ctx, `
			UPDATE auctions SET admin_ship_deadline_at = ?, updated_at = NOW() WHERE auction_id = ?
		`, newDeadline, auctionID)
		if err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{"extend_days": extendDays, "deadline": newDeadline.Format(time.RFC3339)})
		summary := fmt.Sprintf("ขยายกำหนดส่งของ +%d วัน (ถึง %s)", extendDays, newDeadline.Format("02/01/2006"))
		return insertModerationActionTx(ctx, tx, adminID, ModActionDisputeExtendShip, "auction", auctionID, summary, note, meta)
	})
}

func (r *Repository) AdminExtendConfirmDeadline(ctx context.Context, auctionID string, adminID int, extendDays int, note string) error {
	if extendDays < 1 || extendDays > 90 {
		return errors.New("extend_days must be 1-90")
	}
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var shipped sql.NullTime
		var current sql.NullTime
		err := tx.QueryRowContext(ctx, `
			SELECT seller_shipped_at, admin_confirm_deadline_at FROM auctions WHERE auction_id = ? FOR UPDATE
		`, auctionID).Scan(&shipped, &current)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if !shipped.Valid {
			return errors.New("seller has not shipped yet")
		}
		base := time.Now()
		if current.Valid && current.Time.After(base) {
			base = current.Time
		}
		newDeadline := base.AddDate(0, 0, extendDays)
		_, err = tx.ExecContext(ctx, `
			UPDATE auctions SET admin_confirm_deadline_at = ?, updated_at = NOW() WHERE auction_id = ?
		`, newDeadline, auctionID)
		if err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{"extend_days": extendDays, "deadline": newDeadline.Format(time.RFC3339)})
		summary := fmt.Sprintf("ขยายกำหนดยืนยันรับของ +%d วัน (ถึง %s)", extendDays, newDeadline.Format("02/01/2006"))
		return insertModerationActionTx(ctx, tx, adminID, ModActionDisputeExtendConfirm, "auction", auctionID, summary, note, meta)
	})
}
