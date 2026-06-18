package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/rnikrozoft/pramool-backoffice-core/model/dto"
	"github.com/rnikrozoft/pramool-backoffice-core/repository"
)

var withdrawalSortColumns = map[string]string{
	"created_at":    "w.created_at",
	"amount":        "w.amount",
	"status":        "w.status",
	"withdrawal_id": "w.withdrawal_id",
	"user":          "u.first_name",
}

func (s *Service) GetInbox(ctx context.Context, limit int) (*dto.InboxListResponse, error) {
	summaryRow, err := s.repo.GetInboxSummary(ctx)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListInboxItems(ctx, limit)
	if err != nil {
		return nil, err
	}
	summary := dto.InboxSummaryResponse{
		PendingReports:   summaryRow.PendingReports,
		PendingAppeals:   summaryRow.PendingAppeals,
		PendingShip:      summaryRow.PendingShip,
		PendingConfirm:   summaryRow.PendingConfirm,
		StuckWithdrawals: summaryRow.StuckWithdrawals,
		ActiveAuctions:   summaryRow.ActiveAuctions,
	}
	summary.TotalUrgent = summary.PendingReports + summary.PendingAppeals + summary.StuckWithdrawals
	go s.maybeNotifyPendingWork(context.Background(), summary)
	out := &dto.InboxListResponse{Summary: summary}
	for _, it := range items {
		out.Items = append(out.Items, dto.InboxItemResponse{
			Kind:       it.Kind,
			ID:         it.ID,
			Title:      it.Title,
			Subtitle:   it.Subtitle,
			LinkPath:   it.LinkPath,
			Priority:   it.Priority,
			OccurredAt: it.OccurredAt.Format(time.RFC3339),
		})
	}
	return out, nil
}

func (s *Service) GlobalSearch(ctx context.Context, q string) (*dto.GlobalSearchResponse, error) {
	rows, err := s.repo.GlobalSearch(ctx, q, 15)
	if err != nil {
		return nil, err
	}
	out := &dto.GlobalSearchResponse{}
	for _, r := range rows {
		out.Items = append(out.Items, dto.GlobalSearchHitResponse{
			Kind: r.Kind, ID: r.ID, Title: r.Title, Subtitle: r.Subtitle, LinkPath: r.LinkPath,
		})
	}
	return out, nil
}

