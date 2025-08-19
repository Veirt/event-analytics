package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/veirt/event-analytics/internal/http"
)

func main() {
	app := fiber.New()

	v1 := app.Group("/v1")
	http.RegisterEventRoutes(v1)

	app.Listen(":3000")
}
