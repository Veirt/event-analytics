package config

import (
	"github.com/gofiber/fiber/v2"
	"github.com/spf13/viper"
)

func NewApp(cfg *viper.Viper) *fiber.App {
	return fiber.New(fiber.Config{
		AppName: "event-analytics",
		Prefork: cfg.GetBool("server.prefork"),
	})
}
