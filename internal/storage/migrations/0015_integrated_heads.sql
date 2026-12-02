-- Migration 0015: authorized integrated head per hardened run. The original
-- offline_run_scopes baseline remains immutable; this row advances only through
-- a valid task approval transaction.
CREATE TABLE IF NOT EXISTS run_integrated_heads (
  run_id TEXT PRIMARY KEY,
  head_commit TEXT NOT NULL,
  base_commit TEXT NOT NULL,
  workspace TEXT NOT NULL,
  task_id TEXT NOT NULL,
  attempt_id TEXT NOT NULL,
  manifest_id TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
