package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uptrace/bun"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAdminExists      = errors.New("admin already exists")
	ErrAuctionNotActive = errors.New("auction is not active")
)

type Repository struct {
	db *bun.DB
}

func New(db *bun.DB) *Repository {
	return &Repository{db: db}
}

type adminRow struct {
	bun.BaseModel `bun:"table:admin_users"`
	AdminID      int       `bun:"admin_id,pk,autoincrement"`
	Email        string    `bun:"email"`
	PasswordHash string    `bun:"password_hash"`
	DisplayName  string    `bun:"display_name"`
	CreatedAt    time.Time `bun:"created_at"`
}

func (r *Repository) CountAdmins(ctx context.Context) (int64, error) {
	n, err := r.db.NewSelect().TableExpr("admin_users").Count(ctx)
	return int64(n), err
}

func (r *Repository) CreateAdmin(ctx context.Context, email, password, displayName string) (*adminRow, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	row := &adminRow{
		Email:        strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: string(hash),
		DisplayName:  strings.TrimSpace(displayName),
	}
	err = r.db.NewInsert().
		Model(row).
		Returning("admin_id", "email", "password_hash", "display_name", "created_at").
		Scan(ctx, row)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (r *Repository) AuthenticateAdmin(ctx context.Context, email, password string) (*adminRow, error) {
	row := new(adminRow)
	err := r.db.NewSelect().TableExpr("admin_users").
		Column("admin_id", "email", "password_hash", "display_name", "created_at").
		Where("email = ?", strings.ToLower(strings.TrimSpace(email))).
		Scan(ctx, row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(row.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}
	return row, nil
}

func (r *Repository) GetAdminByID(ctx context.Context, adminID int) (*adminRow, error) {
	row := new(adminRow)
	err := r.db.NewSelect().TableExpr("admin_users").
		Column("admin_id", "email", "password_hash", "display_name", "created_at").
		Where("admin_id = ?", adminID).
		Scan(ctx, row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return row, nil
}

func (r *Repository) CountUsers(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.NewRaw(`SELECT COUNT(*)::bigint FROM users`).Scan(ctx, &n)
	return n, err
}

type AuctionListRow struct {
	AuctionID       string     `bun:"auction_id"`
	Title           string     `bun:"title"`
	SellerID        string     `bun:"seller_id"`
	SellerFirst     string     `bun:"seller_first"`
	SellerLast      string     `bun:"seller_last"`
	WinnerID        *string    `bun:"winner_id"`
	WinnerFirst     *string    `bun:"winner_first"`
	WinnerLast      *string    `bun:"winner_last"`
	Status          string     `bun:"status"`
	CurrentBid      int64      `bun:"current_bid"`
	EndAt           time.Time  `bun:"end_at"`
	SellerShippedAt *time.Time `bun:"seller_shipped_at"`
	BuyerReceivedAt *time.Time `bun:"buyer_received_at"`
	ShipmentStatus  string     `bun:"shipment_status"`
	CarrierName     *string    `bun:"carrier_name"`
	TrackingNumber  *string    `bun:"tracking_number"`
}

func (r *Repository) auctionSelectBase() *bun.SelectQuery {
	return r.db.NewSelect().
		TableExpr("auctions AS a").
		Join("LEFT JOIN users AS su ON su.user_id = a.seller_id").
		Join("LEFT JOIN users AS wu ON wu.user_id = a.winner_id")
}

func (r *Repository) auctionListColumns(sel *bun.SelectQuery) *bun.SelectQuery {
	return sel.
		Column(
			"a.auction_id", "a.title", "a.seller_id", "a.winner_id",
			"a.status", "a.current_bid", "a.end_at",
			"a.seller_shipped_at", "a.buyer_received_at",
			"a.shipment_status", "a.carrier_name", "a.tracking_number",
		).
		ColumnExpr("su.first_name AS seller_first").
		ColumnExpr("su.last_name AS seller_last").
		ColumnExpr("wu.first_name AS winner_first").
		ColumnExpr("wu.last_name AS winner_last")
}

func (r *Repository) CountActiveAuctions(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.NewRaw(`
		SELECT COUNT(*)::bigint FROM auctions
		WHERE status = 'active' AND end_at > NOW()
	`).Scan(ctx, &n)
	return n, err
}

func auctionSearch(sel *bun.SelectQuery, q string) *bun.SelectQuery {
	q = strings.TrimSpace(q)
	if q == "" {
		return sel
	}
	pattern := "%" + q + "%"
	return sel.Where(`(
		a.auction_id ILIKE ? OR a.title ILIKE ? OR a.seller_id ILIKE ? OR
		su.first_name ILIKE ? OR su.last_name ILIKE ? OR
		COALESCE(a.winner_id::text, '') ILIKE ? OR COALESCE(wu.first_name, '') ILIKE ? OR COALESCE(wu.last_name, '') ILIKE ? OR
		COALESCE(a.tracking_number, '') ILIKE ? OR COALESCE(a.carrier_name, '') ILIKE ?
	)`, pattern, pattern, pattern, pattern, pattern, pattern, pattern, pattern, pattern, pattern)
}

func (r *Repository) ListAuctions(ctx context.Context, scope, q string, limit, offset int, sort ListSort) ([]AuctionListRow, int64, error) {
	sel := r.auctionSelectBase()
	switch scope {
	case "active":
		sel = sel.Where("a.status = ? AND a.end_at > NOW()", "active")
	case "pending_ship":
		sel = sel.Where(`a.status IN ('closed', 'ended') AND a.winner_id IS NOT NULL AND a.seller_shipped_at IS NULL
			AND a.buyer_escrow_refunded_at IS NULL AND a.seller_payout_at IS NULL`)
	case "pending_confirm":
		sel = sel.Where("a.seller_shipped_at IS NOT NULL AND a.buyer_received_at IS NULL")
	case "shipments":
		sel = sel.Where("a.winner_id IS NOT NULL AND (a.seller_shipped_at IS NOT NULL OR a.tracking_number IS NOT NULL OR a.shipment_status <> 'pending')")
	default:
		// all settled/ended with winner for general listing
	}
	sel = auctionSearch(sel, q)

	total, err := sel.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	var rows []AuctionListRow
	err = r.auctionListColumns(sel).
		OrderExpr(sort.SQL()).
		Limit(limit).
		Offset(offset).
		Scan(ctx, &rows)
	return rows, int64(total), err
}

func (r *Repository) CountPendingShip(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.NewRaw(`
		SELECT COUNT(*)::bigint FROM auctions
		WHERE status IN ('closed', 'ended') AND winner_id IS NOT NULL AND seller_shipped_at IS NULL
		  AND buyer_escrow_refunded_at IS NULL AND seller_payout_at IS NULL
	`).Scan(ctx, &n)
	return n, err
}

func (r *Repository) CountPendingConfirm(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.NewRaw(`
		SELECT COUNT(*)::bigint FROM auctions
		WHERE seller_shipped_at IS NOT NULL AND buyer_received_at IS NULL
	`).Scan(ctx, &n)
	return n, err
}

type ShipmentEventRow struct {
	bun.BaseModel `bun:"table:auction_shipment_events"`
	EventID   int64     `bun:"event_id,pk,autoincrement"`
	AuctionID string    `bun:"auction_id"`
	Status    string    `bun:"status"`
	Location  *string   `bun:"location"`
	Note      *string   `bun:"note"`
	CreatedAt time.Time `bun:"created_at"`
}

func (r *Repository) GetAuctionShipment(ctx context.Context, auctionID string) (*AuctionListRow, []ShipmentEventRow, error) {
	row := new(AuctionListRow)
	err := r.auctionListColumns(r.auctionSelectBase().
		Where("a.auction_id = ?", auctionID)).
		Scan(ctx, row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, ErrNotFound
		}
		return nil, nil, err
	}
	var events []ShipmentEventRow
	err = r.db.NewSelect().TableExpr("auction_shipment_events").
		Column("event_id", "auction_id", "status", "location", "note", "created_at").
		Where("auction_id = ?", auctionID).
		OrderExpr("created_at DESC").
		Scan(ctx, &events)
	if err != nil {
		return nil, nil, err
	}
	return row, events, nil
}

func (r *Repository) UpdateShipment(ctx context.Context, auctionID string, carrier, tracking, status, location, note string) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().TableExpr("auctions").
			Set("carrier_name = ?", nullIfEmpty(carrier)).
			Set("tracking_number = ?", nullIfEmpty(tracking)).
			Set("shipment_status = ?", status).
			Set("updated_at = NOW()").
			Where("auction_id = ?", auctionID).
			Exec(ctx)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return ErrNotFound
		}
		if status == "" {
			return nil
		}
		ev := &ShipmentEventRow{
			AuctionID: auctionID,
			Status:    status,
		}
		if location != "" {
			ev.Location = &location
		}
		if note != "" {
			ev.Note = &note
		}
		_, err = tx.NewInsert().Model(ev).Exec(ctx)
		return err
	})
}

