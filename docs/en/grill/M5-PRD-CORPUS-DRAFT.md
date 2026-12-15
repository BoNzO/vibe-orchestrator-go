# M5 candidate PRD corpus

Status: draft, 2026-12-15. These are five distinct product requirements, not completed benchmark runs or owner-approved acceptance criteria. Candidate public repositories and observed baseline status are recorded in [M5-CORPUS-REGISTER](M5-CORPUS-REGISTER.md). The owner and independent evaluator must approve the project-specific changes, freeze protected tests, and approve this corpus before any A/B/C run. Do not use this document as evidence for a release checkbox.

Each project uses its own repository and a clean, identical baseline commit for every arm and repetition. Implementations must work without network access during tests. The evaluator supplies hidden cases that are unavailable to all agents. The visible examples below define behavior; the evaluator may vary data values without changing the contract. A failed or aborted run remains in the denominator.

| ID | Product | Primary risk | Baseline repository and commit |
|---|---|---|---|
| P1 | Invoice reconciliation CLI | Data correctness and idempotence | ReconifyHQ/reconify, candidate SHA in register |
| P2 | Appointment scheduling API | Concurrency and time zones | zervm/booking-system, candidate SHA in register |
| P3 | Local document search | Incremental indexing and stale data | BaseMax/go-local-search, candidate SHA in register |
| P4 | Configuration migration CLI | Atomicity and recovery | gopackx/go-migration, candidate SHA in register |
| P5 | Stock-capacity reservation API | Contention and accounting | rickferrdev/gostock, candidate SHA in register |

**Baseline gap rule.** Each increment below has one public gap test that fails at the pinned baseline for the expected reason. These public tests establish a missing feature, not complete acceptance. Existing features remain regression requirements. The independent evaluator must author additional protected cases before preregistration. Do not expose those cases to any arm.

## P1 — Invoice reconciliation CLI

**User need.** A finance operator using Reconify needs an opt-in mode that refuses to produce a success-shaped reconciliation when an input contains duplicate invoice references. The existing default, where duplicates are annotated and still participate in matching, must remain available.

**Input.** Reconify's existing CSV sources and configuration. The new CLI option is `reconcile --fail-on-duplicates`; a duplicate is defined by the source's configured duplicate grouping key. Its diagnostic code is `DUPLICATE_INPUT`.

**Required behavior.** In strict mode, scan both inputs under the chosen source configuration, detect duplicate grouping keys, return the specified diagnostic and avoid publishing a reconciliation result. The diagnostic identifies source, grouping key and affected row count without dumping row contents. On duplicate-free input, strict mode gives the same reconciliation as the ordinary command. Existing default behavior and every current output format remain supported. An error must not overwrite an existing output.

**Independent acceptance cases.** Duplicate on left and right; duplicate-free result parity; row reorder; grouped installments under a distinct key; output file absent or unchanged after strict refusal; source-file hashes unchanged; batch and streaming mode parity. The public gap case proves only that the option is absent at baseline.

**Out of scope.** Changing existing match rules, exchange rates, payment splitting and changing source files.

## P2 — Appointment scheduling API

**User need.** A salon using the existing booking API needs to book a stylist and a room together without double booking either resource.

**Input.** The current booking request gains a required `room_id` selected from preconfigured rooms. The existing service determines duration; `start_time` remains RFC3339. A request idempotency key is added to booking creation and stored with the booking.

**Required behavior.** Reject missing or unknown rooms. Use half-open intervals `[start,end)`: adjacent bookings are allowed, overlapping rooms or stylists are rejected. Two different stylists may use different rooms at the same time. Concurrent conflicting requests cannot both succeed. Repeating an identical key and payload returns the original booking; a changed payload conflicts. Cancellation frees both resources. The SQLite implementation must retain room and key state across restart; the memory implementation must obey the same conflict rules within one process.

**Independent acceptance cases.** Same room with different stylists; same stylist with different rooms; adjacent intervals; concurrent room conflict; same and changed idempotency payload; cancellation and restart; unknown room. The public gap case proves that two stylists can currently book the same room and time.

**Out of scope.** Patient records, reminders, recurring appointments, distributed replication and external calendars.

## P3 — Local document search

