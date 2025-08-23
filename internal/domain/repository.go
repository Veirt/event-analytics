package domain

import (
	"context"
)

type EventRepository interface {
	CreateEvent(ctx context.Context, event *Event) error
}

type AnalyticsRepository interface {
	GetTopPages(ctx context.Context, query *AnalyticsQuery) ([]PageView, error)
}
