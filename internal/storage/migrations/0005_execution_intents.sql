-- Durable journal for one attempt's external execution protocol.
CREATE TABLE execution_intents (
  id TEXT PRIMARY KEY NOT NULL,
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE RESTRICT,
  workspace TEXT NOT NULL CHECK(length(workspace)>0),
  phase TEXT NOT NULL CHECK(phase IN ('prepared','checkpointed','authorized','settled')),
  revision INTEGER NOT NULL CHECK(revision>=1),
  checkpoint_ref TEXT NOT NULL DEFAULT '',
  checkpoint_commit TEXT NOT NULL DEFAULT '',
  outcome TEXT NOT NULL DEFAULT '',
  evidence TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK((phase='prepared' AND checkpoint_ref='' AND checkpoint_commit='') OR phase='settled' OR (checkpoint_ref<>'' AND checkpoint_commit<>'')),
  CHECK((phase='settled' AND outcome IN ('completed','aborted','reconciled') AND evidence<>'') OR (phase<>'settled' AND outcome='' AND evidence=''))
);
-- migrate: split
CREATE UNIQUE INDEX execution_intents_live_run ON execution_intents(run_id) WHERE phase<>'settled';
-- migrate: split
CREATE UNIQUE INDEX execution_intents_live_workspace ON execution_intents(workspace) WHERE phase<>'settled';
