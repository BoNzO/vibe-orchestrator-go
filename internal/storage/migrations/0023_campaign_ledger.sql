-- M5 campaign accounting and shared ceiling ledger. A campaign owns the
-- immutable run order, per-run ceilings, global ceiling and campaign deadline.
CREATE TABLE IF NOT EXISTS campaigns (
  id TEXT PRIMARY KEY,
  protocol_sha256 TEXT NOT NULL CHECK(length(protocol_sha256)=64),
  global_cap_usd REAL NOT NULL CHECK(global_cap_usd>0),
  per_run_cap_usd REAL NOT NULL CHECK(per_run_cap_usd>0 AND per_run_cap_usd<=global_cap_usd),
  deadline_at TEXT NOT NULL,
  status TEXT NOT NULL CHECK(status IN ('open','expired','closed')),
  created_at TEXT NOT NULL
);
-- migrate: split
CREATE TABLE IF NOT EXISTS campaign_runs (
  campaign_id TEXT NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
  slot INTEGER NOT NULL CHECK(slot>=1),
  block TEXT NOT NULL,
  project TEXT NOT NULL,
  repetition INTEGER NOT NULL CHECK(repetition>=1),
  position INTEGER NOT NULL CHECK(position>=1),
  arm TEXT NOT NULL CHECK(arm IN ('A','B','C')),
  run_id TEXT,
  status TEXT NOT NULL CHECK(status IN ('pending','running','completed','failed','aborted','timed_out','budget_exhausted','campaign_timeout','inconclusive')),
  started_at TEXT NOT NULL DEFAULT '',
  stopped_at TEXT NOT NULL DEFAULT '',
  PRIMARY KEY(campaign_id, slot),
  UNIQUE(campaign_id, run_id)
);
-- migrate: split
CREATE TABLE IF NOT EXISTS campaign_calls (
  campaign_id TEXT NOT NULL,
  run_id TEXT NOT NULL,
  call_id TEXT NOT NULL,
  arm TEXT NOT NULL CHECK(arm IN ('A','B','C')),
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
  PRIMARY KEY(campaign_id, run_id, call_id),
  FOREIGN KEY(campaign_id, run_id) REFERENCES campaign_runs(campaign_id, run_id)
);
