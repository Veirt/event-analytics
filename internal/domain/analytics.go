package domain

import (
	"fmt"
	"time"
)

type PageView struct {
	URL   string `json:"url" db:"url"`
	Views int64  `json:"views" db:"views"`
}

type AnalyticsQuery struct {
	SiteID string    `json:"site_id"`
	From   time.Time `json:"from"`
	To     time.Time `json:"to"`
}

func NewAnalyticsQuery(siteID string) *AnalyticsQuery {
	now := time.Now().UTC()
	return &AnalyticsQuery{
		SiteID: siteID,
		From:   now.Truncate(24*time.Hour).AddDate(0, 0, -7), // Last 7 days
		To:     now,
	}
}

func (q *AnalyticsQuery) Validate() error {
	if q.SiteID == "" {
		return NewValidationError("site_id", "site_id is required")
	}
	if !q.From.Before(q.To) {
		return NewValidationError("date_range", "from must be earlier than to")
	}
	return nil
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

func IsValidationError(err error) bool {
	_, ok := err.(*ValidationError)
	return ok
}
