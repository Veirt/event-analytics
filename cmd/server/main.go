package main

import (
	"log"

	"github.com/veirt/event-analytics/internal/config"
	"github.com/veirt/event-analytics/internal/http"
	"github.com/veirt/event-analytics/internal/middleware"
	"github.com/veirt/event-analytics/internal/repository"
	"github.com/veirt/event-analytics/internal/usecase"
)

func main() {
	cfg := config.NewViper()

	app := config.NewApp(cfg)

	middleware.Setup(app)

	pool := config.MustNewPool(cfg)
	defer pool.Close()

	eventRepo := repository.NewPostgresEventRepository(pool)
	analyticsRepo := repository.NewPostgresAnalyticsRepository(pool)

	eventUsecase := usecase.NewEventUsecase(eventRepo)
	analyticsUsecase := usecase.NewAnalyticsUsecase(analyticsRepo)

	eventHandler := http.NewEventHttpHandler(eventUsecase)
	analyticsHandler := http.NewAnalyticsHttpHandler(analyticsUsecase)

	v1 := app.Group("/v1")
	http.RegisterEventRoutes(v1, eventHandler)
	http.RegisterAnalyticsRoutes(v1, analyticsHandler)

	log.Fatal(app.Listen(config.DefaultServerPort))
}
