-- Migration 0003: attempt audit trail. The attempt row carries the full
-- execution fingerprint: prompt hash, CLI version, session, PID and the
-- token/cost usage reported by the provider.
-- Statements are separated by `-- migrate: split` lines (see migrate.go).

ALTER TABLE attempts ADD COLUMN pid INTEGER NOT NULL DEFAULT 0;
-- migrate: split
ALTER TABLE attempts ADD COLUMN input_tokens INTEGER NOT NULL DEFAULT 0;
-- migrate: split
ALTER TABLE attempts ADD COLUMN output_tokens INTEGER NOT NULL DEFAULT 0;
-- migrate: split
ALTER TABLE attempts ADD COLUMN cost REAL NOT NULL DEFAULT 0;
