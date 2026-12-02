-- Migration 0014: explicit hardened-run classification and trusted
-- verification admissions. The classification is durable and immutable:
-- no in-place conversion between legacy and hardened is permitted.

ALTER TABLE runs ADD COLUMN hardened INTEGER NOT NULL DEFAULT 0 CHECK(hardened IN (0,1));
-- migrate: split
CREATE TRIGGER IF NOT EXISTS runs_hardened_immutable
BEFORE UPDATE OF hardened ON runs
WHEN OLD.hardened <> NEW.hardened
BEGIN
  SELECT RAISE(ABORT, 'run hardening is immutable');
END;
-- migrate: split
CREATE TABLE IF NOT EXISTS verification_admissions (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  scope TEXT NOT NULL CHECK(scope IN ('task','run')),
  task_id TEXT NOT NULL DEFAULT '',
  attempt_id TEXT NOT NULL DEFAULT '',
  candidate_commit TEXT NOT NULL,
  baseline_commit TEXT NOT NULL,
  runtime_identity TEXT NOT NULL,
  dependency_identity TEXT NOT NULL,
  protected_tests_hash TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state IN ('admitted','completed','failed')),
  created_at TEXT NOT NULL,
  completed_at TEXT NOT NULL DEFAULT ''
);
-- migrate: split
ALTER TABLE verification_manifests ADD COLUMN scope TEXT NOT NULL DEFAULT 'task';
-- migrate: split
ALTER TABLE verification_manifests ADD COLUMN admission_id TEXT NOT NULL DEFAULT '';
-- migrate: split
CREATE INDEX IF NOT EXISTS verification_manifests_scope
  ON verification_manifests(run_id, scope, created_at);
-- migrate: split
CREATE TABLE IF NOT EXISTS verification_attestations (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  protected_tests_hash TEXT NOT NULL,
  dependency_identity TEXT NOT NULL,
  runtime_identity TEXT NOT NULL,
  created_at TEXT NOT NULL
);
-- migrate: split
CREATE INDEX IF NOT EXISTS verification_attestations_lookup
  ON verification_attestations(run_id, created_at);
-- migrate: split
CREATE INDEX IF NOT EXISTS verification_admissions_lookup
  ON verification_admissions(run_id, state, created_at);
