-- Immutable run configuration binding: the first recorded fingerprint is
-- authoritative for the life of the run.
CREATE TABLE IF NOT EXISTS run_configs (
  run_id TEXT PRIMARY KEY REFERENCES runs(id) ON DELETE CASCADE,
  fingerprint TEXT NOT NULL CHECK(length(fingerprint)=64),
  created_at TEXT NOT NULL
);
-- migrate: split
-- Owner-authorized run-level provider maxima and the recovery reserve, kept in
-- their own table so usage counters stay in budgets. Zero disables a maximum;
-- no value is invented by the schema.
CREATE TABLE IF NOT EXISTS run_budget_caps (
  run_id TEXT PRIMARY KEY REFERENCES runs(id) ON DELETE CASCADE,
  max_input_tokens INTEGER NOT NULL DEFAULT 0,
  max_output_tokens INTEGER NOT NULL DEFAULT 0,
  max_cost_usd REAL NOT NULL DEFAULT 0,
  recovery_reserve_usd REAL NOT NULL DEFAULT 0,
  unknown_requests INTEGER NOT NULL DEFAULT 0
);
