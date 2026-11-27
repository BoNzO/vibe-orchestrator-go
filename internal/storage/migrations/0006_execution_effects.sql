-- Expected effects are committed before their external operation. Observed
-- identities are immutable; a lost response leaves the effect expected.
CREATE TABLE execution_effects (
  intent_id TEXT NOT NULL REFERENCES execution_intents(id) ON DELETE RESTRICT,
  kind TEXT NOT NULL CHECK(kind IN ('checkpoint','staging','container','worktree','candidate')),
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
CREATE TABLE execution_incidents (
  intent_id TEXT PRIMARY KEY NOT NULL REFERENCES execution_intents(id) ON DELETE RESTRICT,
  code TEXT NOT NULL CHECK(length(code)>0),
  status TEXT NOT NULL CHECK(status IN ('open','resolved')),
  revision INTEGER NOT NULL CHECK(revision>=1),
  resolution_evidence TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK((status='open' AND resolution_evidence='') OR (status='resolved' AND resolution_evidence<>''))
);
-- migrate: split
CREATE INDEX execution_incidents_open ON execution_incidents(status) WHERE status='open';
-- migrate: split
CREATE TABLE execution_results (
  intent_id TEXT PRIMARY KEY NOT NULL REFERENCES execution_intents(id) ON DELETE RESTRICT,
  attempt_id TEXT NOT NULL DEFAULT '',
  candidate_ref TEXT NOT NULL CHECK(length(candidate_ref)>0),
  candidate_commit TEXT NOT NULL CHECK(length(candidate_commit)>0),
  output_hash TEXT NOT NULL CHECK(length(output_hash)>0),
  evidence TEXT NOT NULL CHECK(length(evidence)>0),
  created_at TEXT NOT NULL
);
-- migrate: split
CREATE TABLE execution_domain_incidents (
  key TEXT PRIMARY KEY NOT NULL,
  code TEXT NOT NULL CHECK(length(code)>0),
  status TEXT NOT NULL CHECK(status IN ('open','resolved')),
  revision INTEGER NOT NULL CHECK(revision>=1),
  resolution_evidence TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK((status='open' AND resolution_evidence='') OR (status='resolved' AND resolution_evidence<>''))
);
