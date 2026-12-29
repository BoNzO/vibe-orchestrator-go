# Verification recipes

Versioned, checksummed declarative prompt recipes loaded by `internal/recipe`.
See `docs/en/M5-I195-CLASSIFICATION.md` for schema rules, allowed checks and
measured prompt sizes. Recipes never grant tools or run arbitrary commands.
Changing a recipe requires updating `manifest.json` SHA-256; an unknown field,
external path, digest mismatch, incompatible baseline or unapproved check is a
hard load error. Existing projects' prompts do not change when a new recipe is
added.

P5 v1.2.0 uses the same 10,000-byte base ceiling as P1. The R21 replay
with runtime IDs and the actual project message measured 7,238, 7,848,
7,314 and 7,579 bytes. Task 2 maps both requirements. Its 1,289-byte PRD
section includes obligations absent from the project summary. Keeping it
intact leaves 2,152 bytes for variation in paths and task wording. The
8,192-byte developer feedback reserve remains separate (I260).
