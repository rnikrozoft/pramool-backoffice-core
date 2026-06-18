package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rnikrozoft/pramool-backoffice-core/internal/liveauction"
	"github.com/rnikrozoft/pramool-backoffice-core/internal/walletclient"
	"github.com/rnikrozoft/pramool-backoffice-core/model"
	"github.com/rnikrozoft/pramool-backoffice-core/model/dto"
	"github.com/rnikrozoft/pramool-backoffice-core/internal/mask"
	"github.com/rnikrozoft/pramool-backoffice-core/internal/nationalid"
	"github.com/rnikrozoft/pramool-backoffice-core/repository"
)

var ErrSystemCategoryModify = errors.New("system category cannot be modified")

func sellerReviewAvgRating(starPoints int64, reviewCount int) float64 {
	if reviewCount <= 0 {
		return 0
	}
	avg := float64(starPoints) / float64(reviewCount) / 2.0
	if avg < 0 {
		avg = 0
	}
	if avg > 5 {
		avg = 5
	}
	return math.Round(avg*10) / 10
}

var (
	userSortColumns = map[string]string{
		"user_id":    "u.user_id",
		"name":       "u.first_name",
		"tel":        "u.tel",
		"email":      "u.email",
		"credit":     "u.credit",
		"created_at": "u.created_at",
		"status":     "u.suspended_at",
	}
	auctionSortColumns = map[string]string{
		"auction_id":        "a.auction_id",
		"title":             "a.title",
		"seller":            "su.first_name",
		"current_bid":       "a.current_bid",
		"end_at":            "a.end_at",
		"status":            "a.status",
		"winner":            "wu.first_name",
		"seller_shipped_at": "a.seller_shipped_at",
		"shipment_status":   "a.shipment_status",
		"tracking_number":   "a.tracking_number",
		"carrier_name":      "a.carrier_name",
	}
	moneyFlowSortColumns = map[string]string{
		"created_at":  "created_at",
		"entry_type":  "entry_type",
		"user":        "user_name",
		"user_id":     "user_id",
		"amount":      "ledger_amount",
		"status":      "status",
		"auction_id":  "auction_id",
	}
	reportSortColumns = map[string]string{
		"report_count": "report_count",
		"report_id":    "report_id",
		"auction_id":   "auction_id",
		"title":        "auction_title",
		"seller":       "seller_first",
		"created_at":   "created_at",
		"status":       "status",
	}
	appealSortColumns = map[string]string{
		"appeal_id":  "a.appeal_id",
		"user":       "u.first_name",
		"created_at": "a.created_at",
		"status":     "a.status",
	}
	moderationSortColumns = map[string]string{
		"created_at":  "m.created_at",
		"action_type": "m.action_type",
		"admin":       "au.display_name",
		"target_id":   "m.target_id",
	}
)

type Service struct {
	repo         *repository.Repository
	jwtSecret    string
	walletClient *walletclient.Client
}

func New(repo *repository.Repository, jwtSecret string, walletClient *walletclient.Client) *Service {
	return &Service{
		repo:         repo,
		jwtSecret:    jwtSecret,
		walletClient: walletClient,
	}
}

func (s *Service) issueToken(adminID int, email string, ttl time.Duration) (string, error) {
	claims := model.AdminClaims{
		AdminID:  adminID,
		Email:    email,
		TokenUse: model.TokenUseAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", adminID),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.jwtSecret))
}

func (s *Service) Bootstrap(ctx context.Context, req dto.BootstrapRequest) (*dto.LoginResponse, string, error) {
	n, err := s.repo.CountAdmins(ctx)
	if err != nil {
		return nil, "", err
	}
	if n > 0 {
		return nil, "", repository.ErrAdminExists
	}
	if strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Password) == "" {
		return nil, "", errors.New("email and password required")
	}
	admin, err := s.repo.CreateAdmin(ctx, req.Email, req.Password, req.DisplayName)
	if err != nil {
		return nil, "", err
	}
	token, err := s.issueToken(admin.AdminID, admin.Email, 24*time.Hour)
	if err != nil {
		return nil, "", err
	}
	return &dto.LoginResponse{
		AdminID:     admin.AdminID,
		Email:       admin.Email,
		DisplayName: admin.DisplayName,
	}, token, nil
}

func (s *Service) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, string, error) {
	admin, err := s.repo.AuthenticateAdmin(ctx, req.Email, req.Password)
	if err != nil {
		return nil, "", err
	}
	token, err := s.issueToken(admin.AdminID, admin.Email, 24*time.Hour)
	if err != nil {
		return nil, "", err
	}
	return &dto.LoginResponse{
		AdminID:     admin.AdminID,
		Email:       admin.Email,
		DisplayName: admin.DisplayName,
	}, token, nil
}

