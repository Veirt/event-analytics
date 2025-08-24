package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/veirt/event-analytics/internal/domain"
)

type AnalyticsUsecase struct {
	analyticsRepo domain.AnalyticsRepository
}

func NewAnalyticsUsecase(analyticsRepo domain.AnalyticsRepository) *AnalyticsUsecase {
	return &AnalyticsUsecase{
		analyticsRepo: analyticsRepo,
	}
}

func (u *AnalyticsUsecase) GetTopPages(ctx context.Context, siteID string, from, to *time.Time) ([]domain.PageView, error) {
	query := domain.NewGetTopPagesQuery(siteID)

	if from != nil {
		query.From = from.UTC()
	}
	if to != nil {
		query.To = to.UTC().Add(24 * time.Hour)
	}

	if err := query.Validate(); err != nil {
		return nil, err
	}

	results, err := u.analyticsRepo.GetTopPages(ctx, query)
	if err != nil {
		slog.Error("analytics_usecase: failed to get top pages",
			"site_id", siteID,
			"from", query.From,
			"to", query.To,
			"error", err)
		return nil, err
	}

	slog.Info("analytics_usecase: retrieved top pages",
		"site_id", siteID,
		"count", len(results),
		"from", query.From,
		"to", query.To)

	return results, nil
}

func (u *AnalyticsUsecase) GetActiveUsers(ctx context.Context, siteID string, from, to *time.Time, granularity string) ([]domain.ActiveUser, error) {
	query := domain.NewGetActiveUsersQuery(siteID)

	if from != nil {
		query.From = from.UTC()
	}
	if to != nil {
		query.To = to.UTC().Add(24 * time.Hour)
	}

	activeUsers, err := u.analyticsRepo.GetActiveUsers(ctx, query)
	if err != nil {
		slog.Error("analytics_usecase: failed to get active users",
			"site_id", siteID,
			"from", query.From,
			"to", query.To,
			"granularity", granularity,
			"error", err)
		return nil, err
	}

	slog.Info("analytics_usecase: retrieved active users",
		"site_id", siteID,
		"count", activeUsers,
		"from", query.From,
		"to", query.To,
		"granularity", granularity)

	return activeUsers, nil

}
