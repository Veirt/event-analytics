package main

import (
	"github.com/veirt/event-analytics/internal/config"
	"github.com/veirt/event-analytics/internal/http"
)

func main() {
	cfg := config.NewViper()
	app := config.NewApp(cfg)
	pool := config.MustNewPool(cfg)
	defer pool.Close()

	v1 := app.Group("/v1")

	eventHttpHandler := http.NewEventHttpHandler(pool)
	analyticsHttpHandler := http.NewAnalyticsHttpHandler(pool)

	http.RegisterEventRoutes(v1, &eventHttpHandler)
	http.RegisterAnalyticsRoutes(v1, &analyticsHttpHandler)

	app.Listen(":3000")
}
