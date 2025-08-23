package config

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/viper"
)

func MustNewPool(cfg *viper.Viper) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), cfg.GetString("database.url"))
	if err != nil {
		slog.Error("error when creating database connection pool", "err", err)
		os.Exit(1)
	}

	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("error when pinging database", "err", err)
		os.Exit(1)
	}

	return pool
}
