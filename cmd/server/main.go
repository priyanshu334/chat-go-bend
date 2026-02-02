package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/priyanshu334/go-chat/internal/config"
	"github.com/priyanshu334/go-chat/internal/db"
	"github.com/priyanshu334/go-chat/internal/logger"
	"github.com/priyanshu334/go-chat/internal/modules/auth"
	"github.com/priyanshu334/go-chat/internal/modules/chat"
	"github.com/priyanshu334/go-chat/internal/pkg/middleware"
	"go.uber.org/zap"
)

func main() {
	config.Load()
	app := fiber.New()

	logger.Init(config.Cfg.AppPort)
	defer logger.Log.Sync()

	db.Connect()
	auth.RegisterRoutes(app, db.DB)
	chat.RegisterRoutes(app, db.DB)
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})
	app.Get("/me", middleware.JWTProtected(), func(c *fiber.Ctx) error {
		userId := c.Locals("user_id")
		return c.JSON(fiber.Map{
			"user_id": userId,
		})
	})
	logger.Log.Info("server starting", zap.String("port", config.Cfg.AppPort))
	app.Listen(":3000")
}