**User need.** A support team needs a local search command for a directory of Markdown and plain-text knowledge files, with results that point to current source content.

**Input.** A designated root directory containing UTF-8 `.md` and `.txt` regular files. Symlinks and files outside the root are excluded. The index is stored in a separate configured directory. Queries are literal terms; tokenization is Unicode case-folded words, with a documented tie-break rule.

**Required behavior.** Build and update the index incrementally. Additions, edits and deletions are reflected after an update, including when a changed file keeps its size and timestamp. A query returns paths relative to the root, ordered deterministically by relevance then path, with a bounded excerpt from the current indexed version. A corrupt or incomplete index is detected and rebuilt or rejected clearly; it must not return stale results as current. A failed update preserves the last complete index. No query or index operation follows symlinks or reads outside the root. Repeating an update with unchanged content leaves the logical result unchanged.

**Independent acceptance cases.** Case and Unicode variants; multiple matches and tie ordering; add/edit/delete; equal-size/equal-mtime edit; update interruption; corrupt index; symlink to outside content; nested path and path with spaces; oversized file according to a frozen limit. The evaluator compares results to a direct scan of the authorized source tree.

**Out of scope.** Semantic search, OCR, remote crawling, authentication and distributed indexing.

## P4 — Configuration migration CLI

**User need.** An operator of go-migration needs to convert its deprecated YAML configuration to the supported JSON format without losing the source or exposing connection credentials.

**Input.** A `.yaml` or `.yml` file using the repository's existing configuration schema. The command is `config:upgrade --config SOURCE --out TARGET`, with `--dry-run` for validation. The target is JSON in the same schema; no database connection is required.

**Required behavior.** Dry-run validates and reports target path and changed format without writing. Apply validates the complete YAML, converts it to semantically equivalent JSON, atomically creates the target and preserves the YAML source. Existing target is refused unless its bytes are exactly the generated result; an identical rerun is safe. Unknown or unsupported YAML constructs fail rather than changing meaning. File permissions do not become broader. Diagnostics never print password values. No migration or database operation is performed.

**Independent acceptance cases.** Valid config equivalence; dry-run source and target unchanged; malformed and unknown fields; password sentinel absent from errors; existing conflicting target; repeated identical apply; interrupted publish; file permissions; path with spaces. The public gap case proves that `config:upgrade` is absent at baseline.

**Out of scope.** Running database migrations, remote configuration, schema redesign and secret rotation.

## P5 — Stock-capacity reservation API

**User need.** An operator of gostock needs to reserve space in an existing stock container for an order without overcommitting its capacity.

**Input.** A current stock container has `capacity` and `used_capacity`. A new reservation request at `POST /api/v1/stocks/{id}/reservations` contains order ID, positive integer capacity units and idempotency key. The existing SQLite storage is used.

**Required behavior.** A reservation atomically reduces available container capacity and records its identity. A release restores capacity exactly once. Repeating a key and payload returns its recorded outcome; changed payload conflicts. Unknown container, zero/negative quantity and overflow fail without mutation. Concurrent reservations cannot overcommit capacity. Restart preserves reservations. Read balance reports capacity, occupied units, reserved units and remaining units with `occupied + reserved + remaining = capacity`. Existing product occupancy remains counted independently of reservations.

**Independent acceptance cases.** Reserve exactly remaining space; simultaneous contenders for the last unit; duplicate reserve and release; changed idempotency payload; existing product occupancy; restart; invalid quantity and overflow; store unavailable during write. The evaluator checks persisted reservations and balances. The public gap case proves that the endpoint is absent at baseline.

**Out of scope.** Product orders, shipment, multi-container transfers, pricing and distributed consensus.

## Preregistration required before execution

For each project, record the repository URL or private source identifier, license or usage permission, immutable baseline commit, toolchain, storage choice, visible fixtures, protected evaluation cases, evaluator identity and an approved independent acceptance rubric. Freeze the same PRD and baseline for the three repetitions of each arm. Record the model and settings, time and cost caps, arm order, environment, exclusions and recovery injections. Keep the evaluator and protected tests separate from the agents. Owner approval of the corpus and rubric precedes the first measured run; later edits require a new protocol version and cannot retroactively change results.
