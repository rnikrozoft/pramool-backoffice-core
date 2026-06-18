package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/rnikrozoft/pramool-backoffice-core/middleware"
	"github.com/rnikrozoft/pramool-backoffice-core/model/dto"
	"github.com/rnikrozoft/pramool-backoffice-core/repository"
	"github.com/rnikrozoft/pramool-backoffice-core/service"
)

func (h *Handler) GetAccountDeletionReadiness(c *fiber.Ctx) error {
	resp, err := h.svc.GetAccountDeletionReadiness(c.Context(), c.Params("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ExecuteAccountDeletion(c *fiber.Ctx) error {
	req := new(dto.ExecuteAccountDeletionRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	err := h.svc.ExecuteAccountDeletion(c.Context(), middleware.AdminIDFromCtx(c), c.Params("id"), *req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		if errors.Is(err, service.ErrAccountDeletionBlocked) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "ยังไม่สามารถลบบัญชีได้ มีข้อผูกพันค้างอยู่"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) ListPrivacyBreaches(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListPrivacyBreaches(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) CreatePrivacyBreach(c *fiber.Ctx) error {
	req := new(dto.PrivacyBreachItem)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, err := h.svc.CreatePrivacyBreach(c.Context(), middleware.AdminIDFromCtx(c), *req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *Handler) ListDPIARecords(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	resp, err := h.svc.ListDPIARecords(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) CreateDPIARecord(c *fiber.Ctx) error {
	req := new(dto.DPIARecordItem)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, err := h.svc.CreateDPIARecord(c.Context(), middleware.AdminIDFromCtx(c), *req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *Handler) ListRetentionJobsAdmin(c *fiber.Ctx) error {
	resp, err := h.svc.ListRetentionJobsAdmin(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) ListDataProcessorsAdmin(c *fiber.Ctx) error {
	resp, err := h.svc.ListDataProcessorsAdmin(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(resp)
}

func (h *Handler) CreateDataProcessorAdmin(c *fiber.Ctx) error {
	req := new(dto.DataProcessorAdminItem)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	resp, err := h.svc.CreateDataProcessorAdmin(c.Context(), *req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *Handler) UpdateDataProcessorAdmin(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid id"})
	}
	req := new(dto.DataProcessorAdminItem)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}
	if err := h.svc.UpdateDataProcessorAdmin(c.Context(), id, *req); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) DeleteDataProcessorAdmin(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid id"})
	}
	if err := h.svc.DeleteDataProcessorAdmin(c.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "not found"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}
