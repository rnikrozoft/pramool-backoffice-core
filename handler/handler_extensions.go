package handler

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/rnikrozoft/pramool-backoffice-core/middleware"
	"github.com/rnikrozoft/pramool-backoffice-core/model/dto"
	"github.com/rnikrozoft/pramool-backoffice-core/repository"
)

func (h *Handler) GetInbox(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	resp, err := h.svc.GetInbox(c.Context(), limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) GlobalSearch(c *fiber.Ctx) error {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		return c.JSON(dto.GlobalSearchResponse{Items: nil})
	}
	resp, err := h.svc.GlobalSearch(c.Context(), q)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) GetAuctionDetail(c *fiber.Ctx) error {
	resp, err := h.svc.GetAuctionDetail(c.Context(), c.Params("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) AdminForceRefundBuyer(c *fiber.Ctx) error {
	req := new(dto.DisputeActionRequest)
	_ = c.BodyParser(req)
	if err := h.svc.AdminForceRefundBuyer(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), *req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) AdminForcePayoutSeller(c *fiber.Ctx) error {
	req := new(dto.DisputeActionRequest)
	_ = c.BodyParser(req)
	if err := h.svc.AdminForcePayoutSeller(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), *req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) AdminExtendShipDeadline(c *fiber.Ctx) error {
	req := new(dto.ExtendDeadlineRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	if err := h.svc.AdminExtendShipDeadline(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), *req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) AdminExtendConfirmDeadline(c *fiber.Ctx) error {
	req := new(dto.ExtendDeadlineRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	if err := h.svc.AdminExtendConfirmDeadline(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), *req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ApplyPostingBan(c *fiber.Ctx) error {
	req := new(dto.PostingBanRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	if err := h.svc.ApplyPostingBan(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), *req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ClearPostingBan(c *fiber.Ctx) error {
	req := new(dto.DisputeActionRequest)
	_ = c.BodyParser(req)
	if err := h.svc.ClearPostingBan(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), req.AdminNote); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) AdjustUserReputation(c *fiber.Ctx) error {
	req := new(dto.AdjustReputationRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	if err := h.svc.AdjustUserReputation(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), *req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ListUserModerationHistory(c *fiber.Ctx) error {
	items, err := h.svc.ListUserModerationHistory(c.Context(), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *Handler) ListUserWithdrawals(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListUserWithdrawals(c.Context(), c.Query("status", "all"), c.Query("q"), c.Query("sort"), c.Query("order"), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) AdminRefundWithdrawal(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid id"})
	}
	req := new(dto.DisputeActionRequest)
	_ = c.BodyParser(req)
	if err := h.svc.AdminRefundWithdrawal(c.Context(), middleware.AdminIDFromCtx(c), id, req.AdminNote); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) BusinessAnalytics(c *fiber.Ctx) error {
	year, _ := strconv.Atoi(c.Query("year", "0"))
	resp, err := h.svc.BusinessAnalytics(c.Context(), year)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) CategoryAnalytics(c *fiber.Ctx) error {
	resp, err := h.svc.CategoryAnalytics(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) GetPlatformSettings(c *fiber.Ctx) error {
	resp, err := h.svc.GetPlatformSettings(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) UpdatePlatformSettings(c *fiber.Ctx) error {
	req := new(dto.UpdatePlatformSettingsRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	if err := h.svc.UpdatePlatformSettings(c.Context(), middleware.AdminIDFromCtx(c), *req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ListAnnouncements(c *fiber.Ctx) error {
	resp, err := h.svc.ListAnnouncements(c.Context(), false)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) PublicAnnouncements(c *fiber.Ctx) error {
	resp, err := h.svc.ListAnnouncements(c.Context(), true)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) PublicListingSettings(c *fiber.Ctx) error {
	resp, err := h.svc.PublicListingSettings(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) CreateAnnouncement(c *fiber.Ctx) error {
	req := new(dto.CreateAnnouncementRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	item, err := h.svc.CreateAnnouncement(c.Context(), middleware.AdminIDFromCtx(c), *req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(item)
}

func (h *Handler) UpdateAnnouncement(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid id"})
	}
	req := new(dto.UpdateAnnouncementRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	if err := h.svc.UpdateAnnouncement(c.Context(), id, *req); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) DeleteAnnouncement(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid id"})
	}
	if err := h.svc.DeleteAnnouncement(c.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ListSuspiciousBids(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListSuspiciousBids(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ExportMoneyFlowCSV(c *fiber.Ctx) error {
	c.Set("Content-Type", "text/csv; charset=utf-8")
	c.Set("Content-Disposition", `attachment; filename="money-flow.csv"`)
	if err := h.svc.ExportMoneyFlowCSV(c.Context(), c); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return nil
}

func (h *Handler) ExportModerationCSV(c *fiber.Ctx) error {
	c.Set("Content-Type", "text/csv; charset=utf-8")
	c.Set("Content-Disposition", `attachment; filename="moderation-log.csv"`)
	if err := h.svc.ExportModerationCSV(c.Context(), c); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return nil
}

func (h *Handler) TestAdminNotification(c *fiber.Ctx) error {
	if err := h.svc.TestAdminNotification(c.Context()); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func adminRequestIP(c *fiber.Ctx) string {
	ip := strings.TrimSpace(c.IP())
	if forwarded := strings.TrimSpace(c.Get("X-Forwarded-For")); forwarded != "" {
		if idx := strings.Index(forwarded, ","); idx > 0 {
			return strings.TrimSpace(forwarded[:idx])
		}
		return forwarded
	}
	return ip
}

func (h *Handler) RevealUserSensitive(c *fiber.Ctx) error {
	req := new(dto.RevealSensitiveRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, err := h.svc.RevealUserSensitiveField(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), req.Field, adminRequestIP(c))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ListDSARRequests(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListDSARRequests(c.Context(), c.Query("status", "pending"), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) UpdateDSARRequest(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid id"})
	}
	req := new(dto.UpdateDSARRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	if err := h.svc.UpdateDSARRequest(c.Context(), middleware.AdminIDFromCtx(c), id, *req); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}
