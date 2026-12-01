-- Gateway authorization and request reservations belong to an existing M1 intent.
CREATE TABLE gateway_authorizations (
  intent_id TEXT PRIMARY KEY NOT NULL REFERENCES execution_intents(id) ON DELETE RESTRICT,
  token_hash TEXT NOT NULL CHECK(length(token_hash)=64),
  provider TEXT NOT NULL,
  model TEXT NOT NULL,
  path TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  max_requests INTEGER NOT NULL CHECK(max_requests BETWEEN 1 AND 100),
  max_request_bytes INTEGER NOT NULL CHECK(max_request_bytes BETWEEN 1 AND 1048576),
  max_response_bytes INTEGER NOT NULL CHECK(max_response_bytes BETWEEN 1 AND 8388608),
  max_output_tokens INTEGER NOT NULL CHECK(max_output_tokens BETWEEN 0 AND 4096),
  timeout_ms INTEGER NOT NULL CHECK(timeout_ms BETWEEN 1000 AND 1800000),
  reserved INTEGER NOT NULL DEFAULT 0 CHECK(reserved>=0 AND reserved<=max_requests),
  state TEXT NOT NULL DEFAULT 'active' CHECK(state IN ('active','revoked','uncertain')),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
-- migrate: split
CREATE TABLE gateway_requests (
  intent_id TEXT NOT NULL REFERENCES gateway_authorizations(intent_id) ON DELETE RESTRICT,
  ordinal INTEGER NOT NULL CHECK(ordinal>=1),
  state TEXT NOT NULL CHECK(state IN ('expected','observed','uncertain')),
  input_tokens INTEGER NOT NULL DEFAULT 0 CHECK(input_tokens>=0),
  output_tokens INTEGER NOT NULL DEFAULT 0 CHECK(output_tokens>=0),
  monetary_cost_usd REAL NOT NULL DEFAULT 0 CHECK(monetary_cost_usd>=0),
  allowance_usd REAL NOT NULL DEFAULT 0 CHECK(allowance_usd>=0),
  billing_source TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(intent_id,ordinal)
);
-- migrate: split
CREATE INDEX gateway_requests_pending ON gateway_requests(state) WHERE state='expected';
