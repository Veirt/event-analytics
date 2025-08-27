package config

import "time"

const (
	// Server configuration
	DefaultServerPort = ":3000"

	// Database configuration
	DefaultQueryTimeout = 3 * time.Second

	// Event constants
	PageViewEventName = "page_view"

	// Analytics defaults
	DefaultAnalyticsRange = 7 * 24 * time.Hour // 7 days
)
