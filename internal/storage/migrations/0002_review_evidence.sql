-- Migration 0002: persist review requirement evidence for the audit trail.
-- Statements are separated by `-- migrate: split` lines (see migrate.go).

ALTER TABLE reviews ADD COLUMN requirement_evidence_json TEXT NOT NULL DEFAULT '{}';
