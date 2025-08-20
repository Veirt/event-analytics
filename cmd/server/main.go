package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/veirt/event-analytics/internal/http"
)

func main() {
	app := fiber.New(fiber.Config{
		Prefork: true,
	})

	pool, err := pgxpool.New(context.Background(), os.Getenv("POSTGRES_URL"))
	if err != nil {
		slog.Error(fmt.Sprintf("unable to connect to database: %v", err))
		os.Exit(1)
	}
	defer pool.Close()

	v1 := app.Group("/v1")
	eventHttpHandler := http.NewEventHttpHandler(pool)
	http.RegisterEventRoutes(v1, &eventHttpHandler)

	app.Listen(":3000")
}