func (s *Service) GetAuctionDetail(ctx context.Context, auctionID string) (*dto.AuctionDetailResponse, error) {
	row, err := s.repo.GetAuctionDetail(ctx, auctionID)
	if err != nil {
		return nil, err
	}
	bids, _ := s.repo.ListAuctionBidHistory(ctx, auctionID, 50)
	reports, _ := s.repo.ListAuctionReportsBrief(ctx, auctionID)
	moderation, _ := s.repo.ListAuctionModerationBrief(ctx, auctionID)
	_, events, _ := s.repo.GetAuctionShipment(ctx, auctionID)

	sellerFirst, sellerLast := splitName(row.SellerName)
	winnerFirst, winnerLast := splitName(row.WinnerName)
	resp := &dto.AuctionDetailResponse{
		AuctionListItem: mapAuctionRow(repository.AuctionListRow{
			AuctionID: row.AuctionID, Title: row.Title, SellerID: row.SellerID,
			SellerFirst: sellerFirst, SellerLast: sellerLast,
			WinnerID: strPtr(row.WinnerID), WinnerFirst: strPtr(winnerFirst), WinnerLast: strPtr(winnerLast),
			Status: row.Status, CurrentBid: row.CurrentBid, EndAt: row.EndAt,
			SellerShippedAt: row.SellerShippedAt, BuyerReceivedAt: row.BuyerReceivedAt,
			ShipmentStatus: row.ShipmentStatus, CarrierName: strPtr(row.CarrierName), TrackingNumber: strPtr(row.TrackingNumber),
		}),
		Description:    row.Description,
		Category:       row.Category,
		StartPrice:     row.StartPrice,
		TotalBids:      row.TotalBids,
		CreatedAt:      row.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      row.UpdatedAt.Format(time.RFC3339),
		Bids:           []dto.AuctionBidHistoryItem{},
		Reports:        []dto.AuctionReportBriefItem{},
		Moderation:     []dto.AuctionModerationBriefItem{},
		ShipmentEvents: []dto.ShipmentEventItem{},
	}
	if row.SettledAt != nil {
		resp.SettledAt = row.SettledAt.Format(time.RFC3339)
	}
	if row.SellerPayoutAt != nil {
		resp.SellerPayoutAt = row.SellerPayoutAt.Format(time.RFC3339)
	}
	if row.BuyerEscrowRefundedAt != nil {
		resp.BuyerEscrowRefundedAt = row.BuyerEscrowRefundedAt.Format(time.RFC3339)
	}
	if row.AdminShipDeadlineAt != nil {
		resp.AdminShipDeadlineAt = row.AdminShipDeadlineAt.Format(time.RFC3339)
	}
	if row.AdminConfirmDeadlineAt != nil {
		resp.AdminConfirmDeadlineAt = row.AdminConfirmDeadlineAt.Format(time.RFC3339)
	}
	for _, b := range bids {
		resp.Bids = append(resp.Bids, dto.AuctionBidHistoryItem{
			BidderID: b.BidderID, BidderName: b.BidderName, Amount: b.Amount,
			CreatedAt: b.CreatedAt.Format(time.RFC3339),
		})
	}
	for _, r := range reports {
		resp.Reports = append(resp.Reports, dto.AuctionReportBriefItem{
			ReportID: r.ReportID, Reason: r.Reason, Status: r.Status,
			CreatedAt: r.CreatedAt.Format(time.RFC3339),
		})
	}
	for _, m := range moderation {
		resp.Moderation = append(resp.Moderation, dto.AuctionModerationBriefItem{
			ActionID: m.ActionID, ActionType: m.ActionType, Summary: m.Summary, AdminName: m.AdminName,
			CreatedAt: m.CreatedAt.Format(time.RFC3339),
		})
	}
	if len(events) > 0 {
		for _, ev := range events {
			item := dto.ShipmentEventItem{EventID: ev.EventID, Status: ev.Status, CreatedAt: ev.CreatedAt.Format(time.RFC3339)}
			if ev.Location != nil {
				item.Location = *ev.Location
			}
			if ev.Note != nil {
				item.Note = *ev.Note
			}
			resp.ShipmentEvents = append(resp.ShipmentEvents, item)
		}
	}
	return resp, nil
}

