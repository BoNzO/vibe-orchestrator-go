-- Migration 0013: owner-controlled verification criteria, trusted policy,
-- versioned manifests and decision history. Manifests are append-only by
-- convention (no updater); evidence is bound to a canonical hash.

CREATE TABLE IF NOT EXISTS verification_criteria (
  run_id TEXT NOT NULL,
  version INTEGER NOT NULL,
  criteria_json TEXT NOT NULL,
  criteria_hash TEXT NOT NULL,
  actor TEXT NOT NULL,
  authorization TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  PRIMARY KEY (run_id, version)
);
-- migrate: split
CREATE TABLE IF NOT EXISTS verification_policies (
  run_id TEXT NOT NULL,
  version INTEGER NOT NULL,
  policy_json TEXT NOT NULL,
  policy_hash TEXT NOT NULL,
  criteria_version INTEGER NOT NULL,
  actor TEXT NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY (run_id, version)
);
-- migrate: split
CREATE TABLE IF NOT EXISTS verification_manifests (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  task_id TEXT NOT NULL,
  attempt_id TEXT NOT NULL,
  candidate_commit TEXT NOT NULL,
  status TEXT NOT NULL,
  manifest_json TEXT NOT NULL,
  created_at TEXT NOT NULL
);
-- migrate: split
CREATE INDEX IF NOT EXISTS verification_manifests_lookup
  ON verification_manifests(run_id, task_id, created_at);
-- migrate: split
CREATE TABLE IF NOT EXISTS verification_decisions (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  kind TEXT NOT NULL,
  actor TEXT NOT NULL,
  approved INTEGER NOT NULL,
  reason TEXT NOT NULL DEFAULT '',
  payload_json TEXT NOT NULL DEFAULT '{}',
  created_at TEXT NOT NULL
);
-- migrate: split
CREATE INDEX IF NOT EXISTS verification_decisions_lookup
  ON verification_decisions(run_id, created_at);