func (s *Service) Me(ctx context.Context, adminID int) (*dto.LoginResponse, error) {
	admin, err := s.repo.GetAdminByID(ctx, adminID)
	if err != nil {
		return nil, err
	}
	return &dto.LoginResponse{
		AdminID:     admin.AdminID,
		Email:       admin.Email,
		DisplayName: admin.DisplayName,
	}, nil
}

func (s *Service) DashboardStats(ctx context.Context) (*dto.DashboardStatsResponse, error) {
	users, err := s.repo.CountUsers(ctx)
	if err != nil {
		return nil, err
	}
	active, err := s.repo.CountActiveAuctions(ctx)
	if err != nil {
		return nil, err
	}
	pendingShip, err := s.repo.CountPendingShip(ctx)
	if err != nil {
		return nil, err
	}
	pendingConfirm, err := s.repo.CountPendingConfirm(ctx)
	if err != nil {
		return nil, err
	}
	platformRev, err := s.walletClient.PlatformRevenue(ctx)
	if err != nil {
		return nil, err
	}
	return &dto.DashboardStatsResponse{
		UserCount:             users,
		ActiveAuctionCount:    active,
		PendingShipCount:      pendingShip,
		PendingConfirmCount:   pendingConfirm,
		PlatformRevenueBaht:   platformRev.TotalPlatformShareBaht,
		PlatformWithdrawnBaht: platformRev.TotalWithdrawnBaht,
		PlatformAvailableBaht: platformRev.AvailableBalanceBaht,
	}, nil
}

func (s *Service) ListUsers(ctx context.Context, q, sortKey, order string, limit, offset int, creditDebtOnly bool) (*dto.UserListResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	sort := repository.ParseListSort(sortKey, order, userSortColumns, "u.created_at")
	rows, total, err := s.repo.ListUsers(ctx, q, limit, offset, sort, creditDebtOnly)
	if err != nil {
		return nil, err
	}
	items := make([]dto.UserListItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, dto.UserListItem{
			UserID:      r.UserID,
			Tel:         r.Tel,
			FirstName:   r.FirstName,
			LastName:    r.LastName,
			Email:       r.Email,
			Credit:      r.Credit,
			CreatedAt:   r.CreatedAt.Format(time.RFC3339),
			IsSuspended: r.SuspendedAt != nil,
		})
	}
	return &dto.UserListResponse{Total: total, Limit: limit, Offset: offset, Items: items}, nil
}

