-- Owner-frozen minimum free disk space for a campaign. Zero/absent preserves
-- the historical behaviour for non-M5 callers; positive thresholds are
-- enforced at start and before every slot admission.
CREATE TABLE IF NOT EXISTS campaign_disk_limits (
  campaign_id TEXT PRIMARY KEY,
  min_free_bytes INTEGER NOT NULL CHECK(min_free_bytes>=0),
  FOREIGN KEY(campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE
);
