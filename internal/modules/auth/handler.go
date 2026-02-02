package auth

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(c *fiber.Ctx) error {
	var body struct {
		Email     string `json:"email"`
		Passworrd string `json:"password"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.ErrConflict
	}
	err := h.service.Register(body.Email, body.Passworrd)
	if err != nil {
		return fiber.ErrConflict
	}
	return c.SendStatus(fiber.StatusCreated)
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&body); err != nil {
		return fiber.ErrConflict
	}
	token, err := h.service.Login(body.Email, body.Password)

	if err != nil {
		return fiber.ErrConflict
	}
	return c.JSON(token)
}
