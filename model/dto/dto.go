package dto

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AdminID     int    `json:"admin_id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

type BootstrapRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type DashboardStatsResponse struct {
	UserCount              int64 `json:"user_count"`
	ActiveAuctionCount     int64 `json:"active_auction_count"`
	PendingShipCount       int64 `json:"pending_ship_count"`
	PendingConfirmCount    int64 `json:"pending_confirm_count"`
	PlatformRevenueBaht    int64 `json:"platform_revenue_baht"`
	PlatformWithdrawnBaht  int64 `json:"platform_withdrawn_baht"`
	PlatformAvailableBaht  int64 `json:"platform_available_baht"`
}

type UserListItem struct {
	UserID      string `json:"user_id"`
	Tel         string `json:"tel"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Credit      int64  `json:"credit"`
	CreatedAt   string `json:"created_at"`
	IsSuspended bool   `json:"is_suspended"`
}

type UserDetailResponse struct {
	UserID               string  `json:"user_id"`
	Tel                  string  `json:"tel"`
	FirstName            string  `json:"first_name"`
	LastName             string  `json:"last_name"`
	Email                string  `json:"email"`
	Facebook             string  `json:"facebook"`
	Credit               int64   `json:"credit"`
	AddressPrimary       string  `json:"address_primary"`
	Address              string  `json:"address"`
	Soi                  string  `json:"soi"`
	Road                 string  `json:"road"`
	SubDistrict          string  `json:"sub_district"`
	District             string  `json:"district"`
	Province             string  `json:"province"`
	ZipCode              string  `json:"zip_code"`
	BankCode             string  `json:"bank_code,omitempty"`
	BankName             string  `json:"bank_name,omitempty"`
	BankAccountName      string  `json:"bank_account_name,omitempty"`
	BankAccountNumber    string  `json:"bank_account_number,omitempty"`
	BankAccountMasked    bool    `json:"bank_account_number_masked,omitempty"`
	OmiseRecipientID     string  `json:"omise_recipient_id,omitempty"`
	ReputationPoints     int64   `json:"reputation_points"`
	SellerReviewAvgRating float64 `json:"seller_review_avg_rating"`
	SellerReviewCount    int     `json:"seller_review_count"`
	SellerNoShipCount    int     `json:"seller_no_ship_count"`
	IsSuspended              bool   `json:"is_suspended"`
	SuspendedAt              string `json:"suspended_at,omitempty"`
	SuspendedReason      string  `json:"suspended_reason,omitempty"`
	SuspendedByAdminID   int     `json:"suspended_by_admin_id,omitempty"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
	ActiveSellerAuctions int64   `json:"active_seller_auctions"`
	ActiveBidAuctions    int64   `json:"active_bid_auctions"`
	TotalAuctionsListed  int64   `json:"total_auctions_listed"`
	PendingSellerShip    int64   `json:"pending_seller_ship"`
	PendingBuyerConfirm  int64   `json:"pending_buyer_confirm"`
	RestrictedUntil            string `json:"restricted_until,omitempty"`
	RestrictedReason           string `json:"restricted_reason,omitempty"`
	PostingRestrictedUntil     string `json:"posting_restricted_until,omitempty"`
	PostingRestrictedReason    string `json:"posting_restricted_reason,omitempty"`
	InternalID                 string `json:"internal_id,omitempty"` // deprecated: same as user_id
	NationalID                 string `json:"national_id,omitempty"`
	NationalIDMasked           bool   `json:"national_id_masked,omitempty"`
	UserIDMasked               bool   `json:"user_id_masked,omitempty"` // deprecated
	TelMasked                  bool   `json:"tel_masked,omitempty"`
	IsDeleted                  bool   `json:"is_deleted,omitempty"`
	AnonymizedAt               string `json:"anonymized_at,omitempty"`
}

type SuspendUserRequest struct {
	Reason string `json:"reason"`
}

type SuspendUserResponse struct {
	OK                            bool     `json:"ok"`
	ClosedWithoutBids             int      `json:"closed_without_bids"`
	ClosedWithRefunds             int      `json:"closed_with_refunds"`
	RefundedBidderCount           int      `json:"refunded_bidder_count"`
	RefundedBidderBaht            int64    `json:"refunded_bidder_baht"`
	RefundedSellerListingBaht int64    `json:"refunded_seller_listing_baht"`
	ClosedAuctionIDs          []string `json:"closed_auction_ids,omitempty"`
}

type UserListResponse struct {
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
	Items  []UserListItem `json:"items"`
}

type AuctionListItem struct {
	AuctionID       string `json:"auction_id"`
	Title           string `json:"title"`
	SellerID        string `json:"seller_id"`
	SellerName      string `json:"seller_name,omitempty"`
	WinnerID        string `json:"winner_id,omitempty"`
	WinnerName      string `json:"winner_name,omitempty"`
	Status          string `json:"status"`
	CurrentBid      int64  `json:"current_bid"`
	EndAt           string `json:"end_at"`
	SellerShippedAt string `json:"seller_shipped_at,omitempty"`
	BuyerReceivedAt string `json:"buyer_received_at,omitempty"`
	ShipmentStatus  string `json:"shipment_status,omitempty"`
	CarrierName     string `json:"carrier_name,omitempty"`
	TrackingNumber  string `json:"tracking_number,omitempty"`
}

type AuctionListResponse struct {
	Total  int64             `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
	Items  []AuctionListItem `json:"items"`
}

