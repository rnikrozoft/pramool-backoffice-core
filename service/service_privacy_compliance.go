package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rnikrozoft/pramool-backoffice-core/model/dto"
	"github.com/rnikrozoft/pramool-backoffice-core/repository"
)

var ErrAccountDeletionBlocked = errors.New("account deletion blocked")

func (s *Service) GetAccountDeletionReadiness(ctx context.Context, userID string) (*dto.AccountDeletionReadinessResponse, error) {
	b, err := s.repo.GetAccountDeletionBlockers(ctx, strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	resp := &dto.AccountDeletionReadinessResponse{
		AlreadyDeleted:       b.AlreadyDeleted,
		CreditBalance:        b.CreditBalance,
		ActiveSellerAuctions: b.ActiveSellerAuctions,
		ActiveBidAuctions:    b.ActiveBidAuctions,
		PendingSellerShip:    b.PendingSellerShip,
		PendingBuyerConfirm:  b.PendingBuyerConfirm,
		PendingWithdrawals:   b.PendingWithdrawals,
	}
	var blockers []string
	if b.AlreadyDeleted {
		blockers = append(blockers, "บัญชีถูกลบแล้ว")
	}
	if b.CreditBalance > 0 {
		blockers = append(blockers, fmt.Sprintf("มียอดเครดิตคงเหลือ %d บาท", b.CreditBalance))
	}
	if b.ActiveSellerAuctions > 0 {
		blockers = append(blockers, fmt.Sprintf("มีประมูลที่เปิดอยู่ %d รายการ", b.ActiveSellerAuctions))
	}
	if b.ActiveBidAuctions > 0 {
		blockers = append(blockers, fmt.Sprintf("กำลังบิดอยู่ %d รายการ", b.ActiveBidAuctions))
	}
	if b.PendingSellerShip > 0 {
		blockers = append(blockers, fmt.Sprintf("รอจัดส่ง %d รายการ", b.PendingSellerShip))
	}
	if b.PendingBuyerConfirm > 0 {
		blockers = append(blockers, fmt.Sprintf("รอยืนยันรับของ %d รายการ", b.PendingBuyerConfirm))
	}
	if b.PendingWithdrawals > 0 {
		blockers = append(blockers, fmt.Sprintf("มีคำขอถอนเงินค้าง %d รายการ", b.PendingWithdrawals))
	}
	resp.Blockers = blockers
	resp.CanDelete = len(blockers) == 0
	return resp, nil
}

func (s *Service) ExecuteAccountDeletion(ctx context.Context, adminID int, userID string, req dto.ExecuteAccountDeletionRequest) error {
	readiness, err := s.GetAccountDeletionReadiness(ctx, userID)
	if err != nil {
		return err
	}
	if readiness.AlreadyDeleted {
		return errors.New("account already deleted")
	}
	if !readiness.CanDelete {
		return ErrAccountDeletionBlocked
	}
	if err := s.repo.AnonymizeUserAccount(ctx, userID); err != nil {
		return err
	}
	if req.DSARRequestID > 0 {
		_ = s.repo.MarkDSARDeletionExecuted(ctx, req.DSARRequestID)
	}
	_ = s.repo.LogSensitiveAccess(ctx, adminID, userID, "account_anonymize", "")
	return nil
}

func (s *Service) ListPrivacyBreaches(ctx context.Context, limit, offset int) (*dto.PrivacyBreachListResponse, error) {
	rows, total, err := s.repo.ListPrivacyBreaches(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	items := make([]dto.PrivacyBreachItem, 0, len(rows))
	for _, row := range rows {
		item := dto.PrivacyBreachItem{
			ID: row.ID, Title: row.Title, Severity: row.Severity, Status: row.Status,
			DiscoveredAt: row.DiscoveredAt.Format(time.RFC3339),
			Summary: row.Summary, CreatedAt: row.CreatedAt.Format(time.RFC3339),
			UpdatedAt: row.UpdatedAt.Format(time.RFC3339),
		}
		if row.ReportedToDPCAt != nil {
			item.ReportedToDPCAt = row.ReportedToDPCAt.Format(time.RFC3339)
		}
		if row.AffectedUserEstimate != nil {
			item.AffectedUserEstimate = *row.AffectedUserEstimate
		}
		if row.Remediation != nil {
			item.Remediation = *row.Remediation
		}
		if row.ClosedAt != nil {
			item.ClosedAt = row.ClosedAt.Format(time.RFC3339)
		}
		items = append(items, item)
	}
	return &dto.PrivacyBreachListResponse{Total: total, Limit: limit, Offset: offset, Items: items}, nil
}

func (s *Service) CreatePrivacyBreach(ctx context.Context, adminID int, req dto.PrivacyBreachItem) (*dto.PrivacyBreachItem, error) {
	discovered, err := time.Parse(time.RFC3339, req.DiscoveredAt)
	if err != nil {
		discovered = time.Now()
	}
	row := repository.PrivacyBreachRow{
		Title: req.Title, Severity: req.Severity, Status: req.Status,
		DiscoveredAt: discovered, Summary: req.Summary,
	}
	adminIDCopy := adminID
	row.CreatedByAdminID = &adminIDCopy
	if req.AffectedUserEstimate > 0 {
		v := req.AffectedUserEstimate
		row.AffectedUserEstimate = &v
	}
	if req.Remediation != "" {
		row.Remediation = &req.Remediation
	}
	created, err := s.repo.CreatePrivacyBreach(ctx, row)
	if err != nil {
		return nil, err
	}
	out := &dto.PrivacyBreachItem{
		ID: created.ID, Title: created.Title, Severity: created.Severity, Status: created.Status,
		DiscoveredAt: created.DiscoveredAt.Format(time.RFC3339), Summary: created.Summary,
		CreatedAt: created.CreatedAt.Format(time.RFC3339), UpdatedAt: created.UpdatedAt.Format(time.RFC3339),
	}
	return out, nil
}

func (s *Service) ListDPIARecords(ctx context.Context, limit, offset int) (*dto.DPIARecordListResponse, error) {
	rows, total, err := s.repo.ListDPIARecords(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	items := make([]dto.DPIARecordItem, 0, len(rows))
	for _, row := range rows {
		item := dto.DPIARecordItem{
			ID: row.ID, Title: row.Title, ProcessingActivity: row.ProcessingActivity,
			RiskLevel: row.RiskLevel, Status: row.Status,
			CreatedAt: row.CreatedAt.Format(time.RFC3339), UpdatedAt: row.UpdatedAt.Format(time.RFC3339),
		}
		if row.ReviewNotes != nil {
			item.ReviewNotes = *row.ReviewNotes
		}
		if row.NextReviewAt != nil {
			item.NextReviewAt = row.NextReviewAt.Format("2006-01-02")
		}
		items = append(items, item)
	}
	return &dto.DPIARecordListResponse{Total: total, Limit: limit, Offset: offset, Items: items}, nil
}

func (s *Service) CreateDPIARecord(ctx context.Context, adminID int, req dto.DPIARecordItem) (*dto.DPIARecordItem, error) {
	row := repository.DPIARecordRow{
		Title: req.Title, ProcessingActivity: req.ProcessingActivity,
		RiskLevel: req.RiskLevel, Status: req.Status,
	}
	adminIDCopy := adminID
	row.CreatedByAdminID = &adminIDCopy
	if req.ReviewNotes != "" {
		row.ReviewNotes = &req.ReviewNotes
	}
	if req.NextReviewAt != "" {
		if t, err := time.Parse("2006-01-02", req.NextReviewAt); err == nil {
			row.NextReviewAt = &t
		}
	}
	created, err := s.repo.CreateDPIARecord(ctx, row)
	if err != nil {
		return nil, err
	}
	return &dto.DPIARecordItem{
		ID: created.ID, Title: created.Title, ProcessingActivity: created.ProcessingActivity,
		RiskLevel: created.RiskLevel, Status: created.Status,
		CreatedAt: created.CreatedAt.Format(time.RFC3339), UpdatedAt: created.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *Service) ListRetentionJobsAdmin(ctx context.Context) (*dto.RetentionJobAdminListResponse, error) {
	rows, err := s.repo.ListRetentionJobDefinitionsAdmin(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]dto.RetentionJobAdminItem, 0, len(rows))
	for _, row := range rows {
		item := dto.RetentionJobAdminItem{
			JobID: row.JobID, NameTH: row.NameTH, Description: row.Description,
			RetentionDays: row.RetentionDays, BatchRunner: row.BatchRunner, IsEnabled: row.IsEnabled,
		}
		if row.LastRunAt != nil {
			item.LastRunAt = row.LastRunAt.Format(time.RFC3339)
		}
		if row.LastDeletedCount != nil {
			item.LastDeletedCount = *row.LastDeletedCount
		}
		items = append(items, item)
	}
	return &dto.RetentionJobAdminListResponse{
		Items: items,
		BatchNote: "งาน batch_runner=future รอ batch runner กลาง — ตอนนี้ยังไม่รันอัตโนมัติ (ดู retention_job_definitions ในฐานข้อมูล)",
	}, nil
}
