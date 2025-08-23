package config

import "time"

const (
	// Server configuration
	DefaultServerPort = ":3000"
	
	// Database configuration
	DefaultMinConns         = 2
	DefaultMaxConns         = 10
	DefaultMaxConnIdleTime  = 30 * time.Minute
	DefaultMaxConnLifetime  = 1 * time.Hour
	DefaultQueryTimeout     = 3 * time.Second
	
	// Event constants
	PageViewEventName = "page_view"
	
	// Analytics defaults
	DefaultAnalyticsRange = 7 * 24 * time.Hour // 7 days
)
