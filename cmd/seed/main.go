package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

type Props map[string]any

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func main() {
	var (
		total      = flag.Int("total", 1_000_000, "total number of events to generate")
		batchSize  = flag.Int("batch", 10_000, "rows per COPY batch")
		days       = flag.Int("days", 30, "spread timestamps across the last N days")
		sitesN     = flag.Int("sites", 5, "number of distinct site_id values")
		seed       = flag.Int64("seed", 42, "PRNG seed for reproducibility")
		sitePrefix = flag.String("site_prefix", "site-", "prefix for site IDs (e.g., site-1)")
		dsn        = flag.String("dsn", os.Getenv("DATABASE_URL"), "Postgres DSN (env DATABASE_URL if empty)")
		base       = flag.String("base_time", "2025-08-01T00:00:00Z", "fixed base time (RFC3339)")
		clear      = flag.Bool("truncate", false, "TRUNCATE events before seeding")
	)
	flag.Parse()

	if *dsn == "" {
		log.Fatal("missing DSN: provide -dsn or set DATABASE_URL")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, *dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, `SET TIME ZONE 'UTC'`); err != nil {
		log.Printf("warn: set timezone: %v", err)
	}

	if *clear {
		log.Printf("TRUNCATE events …")
		if _, err := conn.Exec(ctx, `TRUNCATE TABLE events RESTART IDENTITY`); err != nil {
			log.Fatalf("truncate: %v", err)
		}
	}

	rng := rand.New(rand.NewSource(*seed))
	baseTime, _ := time.Parse(time.RFC3339, *base)
	now := baseTime.UTC()

	// Catalogs (weighted for a realistic distribution)
	siteIDs := make([]string, *sitesN)
	for i := 0; i < *sitesN; i++ {
		siteIDs[i] = fmt.Sprintf("%s%d", *sitePrefix, i+1)
	}

	eventNames := weighted(
		[]string{"page_view", "signup_start", "signup_submit", "login", "product_view", "add_to_cart", "checkout_start", "purchase"},
		[]int{55, 6, 3, 8, 15, 7, 4, 2},
	)
	urls := weighted(
		[]string{"/", "/pricing", "/docs", "/blog", "/product/alpha", "/product/beta", "/cart", "/checkout"},
		[]int{30, 8, 12, 12, 12, 10, 8, 8},
	)
	referrers := weighted(
		[]string{"", "https://google.com", "https://bing.com", "https://twitter.com", "https://news.ycombinator.com", "https://t.co/xyz"},
		[]int{35, 35, 5, 10, 10, 5},
	)
	uas := weighted(
		[]string{"Chrome", "Safari", "Firefox", "Edge"},
		[]int{55, 20, 15, 10},
	)
	countries := weighted(
		[]string{"US", "IN", "ID", "DE", "GB", "BR", "JP", "AU"},
		[]int{20, 18, 10, 8, 8, 12, 8, 6},
	)
	campaigns := weighted(
		[]string{"", "spring_sale", "launch_x", "content_marketing"},
		[]int{70, 15, 10, 5},
	)
	experiments := weighted(
		[]string{"A", "B", ""},
		[]int{45, 45, 10},
	)

	// Controls “new vs returning” user reuse & session reuse
	userBase := 400_000    // approximate distinct users
	sessionPerUserAvg := 3 // rough multiplier for session variety
	secSpan := int64(*days * 24 * 3600)

	log.Printf("Seeding %d events in batches of %d (days=%d, sites=%d)...", *total, *batchSize, *days, *sitesN)
	start := time.Now()

	z := rand.NewZipf(rng, 1.2, 1, uint64(userBase-1))

	for inserted := 0; inserted < *total; {
		n := min(*batchSize, *total-inserted)
		rows := make([][]any, n)

		for i := range n {
			site := siteIDs[rng.Intn(len(siteIDs))]

			// Heavy-tail user distribution (a few heavy users, many light)
			user := fmt.Sprintf("u-%d", 1+int(z.Uint64()))
			sess := fmt.Sprintf("%s-s-%d", user, rng.Intn(sessionPerUserAvg*10)+1)

			name := pick(rng, eventNames)
			url := pick(rng, urls)
			ref := pick(rng, referrers)

			// Bias timestamps toward "more recent" within [now-days, now]
			offset := time.Duration(randBiasRecent(rng, secSpan)) * time.Second
			ts := now.Add(-offset)

			props := Props{
				"ua":         pick(rng, uas),
				"country":    pick(rng, countries),
				"campaign":   pick(rng, campaigns),
				"experiment": pick(rng, experiments),
			}
			propsJSON := mustJSON(props)

			rows[i] = []any{site, user, sess, name, ts, url, ref, propsJSON}
		}

		copyCount, err := conn.CopyFrom(
			ctx,
			pgx.Identifier{"events"},
			[]string{"site_id", "user_id", "session_id", "name", "timestamp", "url", "referrer", "props"},
			pgx.CopyFromRows(rows),
		)
		if err != nil {
			log.Fatalf("copy: %v", err)
		}

		inserted += int(copyCount)
		if inserted%100_000 == 0 || inserted == *total {
			elapsed := time.Since(start).Round(time.Second)
			log.Printf("Inserted %d / %d (%.1f%%) in %s", inserted, *total, float64(inserted)/float64(*total)*100.0, elapsed)
		}
	}

	log.Printf("Done. Total: %d rows in %s", *total, time.Since(start).Round(time.Second))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type weightedChoice[T any] struct {
	val   T
	cumWt int
}

func weighted[T any](values []T, weights []int) []weightedChoice[T] {
	if len(values) != len(weights) {
		panic("values and weights must match")
	}
	sum := 0
	out := make([]weightedChoice[T], len(values))
	for i, v := range values {
		sum += weights[i]
		out[i] = weightedChoice[T]{val: v, cumWt: sum}
	}
	return out
}

func pick[T any](rng *rand.Rand, table []weightedChoice[T]) T {
	max := table[len(table)-1].cumWt
	r := rng.Intn(max) + 1
	for _, c := range table {
		if r <= c.cumWt {
			return c.val
		}
	}
	return table[len(table)-1].val
}

func randBiasRecent(rng *rand.Rand, span int64) int64 {
	u := rng.Float64()
	b := u * u
	return int64(b * float64(span))
}
