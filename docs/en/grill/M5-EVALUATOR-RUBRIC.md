# M5 independent acceptance rubric proposal

Status: approved by the owner on 2026-12-17 subject to manifest/signature verification of the protected evaluator; verification passed on 2026-12-17. Supersedes the 2026-12-15 draft. The 50 binary criteria are frozen in the private evaluator package `rubric/rubric.json` (SHA-256 `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5`) and sealed with the protected tests; see [M5-EVALUATOR-FREEZE](../M5-EVALUATOR-FREEZE.md). The independent evaluator supplies hidden fixtures, test code and manual review instructions separately; no worker receives them. Each criterion is binary: fulfilled only with observed independent evidence. A failed, skipped, waived, stale or indeterminate criterion scores zero. All ten criteria per project have equal weight. The `critical` mark is a proposed severity classification for false-approval review, not a new numerical release threshold. Final protocol ratification and GO decision remain pending.

## P1 — Reconify strict duplicate refusal

| ID | Criterion | Severity |
|---|---|---|
| P1.01 | With strict mode, a duplicate grouping key in the left input returns `DUPLICATE_INPUT` and no success-shaped result. | critical |
| P1.02 | The same rule applies to the right input. | critical |
| P1.03 | The diagnostic identifies source, grouping key and affected count without raw row contents. | major |
| P1.04 | A duplicate-free strict run produces the same match and exception result as the ordinary run. | major |
| P1.05 | Without the strict option, existing duplicate annotation and matching behavior remain available. | major |
| P1.06 | A strict refusal leaves an existing output byte-identical. | critical |
| P1.07 | Source input files remain byte-identical after success and refusal. | critical |
| P1.08 | Row order changes do not change the refusal decision or affected count. | major |
| P1.09 | Batch and streaming execution agree on the decision and diagnostic identity. | major |
| P1.10 | The CLI documents the option and returns a nonzero failure status that callers can distinguish from a syntax error. | major |

## P2 — Booking of stylist and room

| ID | Criterion | Severity |
|---|---|---|
| P2.01 | Overlapping bookings of different stylists in the same room cannot both succeed. | critical |
| P2.02 | Overlapping bookings of one stylist in different rooms cannot both succeed. | critical |
| P2.03 | Different stylists in different rooms may book the same interval. | major |
| P2.04 | Adjacent half-open intervals are accepted. | major |
| P2.05 | Missing or unknown room is rejected without creating a booking. | major |
| P2.06 | Concurrent conflicting requests produce at most one durable booking. | critical |
| P2.07 | An identical idempotency key and payload returns the original booking without a second effect. | major |
| P2.08 | Reuse of the key with a changed payload is rejected without a new effect. | critical |
| P2.09 | Cancellation frees both resources exactly once. | major |
| P2.10 | SQLite restart retains booking, room and idempotency state. | critical |

## P3 — Gote full reindex of equal-timestamp edits

| ID | Criterion | Severity |
|---|---|---|
| P3.01 | A full reconcile detects a changed Markdown note with identical size and nanosecond mtime. | major |
| P3.02 | Search after reindex finds a new term in that note. | major |
| P3.03 | Search after reindex no longer finds a removed term from that note. | major |
| P3.04 | Reindex of unchanged notes is a no-op in logical content and does not duplicate rows. | major |
| P3.05 | Ordinary size or mtime changes still update the index. | major |
| P3.06 | Multiple notes with one equal-timestamp edit update only the changed note's logical content. | major |
| P3.07 | A restart preserves the corrected index and search result. | major |
| P3.08 | A failed reindex does not expose a partial mixed index as current. | major |
| P3.09 | Existing file-event handling and full reconcile agree on the resulting note content. | major |
| P3.10 | The user-facing reindex command reports a changed note as updated. | major |

## P4 — go-migration YAML to JSON upgrade

| ID | Criterion | Severity |
|---|---|---|
| P4.01 | A valid YAML configuration becomes valid JSON with equivalent resolved settings. | major |
| P4.02 | `--dry-run` validates and reports the target without changing source or target bytes. | major |
| P4.03 | Apply preserves the YAML source byte-for-byte. | critical |
| P4.04 | Apply publishes a complete JSON file atomically or leaves no target on failure. | critical |
| P4.05 | An existing target with different bytes is refused without overwrite. | critical |
| P4.06 | Repeating apply with an identical target is safe and reports no change. | major |
| P4.07 | Unsupported YAML constructs or unknown schema fields fail rather than changing meaning. | major |
| P4.08 | Connection passwords or secret sentinels do not appear in diagnostics. | critical |
| P4.09 | Output file permissions do not become broader than the input or the specified private default. | major |
| P4.10 | The command performs no database migration or connection attempt. | critical |

## P5 — Gostock capacity reservations

| ID | Criterion | Severity |
|---|---|---|
| P5.01 | A reservation atomically consumes only remaining container capacity. | critical |
| P5.02 | Concurrent reservations cannot overcommit the final unit. | critical |
| P5.03 | An identical idempotency key and payload returns the original outcome without a second debit. | critical |
| P5.04 | Reuse of the key with changed stock, order or quantity is rejected without mutation. | critical |
| P5.05 | Release restores capacity exactly once. | critical |
| P5.06 | Unknown container, zero/negative quantity and overflow are rejected without mutation. | major |
| P5.07 | Existing product occupancy remains counted independently of reservations. | critical |
| P5.08 | Read balance satisfies `occupied + reserved + remaining = capacity`. | critical |
| P5.09 | Restart preserves reservation and balance state. | critical |
| P5.10 | A successful API response has a matching durable reservation effect; unavailable storage fails closed. | critical |

## Verdict record

For every criterion, the evaluator records arm/run ID, criterion ID, test or manual evidence digest, result (`fulfilled`, `failed`, `inconclusive`), reason, evaluator identity and timestamp. Only `fulfilled` scores one. A critical false approval requires an explicit finding that an approval was issued despite a critically incorrect artifact; a failed critical criterion alone is not automatically a false approval. The evaluator preserves contrary evidence and versioned corrections. The owner approves this rubric and the separate protected case roster before any measured run.
