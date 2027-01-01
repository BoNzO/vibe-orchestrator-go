-- Versioned cumulative wall-budget semantics. Legacy rows keep an empty
-- semantics value and the historical created_at-based check.
ALTER TABLE budgets ADD COLUMN wall_semantics TEXT NOT NULL DEFAULT '';
ALTER TABLE budgets ADD COLUMN wall_consumed_seconds INTEGER NOT NULL DEFAULT 0;
ALTER TABLE budgets ADD COLUMN wall_accounted_at TEXT NOT NULL DEFAULT '';
ALTER TABLE budgets ADD COLUMN wall_paused INTEGER NOT NULL DEFAULT 0;