func (s *Service) GetUserDetail(ctx context.Context, userID string) (*dto.UserDetailResponse, error) {
	row, err := s.repo.GetUserDetail(ctx, strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	nationalID := ""
	nationalIDMasked := false
	if row.NationalIDEnc != nil && strings.TrimSpace(*row.NationalIDEnc) != "" {
		nationalIDMasked = true
		if plain, err := nationalid.Decrypt(*row.NationalIDEnc); err == nil && plain != "" {
			nationalID = mask.NationalID(plain)
		} else {
			nationalID = "*************"
		}
	}
	resp := &dto.UserDetailResponse{
		UserID:               row.UserID,
		NationalID:           nationalID,
		NationalIDMasked:     nationalIDMasked,
		UserIDMasked:         false,
		Tel:                  mask.Phone(row.Tel),
		TelMasked:            strings.TrimSpace(row.Tel) != "",
		FirstName:            row.FirstName,
		LastName:             row.LastName,
		Email:                row.Email,
		Facebook:             row.Facebook,
		Credit:               row.Credit,
		AddressPrimary:       row.AddressPrimary,
		Address:              row.Address,
		Soi:                  row.Soi,
		Road:                 row.Road,
		SubDistrict:          row.SubDistrict,
		District:             row.District,
		Province:             row.Province,
		ZipCode:              row.ZipCode,
		ReputationPoints:      row.ReputationPoints,
		SellerReviewAvgRating: sellerReviewAvgRating(row.ReputationPoints, row.SellerReviewCount),
		SellerReviewCount:     row.SellerReviewCount,
		SellerNoShipCount:    row.SellerNoShipCount,
		IsSuspended:            row.SuspendedAt != nil,
		CreatedAt:              row.CreatedAt.Format(time.RFC3339),
		UpdatedAt:            row.UpdatedAt.Format(time.RFC3339),
		ActiveSellerAuctions: row.ActiveSellerAuctions,
		ActiveBidAuctions:    row.ActiveBidAuctions,
		TotalAuctionsListed:  row.TotalAuctionsListed,
		PendingSellerShip:    row.PendingSellerShip,
		PendingBuyerConfirm:  row.PendingBuyerConfirm,
	}
	if row.BankCode != nil {
		resp.BankCode = *row.BankCode
	}
	if row.BankNameTH != nil {
		resp.BankName = *row.BankNameTH
	}
	if row.BankAccountName != nil {
		resp.BankAccountName = *row.BankAccountName
	}
	if row.BankAccountNumber != nil {
		resp.BankAccountNumber = mask.BankAccountNumber(*row.BankAccountNumber)
		resp.BankAccountMasked = *row.BankAccountNumber != ""
	}
	if row.OmiseRecipientID != nil {
		resp.OmiseRecipientID = *row.OmiseRecipientID
	}
	if row.SuspendedAt != nil {
		resp.SuspendedAt = row.SuspendedAt.Format(time.RFC3339)
	}
	if row.SuspendedReason != nil {
		resp.SuspendedReason = *row.SuspendedReason
	}
	if row.SuspendedByAdminID != nil {
		resp.SuspendedByAdminID = *row.SuspendedByAdminID
	}
	if row.RestrictedUntil != nil {
		resp.RestrictedUntil = row.RestrictedUntil.Format(time.RFC3339)
	}
	if row.RestrictedReason != nil {
		resp.RestrictedReason = *row.RestrictedReason
	}
	if row.PostingRestrictedUntil != nil {
		resp.PostingRestrictedUntil = row.PostingRestrictedUntil.Format(time.RFC3339)
	}
	if row.PostingRestrictedReason != nil {
		resp.PostingRestrictedReason = *row.PostingRestrictedReason
	}
	if row.DeletedAt != nil {
		resp.IsDeleted = true
	}
	if row.AnonymizedAt != nil {
		resp.AnonymizedAt = row.AnonymizedAt.Format(time.RFC3339)
	}
	return resp, nil
}

func (s *Service) SuspendUser(ctx context.Context, adminID int, userID string, req dto.SuspendUserRequest) (*dto.SuspendUserResponse, error) {
	if strings.TrimSpace(req.Reason) == "" {
		return nil, errors.New("reason is required")
	}
	result, err := s.repo.SuspendUser(ctx, userID, adminID, req.Reason)
	if err != nil {
		return nil, err
	}
	liveauction.ClearAuctions(ctx, result.ClosedAuctionIDs)
	return &dto.SuspendUserResponse{
		OK:                            true,
		ClosedWithoutBids:             result.ClosedWithoutBids,
		ClosedWithRefunds:             result.ClosedWithRefunds,
		RefundedBidderCount:           result.RefundedBidderCount,
		RefundedBidderBaht:            result.RefundedBidderBaht,
		RefundedSellerListingBaht: result.RefundedSellerListingBaht,
		ClosedAuctionIDs:          result.ClosedAuctionIDs,
	}, nil
}

func (s *Service) UnsuspendUser(ctx context.Context, adminID int, userID string) error {
	return s.repo.UnsuspendUser(ctx, userID, adminID)
}

func (s *Service) ListAuctions(ctx context.Context, scope, q, sortKey, order string, limit, offset int) (*dto.AuctionListResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	sort := repository.ParseListSort(sortKey, order, auctionSortColumns, "a.end_at")
	rows, total, err := s.repo.ListAuctions(ctx, scope, q, limit, offset, sort)
	if err != nil {
		return nil, err
	}
	items := make([]dto.AuctionListItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, mapAuctionRow(r))
	}
	return &dto.AuctionListResponse{Total: total, Limit: limit, Offset: offset, Items: items}, nil
}

func mapAuctionRow(r repository.AuctionListRow) dto.AuctionListItem {
	item := dto.AuctionListItem{
		AuctionID:  r.AuctionID,
		Title:      r.Title,
		SellerID:   r.SellerID,
		SellerName: repository.FormatPerson(r.SellerFirst, r.SellerLast),
		Status:     r.Status,
		CurrentBid: r.CurrentBid,
		EndAt:      r.EndAt.Format(time.RFC3339),
		ShipmentStatus: r.ShipmentStatus,
	}
	if r.WinnerID != nil {
		item.WinnerID = *r.WinnerID
	}
	if r.WinnerFirst != nil && r.WinnerLast != nil {
		item.WinnerName = repository.FormatPerson(*r.WinnerFirst, *r.WinnerLast)
	}
	if r.SellerShippedAt != nil {
		item.SellerShippedAt = r.SellerShippedAt.Format(time.RFC3339)
	}
	if r.BuyerReceivedAt != nil {
		item.BuyerReceivedAt = r.BuyerReceivedAt.Format(time.RFC3339)
	}
	if r.CarrierName != nil {
		item.CarrierName = *r.CarrierName
	}
	if r.TrackingNumber != nil {
		item.TrackingNumber = *r.TrackingNumber
	}
	return item
}

