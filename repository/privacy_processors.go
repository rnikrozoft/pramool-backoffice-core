package repository

import (
	"context"
	"errors"
	"time"

	"github.com/uptrace/bun"
)

type DataProcessorRow struct {
	bun.BaseModel  `bun:"table:data_processors"`
	ProcessorID    int     `bun:"processor_id,pk,autoincrement"`
	Name           string  `bun:"name,notnull"`
	Purpose        string  `bun:"purpose,notnull"`
	DataCategories string  `bun:"data_categories,notnull"`
	Location       string  `bun:"location,notnull"`
	PrivacyURL     *string `bun:"privacy_url"`
	DPAStatus      string  `bun:"dpa_status,notnull"`
	IsActive       bool      `bun:"is_active,notnull"`
	SortOrder      int       `bun:"sort_order,notnull"`
	UpdatedAt      time.Time `bun:"updated_at,notnull,default:current_timestamp"`
}

func (r *Repository) ListDataProcessors(ctx context.Context) ([]DataProcessorRow, error) {
	var rows []DataProcessorRow
	err := r.db.NewSelect().TableExpr("data_processors").
		OrderExpr("sort_order ASC, processor_id ASC").
		Scan(ctx, &rows)
	return rows, err
}

func (r *Repository) CreateDataProcessor(ctx context.Context, row DataProcessorRow) (*DataProcessorRow, error) {
	_, err := r.db.NewInsert().Model(&row).Returning("*").Exec(ctx)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) UpdateDataProcessor(ctx context.Context, id int, row DataProcessorRow) error {
	res, err := r.db.NewUpdate().TableExpr("data_processors").
		Set("name = ?", row.Name).
		Set("purpose = ?", row.Purpose).
		Set("data_categories = ?", row.DataCategories).
		Set("location = ?", row.Location).
		Set("privacy_url = ?", row.PrivacyURL).
		Set("dpa_status = ?", row.DPAStatus).
		Set("is_active = ?", row.IsActive).
		Set("sort_order = ?", row.SortOrder).
		Set("updated_at = NOW()").
		Where("processor_id = ?", id).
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

func (r *Repository) DeleteDataProcessor(ctx context.Context, id int) error {
	res, err := r.db.NewDelete().TableExpr("data_processors").Where("processor_id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

var ErrProcessorInUse = errors.New("processor in use")
