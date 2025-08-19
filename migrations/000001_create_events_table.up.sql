CREATE TABLE events (
  id           BIGSERIAL PRIMARY KEY,
  site_id      TEXT NOT NULL,
  user_id      TEXT,
  session_id   TEXT,
  name         TEXT NOT NULL,
  timestamp    TIMESTAMPTZ NOT NULL,
  url          TEXT,
  referrer     TEXT,
  props        JSONB DEFAULT '{}'::jsonb
);
