-- M5 A05: provider quota preflight policy and immutable observations separate
-- from monetary caps/reservations. A stale/unknown/insufficient observation
-- blocks campaign admission fail-closed.
CREATE TABLE IF NOT EXISTS campaign_provider_quota_policy (
  campaign_id TEXT PRIMARY KEY,
  ttl_seconds INTEGER NOT NULL CHECK(ttl_seconds>0),
  min_free_percent INTEGER NOT NULL CHECK(min_free_percent>=0 AND min_free_percent<=100),
  FOREIGN KEY(campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE
);
-- migrate: split
CREATE TABLE IF NOT EXISTS campaign_provider_quota_checks (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  campaign_id TEXT NOT NULL,
  observed_at TEXT NOT NULL,
  status TEXT NOT NULL CHECK(status IN ('quota_available','quota_insufficient','quota_unknown','quota_stale','rate_limited','auth_failed','timeout','connection_reset','refused_before_send','potentially_received')),
  refusal_class TEXT NOT NULL DEFAULT '',
  reason TEXT NOT NULL DEFAULT '',
  min_free_percent INTEGER NOT NULL,
  ttl_seconds INTEGER NOT NULL,
  meters_json TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  FOREIGN KEY(campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE
);
-- migrate: split
CREATE INDEX IF NOT EXISTS campaign_provider_quota_checks_latest
ON campaign_provider_quota_checks(campaign_id, id DESC);
