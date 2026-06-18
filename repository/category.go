package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/uptrace/bun"
)

const DefaultCategoryName = "อื่นๆ"

var ErrSystemCategory = errors.New("system category cannot be deleted")

type auctionCategoryRow struct {
	AuctionID string `bun:"auction_id"`
	Category  string `bun:"category"`
}

func (r *Repository) GetCategoryByID(ctx context.Context, id int) (*CategoryRow, error) {
	row := new(CategoryRow)
	err := r.db.NewSelect().TableExpr("product_categories").
		Column("category_id", "name", "sort_order", "is_active", "is_system", "created_at", "updated_at").
		Where("category_id = ?", id).
		Scan(ctx, row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return row, nil
}

func reassignCategoryTags(raw, removedName, fallback string) string {
	parts := strings.Split(raw, "|")
	out := make([]string, 0, len(parts)+1)
	seen := make(map[string]bool, len(parts)+1)
	hadRemoved := false
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t == "" {
			continue
		}
		if t == removedName {
			hadRemoved = true
			continue
		}
		if seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	if hadRemoved && !seen[fallback] {
		out = append(out, fallback)
	}
	if len(out) == 0 {
		return fallback
	}
	return strings.Join(out, "|")
}

func (r *Repository) DeleteCategory(ctx context.Context, id int) (int64, error) {
	var reassigned int64
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := new(CategoryRow)
		err := tx.NewSelect().TableExpr("product_categories").
			Column("category_id", "name", "sort_order", "is_active", "is_system", "created_at", "updated_at").
			Where("category_id = ?", id).
			For("UPDATE").
			Scan(ctx, row)
		if err != nil {
			if err == sql.ErrNoRows {
				return ErrNotFound
			}
			return err
		}
		if row.IsSystem {
			return ErrSystemCategory
		}

		var auctions []auctionCategoryRow
		err = tx.NewRaw(`
			SELECT auction_id, category
			FROM auctions
			WHERE ? = ANY(string_to_array(category, '|'))
		`, row.Name).Scan(ctx, &auctions)
		if err != nil {
			return err
		}
		for _, a := range auctions {
			next := reassignCategoryTags(a.Category, row.Name, DefaultCategoryName)
			if next == a.Category {
				continue
			}
			res, err := tx.NewUpdate().TableExpr("auctions").
				Set("category = ?", next).
				Set("updated_at = NOW()").
				Where("auction_id = ?", a.AuctionID).
				Exec(ctx)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			reassigned += n
		}

		res, err := tx.NewDelete().TableExpr("product_categories").Where("category_id = ?", id).Exec(ctx)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return ErrNotFound
		}
		return nil
	})
	return reassigned, err
}