func (s *Service) GetShipment(ctx context.Context, auctionID string) (*dto.ShipmentDetailResponse, error) {
	row, events, err := s.repo.GetAuctionShipment(ctx, auctionID)
	if err != nil {
		return nil, err
	}
	resp := &dto.ShipmentDetailResponse{
		AuctionListItem: mapAuctionRow(*row),
		Events:          make([]dto.ShipmentEventItem, 0, len(events)),
	}
	for _, e := range events {
		ev := dto.ShipmentEventItem{
			EventID:   e.EventID,
			Status:    e.Status,
			CreatedAt: e.CreatedAt.Format(time.RFC3339),
		}
		if e.Location != nil {
			ev.Location = *e.Location
		}
		if e.Note != nil {
			ev.Note = *e.Note
		}
		resp.Events = append(resp.Events, ev)
	}
	return resp, nil
}

func (s *Service) UpdateShipment(ctx context.Context, auctionID string, req dto.UpdateShipmentRequest) error {
	status := strings.TrimSpace(req.ShipmentStatus)
	if status == "" {
		status = "in_transit"
	}
	if err := repository.ValidateShipmentStatus(status); err != nil {
		return err
	}
	return s.repo.UpdateShipment(ctx, auctionID, req.CarrierName, req.TrackingNumber, status, req.Location, req.Note)
}

func (s *Service) ListCategories(ctx context.Context, activeOnly bool) (*dto.CategoryListResponse, error) {
	rows, err := s.repo.ListCategories(ctx, activeOnly)
	if err != nil {
		return nil, err
	}
	items := make([]dto.CategoryItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, categoryItemFromRow(r))
	}
	return &dto.CategoryListResponse{Items: items}, nil
}

func (s *Service) CreateCategory(ctx context.Context, req dto.CreateCategoryRequest) (*dto.CategoryItem, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name required")
	}
	row, err := s.repo.CreateCategory(ctx, req.Name, req.SortOrder)
	if err != nil {
		return nil, err
	}
	return ptr(categoryItemFromRow(*row)), nil
}

func categoryItemFromRow(r repository.CategoryRow) dto.CategoryItem {
	return dto.CategoryItem{
		CategoryID: r.CategoryID,
		Name:       r.Name,
		SortOrder:  r.SortOrder,
		IsActive:   r.IsActive,
		IsSystem:   r.IsSystem,
	}
}

func (s *Service) UpdateCategory(ctx context.Context, id int, req dto.UpdateCategoryRequest) (*dto.CategoryItem, error) {
	cat, err := s.repo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if cat.IsSystem {
		if req.Name != nil && strings.TrimSpace(*req.Name) != cat.Name {
			return nil, ErrSystemCategoryModify
		}
		if req.IsActive != nil && !*req.IsActive {
			return nil, ErrSystemCategoryModify
		}
	}
	row, err := s.repo.UpdateCategory(ctx, id, req.Name, req.SortOrder, req.IsActive)
	if err != nil {
		return nil, err
	}
	return ptr(categoryItemFromRow(*row)), nil
}

func ptr[T any](v T) *T { return &v }

func (s *Service) DeleteCategory(ctx context.Context, id int) (int64, error) {
	return s.repo.DeleteCategory(ctx, id)
}

func (s *Service) PlatformRevenue(ctx context.Context) (*dto.PlatformRevenueResponse, error) {
	return s.walletClient.PlatformRevenue(ctx)
}

func (s *Service) PlatformWithdraw(ctx context.Context, adminID int, req dto.PlatformWithdrawRequest) (*dto.PlatformWithdrawResponse, error) {
	return s.walletClient.PlatformWithdraw(ctx, adminID, req.AmountBaht)
}

func (s *Service) ListPlatformWithdrawals(ctx context.Context) (*dto.PlatformWithdrawListResponse, error) {
	return s.walletClient.ListPlatformWithdrawals(ctx)
}

var bangkokLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return time.FixedZone("Asia/Bangkok", 7*3600)
	}
	return loc
}()