func splitName(full string) (first, last string) {
	parts := strings.Fields(strings.TrimSpace(full))
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

func strPtr(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

func (s *Service) AdminForceRefundBuyer(ctx context.Context, adminID int, auctionID string, req dto.DisputeActionRequest) error {
	return s.repo.AdminForceRefundBuyer(ctx, auctionID, adminID, req.AdminNote, 90)
}

func (s *Service) AdminForcePayoutSeller(ctx context.Context, adminID int, auctionID string, req dto.DisputeActionRequest) error {
	keepPct := int64(90)
	settings, err := s.repo.GetPlatformSettings(ctx)
	if err == nil {
		var fees map[string]any
		if raw, ok := settings["fees"]; ok {
			_ = json.Unmarshal(raw, &fees)
			if v, ok := fees["seller_keep_normal_pct"].(float64); ok {
				keepPct = int64(v)
			}
		}
	}
	return s.repo.AdminForcePayoutSeller(ctx, auctionID, adminID, req.AdminNote, keepPct)
}

func (s *Service) AdminExtendShipDeadline(ctx context.Context, adminID int, auctionID string, req dto.ExtendDeadlineRequest) error {
	if req.ExtendDays <= 0 {
		req.ExtendDays = 7
	}
	return s.repo.AdminExtendShipDeadline(ctx, auctionID, adminID, req.ExtendDays, req.AdminNote)
}

func (s *Service) AdminExtendConfirmDeadline(ctx context.Context, adminID int, auctionID string, req dto.ExtendDeadlineRequest) error {
	if req.ExtendDays <= 0 {
		req.ExtendDays = 7
	}
	return s.repo.AdminExtendConfirmDeadline(ctx, auctionID, adminID, req.ExtendDays, req.AdminNote)
}

func (s *Service) ApplyPostingBan(ctx context.Context, adminID int, userID string, req dto.PostingBanRequest) error {
	if req.Days <= 0 {
		req.Days = 30
	}
	return s.repo.ApplyPostingBan(ctx, userID, adminID, req.Days, req.Reason)
}

func (s *Service) ClearPostingBan(ctx context.Context, adminID int, userID string, note string) error {
	return s.repo.ClearPostingBan(ctx, userID, adminID, note)
}

func (s *Service) AdjustUserReputation(ctx context.Context, adminID int, userID string, req dto.AdjustReputationRequest) error {
	return s.repo.AdjustUserReputation(ctx, userID, adminID, req.Delta, req.Note)
}

func (s *Service) ListUserModerationHistory(ctx context.Context, userID string) ([]dto.ModerationActionListItem, error) {
	rows, err := s.repo.ListUserModerationHistory(ctx, userID, 30)
	if err != nil {
		return nil, err
	}
	return mapModerationRows(rows), nil
}

func mapModerationRows(rows []repository.ModerationActionRow) []dto.ModerationActionListItem {
	items := make([]dto.ModerationActionListItem, 0, len(rows))
	for _, r := range rows {
		item := dto.ModerationActionListItem{
			ActionID: r.ActionID, AdminID: r.AdminID, AdminName: r.AdminName,
			ActionType: r.ActionType, TargetType: r.TargetType, TargetID: r.TargetID,
			Summary: r.Summary, CreatedAt: r.CreatedAt.Format(time.RFC3339),
		}
		if r.Note != nil {
			item.AdminNote = *r.Note
		}
		items = append(items, item)
	}
	return items
}

func (s *Service) ListUserWithdrawals(ctx context.Context, status, q, sortKey, order string, limit, offset int) (*dto.UserWithdrawalListResponse, error) {
	sort := repository.ParseListSort(sortKey, order, withdrawalSortColumns, "w.created_at DESC")
	rows, total, err := s.repo.ListUserWithdrawals(ctx, status, q, limit, offset, sort)
	if err != nil {
		return nil, err
	}
	resp := &dto.UserWithdrawalListResponse{Total: total, Limit: limit, Offset: offset}
	for _, r := range rows {
		item := dto.UserWithdrawalItem{
			WithdrawalID: r.WithdrawalID, UserID: r.UserID, UserName: r.UserName,
			Amount: r.Amount, FeeAmount: r.FeeAmount, TransferAmount: r.TransferAmount,
			Status: r.Status, CreatedAt: r.CreatedAt.Format(time.RFC3339), UpdatedAt: r.UpdatedAt.Format(time.RFC3339),
		}
		if r.OmiseTransferID != nil {
			item.OmiseTransferID = *r.OmiseTransferID
		}
		if r.FailureReason != nil {
			item.FailureReason = *r.FailureReason
		}
		resp.Items = append(resp.Items, item)
	}
	return resp, nil
}

func (s *Service) AdminRefundWithdrawal(ctx context.Context, adminID int, withdrawalID int64, reason string) error {
	return s.repo.AdminRefundWithdrawal(ctx, withdrawalID, adminID, reason)
}

func (s *Service) BusinessAnalytics(ctx context.Context, year int) (*dto.BusinessAnalyticsResponse, error) {
	if year < 2000 {
		year = time.Now().Year()
	}
	loc, _ := time.LoadLocation("Asia/Bangkok")
	start := time.Date(year, 1, 1, 0, 0, 0, 0, loc)
	end := start.AddDate(1, 0, 0)
	rows, err := s.repo.BusinessAnalyticsByMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}
	resp := &dto.BusinessAnalyticsResponse{Year: year}
	for _, r := range rows {
		resp.Items = append(resp.Items, dto.BusinessAnalyticsMonthItem{
			Month: r.Month, GMVBaht: r.GMVBaht, ClosedAuctions: r.ClosedAuctions,
			OpenedAuctions: r.OpenedAuctions, ReportsCount: r.ReportsCount, NoShipRefunds: r.NoShipRefunds,
		})
	}
	return resp, nil
}

func (s *Service) CategoryAnalytics(ctx context.Context) (*dto.CategoryAnalyticsResponse, error) {
	rows, err := s.repo.CategoryAnalytics(ctx, 30)
	if err != nil {
		return nil, err
	}
	resp := &dto.CategoryAnalyticsResponse{}
	for _, r := range rows {
		resp.Items = append(resp.Items, dto.CategoryAnalyticsItem{
			CategoryName: r.CategoryName, AuctionCount: r.AuctionCount,
			ClosedCount: r.ClosedCount, GMVBaht: r.GMVBaht, ReportCount: r.ReportCount,
		})
	}
	return resp, nil
}

func (s *Service) GetPlatformSettings(ctx context.Context) (*dto.PlatformSettingsResponse, error) {
	raw, err := s.repo.GetPlatformSettings(ctx)
	if err != nil {
		return nil, err
	}
	resp := &dto.PlatformSettingsResponse{
		Fulfillment:   mapFromJSON(raw["fulfillment"]),
		Fees:          mapFromJSON(raw["fees"]),
		Listing:       mapFromJSON(raw["listing"]),
		Notifications: mapFromJSON(raw["notifications"]),
	}
	return resp, nil
}

func mapFromJSON(b json.RawMessage) map[string]any {
	if len(b) == 0 {
		return map[string]any{}
	}
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	if m == nil {
		return map[string]any{}
	}
	return m
}

func (s *Service) PublicListingSettings(ctx context.Context) (*dto.PublicListingSettingsResponse, error) {
	raw, err := s.repo.GetPlatformSettings(ctx)
	if err != nil {
		return nil, err
	}
	listing := mapFromJSON(raw["listing"])
	if len(listing) == 0 {
		return nil, fmt.Errorf("platform_settings.listing missing")
	}
	minStart, ok := listing["min_start_price_thb"].(float64)
	if !ok || minStart < 1 {
		return nil, fmt.Errorf("platform_settings.listing.min_start_price_thb missing")
	}
	bidCancel, ok := listing["bid_cancel_option_fee_thb"].(float64)
	if !ok || bidCancel < 0 {
		return nil, fmt.Errorf("platform_settings.listing.bid_cancel_option_fee_thb missing")
	}
	freeDays, ok := listing["free_listing_duration_days"].(float64)
	if !ok || freeDays < 1 {
		return nil, fmt.Errorf("platform_settings.listing.free_listing_duration_days missing")
	}
	extraPct, ok := listing["extra_listing_day_fee_pct"].(float64)
	if !ok || extraPct < 0 {
		return nil, fmt.Errorf("platform_settings.listing.extra_listing_day_fee_pct missing")
	}
	autoRenewFee, ok := listing["auto_renew_option_fee_thb"].(float64)
	if !ok || autoRenewFee < 0 {
		return nil, fmt.Errorf("platform_settings.listing.auto_renew_option_fee_thb missing")
	}
	return &dto.PublicListingSettingsResponse{
		MinStartPriceTHB:        int64(minStart),
		BidCancelOptionFeeTHB:   int64(bidCancel),
		FreeListingDurationDays: int(freeDays),
		ExtraListingDayFeePct:   int64(extraPct),
		AutoRenewOptionFeeTHB:   int64(autoRenewFee),
	}, nil
}

func (s *Service) UpdatePlatformSettings(ctx context.Context, adminID int, req dto.UpdatePlatformSettingsRequest) error {
	if req.Fulfillment != nil {
		b, _ := json.Marshal(req.Fulfillment)
		if err := s.repo.UpsertPlatformSetting(ctx, "fulfillment", b, adminID); err != nil {
			return err
		}
	}
	if req.Fees != nil {
		b, _ := json.Marshal(req.Fees)
		if err := s.repo.UpsertPlatformSetting(ctx, "fees", b, adminID); err != nil {
			return err
		}
	}
	if req.Listing != nil {
		b, _ := json.Marshal(req.Listing)
		if err := s.repo.UpsertPlatformSetting(ctx, "listing", b, adminID); err != nil {
			return err
		}
	}
	if req.Notifications != nil {
		b, _ := json.Marshal(req.Notifications)
		if err := s.repo.UpsertPlatformSetting(ctx, "notifications", b, adminID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ListAnnouncements(ctx context.Context, activeOnly bool) (*dto.AnnouncementListResponse, error) {
	rows, err := s.repo.ListAnnouncements(ctx, activeOnly)
	if err != nil {
		return nil, err
	}
	resp := &dto.AnnouncementListResponse{Items: []dto.AnnouncementItem{}}
	for _, r := range rows {
		resp.Items = append(resp.Items, mapAnnouncement(r))
	}
	return resp, nil
}

func mapAnnouncement(r repository.AnnouncementRow) dto.AnnouncementItem {
	item := dto.AnnouncementItem{
		AnnouncementID: r.AnnouncementID, Title: r.Title, Body: r.Body,
		Severity: r.Severity, IsActive: r.IsActive,
		StartsAt: r.StartsAt.Format(time.RFC3339), CreatedAt: r.CreatedAt.Format(time.RFC3339),
		UpdatedAt: r.UpdatedAt.Format(time.RFC3339),
	}
	if r.LinkURL != nil {
		item.LinkURL = *r.LinkURL
	}
	if r.EndsAt != nil {
		item.EndsAt = r.EndsAt.Format(time.RFC3339)
	}
	return item
}

func (s *Service) CreateAnnouncement(ctx context.Context, adminID int, req dto.CreateAnnouncementRequest) (*dto.AnnouncementItem, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("title required")
	}
	row := &repository.AnnouncementRow{
		Title: req.Title, Body: req.Body, Severity: defaultSeverity(req.Severity), IsActive: req.IsActive,
	}
	if req.LinkURL != "" {
		row.LinkURL = &req.LinkURL
	}
	if t, err := time.Parse(time.RFC3339, req.StartsAt); err == nil {
		row.StartsAt = t
	} else {
		row.StartsAt = time.Now()
	}
	if req.EndsAt != "" {
		if t, err := time.Parse(time.RFC3339, req.EndsAt); err == nil {
			row.EndsAt = &t
		}
	}
	if err := s.repo.CreateAnnouncement(ctx, row, adminID); err != nil {
		return nil, err
	}
	item := mapAnnouncement(*row)
	return &item, nil
}

func defaultSeverity(s string) string {
	switch strings.TrimSpace(s) {
	case "warning", "critical":
		return s
	default:
		return "info"
	}
}

func (s *Service) UpdateAnnouncement(ctx context.Context, id int64, req dto.UpdateAnnouncementRequest) error {
	row := &repository.AnnouncementRow{UpdatedAt: time.Now()}
	if req.Title != nil {
		row.Title = *req.Title
	}
	if req.Body != nil {
		row.Body = *req.Body
	}
	if req.LinkURL != nil {
		row.LinkURL = req.LinkURL
	}
	if req.Severity != nil {
		row.Severity = defaultSeverity(*req.Severity)
	}
	if req.IsActive != nil {
		row.IsActive = *req.IsActive
	}
	if req.StartsAt != nil && *req.StartsAt != "" {
		if t, err := time.Parse(time.RFC3339, *req.StartsAt); err == nil {
			row.StartsAt = t
		}
	}
	if req.EndsAt != nil {
		if *req.EndsAt == "" {
			row.EndsAt = nil
		} else if t, err := time.Parse(time.RFC3339, *req.EndsAt); err == nil {
			row.EndsAt = &t
		}
	}
	return s.repo.UpdateAnnouncement(ctx, id, row)
}

func (s *Service) DeleteAnnouncement(ctx context.Context, id int64) error {
	return s.repo.DeleteAnnouncement(ctx, id)
}

func (s *Service) ListSuspiciousBids(ctx context.Context, limit, offset int) (*dto.SuspiciousBidListResponse, error) {
	rows, total, err := s.repo.ListSuspiciousBids(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	resp := &dto.SuspiciousBidListResponse{Total: total, Limit: limit, Offset: offset}
	for _, r := range rows {
		resp.Items = append(resp.Items, dto.SuspiciousBidItem{
			AuctionID: r.AuctionID, AuctionTitle: r.AuctionTitle, SellerID: r.SellerID,
			BidderID: r.BidderID, BidderName: r.BidderName, BidCount: r.BidCount,
			LastBidAt: r.LastBidAt.Format(time.RFC3339), FlagReason: r.FlagReason,
		})
	}
	return resp, nil
}

func (s *Service) ExportMoneyFlowCSV(ctx context.Context, w io.Writer) error {
	sort := repository.ParseListSort("created_at", "desc", moneyFlowSortColumns, "created_at")
	rows, err := s.repo.ListMoneyFlow(ctx, "", "all", "", 10000, 0, sort)
	if err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"created_at", "entry_type", "user_id", "user_name", "amount", "auction_id", "status", "note"})
	for _, r := range rows {
		userID, userName, auctionID, status, note, amount := "", "", "", "", "", "0"
		if r.UserID != nil {
			userID = *r.UserID
		}
		if r.UserName != nil {
			userName = *r.UserName
		}
		if r.AuctionID != nil {
			auctionID = *r.AuctionID
		}
		if r.Status != nil {
			status = *r.Status
		}
		if r.Note != nil {
			note = *r.Note
		}
		if r.LedgerAmount != nil {
			amount = strconv.FormatInt(*r.LedgerAmount, 10)
		}
		_ = cw.Write([]string{r.CreatedAt.Format(time.RFC3339), r.EntryType, userID, userName, amount, auctionID, status, note})
	}
	cw.Flush()
	return cw.Error()
}

func (s *Service) ExportModerationCSV(ctx context.Context, w io.Writer) error {
	sort := repository.ParseListSort("created_at", "desc", moderationSortColumns, "m.created_at")
	rows, _, err := s.repo.ListModerationActions(ctx, "all", "", 10000, 0, sort)
	if err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"created_at", "action_type", "admin_name", "target_type", "target_id", "summary", "note"})
	for _, r := range rows {
		note := ""
		if r.Note != nil {
			note = *r.Note
		}
		_ = cw.Write([]string{
			r.CreatedAt.Format(time.RFC3339), r.ActionType, r.AdminName,
			r.TargetType, r.TargetID, r.Summary, note,
		})
	}
	cw.Flush()
	return cw.Error()
}