type ShipmentEventItem struct {
	EventID   int64  `json:"event_id"`
	Status    string `json:"status"`
	Location  string `json:"location,omitempty"`
	Note      string `json:"note,omitempty"`
	CreatedAt string `json:"created_at"`
}

type ShipmentDetailResponse struct {
	AuctionListItem
	Events []ShipmentEventItem `json:"events"`
}

type UpdateShipmentRequest struct {
	CarrierName    string `json:"carrier_name"`
	TrackingNumber string `json:"tracking_number"`
	ShipmentStatus string `json:"shipment_status"`
	Location       string `json:"location"`
	Note           string `json:"note"`
}

type CategoryItem struct {
	CategoryID int    `json:"category_id"`
	Name       string `json:"name"`
	SortOrder  int    `json:"sort_order"`
	IsActive   bool   `json:"is_active"`
	IsSystem   bool   `json:"is_system"`
}

type CategoryListResponse struct {
	Items []CategoryItem `json:"items"`
}

type CreateCategoryRequest struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
}

type UpdateCategoryRequest struct {
	Name      *string `json:"name"`
	SortOrder *int    `json:"sort_order"`
	IsActive  *bool   `json:"is_active"`
}

type PlatformRevenueResponse struct {
	TotalPlatformShareBaht   int64 `json:"total_platform_share_baht"`
	CompletedPayoutAuctions  int64 `json:"completed_payout_auctions"`
	TotalWithdrawnBaht       int64 `json:"total_withdrawn_baht"`
	AvailableBalanceBaht     int64 `json:"available_balance_baht"`
}

type PlatformWithdrawRequest struct {
	AmountBaht int64 `json:"amount_baht"`
}

type PlatformWithdrawResponse struct {
	WithdrawalID           int64  `json:"withdrawal_id"`
	AmountBaht             int64  `json:"amount_baht"`
	Status                 string `json:"status"`
	OmiseTransferID        string `json:"omise_transfer_id,omitempty"`
	OmiseStatus            string `json:"omise_status,omitempty"`
	TotalPlatformShareBaht int64  `json:"total_platform_share_baht"`
	TotalWithdrawnBaht     int64  `json:"total_withdrawn_baht"`
	AvailableBalanceBaht   int64  `json:"available_balance_baht"`
}

type PlatformWithdrawListItem struct {
	WithdrawalID    int64  `json:"withdrawal_id"`
	AmountBaht      int64  `json:"amount_baht"`
	Status          string `json:"status"`
	OmiseTransferID string `json:"omise_transfer_id,omitempty"`
	OmiseStatus     string `json:"omise_status,omitempty"`
	CreatedAt       string `json:"created_at"`
}

type PlatformWithdrawListResponse struct {
	Items []PlatformWithdrawListItem `json:"items"`
}

