package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rnikrozoft/pramool-backoffice-core/internal/nationalid"
	"github.com/uptrace/bun"
)

type PrivacyBreachRow struct {
	bun.BaseModel        `bun:"table:privacy_breach_incidents"`
	ID                   int64      `bun:"id,pk,autoincrement"`
	Title                string     `bun:"title,notnull"`
	Severity             string     `bun:"severity,notnull"`
	Status               string     `bun:"status,notnull"`
	DiscoveredAt         time.Time  `bun:"discovered_at,notnull"`
	ReportedToDPCAt      *time.Time `bun:"reported_to_dpc_at"`
	AffectedUserEstimate *int       `bun:"affected_user_estimate"`
	Summary              string     `bun:"summary,notnull"`
	Remediation          *string    `bun:"remediation"`
	CreatedByAdminID     *int       `bun:"created_by_admin_id"`
	CreatedAt            time.Time  `bun:"created_at,notnull"`
	UpdatedAt            time.Time  `bun:"updated_at,notnull"`
	ClosedAt             *time.Time `bun:"closed_at"`
}

type DPIARecordRow struct {
	bun.BaseModel      `bun:"table:dpia_records"`
	ID                 int64      `bun:"id,pk,autoincrement"`
	Title              string     `bun:"title,notnull"`
	ProcessingActivity string     `bun:"processing_activity,notnull"`
	RiskLevel          string     `bun:"risk_level,notnull"`
	Status             string     `bun:"status,notnull"`
	ReviewNotes        *string    `bun:"review_notes"`
	NextReviewAt       *time.Time `bun:"next_review_at"`
	CreatedByAdminID   *int       `bun:"created_by_admin_id"`
	CreatedAt          time.Time  `bun:"created_at,notnull"`
	UpdatedAt          time.Time  `bun:"updated_at,notnull"`
}

func (r *Repository) GetUserNationalID(ctx context.Context, userID string) (string, error) {
	var enc sql.NullString
	err := r.db.NewRaw(`SELECT national_id_enc FROM users WHERE user_id = ?`, strings.TrimSpace(userID)).Scan(ctx, &enc)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	if !enc.Valid || strings.TrimSpace(enc.String) == "" {
		return "", ErrNotFound
	}
	return nationalid.Decrypt(enc.String)
}

