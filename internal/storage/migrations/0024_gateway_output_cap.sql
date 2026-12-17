-- M5 owner amendment: allow the funded 8192 output-token cap through the
-- durable gateway authorization. SQLite cannot alter a CHECK constraint, so
-- the parent and its referencing table are rebuilt transactionally.
CREATE TABLE gateway_authorizations_new (
  intent_id TEXT PRIMARY KEY NOT NULL REFERENCES execution_intents(id) ON DELETE RESTRICT,
  token_hash TEXT NOT NULL CHECK(length(token_hash)=64),
  provider TEXT NOT NULL,
  model TEXT NOT NULL,
  path TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  max_requests INTEGER NOT NULL CHECK(max_requests BETWEEN 1 AND 100),
  max_request_bytes INTEGER NOT NULL CHECK(max_request_bytes BETWEEN 1 AND 1048576),
  max_response_bytes INTEGER NOT NULL CHECK(max_response_bytes BETWEEN 1 AND 8388608),
  max_output_tokens INTEGER NOT NULL CHECK(max_output_tokens BETWEEN 0 AND 8192),
  timeout_ms INTEGER NOT NULL CHECK(timeout_ms BETWEEN 1000 AND 1800000),
  reserved INTEGER NOT NULL DEFAULT 0 CHECK(reserved>=0 AND reserved<=max_requests),
  state TEXT NOT NULL DEFAULT 'active' CHECK(state IN ('active','revoked','uncertain')),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  max_request_cost_usd REAL NOT NULL DEFAULT 0,
  require_cost_bound INTEGER NOT NULL DEFAULT 0,
  max_request_input_tokens INTEGER NOT NULL DEFAULT 0,
  config_fingerprint TEXT NOT NULL DEFAULT ''
);
-- migrate: split
INSERT INTO gateway_authorizations_new (
  intent_id,token_hash,provider,model,path,expires_at,max_requests,max_request_bytes,max_response_bytes,
  max_output_tokens,timeout_ms,reserved,state,created_at,updated_at,max_request_cost_usd,
  require_cost_bound,max_request_input_tokens,config_fingerprint
)
SELECT intent_id,token_hash,provider,model,path,expires_at,max_requests,max_request_bytes,max_response_bytes,
  max_output_tokens,timeout_ms,reserved,state,created_at,updated_at,max_request_cost_usd,
  require_cost_bound,max_request_input_tokens,config_fingerprint
FROM gateway_authorizations;
-- migrate: split
CREATE TABLE gateway_requests_new (
  intent_id TEXT NOT NULL REFERENCES gateway_authorizations_new(intent_id) ON DELETE RESTRICT,
  ordinal INTEGER NOT NULL CHECK(ordinal>=1),
  state TEXT NOT NULL CHECK(state IN ('expected','observed','uncertain')),
  input_tokens INTEGER NOT NULL DEFAULT 0 CHECK(input_tokens>=0),
  output_tokens INTEGER NOT NULL DEFAULT 0 CHECK(output_tokens>=0),
  monetary_cost_usd REAL NOT NULL DEFAULT 0 CHECK(monetary_cost_usd>=0),
  allowance_usd REAL NOT NULL DEFAULT 0 CHECK(allowance_usd>=0),
  billing_source TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  reserved_cost_usd REAL NOT NULL DEFAULT 0,
  reserved_output_tokens INTEGER NOT NULL DEFAULT 0,
  reserved_input_tokens INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY(intent_id,ordinal)
);
-- migrate: split
INSERT INTO gateway_requests_new (
  intent_id,ordinal,state,input_tokens,output_tokens,monetary_cost_usd,allowance_usd,
  billing_source,created_at,updated_at,reserved_cost_usd,reserved_output_tokens,reserved_input_tokens
)
SELECT intent_id,ordinal,state,input_tokens,output_tokens,monetary_cost_usd,allowance_usd,
  billing_source,created_at,updated_at,reserved_cost_usd,reserved_output_tokens,reserved_input_tokens
FROM gateway_requests;
-- migrate: split
DROP TABLE gateway_requests;
-- migrate: split
DROP TABLE gateway_authorizations;
-- migrate: split
ALTER TABLE gateway_authorizations_new RENAME TO gateway_authorizations;
-- migrate: split
ALTER TABLE gateway_requests_new RENAME TO gateway_requests;
-- migrate: split
CREATE INDEX gateway_requests_pending ON gateway_requests(state) WHERE state='expected';
