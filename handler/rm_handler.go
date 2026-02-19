package handler

import (
	"github.com/banking-superapp/rm-service/model"
	"github.com/banking-superapp/rm-service/service"
	"github.com/gofiber/fiber/v2"
)

type RMHandler struct{ svc service.RMService }

func NewRMHandler(svc service.RMService) *RMHandler { return &RMHandler{svc: svc} }

func (h *RMHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	rm, err := h.svc.GetRMProfile(c.Context(), userID)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusOK, rm, "")
}

func (h *RMHandler) InitiateCall(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	var req model.InitiateCallRequest
	if err := c.BodyParser(&req); err != nil {
		return respond(c, fiber.StatusBadRequest, nil, "invalid request body")
	}
	if err := h.svc.InitiateCall(c.Context(), userID, &req); err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusOK, fiber.Map{"status": "call initiated"}, "")
}

func (h *RMHandler) SendWhatsApp(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	var req model.WhatsAppRequest
	if err := c.BodyParser(&req); err != nil {
		return respond(c, fiber.StatusBadRequest, nil, "invalid request body")
	}
	if err := h.svc.SendWhatsApp(c.Context(), userID, &req); err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusOK, fiber.Map{"status": "message sent"}, "")
}

func (h *RMHandler) BookAppointment(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	var req model.BookAppointmentRequest
	if err := c.BodyParser(&req); err != nil {
		return respond(c, fiber.StatusBadRequest, nil, "invalid request body")
	}
	apt, err := h.svc.BookAppointment(c.Context(), userID, &req)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusCreated, apt, "")
}

func (h *RMHandler) GetAppointments(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	appointments, err := h.svc.GetAppointments(c.Context(), userID)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusOK, appointments, "")
}

func respond(c *fiber.Ctx, status int, data interface{}, errMsg string) error {
	if errMsg != "" {
		return c.Status(status).JSON(fiber.Map{"success": false, "error": errMsg})
	}
	return c.Status(status).JSON(fiber.Map{"success": true, "data": data})
}