type UserRegistrationMonthItem struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

type UserRegistrationStatsResponse struct {
	Year  int                         `json:"year,omitempty"`
	Items []UserRegistrationMonthItem `json:"items"`
	Total int64                       `json:"total"`
}

type MoneyFlowItem struct {
	EntryType    string `json:"entry_type"`
	UserID       string `json:"user_id,omitempty"`
	UserName     string `json:"user_name,omitempty"`
	CreatedAt    string `json:"created_at"`
	ChargeID     string `json:"charge_id,omitempty"`
	AuctionID    string `json:"auction_id,omitempty"`
	AuctionTitle string `json:"auction_title,omitempty"`
	Amount       int64  `json:"amount"`
	TopupPaid    *int64 `json:"topup_paid,omitempty"`
	TopupFee     *int64 `json:"topup_fee,omitempty"`
	BidAmount    *int64 `json:"bid_amount,omitempty"`
	Status       string `json:"status,omitempty"`
	Paid         *bool  `json:"paid,omitempty"`
	Credited     *bool  `json:"credited,omitempty"`
	Note         string `json:"note,omitempty"`
	ReferenceID  string `json:"reference_id,omitempty"`
}

type MoneyFlowListResponse struct {
	Total  int64           `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
	Items  []MoneyFlowItem `json:"items"`
}

type MoneyFlowSummaryResponse struct {
	TotalUserCreditBaht        int64 `json:"total_user_credit_baht"`
	TotalTopupCreditedBaht     int64 `json:"total_topup_credited_baht"`
	TotalWithdrawCompletedBaht int64 `json:"total_withdraw_completed_baht"`
	EscrowHeldBaht             int64 `json:"escrow_held_baht"`
	PlatformRevenueBaht        int64 `json:"platform_revenue_baht"`
	PlatformWithdrawnBaht      int64 `json:"platform_withdrawn_baht"`
}

type MoneyFlowMonthlyReportItem struct {
	Month                   string `json:"month"`
	TopupCreditedBaht       int64  `json:"topup_credited_baht"`
	TopupCount              int64  `json:"topup_count"`
	TopupFeeBaht            int64  `json:"topup_fee_baht"`
	WithdrawCompletedBaht   int64  `json:"withdraw_completed_baht"`
	WithdrawCount           int64  `json:"withdraw_count"`
	PlatformFeeBaht         int64  `json:"platform_fee_baht"`
	PlatformFeeCount        int64  `json:"platform_fee_count"`
	PlatformWithdrawBaht    int64  `json:"platform_withdraw_baht"`
	SellerPayoutBaht        int64  `json:"seller_payout_baht"`
	AuctionTxCount          int64  `json:"auction_tx_count"`
}

type MoneyFlowMonthlyReportTotals struct {
	TopupCreditedBaht     int64 `json:"topup_credited_baht"`
	TopupCount            int64 `json:"topup_count"`
	TopupFeeBaht          int64 `json:"topup_fee_baht"`
	WithdrawCompletedBaht int64 `json:"withdraw_completed_baht"`
	WithdrawCount         int64 `json:"withdraw_count"`
	PlatformFeeBaht       int64 `json:"platform_fee_baht"`
	PlatformFeeCount      int64 `json:"platform_fee_count"`
	PlatformWithdrawBaht  int64 `json:"platform_withdraw_baht"`
	SellerPayoutBaht      int64 `json:"seller_payout_baht"`
	AuctionTxCount        int64 `json:"auction_tx_count"`
}

type MoneyFlowMonthlyReportResponse struct {
	Year   int                          `json:"year"`
	Items  []MoneyFlowMonthlyReportItem `json:"items"`
	Totals MoneyFlowMonthlyReportTotals `json:"totals"`
}

type AuctionReportListItem struct {
	ReportCount        int64  `json:"report_count"`
	ReportID           int64  `json:"report_id"`
	AuctionID          string `json:"auction_id"`
	AuctionTitle       string `json:"auction_title"`
	AuctionStatus      string `json:"auction_status"`
	AuctionTotalBids   int64  `json:"auction_total_bids"`
	SellerID           string `json:"seller_id"`
	SellerName         string `json:"seller_name,omitempty"`
	ReporterNames      string `json:"reporter_names,omitempty"`
	Reason             string `json:"reason"`
	Status             string `json:"status"`
	AdminID            *int   `json:"admin_id,omitempty"`
	AdminNote          string `json:"admin_note,omitempty"`
	CreatedAt          string `json:"created_at"`
	ResolvedAt         string `json:"resolved_at,omitempty"`
}

type AuctionReportListResponse struct {
	Total  int64                   `json:"total"`
	Limit  int                     `json:"limit"`
	Offset int                     `json:"offset"`
	Items  []AuctionReportListItem `json:"items"`
}

type ResolveReportRequest struct {
	AdminNote string `json:"admin_note"`
}

type AcceptReportResponse struct {
	OK                        bool   `json:"ok"`
	AuctionID                 string `json:"auction_id"`
	RemovedAuctionCount       int    `json:"removed_auction_count"`
	RefundedBidderCount       int    `json:"refunded_bidder_count"`
	RefundedBidderBaht        int64  `json:"refunded_bidder_baht"`
	RefundedSellerListingBaht int64  `json:"refunded_seller_listing_baht"`
	PenalizedBidderCount      int    `json:"penalized_bidder_count"`
	RewardedReporterCount     int    `json:"rewarded_reporter_count"`
	RewardedReporterBaht      int64  `json:"rewarded_reporter_baht"`
}

type RestrictionAppealListItem struct {
	AppealID           int64  `json:"appeal_id"`
	UserID             string `json:"user_id"`
	UserName           string `json:"user_name,omitempty"`
	UserTel            string `json:"user_tel"`
	Reason             string `json:"reason"`
	Status             string `json:"status"`
	RestrictedUntil    string `json:"restricted_until,omitempty"`
	RestrictedReason   string `json:"restricted_reason,omitempty"`
	ReputationPoints   int64  `json:"reputation_points"`
	CreatedAt          string `json:"created_at"`
	ResolvedAt         string `json:"resolved_at,omitempty"`
	AdminNote          string `json:"admin_note,omitempty"`
}

type RestrictionAppealListResponse struct {
	Total  int64                       `json:"total"`
	Limit  int                         `json:"limit"`
	Offset int                         `json:"offset"`
	Items  []RestrictionAppealListItem `json:"items"`
}

type ModerationActionListItem struct {
	ActionID   int64  `json:"action_id"`
	AdminID    int    `json:"admin_id"`
	AdminName  string `json:"admin_name"`
	ActionType string `json:"action_type"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Summary    string `json:"summary"`
	AdminNote  string `json:"admin_note,omitempty"`
	CreatedAt  string `json:"created_at"`
}