func (s *Service) UserRegistrationStats(ctx context.Context, year int) (*dto.UserRegistrationStatsResponse, error) {
	now := time.Now().In(bangkokLoc)
	if year <= 0 {
		year = now.Year()
	}
	if year < 2000 || year > now.Year()+1 {
		return nil, errors.New("invalid year")
	}

	start := time.Date(year, 1, 1, 0, 0, 0, 0, bangkokLoc)
	end := start.AddDate(1, 0, 0)

	rows, err := s.repo.CountUsersByRegistrationMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}

	countMap := make(map[string]int64, len(rows))
	for _, row := range rows {
		countMap[row.Month] = row.Count
	}

	items := make([]dto.UserRegistrationMonthItem, 0, 12)
	var total int64
	for m := 1; m <= 12; m++ {
		key := fmt.Sprintf("%d-%02d", year, m)
		count := countMap[key]
		items = append(items, dto.UserRegistrationMonthItem{Month: key, Count: count})
		total += count
	}

	return &dto.UserRegistrationStatsResponse{
		Year:  year,
		Items: items,
		Total: total,
	}, nil
}

func moneyFlowAmount(row repository.MoneyFlowRow) int64 {
	switch row.EntryType {
	case "topup":
		if row.TopupAmount != nil {
			return *row.TopupAmount
		}
	case "withdraw", "platform_withdraw":
		if row.LedgerAmount != nil {
			return *row.LedgerAmount
		}
	case "platform_fee":
		if row.LedgerAmount != nil {
			return *row.LedgerAmount
		}
	default:
		if row.LedgerAmount != nil {
			return *row.LedgerAmount
		}
	}
	return 0
}

func moneyFlowReference(row repository.MoneyFlowRow) string {
	if row.ChargeID != nil && *row.ChargeID != "" {
		return *row.ChargeID
	}
	if row.BidTxID != nil {
		return fmt.Sprintf("%d", *row.BidTxID)
	}
	if row.WithdrawalID != nil {
		return fmt.Sprintf("%d", *row.WithdrawalID)
	}
	return ""
}

func (s *Service) MoneyFlowSummary(ctx context.Context) (*dto.MoneyFlowSummaryResponse, error) {
	row, err := s.repo.MoneyFlowSummary(ctx)
	if err != nil {
		return nil, err
	}
	return &dto.MoneyFlowSummaryResponse{
		TotalUserCreditBaht:        row.TotalUserCreditBaht,
		TotalTopupCreditedBaht:     row.TotalTopupCreditedBaht,
		TotalWithdrawCompletedBaht: row.TotalWithdrawCompletedBaht,
		EscrowHeldBaht:             row.EscrowHeldBaht,
		PlatformRevenueBaht:        row.PlatformRevenueBaht,
		PlatformWithdrawnBaht:      row.PlatformWithdrawnBaht,
	}, nil
}

func (s *Service) ListMoneyFlow(ctx context.Context, q, filter, sortKey, order string, limit, offset int) (*dto.MoneyFlowListResponse, error) {
	return s.listMoneyFlow(ctx, q, filter, "", sortKey, order, limit, offset)
}

func (s *Service) ListUserTransactions(ctx context.Context, userID, q, filter, sortKey, order string, limit, offset int) (*dto.MoneyFlowListResponse, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, errors.New("user id required")
	}
	if _, err := s.repo.GetUserDetail(ctx, userID); err != nil {
		return nil, err
	}
	return s.listMoneyFlow(ctx, q, filter, userID, sortKey, order, limit, offset)
}

