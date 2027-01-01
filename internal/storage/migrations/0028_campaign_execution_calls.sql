-- M5 F2/T10: physical replica execution accounting in the same global budget.
-- Observed settlements are immutable; unknown calls require an explicit,
-- single-use authoritative reconciliation evidence record.
CREATE TRIGGER IF NOT EXISTS campaign_calls_observed_immutable
BEFORE UPDATE ON campaign_calls
WHEN OLD.state='observed'
BEGIN
  SELECT RAISE(ABORT, 'campaign observed call is immutable');
END;
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_calls_observed_no_delete
BEFORE DELETE ON campaign_calls
WHEN OLD.state='observed'
BEGIN
  SELECT RAISE(ABORT, 'campaign observed call is immutable');
END;
-- migrate: split
CREATE TABLE IF NOT EXISTS campaign_execution_calls (
  campaign_id TEXT NOT NULL,
  execution_id TEXT NOT NULL,
  call_id TEXT NOT NULL,
  model TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state IN ('expected','observed','unknown')),
  reserved_cost_usd REAL NOT NULL CHECK(reserved_cost_usd>=0),
  cost_usd REAL,
  cost_provenance TEXT NOT NULL DEFAULT '' CHECK(cost_provenance IN ('','measured','estimated','unknown')),
  input_tokens INTEGER NOT NULL DEFAULT 0,
  output_tokens INTEGER NOT NULL DEFAULT 0,
  allowance_usd REAL NOT NULL DEFAULT 0,
  billing_source TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(campaign_id, execution_id, call_id),
  FOREIGN KEY(campaign_id, execution_id) REFERENCES campaign_executions(campaign_id, execution_id) ON DELETE RESTRICT
);
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_execution_calls_observed_immutable
BEFORE UPDATE ON campaign_execution_calls
WHEN OLD.state='observed'
BEGIN
  SELECT RAISE(ABORT, 'campaign observed execution call is immutable');
END;
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_execution_calls_observed_no_delete
BEFORE DELETE ON campaign_execution_calls
WHEN OLD.state='observed'
BEGIN
  SELECT RAISE(ABORT, 'campaign observed execution call is immutable');
END;
-- migrate: split
CREATE TABLE IF NOT EXISTS campaign_call_reconciliations (
  campaign_id TEXT NOT NULL,
  run_id TEXT NOT NULL DEFAULT '',
  execution_id TEXT NOT NULL DEFAULT '',
  call_id TEXT NOT NULL,
  evidence_digest TEXT NOT NULL UNIQUE CHECK(length(evidence_digest)=64),
  created_at TEXT NOT NULL,
  PRIMARY KEY(campaign_id, run_id, execution_id, call_id)
);
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_call_reconciliations_no_update
BEFORE UPDATE ON campaign_call_reconciliations
BEGIN
  SELECT RAISE(ABORT, 'campaign reconciliation evidence immutable');
END;
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_call_reconciliations_no_delete
BEFORE DELETE ON campaign_call_reconciliations
BEGIN
  SELECT RAISE(ABORT, 'campaign reconciliation evidence immutable');
END;
