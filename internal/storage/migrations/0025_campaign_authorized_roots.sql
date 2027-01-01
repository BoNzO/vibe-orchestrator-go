-- Durable campaign slot artifact-root registry. A campaign coordinator records
-- the exact canonical fixture root and its fixture identity before any C-slot
-- effect. Historical-effect audits may trust only roots registered for the
-- same campaign; the journal itself cannot grant trust.
CREATE TABLE IF NOT EXISTS campaign_authorized_roots (
  campaign_id TEXT NOT NULL,
  run_id TEXT NOT NULL,
  slot INTEGER NOT NULL CHECK(slot>=1),
  root TEXT NOT NULL CHECK(length(root)>1),
  fixture_identity TEXT NOT NULL CHECK(length(fixture_identity)>0),
  created_at TEXT NOT NULL,
  PRIMARY KEY(campaign_id, run_id),
  UNIQUE(campaign_id, slot),
  FOREIGN KEY(campaign_id, run_id) REFERENCES campaign_runs(campaign_id, run_id) ON DELETE RESTRICT
);
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_authorized_roots_insert_running
BEFORE INSERT ON campaign_authorized_roots
WHEN NOT EXISTS (
  SELECT 1 FROM campaign_runs
  WHERE campaign_id=NEW.campaign_id AND run_id=NEW.run_id AND slot=NEW.slot AND status='running'
)
BEGIN
  SELECT RAISE(ABORT, 'campaign authorized root requires a running slot');
END;
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_authorized_roots_no_update
BEFORE UPDATE ON campaign_authorized_roots
BEGIN
  SELECT RAISE(ABORT, 'campaign authorized root is immutable');
END;
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_authorized_roots_no_delete
BEFORE DELETE ON campaign_authorized_roots
BEGIN
  SELECT RAISE(ABORT, 'campaign authorized root is immutable');
END;