func (s *Service) listMoneyFlow(ctx context.Context, q, filter, userID, sortKey, order string, limit, offset int) (*dto.MoneyFlowListResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	sort := repository.ParseListSort(sortKey, order, moneyFlowSortColumns, "created_at")
	total, err := s.repo.CountMoneyFlow(ctx, q, filter, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.ListMoneyFlow(ctx, q, filter, userID, limit, offset, sort)
	if err != nil {
		return nil, err
	}
	items := mapMoneyFlowRows(rows)
	return &dto.MoneyFlowListResponse{
		Total:  total,
		Limit:  limit,
		Offset: offset,
		Items:  items,
	}, nil
}

func mapMoneyFlowRows(rows []repository.MoneyFlowRow) []dto.MoneyFlowItem {
	items := make([]dto.MoneyFlowItem, 0, len(rows))
	for _, row := range rows {
		item := dto.MoneyFlowItem{
			EntryType:   row.EntryType,
			CreatedAt:   row.CreatedAt.Format(time.RFC3339),
			Amount:      moneyFlowAmount(row),
			ReferenceID: moneyFlowReference(row),
		}
		if row.UserID != nil {
			item.UserID = *row.UserID
		}
		if row.UserName != nil {
			item.UserName = strings.TrimSpace(*row.UserName)
		}
		if row.ChargeID != nil {
			item.ChargeID = *row.ChargeID
		}
		if row.AuctionID != nil {
			item.AuctionID = *row.AuctionID
		}
		if row.AuctionTitle != nil {
			item.AuctionTitle = *row.AuctionTitle
		}
		if row.TopupPaid != nil {
			v := *row.TopupPaid
			item.TopupPaid = &v
		}
		if row.TopupFee != nil {
			v := *row.TopupFee
			item.TopupFee = &v
		}
		if row.BidAmount != nil {
			v := *row.BidAmount
			item.BidAmount = &v
		}
		if row.Status != nil {
			item.Status = *row.Status
		}
		if row.Paid != nil {
			v := *row.Paid
			item.Paid = &v
		}
		if row.Credited != nil {
			v := *row.Credited
			item.Credited = &v
		}
		if row.Note != nil {
			item.Note = *row.Note
		}
		items = append(items, item)
	}
	return items
}

func monthAggMap(rows []repository.MoneyFlowMonthAggRow) map[string]repository.MoneyFlowMonthAggRow {
	m := make(map[string]repository.MoneyFlowMonthAggRow, len(rows))
	for _, row := range rows {
		m[row.Month] = row
	}
	return m
}

func (s *Service) MoneyFlowMonthlyReport(ctx context.Context, year int) (*dto.MoneyFlowMonthlyReportResponse, error) {
	now := time.Now().In(bangkokLoc)
	if year <= 0 {
		year = now.Year()
	}
	if year < 2000 || year > now.Year()+1 {
		return nil, errors.New("invalid year")
	}

	start := time.Date(year, 1, 1, 0, 0, 0, 0, bangkokLoc)
	end := start.AddDate(1, 0, 0)

	data, err := s.repo.MoneyFlowMonthlyReportData(ctx, start, end)
	if err != nil {
		return nil, err
	}

	topupMap := monthAggMap(data.Topup)
	topupFeeMap := monthAggMap(data.TopupFee)
	withdrawMap := monthAggMap(data.Withdraw)
	platformFeeMap := monthAggMap(data.PlatformFee)
	platformWithdrawMap := monthAggMap(data.PlatformWithdraw)
	sellerPayoutMap := monthAggMap(data.SellerPayout)
	auctionTxMap := monthAggMap(data.AuctionTx)

	items := make([]dto.MoneyFlowMonthlyReportItem, 0, 12)
	var totals dto.MoneyFlowMonthlyReportTotals
	for m := 1; m <= 12; m++ {
		key := fmt.Sprintf("%d-%02d", year, m)
		item := dto.MoneyFlowMonthlyReportItem{Month: key}
		if row, ok := topupMap[key]; ok {
			item.TopupCreditedBaht = row.Amount
			item.TopupCount = row.Count
		}
		if row, ok := topupFeeMap[key]; ok {
			item.TopupFeeBaht = row.Amount
		}
		if row, ok := withdrawMap[key]; ok {
			item.WithdrawCompletedBaht = row.Amount
			item.WithdrawCount = row.Count
		}
		if row, ok := platformFeeMap[key]; ok {
			item.PlatformFeeBaht = row.Amount
			item.PlatformFeeCount = row.Count
		}
		if row, ok := platformWithdrawMap[key]; ok {
			item.PlatformWithdrawBaht = row.Amount
		}
		if row, ok := sellerPayoutMap[key]; ok {
			item.SellerPayoutBaht = row.Amount
		}
		if row, ok := auctionTxMap[key]; ok {
			item.AuctionTxCount = row.Count
		}
		items = append(items, item)
		totals.TopupCreditedBaht += item.TopupCreditedBaht
		totals.TopupCount += item.TopupCount
		totals.TopupFeeBaht += item.TopupFeeBaht
		totals.WithdrawCompletedBaht += item.WithdrawCompletedBaht
		totals.WithdrawCount += item.WithdrawCount
		totals.PlatformFeeBaht += item.PlatformFeeBaht
		totals.PlatformFeeCount += item.PlatformFeeCount
		totals.PlatformWithdrawBaht += item.PlatformWithdrawBaht
		totals.SellerPayoutBaht += item.SellerPayoutBaht
		totals.AuctionTxCount += item.AuctionTxCount
	}

	return &dto.MoneyFlowMonthlyReportResponse{
		Year:   year,
		Items:  items,
		Totals: totals,
	}, nil
}

func (s *Service) ListAuctionReports(ctx context.Context, status, q, sortKey, order string, limit, offset int) (*dto.AuctionReportListResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	sort := repository.ParseListSort(sortKey, order, reportSortColumns, "created_at")
	rows, total, err := s.repo.ListAuctionReports(ctx, status, q, limit, offset, sort)
	if err != nil {
		return nil, err
	}
	items := make([]dto.AuctionReportListItem, 0, len(rows))
	for _, r := range rows {
		item := dto.AuctionReportListItem{
			ReportCount:      r.ReportCount,
			ReportID:         r.ReportID,
			AuctionID:        r.AuctionID,
			AuctionTitle:     r.AuctionTitle,
			AuctionStatus:    r.AuctionStatus,
			AuctionTotalBids: r.AuctionTotalBids,
			SellerID:         r.SellerID,
			SellerName:       repository.FormatPerson(r.SellerFirst, r.SellerLast),
			ReporterNames:    r.ReporterNames,
			Reason:           r.Reason,
			Status:           r.Status,
			AdminID:          r.AdminID,
			CreatedAt:        r.CreatedAt.Format(time.RFC3339),
		}
		if r.AdminNote != nil {
			item.AdminNote = *r.AdminNote
		}
		if r.ResolvedAt != nil {
			item.ResolvedAt = r.ResolvedAt.Format(time.RFC3339)
		}
		items = append(items, item)
	}
	return &dto.AuctionReportListResponse{Total: total, Limit: limit, Offset: offset, Items: items}, nil
}

func (s *Service) AcceptAuctionReport(ctx context.Context, adminID int, reportID int64, req dto.ResolveReportRequest) (*dto.AcceptReportResponse, error) {
	result, err := s.repo.AcceptAuctionReport(ctx, reportID, adminID, req.AdminNote)
	if err != nil {
		return nil, err
	}
	liveauction.ClearAuctions(ctx, removedAuctionIDs(result))
	return mapAcceptReportResult(result), nil
}

func (s *Service) AdminRemoveActiveAuction(ctx context.Context, adminID int, auctionID string, req dto.ResolveReportRequest) (*dto.AcceptReportResponse, error) {
	result, err := s.repo.AdminRemoveActiveAuction(ctx, auctionID, adminID, req.AdminNote)
	if err != nil {
		return nil, err
	}
	liveauction.ClearAuctions(ctx, removedAuctionIDs(result))
	return mapAcceptReportResult(result), nil
}

func removedAuctionIDs(result *repository.AcceptReportResult) []string {
	if len(result.RemovedAuctionIDs) > 0 {
		return result.RemovedAuctionIDs
	}
	if result.AuctionID != "" {
		return []string{result.AuctionID}
	}
	return nil
}

func mapAcceptReportResult(result *repository.AcceptReportResult) *dto.AcceptReportResponse {
	return &dto.AcceptReportResponse{
		OK:                        true,
		AuctionID:                 result.AuctionID,
		RemovedAuctionCount:       len(result.RemovedAuctionIDs),
		RefundedBidderCount:       result.RefundedBidderCount,
		RefundedBidderBaht:        result.RefundedBidderBaht,
		RefundedSellerListingBaht: result.RefundedSellerListingBaht,
		PenalizedBidderCount:      result.PenalizedBidderCount,
		RewardedReporterCount:     result.RewardedReporterCount,
		RewardedReporterBaht:      result.RewardedReporterBaht,
	}
}

func (s *Service) RejectAuctionReport(ctx context.Context, adminID int, reportID int64, req dto.ResolveReportRequest) error {
	return s.repo.RejectAuctionReport(ctx, reportID, adminID, req.AdminNote)
}

func (s *Service) ListRestrictionAppeals(ctx context.Context, status, q, sortKey, order string, limit, offset int) (*dto.RestrictionAppealListResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	sort := repository.ParseListSort(sortKey, order, appealSortColumns, "a.created_at")
	rows, total, err := s.repo.ListRestrictionAppeals(ctx, status, q, limit, offset, sort)
	if err != nil {
		return nil, err
	}
	items := make([]dto.RestrictionAppealListItem, 0, len(rows))
	for _, r := range rows {
		item := dto.RestrictionAppealListItem{
			AppealID:         r.AppealID,
			UserID:           r.UserID,
			UserName:         repository.FormatPerson(r.UserFirst, r.UserLast),
			UserTel:          r.UserTel,
			Reason:           r.Reason,
			Status:           r.Status,
			RestrictedReason: r.RestrictedReason,
			ReputationPoints: r.ReputationPoints,
			CreatedAt:        r.CreatedAt.Format(time.RFC3339),
		}
		if r.RestrictedUntil != nil {
			item.RestrictedUntil = r.RestrictedUntil.Format(time.RFC3339)
		}
		if r.ResolvedAt != nil {
			item.ResolvedAt = r.ResolvedAt.Format(time.RFC3339)
		}
		if r.AdminNote != nil {
			item.AdminNote = *r.AdminNote
		}
		items = append(items, item)
	}
	return &dto.RestrictionAppealListResponse{Total: total, Limit: limit, Offset: offset, Items: items}, nil
}

func (s *Service) AcceptRestrictionAppeal(ctx context.Context, adminID int, appealID int64, req dto.ResolveReportRequest) error {
	return s.repo.AcceptRestrictionAppeal(ctx, appealID, adminID, req.AdminNote)
}

func (s *Service) RejectRestrictionAppeal(ctx context.Context, adminID int, appealID int64, req dto.ResolveReportRequest) error {
	return s.repo.RejectRestrictionAppeal(ctx, appealID, adminID, req.AdminNote)
}

func moderationMonthAggMap(rows []repository.ModerationMonthAggRow) map[string]map[string]int64 {
	m := make(map[string]map[string]int64, len(rows))
	for _, row := range rows {
		if m[row.Month] == nil {
			m[row.Month] = make(map[string]int64)
		}
		m[row.Month][row.ActionType] = row.Count
	}
	return m
}

func (s *Service) ListModerationActions(ctx context.Context, actionType, q, sortKey, order string, limit, offset int) (*dto.ModerationActionListResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	sort := repository.ParseListSort(sortKey, order, moderationSortColumns, "m.created_at")
	rows, total, err := s.repo.ListModerationActions(ctx, actionType, q, limit, offset, sort)
	if err != nil {
		return nil, err
	}
	items := make([]dto.ModerationActionListItem, 0, len(rows))
	for _, r := range rows {
		item := dto.ModerationActionListItem{
			ActionID:   r.ActionID,
			AdminID:    r.AdminID,
			AdminName:  r.AdminName,
			ActionType: r.ActionType,
			TargetType: r.TargetType,
			TargetID:   r.TargetID,
			Summary:    r.Summary,
			CreatedAt:  r.CreatedAt.Format(time.RFC3339),
		}
		if r.Note != nil {
			item.AdminNote = *r.Note
		}
		items = append(items, item)
	}
	return &dto.ModerationActionListResponse{Total: total, Limit: limit, Offset: offset, Items: items}, nil
}

func (s *Service) ModerationMonthlyReport(ctx context.Context, year int) (*dto.ModerationMonthlyReportResponse, error) {
	now := time.Now().In(bangkokLoc)
	if year <= 0 {
		year = now.Year()
	}
	if year < 2000 || year > now.Year()+1 {
		return nil, errors.New("invalid year")
	}

	start := time.Date(year, 1, 1, 0, 0, 0, 0, bangkokLoc)
	end := start.AddDate(1, 0, 0)

	rows, err := s.repo.ModerationActionsByMonth(ctx, start, end)
	if err != nil {
		return nil, err
	}
	agg := moderationMonthAggMap(rows)

	items := make([]dto.ModerationMonthlyReportItem, 0, 12)
	var totals dto.ModerationMonthlyReportTotals
	for m := 1; m <= 12; m++ {
		key := fmt.Sprintf("%d-%02d", year, m)
		counts := agg[key]
		item := dto.ModerationMonthlyReportItem{Month: key}
		if counts != nil {
			item.ReportAccept = counts[repository.ModActionReportAccept]
			item.ReportReject = counts[repository.ModActionReportReject]
			item.AdminRemoveAuction = counts[repository.ModActionAdminRemoveAuction]
			item.AppealAccept = counts[repository.ModActionAppealAccept]
			item.AppealReject = counts[repository.ModActionAppealReject]
			item.UserSuspend = counts[repository.ModActionUserSuspend]
			item.UserUnsuspend = counts[repository.ModActionUserUnsuspend]
		}
		item.Total = item.ReportAccept + item.ReportReject + item.AdminRemoveAuction +
			item.AppealAccept + item.AppealReject + item.UserSuspend + item.UserUnsuspend
		items = append(items, item)
		totals.ReportAccept += item.ReportAccept
		totals.ReportReject += item.ReportReject
		totals.AdminRemoveAuction += item.AdminRemoveAuction
		totals.AppealAccept += item.AppealAccept
		totals.AppealReject += item.AppealReject
		totals.UserSuspend += item.UserSuspend
		totals.UserUnsuspend += item.UserUnsuspend
		totals.Total += item.Total
	}

	return &dto.ModerationMonthlyReportResponse{
		Year:   year,
		Items:  items,
		Totals: totals,
	}, nil
}
