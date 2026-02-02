package chat

import "github.com/gofiber/fiber/v2"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}
func (h *Handler) StartConversation(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var body struct {
		OtherUserID uint `json:"other_user_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.ErrBadRequest
	}
	convID, err := h.service.StartConversation(userID, body.OtherUserID)
	if err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(fiber.Map{"conversation_id": convID})
}

func (h *Handler) SendMessage(c *fiber.Ctx) error {
	userId := c.Locals("user_id").(uint)

	var body struct {
		ConversationID uint   `json:"conversation_id"`
		Content        string `json:"content"`
	}

	if err := c.BodyParser(&body); err != nil {
		return fiber.ErrBadRequest
	}

	err := h.service.SendMessage(body.ConversationID, userId, body.Content)

	if err != nil {
		return fiber.ErrInternalServerError
	}
	return c.SendStatus(fiber.StatusCreated)
}