func (s *Service) TestAdminNotification(ctx context.Context) error {
	settings, err := s.repo.GetPlatformSettings(ctx)
	if err != nil {
		return err
	}
	var notif map[string]any
	_ = json.Unmarshal(settings["notifications"], &notif)
	webhook, _ := notif["slack_webhook_url"].(string)
	if strings.TrimSpace(webhook) == "" {
		return errors.New("slack_webhook_url not configured")
	}
	return postSlack(webhook, "ทดสอบแจ้งเตือน Pramool Admin — ระบบพร้อมใช้งาน")
}

func (s *Service) maybeNotifyPendingWork(ctx context.Context, summary dto.InboxSummaryResponse) {
	if summary.TotalUrgent <= 0 {
		return
	}
	settings, err := s.repo.GetPlatformSettings(ctx)
	if err != nil {
		return
	}
	var notif map[string]any
	_ = json.Unmarshal(settings["notifications"], &notif)
	webhook, _ := notif["slack_webhook_url"].(string)
	if strings.TrimSpace(webhook) == "" {
		return
	}
	lastStr, _ := notif["last_notify_at"].(string)
	if lastStr != "" {
		if t, err := time.Parse(time.RFC3339, lastStr); err == nil && time.Since(t) < 15*time.Minute {
			return
		}
	}
	msg := fmt.Sprintf("งานค้างแอดมิน: ร้องเรียน %d · อุทธรณ์ %d · ถอนเงินค้าง %d",
		summary.PendingReports, summary.PendingAppeals, summary.StuckWithdrawals)
	if err := postSlack(webhook, msg); err != nil {
		return
	}
	notif["last_notify_at"] = time.Now().Format(time.RFC3339)
	b, _ := json.Marshal(notif)
	_ = s.repo.UpsertPlatformSetting(ctx, "notifications", b, 0)
}