type ModerationActionListResponse struct {
	Total  int64                      `json:"total"`
	Limit  int                        `json:"limit"`
	Offset int                        `json:"offset"`
	Items  []ModerationActionListItem `json:"items"`
}

type ModerationMonthlyReportItem struct {
	Month               string `json:"month"`
	ReportAccept        int64  `json:"report_accept"`
	ReportReject        int64  `json:"report_reject"`
	AdminRemoveAuction  int64  `json:"admin_remove_auction"`
	AppealAccept        int64  `json:"appeal_accept"`
	AppealReject        int64  `json:"appeal_reject"`
	UserSuspend         int64  `json:"user_suspend"`
	UserUnsuspend       int64  `json:"user_unsuspend"`
	Total               int64  `json:"total"`
}

type ModerationMonthlyReportTotals struct {
	ReportAccept       int64 `json:"report_accept"`
	ReportReject       int64 `json:"report_reject"`
	AdminRemoveAuction int64 `json:"admin_remove_auction"`
	AppealAccept       int64 `json:"appeal_accept"`
	AppealReject       int64 `json:"appeal_reject"`
	UserSuspend        int64 `json:"user_suspend"`
	UserUnsuspend      int64 `json:"user_unsuspend"`
	Total              int64 `json:"total"`
}

type ModerationMonthlyReportResponse struct {
	Year   int                           `json:"year"`
	Items  []ModerationMonthlyReportItem `json:"items"`
	Totals ModerationMonthlyReportTotals `json:"totals"`
}

