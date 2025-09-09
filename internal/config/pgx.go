package config

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/viper"
)

type PoolType int

func MustNewPool(cfg *viper.Viper, cfgKey string) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), cfg.GetString(cfgKey))
	if err != nil {
		slog.Error("pgx: error when creating database connection pool", "err", err)
		os.Exit(1)
	}

	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("pgx: error when pinging database", "err", err)
		os.Exit(1)
	}

	poolConfig := pool.Config()
	poolConfig.ConnConfig.RuntimeParams["TimeZone"] = "UTC"
	poolConfig.MinConns = int32(cfg.GetInt("database.min_conns"))
	poolConfig.MaxConns = int32(cfg.GetInt("database.max_conns"))
	poolConfig.MaxConnIdleTime = cfg.GetDuration("database.max_conn_idle_time")
	poolConfig.MaxConnLifetime = cfg.GetDuration("database.max_conn_lifetime")

	return pool
}
