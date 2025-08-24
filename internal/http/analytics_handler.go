package http

import (
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/veirt/event-analytics/internal/common"
	"github.com/veirt/event-analytics/internal/usecase"
)

type AnalyticsHttpHandler struct {
	analyticsUsecase *usecase.AnalyticsUsecase
}

func NewAnalyticsHttpHandler(analyticsUsecase *usecase.AnalyticsUsecase) *AnalyticsHttpHandler {
	return &AnalyticsHttpHandler{
		analyticsUsecase: analyticsUsecase,
	}
}

func (h *AnalyticsHttpHandler) GetTopPages(c *fiber.Ctx) error {
	q := c.Queries()

	siteID, ok := q["site_id"]
	if !ok || strings.TrimSpace(siteID) == "" {
		return common.JSONFail(c, fiber.StatusBadRequest, "'site_id' is required")
	}

	var from, to *time.Time
	layout := time.DateOnly

	if rawFromDate, ok := q["from"]; ok {
		parsed, err := time.Parse(layout, rawFromDate)
		if err != nil {
			return common.JSONFail(c, fiber.StatusBadRequest, "invalid 'from' date: expected YYYY-MM-DD")
		}
		from = &parsed
	}

	if rawToDate, ok := q["to"]; ok {
		parsed, err := time.Parse(layout, rawToDate)
		if err != nil {
			return common.JSONFail(c, fiber.StatusBadRequest, "invalid 'to' date: expected YYYY-MM-DD")
		}
		to = &parsed
	}

	results, err := h.analyticsUsecase.GetTopPages(c.Context(), siteID, from, to)
	if err != nil {
		slog.Error("analytics_handler: failed to get top pages", "error", err, "site_id", siteID)
		return common.HandleError(c, err)
	}

	return common.JSONSuccess(c, results)
}

func (h *AnalyticsHttpHandler) GetActiveUsers(c *fiber.Ctx) error {
	q := c.Queries()

	siteID, ok := q["site_id"]
	if !ok || strings.TrimSpace(siteID) == "" {
		return common.JSONFail(c, fiber.StatusBadRequest, "'site_id' is required")
	}

	var from, to *time.Time
	layout := time.DateOnly

	if rawFromDate, ok := q["from"]; ok {
		parsed, err := time.Parse(layout, rawFromDate)
		if err != nil {
			return common.JSONFail(c, fiber.StatusBadRequest, "invalid 'from' date: expected YYYY-MM-DD")
		}
		from = &parsed
	}

	if rawToDate, ok := q["to"]; ok {
		parsed, err := time.Parse(layout, rawToDate)
		if err != nil {
			return common.JSONFail(c, fiber.StatusBadRequest, "invalid 'to' date: expected YYYY-MM-DD")
		}
		to = &parsed
	}

	granularity := q["granularity"]
	if granularity != "" && granularity != "daily" && granularity != "hourly" {
		return common.JSONFail(c, fiber.StatusBadRequest, "invalid 'granularity': expected 'daily' or 'hourly'")
	}

	results, err := h.analyticsUsecase.GetActiveUsers(c.Context(), siteID, from, to, granularity)
	if err != nil {
		slog.Error("analytics_handler: failed to get active users", "error", err, "site_id", siteID)
		return common.HandleError(c, err)
	}

	return common.JSONSuccess(c, results)
}

func RegisterAnalyticsRoutes(router fiber.Router, h *AnalyticsHttpHandler) {
	r := router.Group("/")
	r.Get("/top-pages", h.GetTopPages)
	r.Get("/active-users", h.GetActiveUsers)
}
