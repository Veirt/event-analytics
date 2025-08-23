package http

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/veirt/event-analytics/internal/common"
)

type AnalyticsHttpHandler struct {
	Pool *pgxpool.Pool
}

func NewAnalyticsHttpHandler(pool *pgxpool.Pool) AnalyticsHttpHandler {
	return AnalyticsHttpHandler{
		Pool: pool,
	}
}

func (h *AnalyticsHttpHandler) GetTopPages(c *fiber.Ctx) error {
	q := c.Queries()

	siteID, ok := q["site_id"]
	if !ok || strings.TrimSpace(siteID) == "" {
		return common.JSONFail(c, fiber.StatusBadRequest, "site_id is required")
	}

	layout := time.DateOnly

	from := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -7)
	to := time.Now().UTC()

	if rawFromDate, ok := q["from"]; ok {
		parsed, err := time.Parse(layout, rawFromDate)
		if err != nil {
			return common.JSONFail(c, fiber.StatusBadRequest, "invalid 'from' date: expected YYYY-MM-DD")
		}
		from = parsed.UTC()
	}

	if rawToDate, ok := q["to"]; ok {
		parsed, err := time.Parse(layout, rawToDate)
		if err != nil {
			return common.JSONFail(c, fiber.StatusBadRequest, "invalid 'to' date: expected YYYY-MM-DD")
		}
		to = parsed.UTC().Add(24 * time.Hour)
	}

	if !from.Before(to) {
		return common.JSONFail(c, fiber.StatusBadRequest, "'from' must be earlier than 'to'")
	}

	const sqlTopPages = `
		SELECT url, COUNT(*) AS views
		FROM events
		WHERE site_id = @site_id
		  AND name = 'page_view'
		  AND timestamp >= @from
		  AND timestamp <  @to
		GROUP BY url
		ORDER BY views DESC;
	`

	args := pgx.NamedArgs{
		"site_id": siteID,
		"from":    from,
		"to":      to,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := h.Pool.Query(ctx, sqlTopPages, args)
	if err != nil {
		slog.Error("get_top_pages: query failed", "err", err, "site_id", siteID)
		return common.JSONError(c, fiber.StatusInternalServerError, "unable to get top pages")
	}
	defer rows.Close()

	type PageView struct {
		URL   string `json:"url"`
		Views int64  `json:"views"`
	}

	var results []PageView
	for rows.Next() {
		var pv PageView
		if err := rows.Scan(&pv.URL, &pv.Views); err != nil {
			slog.Error("get_top_pages: scan failed", "err", err)
			return common.JSONError(c, fiber.StatusInternalServerError, "unable to read results")
		}
		results = append(results, pv)
	}
	if err := rows.Err(); err != nil {
		slog.Error("get_top_pages: rows error", "err", err)
		return common.JSONError(c, fiber.StatusInternalServerError, "unable to get top pages")
	}

	return c.JSON(results)
}

func RegisterAnalyticsRoutes(router fiber.Router, h *AnalyticsHttpHandler) {
	r := router.Group("/")
	r.Get("/top-pages", h.GetTopPages)

}
