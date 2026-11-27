-- An attempt may authorize exactly one durable execution intent. The claim is
-- inserted atomically with intent preparation, before any external effect.
CREATE TABLE execution_attempt_claims (
  attempt_id TEXT PRIMARY KEY NOT NULL REFERENCES attempts(id) ON DELETE RESTRICT,
  intent_id TEXT NOT NULL UNIQUE REFERENCES execution_intents(id) ON DELETE RESTRICT,
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE RESTRICT,
  created_at TEXT NOT NULL
);
