-- Immutable owner-provided execution scope, independent from agent output.
CREATE TABLE offline_run_scopes (
 run_id TEXT PRIMARY KEY NOT NULL REFERENCES runs(id) ON DELETE RESTRICT,
 workspace TEXT NOT NULL CHECK(length(workspace)>0),
 baseline TEXT NOT NULL CHECK(length(baseline)>0)
);
-- migrate: split
CREATE TRIGGER offline_run_scopes_immutable BEFORE UPDATE ON offline_run_scopes BEGIN SELECT RAISE(ABORT, 'immutable offline run scope'); END;
-- migrate: split
CREATE TRIGGER offline_run_scopes_retained BEFORE DELETE ON offline_run_scopes BEGIN SELECT RAISE(ABORT, 'retained offline run scope'); END;
