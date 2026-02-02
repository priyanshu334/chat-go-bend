package chat

import (
	"github.com/gofiber/fiber/v2"
	"github.com/priyanshu334/go-chat/internal/pkg/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(app *fiber.App, db *gorm.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	chat := app.Group("/chat", middleware.JWTProtected())
	chat.Post("/start", handler.StartConversation)
	chat.Post("/message", handler.SendMessage)
}
