# Verification recipes

Versioned, checksummed declarative prompt recipes loaded by `internal/recipe`.
See `docs/en/M5-I195-CLASSIFICATION.md` for schema rules, allowed checks and
measured prompt sizes. Recipes never grant tools or run arbitrary commands.
Changing a recipe requires updating `manifest.json` SHA-256; an unknown field,
external path, digest mismatch, incompatible baseline or unapproved check is a
hard load error. Existing projects' prompts do not change when a new recipe is
added.
