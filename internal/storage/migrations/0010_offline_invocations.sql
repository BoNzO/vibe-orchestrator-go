CREATE TABLE offline_run_invocations (
 run_id TEXT PRIMARY KEY NOT NULL REFERENCES runs(id) ON DELETE RESTRICT,
 run_dir TEXT NOT NULL,
 agent TEXT NOT NULL,
 model TEXT NOT NULL,
 message TEXT NOT NULL,
 timeout_ns INTEGER NOT NULL CHECK(timeout_ns>0),
 output_limit INTEGER NOT NULL CHECK(output_limit>0)
);
-- migrate: split
CREATE TRIGGER offline_run_invocations_immutable BEFORE UPDATE ON offline_run_invocations BEGIN SELECT RAISE(ABORT, 'immutable offline invocation'); END;
-- migrate: split
CREATE TRIGGER offline_run_invocations_retained BEFORE DELETE ON offline_run_invocations BEGIN SELECT RAISE(ABORT, 'retained offline invocation'); END;
