package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/priyanshu334/go-chat/internal/config"
	"github.com/priyanshu334/go-chat/internal/logger"
	"go.uber.org/zap"
)

func main() {
	config.Load()
	app := fiber.New()
	logger.Init(config.Cfg.AppPort)
	defer logger.Log.Sync()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})
	logger.Log.Info("server starting", zap.String("port", config.Cfg.AppPort))
	app.Listen(":3000")
}
