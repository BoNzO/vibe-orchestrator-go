-- Verification effects belong to admissions, not execution intents. They live
-- in the same authoritative database and are never exposed as guest SQL.
CREATE TABLE IF NOT EXISTS verification_runtime_effects (
  admission_id TEXT NOT NULL,
  resource TEXT NOT NULL,
  image TEXT NOT NULL,
  identity TEXT NOT NULL DEFAULT '',
  state TEXT NOT NULL CHECK(state IN ('expected','observed','uncertain')),
  revision INTEGER NOT NULL CHECK(revision > 0),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(admission_id, resource)
);
