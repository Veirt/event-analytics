CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_events_pv_site_ts_inc_url
ON events (site_id, timestamp)
INCLUDE (url)
WHERE name = 'page_view';
