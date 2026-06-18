package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/uptrace/bun"
)

func insertUserNotificationTx(ctx context.Context, tx bun.Tx, userID, kind, title, body string) error {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil
	}
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if title == "" || body == "" {
		return nil
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO user_notifications (user_id, kind, title, body, expires_at)
		VALUES (?, ?, ?, ?, TIMESTAMPTZ '2099-12-31 23:59:59+00')
	`, userID, kind, title, body)
	return err
}

func notifyReportAcceptedTx(
	ctx context.Context,
	tx bun.Tx,
	sellerID, auctionID string,
	bidderIDs, reporterIDs []string,
	restrictionReason string,
) error {
	sellerBody := fmt.Sprintf(
		"รายการ %s ถูกลบเนื่องจากรายงanฝ่าฝืนกฎ ระบบคืนเครดิตที่เกี่ยวข้องให้ครบ 100%%\nห้ามโพสประมูลใหม่ 30 วัน และคะแนนรีวิวผู้ขาย −10 คะแนน\nเหตุผล: %s",
		auctionID,
		restrictionReason,
	)
	if err := insertUserNotificationTx(ctx, tx, sellerID, "listing_removed_seller", "รายการประมูลถูกลบ", sellerBody); err != nil {
		return err
	}

	bidderBody := fmt.Sprintf(
		"รายการ %s ที่คุณเข้าร่วมถูกลบ ระบบคืนเครดิตที่ hold ให้ครบ 100%% และคะแนนผู้ประมูล −5 คะแนน\nเหตุผล: %s",
		auctionID,
		restrictionReason,
	)
	bidderSeen := make(map[string]struct{}, len(bidderIDs))
	for _, bidderID := range bidderIDs {
		if bidderID == sellerID {
			continue
		}
		if _, ok := bidderSeen[bidderID]; ok {
			continue
		}
		bidderSeen[bidderID] = struct{}{}
		if err := insertUserNotificationTx(ctx, tx, bidderID, "listing_removed_bidder", "รายการประมูลถูกลบ", bidderBody); err != nil {
			return err
		}
	}

	reporterSeen := make(map[string]struct{}, len(reporterIDs))
	for _, reporterID := range reporterIDs {
		if _, ok := reporterSeen[reporterID]; ok {
			continue
		}
		reporterSeen[reporterID] = struct{}{}
		reporterBody := "คำร้องเรียนของคุณได้รับการอนุมัติ ได้รับเครดิต 1 ฿ เข้ากระเป๋าแล้ว"
		if err := insertUserNotificationTx(ctx, tx, reporterID, "report_reward", "รางวัลการร้องเรียน", reporterBody); err != nil {
			return err
		}
	}
	return nil
}

func notifyViolatingAuctionRemovalTx(
	ctx context.Context,
	tx bun.Tx,
	sellerID string,
	removedCount int,
	bidderIDs map[string]struct{},
	reporterIDs []string,
	restrictionReason string,
) error {
	if removedCount <= 0 {
		return nil
	}
	sellerBody := fmt.Sprintf(
		"รายการประมูลของคุณ %d รายการถูกลบ บัญชีถูกจำกัดการใช้งาน 30 วัน (เติม/ถอน/โพส/บิด) และคะแนนรีวิวผู้ขาย −10 คะแนน\nเหตุผล: %s",
		removedCount,
		restrictionReason,
	)
	if err := insertUserNotificationTx(ctx, tx, sellerID, "listing_removed_seller", "รายการประมูลถูกลบ", sellerBody); err != nil {
		return err
	}

	bidderBody := fmt.Sprintf(
		"มีรายการประมูลที่คุณเข้าร่วมถูกลบ เงินประมูลถูกคืนแล้ว บัญชีถูกจำกัด 30 วัน และคะแนนผู้ประมูล −5 คะแนน\nเหตุผล: %s",
		restrictionReason,
	)
	for bidderID := range bidderIDs {
		if bidderID == sellerID {
			continue
		}
		if err := insertUserNotificationTx(ctx, tx, bidderID, "listing_removed_bidder", "การจำกัดบัญชีจากรายการฝ่าฝืน", bidderBody); err != nil {
			return err
		}
	}

	reporterSeen := make(map[string]struct{}, len(reporterIDs))
	for _, reporterID := range reporterIDs {
		if _, ok := reporterSeen[reporterID]; ok {
			continue
		}
		reporterSeen[reporterID] = struct{}{}
		reporterBody := "คำร้องเรียนของคุณได้รับการอนุมัติ ได้รับเครดิต 1 ฿ เข้ากระเป๋าแล้ว"
		if err := insertUserNotificationTx(ctx, tx, reporterID, "report_reward", "รางวัลการร้องเรียน", reporterBody); err != nil {
			return err
		}
	}
	return nil
}
