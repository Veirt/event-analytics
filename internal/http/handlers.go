package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	SiteID    string         `json:"site_id"`
	UserID    *string        `json:"user_id,omitempty"`
	SessionID *string        `json:"session_id,omitempty"`
	Name      string         `json:"name"`
	Timestamp *time.Time     `json:"ts,omitempty"`
	URL       *string        `json:"url,omitempty"`
	Referrer  *string        `json:"referrer,omitempty"`
	Props     map[string]any `json:"props,omitempty"`
}

type EventHttpHandler struct {
	Pool *pgxpool.Pool
}

func NewEventHttpHandler(pool *pgxpool.Pool) EventHttpHandler {
	return EventHttpHandler{
		Pool: pool,
	}
}

func (e *EventHttpHandler) IngestEventHandler(c *fiber.Ctx) error {
	evt := new(Event)

	// TODO: return with proper fail json
	if err := c.BodyParser(evt); err != nil {
		return err
	}

	if evt.SiteID == "" {
		return errors.New("site_id is required")
	}

	if evt.Name == "" {
		return errors.New("name is required")
	}

	now := time.Now().UTC()
	if evt.Timestamp == nil {
		evt.Timestamp = &now
	} else {
		t := evt.Timestamp.UTC()
		evt.Timestamp = &t
	}

	if evt.Props == nil {
		evt.Props = make(map[string]any, 0)
	}

	query := "INSERT INTO events (site_id, user_id, session_id, name, timestamp, url, referrer, props) VALUES (@site_id, @user_id, @session_id, @name, @timestamp, @url, @referrer, @props)"
	args := pgx.NamedArgs{
		"site_id":    evt.SiteID,
		"user_id":    evt.UserID,
		"session_id": evt.SessionID,
		"name":       evt.Name,
		"timestamp":  evt.Timestamp,
		"url":        evt.URL,
		"referrer":   evt.Referrer,
		"props":      evt.Props,
	}

	_, err := e.Pool.Exec(context.Background(), query, args)
	if err != nil {
		slog.Error(fmt.Sprintf("unable to insert row: %v", err))
		return errors.New("unable to insert row")
	}

	slog.Info("ingest_event",
		"site_id", evt.SiteID,
		"name", evt.Name,
		"ts", evt.Timestamp,
		"user_id", *evt.UserID,
		"session_id", *evt.SessionID,
	)

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"status": "success",
		"ts":     evt.Timestamp.Format(time.RFC3339Nano),
	})
}

func RegisterEventRoutes(router fiber.Router, e *EventHttpHandler) {
	r := router.Group("/events")
	r.Post("/", e.IngestEventHandler)

}
