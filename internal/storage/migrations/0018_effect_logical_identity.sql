-- ADR 0044: one logical effect identity, distinct from attempt and transport.
-- Rebuild transactionally: SQLite cannot add a column with a partial unique
-- index guarantee. The primary key is unchanged; legacy rows keep ''.
CREATE TABLE execution_effects_new (
  intent_id TEXT NOT NULL REFERENCES execution_intents(id) ON DELETE RESTRICT,
  kind TEXT NOT NULL CHECK(kind IN ('checkpoint','staging','container','worktree','candidate','output','runtime')),
  resource TEXT NOT NULL CHECK(length(resource)>0),
  expected_identity TEXT NOT NULL CHECK(length(expected_identity)>0),
  state TEXT NOT NULL CHECK(state IN ('expected','observed','absent')),
  revision INTEGER NOT NULL CHECK(revision>=1),
  identity TEXT NOT NULL DEFAULT '',
  logical_id TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(intent_id,kind,resource),
  CHECK((state='expected' AND identity='') OR (state IN ('observed','absent') AND identity<>''))
);
-- migrate: split
INSERT INTO execution_effects_new (intent_id,kind,resource,expected_identity,state,revision,identity,logical_id,created_at,updated_at)
SELECT intent_id,kind,resource,expected_identity,state,revision,identity,'',created_at,updated_at FROM execution_effects;
-- migrate: split
DROP TABLE execution_effects;
-- migrate: split
ALTER TABLE execution_effects_new RENAME TO execution_effects;
-- migrate: split
CREATE UNIQUE INDEX execution_effects_logical ON execution_effects(intent_id,kind,logical_id) WHERE logical_id <> '';
