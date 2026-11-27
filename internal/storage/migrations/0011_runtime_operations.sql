-- SQLite cannot alter an existing CHECK constraint. Rebuild the additive
-- effect-kind table transactionally while preserving all historical rows.
CREATE TABLE execution_effects_new (
  intent_id TEXT NOT NULL REFERENCES execution_intents(id) ON DELETE RESTRICT,
  kind TEXT NOT NULL CHECK(kind IN ('checkpoint','staging','container','worktree','candidate','output','runtime')),
  resource TEXT NOT NULL CHECK(length(resource)>0),
  expected_identity TEXT NOT NULL CHECK(length(expected_identity)>0),
  state TEXT NOT NULL CHECK(state IN ('expected','observed')),
  revision INTEGER NOT NULL CHECK(revision>=1),
  identity TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(intent_id,kind,resource),
  CHECK((state='expected' AND identity='') OR (state='observed' AND identity<>''))
);
-- migrate: split
INSERT INTO execution_effects_new SELECT intent_id,kind,resource,expected_identity,state,revision,identity,created_at,updated_at FROM execution_effects;
-- migrate: split
DROP TABLE execution_effects;
-- migrate: split
ALTER TABLE execution_effects_new RENAME TO execution_effects;
