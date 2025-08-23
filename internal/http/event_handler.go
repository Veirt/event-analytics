package http

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/veirt/event-analytics/internal/common"
	"github.com/veirt/event-analytics/internal/domain"
	"github.com/veirt/event-analytics/internal/usecase"
)

type EventHttpHandler struct {
	eventUsecase *usecase.EventUsecase
}

func NewEventHttpHandler(eventUsecase *usecase.EventUsecase) *EventHttpHandler {
	return &EventHttpHandler{
		eventUsecase: eventUsecase,
	}
}

func (h *EventHttpHandler) IngestEventHandler(c *fiber.Ctx) error {
	var req domain.CreateEventRequest

	if err := c.BodyParser(&req); err != nil {
		slog.Error("event_handler: unable to parse request body", "error", err)
		return common.JSONFail(c, fiber.StatusBadRequest, "unable to parse request body")
	}

	event, err := h.eventUsecase.CreateEvent(c.Context(), &req)
	if err != nil {
		return common.HandleError(c, err)
	}

	return common.JSONSuccessWithTimestamp(c, event.Timestamp)
}

func RegisterEventRoutes(router fiber.Router, h *EventHttpHandler) {
	r := router.Group("/events")
	r.Post("/", h.IngestEventHandler)
}
