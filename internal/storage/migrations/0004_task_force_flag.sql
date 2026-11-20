-- Migration 0004: per-task forced retry flag. A human can explicitly
-- grant one extra attempt past the budget (`vibe retry --force`); the
-- flag is consumed when that attempt starts. 0 means no grant pending.
ALTER TABLE tasks ADD COLUMN force_next_attempt INTEGER NOT NULL DEFAULT 0;