func (r *Repository) GetUserInternalID(ctx context.Context, userID string) (string, error) {
	var id string
	err := r.db.NewRaw(`SELECT internal_id::text FROM users WHERE user_id = ?`, strings.TrimSpace(userID)).Scan(ctx, &id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	return id, nil
}

func (r *Repository) GetDSARRequest(ctx context.Context, id int64) (*DSARRequestRow, error) {
	row := new(DSARRequestRow)
	err := r.db.NewSelect().
		TableExpr("dsar_requests AS d").
		Join("JOIN users u ON u.user_id = d.user_id").
		ColumnExpr("d.*, u.first_name, u.last_name, u.tel").
		Where("d.id = ?", id).
		Scan(ctx, row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return row, nil
}

func (r *Repository) ListPrivacyBreaches(ctx context.Context, limit, offset int) ([]PrivacyBreachRow, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	total, err := r.db.NewSelect().TableExpr("privacy_breach_incidents").Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []PrivacyBreachRow
	err = r.db.NewSelect().TableExpr("privacy_breach_incidents").
		OrderExpr("discovered_at DESC").
		Limit(limit).Offset(offset).
		Scan(ctx, &rows)
	return rows, int64(total), err
}

func (r *Repository) CreatePrivacyBreach(ctx context.Context, row PrivacyBreachRow) (*PrivacyBreachRow, error) {
	_, err := r.db.NewInsert().Model(&row).Returning("*").Exec(ctx)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) UpdatePrivacyBreach(ctx context.Context, id int64, row PrivacyBreachRow) error {
	res, err := r.db.NewUpdate().TableExpr("privacy_breach_incidents").
		Set("title = ?", row.Title).
		Set("severity = ?", row.Severity).
		Set("status = ?", row.Status).
		Set("discovered_at = ?", row.DiscoveredAt).
		Set("reported_to_dpc_at = ?", row.ReportedToDPCAt).
		Set("affected_user_estimate = ?", row.AffectedUserEstimate).
		Set("summary = ?", row.Summary).
		Set("remediation = ?", row.Remediation).
		Set("updated_at = NOW()").
		Set("closed_at = CASE WHEN ? = 'closed' THEN NOW() ELSE closed_at END", row.Status).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListDPIARecords(ctx context.Context, limit, offset int) ([]DPIARecordRow, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	total, err := r.db.NewSelect().TableExpr("dpia_records").Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []DPIARecordRow
	err = r.db.NewSelect().TableExpr("dpia_records").
		OrderExpr("created_at DESC").
		Limit(limit).Offset(offset).
		Scan(ctx, &rows)
	return rows, int64(total), err
}

func (r *Repository) CreateDPIARecord(ctx context.Context, row DPIARecordRow) (*DPIARecordRow, error) {
	_, err := r.db.NewInsert().Model(&row).Returning("*").Exec(ctx)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) UpdateDPIARecord(ctx context.Context, id int64, row DPIARecordRow) error {
	res, err := r.db.NewUpdate().TableExpr("dpia_records").
		Set("title = ?", row.Title).
		Set("processing_activity = ?", row.ProcessingActivity).
		Set("risk_level = ?", row.RiskLevel).
		Set("status = ?", row.Status).
		Set("review_notes = ?", row.ReviewNotes).
		Set("next_review_at = ?", row.NextReviewAt).
		Set("updated_at = NOW()").
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListRetentionJobDefinitionsAdmin(ctx context.Context) ([]RetentionJobDefinitionAdminRow, error) {
	var rows []RetentionJobDefinitionAdminRow
	err := r.db.NewSelect().TableExpr("retention_job_definitions").
		OrderExpr("job_id ASC").
		Scan(ctx, &rows)
	return rows, err
}

type RetentionJobDefinitionAdminRow struct {
	JobID            string     `bun:"job_id,pk"`
	NameTH           string     `bun:"name_th,notnull"`
	Description      string     `bun:"description,notnull"`
	RetentionDays    int        `bun:"retention_days,notnull"`
	BatchRunner      string     `bun:"batch_runner,notnull"`
	IsEnabled        bool       `bun:"is_enabled,notnull"`
	LastRunAt        *time.Time `bun:"last_run_at"`
	LastDeletedCount *int64     `bun:"last_deleted_count"`
}

type AccountDeletionBlockers struct {
	CreditBalance        int64
	ActiveSellerAuctions int64
	ActiveBidAuctions    int64
	PendingSellerShip    int64
	PendingBuyerConfirm  int64
	PendingWithdrawals   int64
	AlreadyDeleted       bool
}

func (r *Repository) GetAccountDeletionBlockers(ctx context.Context, userID string) (*AccountDeletionBlockers, error) {
	userID = strings.TrimSpace(userID)
	out := &AccountDeletionBlockers{}
	err := r.db.NewRaw(`
SELECT
  COALESCE(u.credit, 0),
  (SELECT COUNT(*)::bigint FROM auctions a WHERE a.seller_id = u.user_id AND a.status = 'active' AND a.end_at > NOW()),
  (SELECT COUNT(DISTINCT abp.auction_id)::bigint FROM auction_bid_participants abp
     JOIN auctions a ON a.auction_id = abp.auction_id
     WHERE abp.bidder_user_id = u.user_id AND a.status = 'active' AND a.end_at > NOW()),
  (SELECT COUNT(*)::bigint FROM auctions a
     WHERE a.seller_id = u.user_id AND a.status = 'closed' AND a.seller_payout_at IS NULL
       AND a.winner_id IS NOT NULL AND a.seller_shipped_at IS NULL
       AND a.buyer_escrow_refunded_at IS NULL),
  (SELECT COUNT(*)::bigint FROM auctions a
     WHERE a.winner_id = u.user_id AND a.status = 'closed' AND a.seller_payout_at IS NULL
       AND a.winner_id IS NOT NULL AND a.buyer_received_at IS NULL),
  (SELECT COUNT(*)::bigint FROM withdrawals w
     WHERE w.user_id = u.user_id AND w.status IN ('pending', 'processing')),
  (u.deleted_at IS NOT NULL)
FROM users u
WHERE u.user_id = ?
`, userID).Scan(ctx,
		&out.CreditBalance,
		&out.ActiveSellerAuctions,
		&out.ActiveBidAuctions,
		&out.PendingSellerShip,
		&out.PendingBuyerConfirm,
		&out.PendingWithdrawals,
		&out.AlreadyDeleted,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return out, nil
}

func (r *Repository) AnonymizeUserAccount(ctx context.Context, userID string) error {
	userID = strings.TrimSpace(userID)
	newTel := fmt.Sprintf("9%09d", time.Now().UnixNano()%900000000+100000000)
	res, err := r.db.NewRaw(`
UPDATE users SET
  first_name = '[ลบแล้ว]',
  last_name = '-',
  email = '',
  facebook = '',
  address_primary = '',
  address = '',
  soi = '',
  road = '',
  sub_district = '',
  district = '',
  province = '',
  zip_code = '',
  bank_id = NULL,
  bank_account_name = NULL,
  bank_account_number = NULL,
  omise_recipient_id = NULL,
  password_hash = NULL,
  marketing_opt_in = FALSE,
  national_id_hash = NULL,
  national_id_enc = NULL,
  tel = ?,
  deleted_at = NOW(),
  anonymized_at = NOW(),
  suspended_at = COALESCE(suspended_at, NOW()),
  suspended_reason = COALESCE(NULLIF(TRIM(suspended_reason), ''), 'บัญชีถูกลบตามคำขอ PDPA'),
  updated_at = NOW()
WHERE user_id = ? AND deleted_at IS NULL
`, newTel, userID).Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("account already deleted or not found")
	}
	return r.PurgeUserPersonalDataOnAnonymize(ctx, userID)
}

func (r *Repository) PurgeUserPersonalDataOnAnonymize(ctx context.Context, userID string) error {
	userID = strings.TrimSpace(userID)
	if _, err := r.db.NewRaw(`DELETE FROM user_notifications WHERE user_id = ?`, userID).Exec(ctx); err != nil {
		return err
	}
	if _, err := r.db.NewRaw(`UPDATE consent_log SET user_id = NULL, tel = NULL WHERE user_id = ?`, userID).Exec(ctx); err != nil {
		return err
	}
	if _, err := r.db.NewRaw(`UPDATE dsar_requests SET user_note = NULL WHERE user_id = ?`, userID).Exec(ctx); err != nil {
		return err
	}
	if _, err := r.db.NewRaw(`UPDATE data_disclosure_log SET ip_address = NULL WHERE actor_user_id = ? OR subject_user_id = ?`, userID, userID).Exec(ctx); err != nil {
		return err
	}
	if _, err := r.db.NewRaw(`UPDATE user_restriction_appeals SET reason = '[ลบแล้ว]' WHERE user_id = ?`, userID).Exec(ctx); err != nil {
		return err
	}
	_, err := r.db.NewRaw(`
DELETE FROM dsar_request_exports e
USING dsar_requests d
WHERE d.id = e.dsar_id AND d.user_id = ?
`, userID).Exec(ctx)
	return err
}

func (r *Repository) MarkDSARDeletionExecuted(ctx context.Context, dsarID int64) error {
	_, err := r.db.NewUpdate().TableExpr("dsar_requests").
		Set("deletion_executed_at = NOW()").
		Set("updated_at = NOW()").
		Where("id = ?", dsarID).
		Exec(ctx)
	return err
}
