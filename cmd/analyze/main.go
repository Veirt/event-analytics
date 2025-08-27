package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	var (
		dsn     = flag.String("dsn", os.Getenv("DATABASE_URL"), "Postgres DSN (env DATABASE_URL if empty)")
		table   = flag.String("table", "public.events", "table to analyze (schema.name)")
		vacuum  = flag.Bool("vacuum", false, "use VACUUM (ANALYZE, VERBOSE) instead of ANALYZE")
		verbose = flag.Bool("verbose", true, "print extra info")
		timeout = flag.Duration("timeout", 10*time.Minute, "overall timeout for analyze")
	)
	flag.Parse()

	if *dsn == "" {
		log.Fatal("missing DSN: provide -dsn or set DATABASE_URL")
	}

	// Connect
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	conn, err := pgx.Connect(ctx, *dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, `SET TIME ZONE 'UTC'`); err != nil && *verbose {
		log.Printf("warn: set timezone: %v", err)
	}

	start := time.Now()
	var sql string
	if *vacuum {
		sql = fmt.Sprintf(`VACUUM (ANALYZE, VERBOSE) %s`, *table)
	} else {
		// VERBOSE output goes to server logs; command still ensures stats are up to date.
		sql = fmt.Sprintf(`ANALYZE VERBOSE %s`, *table)
	}

	if *verbose {
		log.Printf("Running: %s", sql)
	}
	if _, err := conn.Exec(ctx, sql); err != nil {
		log.Fatalf("analyze: %v", err)
	}
	elapsed := time.Since(start).Round(time.Millisecond)

	// Show confirmation from pg_stat_all_tables
	var (
		schema, rel                  string
		nLive, nDead                 int64
		lastAnalyze, lastAutoAnalyze *time.Time
	)
	q := `
SELECT schemaname, relname, n_live_tup, n_dead_tup, last_analyze, last_autoanalyze
FROM pg_stat_all_tables
WHERE schemaname = split_part($1, '.', 1)
  AND relname    = split_part($1, '.', 2)
`
	if err := conn.QueryRow(ctx, q, *table).Scan(&schema, &rel, &nLive, &nDead, &lastAnalyze, &lastAutoAnalyze); err != nil {
		log.Fatalf("pg_stat_all_tables: %v", err)
	}

	fmt.Printf("OK: stats updated for %s.%s in %s\n", schema, rel, elapsed)
	fmt.Printf("   n_live_tup=%d n_dead_tup=%d\n", nLive, nDead)
	fmt.Printf("   last_analyze=%v last_autoanalyze=%v\n", ts(lastAnalyze), ts(lastAutoAnalyze))
}

func ts(t *time.Time) string {
	if t == nil {
		return "NULL"
	}
	return t.UTC().Format(time.RFC3339)
}
