package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/veirt/event-analytics/internal/domain"
)

type PostgresEventRepository struct {
	writePool *pgxpool.Pool
	readPool  *pgxpool.Pool
}

func NewPostgresEventRepository(writePool, readPool *pgxpool.Pool) *PostgresEventRepository {
	return &PostgresEventRepository{
		writePool: writePool,
		readPool:  readPool,
	}
}

func (r *PostgresEventRepository) CreateEvent(ctx context.Context, event *domain.Event) error {
	const query = `
		INSERT INTO events (site_id, user_id, session_id, name, timestamp, url, referrer, props)
		VALUES (@site_id, @user_id, @session_id, @name, @timestamp, @url, @referrer, @props)
	`

	args := pgx.NamedArgs{
		"site_id":    event.SiteID,
		"user_id":    event.UserID,
		"session_id": event.SessionID,
		"name":       event.Name,
		"timestamp":  event.Timestamp,
		"url":        event.URL,
		"referrer":   event.Referrer,
		"props":      event.Props,
	}

	_, err := r.writePool.Exec(ctx, query, args)
	return err
}
