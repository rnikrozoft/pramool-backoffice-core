package handler

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rnikrozoft/pramool-backoffice-core/middleware"
	"github.com/rnikrozoft/pramool-backoffice-core/model/dto"
	"github.com/rnikrozoft/pramool-backoffice-core/repository"
	"github.com/rnikrozoft/pramool-backoffice-core/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func setAdminCookie(c *fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     "admin_access_token",
		Value:    token,
		HTTPOnly: true,
		Path:     "/",
		SameSite: "Lax",
		MaxAge:   int((24 * time.Hour).Seconds()),
	})
}

func clearAdminCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     "admin_access_token",
		Value:    "",
		HTTPOnly: true,
		Path:     "/",
		MaxAge:   -1,
	})
}

func (h *Handler) Bootstrap(c *fiber.Ctx) error {
	req := new(dto.BootstrapRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, token, err := h.svc.Bootstrap(c.Context(), *req)
	if err != nil {
		if errors.Is(err, repository.ErrAdminExists) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"message": "admin already exists"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	setAdminCookie(c, token)
	return c.JSON(resp)
}

func (h *Handler) Login(c *fiber.Ctx) error {
	req := new(dto.LoginRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, token, err := h.svc.Login(c.Context(), *req)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidCredentials) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid email or password"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	setAdminCookie(c, token)
	return c.JSON(resp)
}

func (h *Handler) Logout(c *fiber.Ctx) error {
	clearAdminCookie(c)
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) Me(c *fiber.Ctx) error {
	resp, err := h.svc.Me(c.Context(), middleware.AdminIDFromCtx(c))
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "unauthorized"})
	}
	return c.JSON(resp)
}

