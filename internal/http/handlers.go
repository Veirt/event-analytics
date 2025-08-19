package http

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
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

func IngestEventHandler(c *fiber.Ctx) error {
	e := new(Event)

	// TODO: return with proper fail json
	if err := c.BodyParser(e); err != nil {
		return err
	}

	log.Println(e)

	return nil

}

func RegisterEventRoutes(router fiber.Router) {
	r := router.Group("/events")
	r.Post("/", IngestEventHandler)

}