func postSlack(webhookURL, text string) error {
	body, _ := json.Marshal(map[string]string{"text": text})
	req, err := http.NewRequest(http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("slack webhook status %d", resp.StatusCode)
	}
	return nil
}

func (s *Service) RevealUserSensitiveField(ctx context.Context, adminID int, userID, field, ip string) (*dto.RevealSensitiveResponse, error) {
	field = strings.TrimSpace(field)
	userID = strings.TrimSpace(userID)
	switch field {
	case "bank_account_number":
	case "national_id":
	default:
		return nil, errors.New("unsupported field")
	}
	if _, err := s.repo.GetUserDetail(ctx, userID); err != nil {
		return nil, err
	}
	var value string
	var err error
	if field == "bank_account_number" {
		value, err = s.repo.GetUserBankAccountNumber(ctx, userID)
	} else {
		value, err = s.repo.GetUserNationalID(ctx, userID)
	}
	if err != nil {
		return nil, err
	}
	if err := s.repo.LogSensitiveAccess(ctx, adminID, userID, field, ip); err != nil {
		return nil, err
	}
	return &dto.RevealSensitiveResponse{Field: field, Value: value}, nil
}

func (s *Service) ListDSARRequests(ctx context.Context, status string, limit, offset int) (*dto.AdminDSARListResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	rows, total, err := s.repo.ListDSARRequests(ctx, strings.TrimSpace(status), limit, offset)
	if err != nil {
		return nil, err
	}
	items := make([]dto.AdminDSARListItem, 0, len(rows))
	for _, row := range rows {
		item := dto.AdminDSARListItem{
			ID:          row.ID,
			UserID:      row.UserID,
			UserName:    strings.TrimSpace(row.FirstName + " " + row.LastName),
			Tel:         row.Tel,
			RequestType: row.RequestType,
			Status:      row.Status,
			CreatedAt:   row.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   row.UpdatedAt.Format(time.RFC3339),
		}
		if row.UserNote != nil {
			item.UserNote = *row.UserNote
		}
		if row.AdminNote != nil {
			item.AdminNote = *row.AdminNote
		}
		if row.CompletedAt != nil {
			item.CompletedAt = row.CompletedAt.Format(time.RFC3339)
		}
		if row.DueAt != nil {
			item.DueAt = row.DueAt.Format(time.RFC3339)
		}
		if row.DeletionExecutedAt != nil {
			item.DeletionExecutedAt = row.DeletionExecutedAt.Format(time.RFC3339)
		}
		items = append(items, item)
	}
	return &dto.AdminDSARListResponse{Total: total, Limit: limit, Offset: offset, Items: items}, nil
}

func (s *Service) UpdateDSARRequest(ctx context.Context, adminID int, id int64, req dto.UpdateDSARRequest) error {
	status := strings.TrimSpace(req.Status)
	switch status {
	case "pending", "in_progress", "completed", "rejected":
	default:
		return errors.New("invalid status")
	}
	return s.repo.UpdateDSARRequest(ctx, id, status, req.AdminNote, adminID)
}
