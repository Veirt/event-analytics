package usecase

import (
	"context"
	"log/slog"

	"github.com/veirt/event-analytics/internal/domain"
)

type EventUsecase struct {
	eventRepo domain.EventRepository
}

func NewEventUsecase(eventRepo domain.EventRepository) *EventUsecase {
	return &EventUsecase{
		eventRepo: eventRepo,
	}
}

func (u *EventUsecase) CreateEvent(ctx context.Context, req *domain.CreateEventRequest) (*domain.Event, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	event := req.ToEvent()

	if err := u.eventRepo.CreateEvent(ctx, event); err != nil {
		slog.Error("event_usecase: failed to create event",
			"site_id", event.SiteID,
			"name", event.Name,
			"error", err)
		return nil, err
	}

	slog.Info("event_usecase: event created successfully",
		"site_id", event.SiteID,
		"name", event.Name,
		"timestamp", event.Timestamp,
		"user_id", event.UserID,
		"session_id", event.SessionID)

	return event, nil
}
