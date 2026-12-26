-- M5 A06: authoritative reconciliation evidence bound to one physical call.
-- The ledger records the authority, original request fingerprint, usage/cost
-- and digest; rows are immutable and single-use.
CREATE TABLE IF NOT EXISTS campaign_call_reconciliation_evidence (
  campaign_id TEXT NOT NULL,
  run_id TEXT NOT NULL DEFAULT '',
  execution_id TEXT NOT NULL DEFAULT '',
  call_id TEXT NOT NULL,
  evidence_digest TEXT NOT NULL UNIQUE CHECK(length(evidence_digest)=64),
  authority TEXT NOT NULL CHECK(length(authority)>0),
  provider TEXT NOT NULL CHECK(length(provider)>0),
  request_fingerprint TEXT NOT NULL CHECK(length(request_fingerprint)=64),
  evidence_usage_json TEXT NOT NULL,
  cost_usd REAL NOT NULL CHECK(cost_usd>=0),
  provenance TEXT NOT NULL CHECK(provenance='measured'),
  issued_at TEXT NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY(campaign_id, run_id, execution_id, call_id)
);
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_call_reconciliation_evidence_no_update
BEFORE UPDATE ON campaign_call_reconciliation_evidence
BEGIN
  SELECT RAISE(ABORT, 'campaign reconciliation evidence immutable');
END;
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_call_reconciliation_evidence_no_delete
BEFORE DELETE ON campaign_call_reconciliation_evidence
BEGIN
  SELECT RAISE(ABORT, 'campaign reconciliation evidence immutable');
END;