func nullIfEmpty(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.TrimSpace(s)
}

type CategoryRow struct {
	bun.BaseModel `bun:"table:product_categories"`
	CategoryID int       `bun:"category_id,pk,autoincrement"`
	Name       string    `bun:"name"`
	SortOrder  int       `bun:"sort_order"`
	IsActive   bool      `bun:"is_active"`
	IsSystem   bool      `bun:"is_system"`
	CreatedAt  time.Time `bun:"created_at"`
	UpdatedAt  time.Time `bun:"updated_at"`
}

func (r *Repository) ListCategories(ctx context.Context, activeOnly bool) ([]CategoryRow, error) {
	var rows []CategoryRow
	sel := r.db.NewSelect().TableExpr("product_categories")
	if activeOnly {
		sel = sel.Where("is_active = TRUE OR is_system = TRUE")
	}
	err := sel.
		Column("category_id", "name", "sort_order", "is_active", "is_system", "created_at", "updated_at").
		OrderExpr("sort_order ASC, name ASC").
		Scan(ctx, &rows)
	return rows, err
}

func (r *Repository) CreateCategory(ctx context.Context, name string, sortOrder int) (*CategoryRow, error) {
	row := &CategoryRow{Name: strings.TrimSpace(name), SortOrder: sortOrder, IsActive: true}
	err := r.db.NewInsert().
		Model(row).
		Returning("category_id", "name", "sort_order", "is_active", "created_at", "updated_at").
		Scan(ctx, row)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (r *Repository) UpdateCategory(ctx context.Context, id int, name *string, sortOrder *int, isActive *bool) (*CategoryRow, error) {
	q := r.db.NewUpdate().TableExpr("product_categories").Where("category_id = ?", id).Set("updated_at = NOW()")
	if name != nil {
		q = q.Set("name = ?", strings.TrimSpace(*name))
	}
	if sortOrder != nil {
		q = q.Set("sort_order = ?", *sortOrder)
	}
	if isActive != nil {
		q = q.Set("is_active = ?", *isActive)
	}
	res, err := q.Exec(ctx)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	row := new(CategoryRow)
	err = r.db.NewSelect().TableExpr("product_categories").
		Column("category_id", "name", "sort_order", "is_active", "is_system", "created_at", "updated_at").
		Where("category_id = ?", id).
		Scan(ctx, row)
	return row, err
}

func FormatPerson(first, last string) string {
	return strings.TrimSpace(strings.TrimSpace(first) + " " + strings.TrimSpace(last))
}

func ValidateShipmentStatus(s string) error {
	switch strings.TrimSpace(s) {
	case "pending", "seller_shipped", "in_transit", "delivered", "received":
		return nil
	case "":
		return nil
	default:
		return fmt.Errorf("invalid shipment status")
	}
}