type InboxSummaryResponse struct {
	PendingReports   int64 `json:"pending_reports"`
	PendingAppeals   int64 `json:"pending_appeals"`
	PendingShip      int64 `json:"pending_ship"`
	PendingConfirm   int64 `json:"pending_confirm"`
	StuckWithdrawals int64 `json:"stuck_withdrawals"`
	ActiveAuctions   int64 `json:"active_auctions"`
	TotalUrgent      int64 `json:"total_urgent"`
}

type InboxItemResponse struct {
	Kind       string `json:"kind"`
	ID         string `json:"id"`
	Title      string `json:"title"`
	Subtitle   string `json:"subtitle"`
	LinkPath   string `json:"link_path"`
	Priority   int    `json:"priority"`
	OccurredAt string `json:"occurred_at"`
}

type InboxListResponse struct {
	Summary InboxSummaryResponse `json:"summary"`
	Items   []InboxItemResponse  `json:"items"`
}

type GlobalSearchHitResponse struct {
	Kind     string `json:"kind"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	LinkPath string `json:"link_path"`
}

type GlobalSearchResponse struct {
	Items []GlobalSearchHitResponse `json:"items"`
}

type AuctionBidHistoryItem struct {
	BidderID   string `json:"bidder_id"`
	BidderName string `json:"bidder_name"`
	Amount     int64  `json:"amount"`
	CreatedAt  string `json:"created_at"`
}

type AuctionReportBriefItem struct {
	ReportID  int64  `json:"report_id"`
	Reason    string `json:"reason"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type AuctionModerationBriefItem struct {
	ActionID   int64  `json:"action_id"`
	ActionType string `json:"action_type"`
	Summary    string `json:"summary"`
	AdminName  string `json:"admin_name"`
	CreatedAt  string `json:"created_at"`
}

type AuctionDetailResponse struct {
	AuctionListItem
	Description            string                       `json:"description"`
	Category               string                       `json:"category"`
	StartPrice             int64                        `json:"start_price"`
	TotalBids              int64                        `json:"total_bids"`
	SettledAt              string                       `json:"settled_at,omitempty"`
	SellerPayoutAt         string                       `json:"seller_payout_at,omitempty"`
	BuyerEscrowRefundedAt  string                       `json:"buyer_escrow_refunded_at,omitempty"`
	AdminShipDeadlineAt    string                       `json:"admin_ship_deadline_at,omitempty"`
	AdminConfirmDeadlineAt string                       `json:"admin_confirm_deadline_at,omitempty"`
	CreatedAt              string                       `json:"created_at"`
	UpdatedAt              string                       `json:"updated_at"`
	Bids                   []AuctionBidHistoryItem      `json:"bids"`
	Reports                []AuctionReportBriefItem     `json:"reports"`
	Moderation             []AuctionModerationBriefItem `json:"moderation"`
	ShipmentEvents         []ShipmentEventItem          `json:"shipment_events"`
}

type DisputeActionRequest struct {
	AdminNote string `json:"admin_note"`
}

type ExtendDeadlineRequest struct {
	ExtendDays int    `json:"extend_days"`
	AdminNote  string `json:"admin_note"`
}

type PostingBanRequest struct {
	Days   int    `json:"days"`
	Reason string `json:"reason"`
}

type AdjustReputationRequest struct {
	Delta int64  `json:"delta"`
	Note  string `json:"note"`
}

type UserWithdrawalItem struct {
	WithdrawalID    int64  `json:"withdrawal_id"`
	UserID          string `json:"user_id"`
	UserName        string `json:"user_name"`
	Amount          int64  `json:"amount"`
	FeeAmount       int64  `json:"fee_amount"`
	TransferAmount  int64  `json:"transfer_amount"`
	Status          string `json:"status"`
	OmiseTransferID string `json:"omise_transfer_id,omitempty"`
	FailureReason   string `json:"failure_reason,omitempty"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type UserWithdrawalListResponse struct {
	Total  int64                `json:"total"`
	Limit  int                  `json:"limit"`
	Offset int                  `json:"offset"`
	Items  []UserWithdrawalItem `json:"items"`
}

type BusinessAnalyticsMonthItem struct {
	Month          string `json:"month"`
	GMVBaht        int64  `json:"gmv_baht"`
	ClosedAuctions int64  `json:"closed_auctions"`
	OpenedAuctions int64  `json:"opened_auctions"`
	ReportsCount   int64  `json:"reports_count"`
	NoShipRefunds  int64  `json:"no_ship_refunds"`
}

type BusinessAnalyticsResponse struct {
	Year  int                          `json:"year"`
	Items []BusinessAnalyticsMonthItem `json:"items"`
}

type CategoryAnalyticsItem struct {
	CategoryName string `json:"category_name"`
	AuctionCount int64  `json:"auction_count"`
	ClosedCount  int64  `json:"closed_count"`
	GMVBaht      int64  `json:"gmv_baht"`
	ReportCount  int64  `json:"report_count"`
}

type CategoryAnalyticsResponse struct {
	Items []CategoryAnalyticsItem `json:"items"`
}

type PlatformSettingsResponse struct {
	Fulfillment   map[string]any `json:"fulfillment"`
	Fees          map[string]any `json:"fees"`
	Listing       map[string]any `json:"listing"`
	Notifications map[string]any `json:"notifications"`
}

type UpdatePlatformSettingsRequest struct {
	Fulfillment   map[string]any `json:"fulfillment"`
	Fees          map[string]any `json:"fees"`
	Listing       map[string]any `json:"listing"`
	Notifications map[string]any `json:"notifications"`
}

type PublicListingSettingsResponse struct {
	MinStartPriceTHB        int64 `json:"min_start_price_thb"`
	BidCancelOptionFeeTHB   int64 `json:"bid_cancel_option_fee_thb"`
	FreeListingDurationDays int   `json:"free_listing_duration_days"`
	ExtraListingDayFeePct   int64 `json:"extra_listing_day_fee_pct"`
	AutoRenewOptionFeeTHB   int64 `json:"auto_renew_option_fee_thb"`
}

type AnnouncementItem struct {
	AnnouncementID int64  `json:"announcement_id"`
	Title          string `json:"title"`
	Body           string `json:"body"`
	LinkURL        string `json:"link_url,omitempty"`
	Severity       string `json:"severity"`
	IsActive       bool   `json:"is_active"`
	StartsAt       string `json:"starts_at"`
	EndsAt         string `json:"ends_at,omitempty"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type AnnouncementListResponse struct {
	Items []AnnouncementItem `json:"items"`
}

type CreateAnnouncementRequest struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	LinkURL  string `json:"link_url"`
	Severity string `json:"severity"`
	IsActive bool   `json:"is_active"`
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
}

type UpdateAnnouncementRequest struct {
	Title    *string `json:"title"`
	Body     *string `json:"body"`
	LinkURL  *string `json:"link_url"`
	Severity *string `json:"severity"`
	IsActive *bool   `json:"is_active"`
	StartsAt *string `json:"starts_at"`
	EndsAt   *string `json:"ends_at"`
}

type SuspiciousBidItem struct {
	AuctionID    string `json:"auction_id"`
	AuctionTitle string `json:"auction_title"`
	SellerID     string `json:"seller_id"`
	BidderID     string `json:"bidder_id"`
	BidderName   string `json:"bidder_name"`
	BidCount     int64  `json:"bid_count"`
	LastBidAt    string `json:"last_bid_at"`
	FlagReason   string `json:"flag_reason"`
}

type SuspiciousBidListResponse struct {
	Total  int64               `json:"total"`
	Limit  int                 `json:"limit"`
	Offset int                 `json:"offset"`
	Items  []SuspiciousBidItem `json:"items"`
}

type RevealSensitiveRequest struct {
	Field string `json:"field"`
}

type RevealSensitiveResponse struct {
	Field string `json:"field"`
	Value string `json:"value"`
}

type AdminDSARListItem struct {
	ID                 int64  `json:"id"`
	UserID             string `json:"user_id"`
	UserName           string `json:"user_name"`
	Tel                string `json:"tel"`
	RequestType        string `json:"request_type"`
	Status             string `json:"status"`
	UserNote           string `json:"user_note,omitempty"`
	AdminNote          string `json:"admin_note,omitempty"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
	DueAt              string `json:"due_at,omitempty"`
	CompletedAt        string `json:"completed_at,omitempty"`
	DeletionExecutedAt string `json:"deletion_executed_at,omitempty"`
}

type AdminDSARListResponse struct {
	Total  int64               `json:"total"`
	Limit  int                 `json:"limit"`
	Offset int                 `json:"offset"`
	Items  []AdminDSARListItem `json:"items"`
}

type UpdateDSARRequest struct {
	Status    string `json:"status"`
	AdminNote string `json:"admin_note"`
}

type AccountDeletionReadinessResponse struct {
	CanDelete            bool     `json:"can_delete"`
	AlreadyDeleted       bool     `json:"already_deleted"`
	CreditBalance        int64    `json:"credit_balance"`
	ActiveSellerAuctions int64    `json:"active_seller_auctions"`
	ActiveBidAuctions    int64    `json:"active_bid_auctions"`
	PendingSellerShip    int64    `json:"pending_seller_ship"`
	PendingBuyerConfirm  int64    `json:"pending_buyer_confirm"`
	PendingWithdrawals   int64    `json:"pending_withdrawals"`
	Blockers             []string `json:"blockers"`
}

type ExecuteAccountDeletionRequest struct {
	DSARRequestID int64 `json:"dsar_request_id,omitempty"`
}

type PrivacyBreachItem struct {
	ID                   int64  `json:"id"`
	Title                string `json:"title"`
	Severity             string `json:"severity"`
	Status               string `json:"status"`
	DiscoveredAt         string `json:"discovered_at"`
	ReportedToDPCAt      string `json:"reported_to_dpc_at,omitempty"`
	AffectedUserEstimate int    `json:"affected_user_estimate,omitempty"`
	Summary              string `json:"summary"`
	Remediation          string `json:"remediation,omitempty"`
	CreatedAt            string `json:"created_at"`
	UpdatedAt            string `json:"updated_at"`
	ClosedAt             string `json:"closed_at,omitempty"`
}

type PrivacyBreachListResponse struct {
	Total  int64               `json:"total"`
	Limit  int                 `json:"limit"`
	Offset int                 `json:"offset"`
	Items  []PrivacyBreachItem `json:"items"`
}

type DPIARecordItem struct {
	ID                 int64  `json:"id"`
	Title              string `json:"title"`
	ProcessingActivity string `json:"processing_activity"`
	RiskLevel          string `json:"risk_level"`
	Status             string `json:"status"`
	ReviewNotes        string `json:"review_notes,omitempty"`
	NextReviewAt       string `json:"next_review_at,omitempty"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

type DPIARecordListResponse struct {
	Total  int64            `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
	Items  []DPIARecordItem `json:"items"`
}

type RetentionJobAdminItem struct {
	JobID            string `json:"job_id"`
	NameTH           string `json:"name_th"`
	Description      string `json:"description"`
	RetentionDays    int    `json:"retention_days"`
	BatchRunner      string `json:"batch_runner"`
	IsEnabled        bool   `json:"is_enabled"`
	LastRunAt        string `json:"last_run_at,omitempty"`
	LastDeletedCount int64  `json:"last_deleted_count,omitempty"`
}

type RetentionJobAdminListResponse struct {
	Items     []RetentionJobAdminItem `json:"items"`
	BatchNote string                  `json:"batch_note"`
}

type DataProcessorAdminItem struct {
	ProcessorID    int    `json:"processor_id"`
	Name           string `json:"name"`
	Purpose        string `json:"purpose"`
	DataCategories string `json:"data_categories"`
	Location       string `json:"location"`
	PrivacyURL     string `json:"privacy_url,omitempty"`
	DPAStatus      string `json:"dpa_status"`
	IsActive       bool   `json:"is_active"`
	SortOrder      int    `json:"sort_order"`
}

type DataProcessorAdminListResponse struct {
	Items []DataProcessorAdminItem `json:"items"`
}