func (h *Handler) DashboardStats(c *fiber.Ctx) error {
	resp, err := h.svc.DashboardStats(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) UserRegistrationStats(c *fiber.Ctx) error {
	year, _ := strconv.Atoi(c.Query("year", "0"))
	resp, err := h.svc.UserRegistrationStats(c.Context(), year)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) MoneyFlowSummary(c *fiber.Ctx) error {
	resp, err := h.svc.MoneyFlowSummary(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ListMoneyFlow(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListMoneyFlow(c.Context(), c.Query("q"), c.Query("filter", "all"), c.Query("sort"), c.Query("order"), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) MoneyFlowMonthlyReport(c *fiber.Ctx) error {
	year, _ := strconv.Atoi(c.Query("year", "0"))
	resp, err := h.svc.MoneyFlowMonthlyReport(c.Context(), year)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ListUsers(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	creditDebtOnly := c.Query("credit_debt") == "1"
	resp, err := h.svc.ListUsers(c.Context(), c.Query("q"), c.Query("sort"), c.Query("order"), limit, offset, creditDebtOnly)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ListUserTransactions(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListUserTransactions(c.Context(), c.Params("id"), c.Query("q"), c.Query("filter", "all"), c.Query("sort"), c.Query("order"), limit, offset)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) GetUser(c *fiber.Ctx) error {
	resp, err := h.svc.GetUserDetail(c.Context(), c.Params("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) SuspendUser(c *fiber.Ctx) error {
	req := new(dto.SuspendUserRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, err := h.svc.SuspendUser(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), *req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) UnsuspendUser(c *fiber.Ctx) error {
	if err := h.svc.UnsuspendUser(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ListAuctions(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	scope := strings.TrimSpace(c.Query("scope", "active"))
	resp, err := h.svc.ListAuctions(c.Context(), scope, c.Query("q"), c.Query("sort"), c.Query("order"), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) AdminRemoveActiveAuction(c *fiber.Ctx) error {
	auctionID := strings.TrimSpace(c.Params("id"))
	if auctionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid auction id"})
	}
	req := new(dto.ResolveReportRequest)
	_ = c.BodyParser(req)
	resp, err := h.svc.AdminRemoveActiveAuction(c.Context(), middleware.AdminIDFromCtx(c), auctionID, *req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "ไม่พบรายการประมูล"})
		}
		if errors.Is(err, repository.ErrAuctionNotActive) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "รายการนี้ไม่ได้อยู่ในสถานะกำลังประมูล"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) GetShipment(c *fiber.Ctx) error {
	resp, err := h.svc.GetShipment(c.Context(), c.Params("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) UpdateShipment(c *fiber.Ctx) error {
	req := new(dto.UpdateShipmentRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	if err := h.svc.UpdateShipment(c.Context(), c.Params("id"), *req); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ListCategories(c *fiber.Ctx) error {
	activeOnly := strings.EqualFold(c.Query("active_only", "false"), "true")
	resp, err := h.svc.ListCategories(c.Context(), activeOnly)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) PublicCategories(c *fiber.Ctx) error {
	resp, err := h.svc.ListCategories(c.Context(), true)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) CreateCategory(c *fiber.Ctx) error {
	req := new(dto.CreateCategoryRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, err := h.svc.CreateCategory(c.Context(), *req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *Handler) UpdateCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid id"})
	}
	req := new(dto.UpdateCategoryRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, err := h.svc.UpdateCategory(c.Context(), id, *req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		if errors.Is(err, service.ErrSystemCategoryModify) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "ไม่สามารถแก้ไขหมวดหมู่ระบบ (อื่นๆ) ได้"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) DeleteCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid id"})
	}
	reassigned, err := h.svc.DeleteCategory(c.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		if errors.Is(err, repository.ErrSystemCategory) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "ไม่สามารถลบหมวดหมู่ระบบ (อื่นๆ) ได้"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true, "auctions_reassigned": reassigned})
}

func (h *Handler) PlatformRevenue(c *fiber.Ctx) error {
	resp, err := h.svc.PlatformRevenue(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) PlatformWithdraw(c *fiber.Ctx) error {
	req := new(dto.PlatformWithdrawRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, err := h.svc.PlatformWithdraw(c.Context(), middleware.AdminIDFromCtx(c), *req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ListPlatformWithdrawals(c *fiber.Ctx) error {
	resp, err := h.svc.ListPlatformWithdrawals(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ListAuctionReports(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListAuctionReports(c.Context(), c.Query("status", "pending"), c.Query("q"), c.Query("sort"), c.Query("order"), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) AcceptAuctionReport(c *fiber.Ctx) error {
	reportID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || reportID < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid report id"})
	}
	req := new(dto.ResolveReportRequest)
	_ = c.BodyParser(req)
	resp, err := h.svc.AcceptAuctionReport(c.Context(), middleware.AdminIDFromCtx(c), reportID, *req)
	if err != nil {
		if errors.Is(err, repository.ErrReportNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		if errors.Is(err, repository.ErrReportAlreadyResolved) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "report already resolved"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) RejectAuctionReport(c *fiber.Ctx) error {
	reportID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || reportID < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid report id"})
	}
	req := new(dto.ResolveReportRequest)
	_ = c.BodyParser(req)
	if err := h.svc.RejectAuctionReport(c.Context(), middleware.AdminIDFromCtx(c), reportID, *req); err != nil {
		if errors.Is(err, repository.ErrReportNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		if errors.Is(err, repository.ErrReportAlreadyResolved) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "report already resolved"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ListRestrictionAppeals(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListRestrictionAppeals(c.Context(), c.Query("status", "pending"), c.Query("q"), c.Query("sort"), c.Query("order"), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) AcceptRestrictionAppeal(c *fiber.Ctx) error {
	appealID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || appealID < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid appeal id"})
	}
	req := new(dto.ResolveReportRequest)
	_ = c.BodyParser(req)
	if err := h.svc.AcceptRestrictionAppeal(c.Context(), middleware.AdminIDFromCtx(c), appealID, *req); err != nil {
		if errors.Is(err, repository.ErrAppealNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		if errors.Is(err, repository.ErrAppealAlreadyResolved) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "appeal already resolved"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) RejectRestrictionAppeal(c *fiber.Ctx) error {
	appealID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || appealID < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid appeal id"})
	}
	req := new(dto.ResolveReportRequest)
	_ = c.BodyParser(req)
	if err := h.svc.RejectRestrictionAppeal(c.Context(), middleware.AdminIDFromCtx(c), appealID, *req); err != nil {
		if errors.Is(err, repository.ErrAppealNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		if errors.Is(err, repository.ErrAppealAlreadyResolved) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "appeal already resolved"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ListModerationActions(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListModerationActions(c.Context(), c.Query("action_type", "all"), c.Query("q"), c.Query("sort"), c.Query("order"), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ModerationMonthlyReport(c *fiber.Ctx) error {
	year, _ := strconv.Atoi(c.Query("year", "0"))
	resp, err := h.svc.ModerationMonthlyReport(c.Context(), year)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"ok": true, "service": "pramool-backoffice-core"})
}
