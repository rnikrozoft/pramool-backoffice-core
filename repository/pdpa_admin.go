package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/uptrace/bun"
)

type AdminSensitiveAccessLogRow struct {
	bun.BaseModel `bun:"table:admin_sensitive_access_log"`
	ID            int64     `bun:"id,pk,autoincrement"`
	AdminID   int       `bun:"admin_id,notnull"`
	UserID    string    `bun:"user_id,notnull"`
	FieldType string    `bun:"field_type,notnull"`
	IPAddress *string   `bun:"ip_address"`
	CreatedAt time.Time `bun:"created_at,notnull,default:current_timestamp"`
}

type DSARRequestRow struct {
	ID                 int64      `bun:"id,pk,autoincrement"`
	UserID             string     `bun:"user_id,notnull"`
	RequestType        string     `bun:"request_type,notnull"`
	Status             string     `bun:"status,notnull"`
	UserNote           *string    `bun:"user_note"`
	AdminNote          *string    `bun:"admin_note"`
	HandledByAdminID   *int       `bun:"handled_by_admin_id"`
	DueAt              *time.Time `bun:"due_at"`
	DeletionExecutedAt *time.Time `bun:"deletion_executed_at"`
	CreatedAt          time.Time  `bun:"created_at,notnull"`
	UpdatedAt          time.Time  `bun:"updated_at,notnull"`
	CompletedAt        *time.Time `bun:"completed_at"`
	FirstName          string     `bun:"first_name"`
	LastName           string     `bun:"last_name"`
	Tel                string     `bun:"tel"`
}

func (r *Repository) LogSensitiveAccess(ctx context.Context, adminID int, userID, fieldType, ip string) error {
	var ipPtr *string
	if ip != "" {
		ipPtr = &ip
	}
	_, err := r.db.NewInsert().Model(&AdminSensitiveAccessLogRow{
		AdminID:   adminID,
		UserID:    userID,
		FieldType: fieldType,
		IPAddress: ipPtr,
	}).Exec(ctx)
	return err
}

func (r *Repository) GetUserBankAccountNumber(ctx context.Context, userID string) (string, error) {
	var num sql.NullString
	err := r.db.NewRaw(`SELECT bank_account_number FROM users WHERE user_id = ?`, userID).Scan(ctx, &num)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	if !num.Valid {
		return "", nil
	}
	return num.String, nil
}

func (r *Repository) ListDSARRequests(ctx context.Context, status string, limit, offset int) ([]DSARRequestRow, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	sel := r.db.NewSelect().
		TableExpr("dsar_requests AS d").
		Join("JOIN users u ON u.user_id = d.user_id").
		ColumnExpr("d.*, u.first_name, u.last_name, u.tel")
	if status != "" && status != "all" {
		sel = sel.Where("d.status = ?", status)
	}
	total, err := sel.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []DSARRequestRow
	err = sel.OrderExpr("d.created_at DESC").Limit(limit).Offset(offset).Scan(ctx, &rows)
	return rows, int64(total), err
}

func (r *Repository) UpdateDSARRequest(ctx context.Context, id int64, status, adminNote string, adminID int) error {
	status = strings.TrimSpace(status)
	if status == "" {
		return errors.New("status is required")
	}
	res, err := r.db.NewUpdate().TableExpr("dsar_requests").
		Set("status = ?", status).
		Set("admin_note = ?", strings.TrimSpace(adminNote)).
		Set("handled_by_admin_id = ?", adminID).
		Set("updated_at = NOW()").
		Set("completed_at = CASE WHEN ? IN ('completed','rejected') THEN NOW() ELSE completed_at END", status).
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
