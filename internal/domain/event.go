package domain

import (
	"time"
)

type Event struct {
	ID        int64          `json:"id,omitempty" db:"id"`
	SiteID    string         `json:"site_id" db:"site_id"`
	UserID    *string        `json:"user_id,omitempty" db:"user_id"`
	SessionID *string        `json:"session_id,omitempty" db:"session_id"`
	Name      string         `json:"name" db:"name"`
	Timestamp time.Time      `json:"ts" db:"timestamp"`
	URL       *string        `json:"url,omitempty" db:"url"`
	Referrer  *string        `json:"referrer,omitempty" db:"referrer"`
	Props     map[string]any `json:"props,omitempty" db:"props"`
}

type CreateEventRequest struct {
	SiteID    string         `json:"site_id"`
	UserID    *string        `json:"user_id,omitempty"`
	SessionID *string        `json:"session_id,omitempty"`
	Name      string         `json:"name"`
	Timestamp *time.Time     `json:"ts,omitempty"`
	URL       *string        `json:"url,omitempty"`
	Referrer  *string        `json:"referrer,omitempty"`
	Props     map[string]any `json:"props,omitempty"`
}

func (r *CreateEventRequest) ToEvent() *Event {
	now := time.Now().UTC()
	timestamp := now
	if r.Timestamp != nil {
		timestamp = r.Timestamp.UTC()
	}

	props := r.Props
	if props == nil {
		props = make(map[string]any)
	}

	return &Event{
		SiteID:    r.SiteID,
		UserID:    r.UserID,
		SessionID: r.SessionID,
		Name:      r.Name,
		Timestamp: timestamp,
		URL:       r.URL,
		Referrer:  r.Referrer,
		Props:     props,
	}
}

func (r *CreateEventRequest) Validate() error {
	if r.SiteID == "" {
		return NewValidationError("site_id", "site_id is required")
	}
	if r.Name == "" {
		return NewValidationError("name", "name is required")
	}
	return nil
}
