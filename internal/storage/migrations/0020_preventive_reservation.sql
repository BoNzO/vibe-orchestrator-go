-- Preventive provider reservation: the per-request upper bound is recorded
-- before the upstream call and held until the request is observed.
ALTER TABLE gateway_authorizations ADD COLUMN max_request_cost_usd REAL NOT NULL DEFAULT 0;
-- migrate: split
ALTER TABLE gateway_authorizations ADD COLUMN require_cost_bound INTEGER NOT NULL DEFAULT 0;
-- migrate: split
ALTER TABLE gateway_requests ADD COLUMN reserved_cost_usd REAL NOT NULL DEFAULT 0;
-- migrate: split
ALTER TABLE gateway_requests ADD COLUMN reserved_output_tokens INTEGER NOT NULL DEFAULT 0;
-- migrate: split
ALTER TABLE gateway_authorizations ADD COLUMN max_request_input_tokens INTEGER NOT NULL DEFAULT 0;
-- migrate: split
ALTER TABLE gateway_requests ADD COLUMN reserved_input_tokens INTEGER NOT NULL DEFAULT 0;
