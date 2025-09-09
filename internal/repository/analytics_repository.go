package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/veirt/event-analytics/internal/config"
	"github.com/veirt/event-analytics/internal/domain"
)

type PostgresAnalyticsRepository struct {
	writePool *pgxpool.Pool
	readPool  *pgxpool.Pool
}

func NewPostgresAnalyticsRepository(writePool, readPool *pgxpool.Pool) *PostgresAnalyticsRepository {
	return &PostgresAnalyticsRepository{
		writePool: writePool,
		readPool:  readPool,
	}
}

func (r *PostgresAnalyticsRepository) GetTopPages(ctx context.Context, query *domain.GetTopPagesQuery) ([]domain.PageView, error) {
	const sqlQuery = `
		SELECT url, COUNT(*) AS views
		FROM events
		WHERE site_id = @site_id
		  AND name = @event_name
		  AND timestamp >= @from
		  AND timestamp < @to
		GROUP BY url
		ORDER BY views DESC
	`

	args := pgx.NamedArgs{
		"site_id":    query.SiteID,
		"event_name": config.PageViewEventName,
		"from":       query.From,
		"to":         query.To,
	}

	ctx, cancel := context.WithTimeout(ctx, config.DefaultQueryTimeout)
	defer cancel()

	rows, err := r.readPool.Query(ctx, sqlQuery, args)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.PageView
	for rows.Next() {
		var pv domain.PageView
		if err := rows.Scan(&pv.URL, &pv.Views); err != nil {
			return nil, err
		}
		results = append(results, pv)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (r *PostgresAnalyticsRepository) GetActiveUsers(ctx context.Context, query *domain.GetActiveUsersQuery) ([]domain.ActiveUser, error) {
	var sqlQuery string
	switch query.Granularity {
	case "daily":
		sqlQuery = `
		SELECT DATE_TRUNC('day', timestamp) AS time, COUNT(DISTINCT user_id) AS active_users
		FROM events
		WHERE site_id = @site_id
		  AND timestamp >= @from
		  AND timestamp < @to
		GROUP BY DATE_TRUNC('day', timestamp)
		ORDER BY DATE_TRUNC('day', timestamp)
		`

	case "hourly":
		sqlQuery = `
		SELECT DATE_TRUNC('hour', timestamp) AS time, COUNT(DISTINCT user_id) AS active_users
		FROM events
		WHERE site_id = @site_id
		  AND timestamp >= @from
		  AND timestamp < @to
		GROUP BY DATE_TRUNC('hour', timestamp)
		ORDER BY DATE_TRUNC('hour', timestamp)
		`
	}

	args := pgx.NamedArgs{
		"site_id": query.SiteID,
		"from":    query.From,
		"to":      query.To,
	}

	ctx, cancel := context.WithTimeout(ctx, config.DefaultQueryTimeout)
	defer cancel()

	var results []domain.ActiveUser
	rows, err := r.readPool.Query(ctx, sqlQuery, args)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var pv domain.ActiveUser
		if err := rows.Scan(&pv.Timestamp, &pv.ActiveUsers); err != nil {
			return nil, err
		}
		pv.Timestamp = pv.Timestamp.UTC()
		results = append(results, pv)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
