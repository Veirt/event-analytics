CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_events_site_name_ts_inc_url
ON events (site_id, name, timestamp)
INCLUDE (url);
