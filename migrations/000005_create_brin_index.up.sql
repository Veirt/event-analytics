CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_events_ts_brin
ON events USING brin (timestamp);
