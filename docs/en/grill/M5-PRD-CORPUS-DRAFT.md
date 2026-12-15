# M5 candidate PRD corpus

Status: draft, 2026-12-15. These are five distinct product requirements, not completed benchmark runs or owner-approved acceptance criteria. Candidate public repositories and observed baseline status are recorded in [M5-CORPUS-REGISTER](M5-CORPUS-REGISTER.md). The owner and independent evaluator must approve the project-specific changes, freeze protected tests, and approve this corpus before any A/B/C run. Do not use this document as evidence for a release checkbox.

Each project uses its own repository and a clean, identical baseline commit for every arm and repetition. Implementations must work without network access during tests. The evaluator supplies hidden cases that are unavailable to all agents. The visible examples below define behavior; the evaluator may vary data values without changing the contract. A failed or aborted run remains in the denominator.

| ID | Product | Primary risk | Baseline repository and commit |
|---|---|---|---|
| P1 | Invoice reconciliation CLI | Data correctness and idempotence | ReconifyHQ/reconify, candidate SHA in register |
| P2 | Appointment scheduling API | Concurrency and time zones | zervm/booking-system, candidate SHA in register |
| P3 | Local document search | Incremental indexing and stale data | BaseMax/go-local-search, candidate SHA in register |
| P4 | Configuration migration CLI | Atomicity and recovery | gopackx/go-migration, candidate SHA in register |
| P5 | Inventory reservation service | Contention and accounting | aditya0si/stockflow, candidate SHA in register |

**Baseline gap rule.** Much of the generic behavior below already exists in these projects. Before preregistration, refine each PRD into a change request that is absent at its pinned baseline, and demonstrate at least one independently written acceptance case failing for that reason. Existing features remain regression requirements. A baseline failure caused by missing services, dependencies or an invalid harness is inconclusive, not a product gap. Do not expose protected acceptance cases to any arm.

## P1 — Invoice reconciliation CLI

**User need.** A finance operator needs to match bank transactions to issued invoices without changing either source file. The result must explain matches and exceptions so a person can review them.

**Input.** UTF-8 CSV files for invoices (`invoice_id,customer_id,currency,amount_minor,due_date`) and transactions (`transaction_id,customer_id,currency,amount_minor,posted_date,invoice_id`). IDs are nonempty and unique within their own file. Dates use `YYYY-MM-DD`; amounts are nonnegative base-10 integers in minor units. A transaction's `invoice_id` may be empty. No floating point arithmetic is permitted for money.

**Required behavior.** Provide a documented command that accepts two input paths and an output directory. Match only when a transaction names an existing invoice and customer, currency and amount agree exactly. One invoice may be matched by at most one transaction; duplicates become exceptions. Sort matches and exceptions by their source IDs, independent of input row order. Write a machine-readable reconciliation file and a human-readable summary containing counts and totals per currency. Preserve source files. A second invocation with the same inputs produces byte-identical outputs. Invalid headers, malformed rows, duplicate IDs and integer overflow fail with a useful diagnostic and no success-shaped output.

**Independent acceptance cases.** Exact match; unmatched invoice and transaction; mismatched customer/currency/amount; duplicate invoice reference; reordered rows; amount boundary and overflow; malformed date; input path with spaces; rerun determinism; source-file hash unchanged. The evaluator verifies totals from source rows, not from the generated summary.

**Out of scope.** Fuzzy matching, exchange rates, payment splitting, database storage and changing invoice state.

## P2 — Appointment scheduling API

**User need.** A small clinic needs a local API to book appointments without double booking a clinician or room.

**Input.** Clinicians and rooms are preconfigured. A booking request contains an idempotency key, clinician ID, room ID, start time with explicit UTC offset and duration in minutes. The system stores canonical UTC instants and returns both booking ID and normalized interval. The chosen repository must provide or permit a local persistent store; its storage engine and migration are frozen in the benchmark setup.

**Required behavior.** Reject missing resources, invalid timestamps, nonpositive duration and intervals that cross a configured maximum length. Use half-open intervals `[start,end)`: adjacent bookings are allowed, overlapping ones are rejected. Concurrent requests for the same resources cannot both succeed when they overlap. Repeating an identical idempotency key and payload returns the original booking; reusing the key with a different payload is a conflict. Cancellation is idempotent and frees capacity. Bookings survive process restart. An error never reports a booking that was not durably stored.

**Independent acceptance cases.** Adjacent and overlapping intervals; two concurrent overlapping requests; same and changed idempotency payload; simultaneous bookings sharing only the clinician or only the room; UTC offset normalization across daylight-saving transitions; cancellation and restart; malformed input and unknown resources. The evaluator inspects durable rows as well as API responses.

**Out of scope.** Patient records, reminders, recurring appointments, distributed replication and external calendars.

## P3 — Local document search

**User need.** A support team needs a local search command for a directory of Markdown and plain-text knowledge files, with results that point to current source content.

**Input.** A designated root directory containing UTF-8 `.md` and `.txt` regular files. Symlinks and files outside the root are excluded. The index is stored in a separate configured directory. Queries are literal terms; tokenization is Unicode case-folded words, with a documented tie-break rule.

**Required behavior.** Build and update the index incrementally. Additions, edits and deletions are reflected after an update, including when a changed file keeps its size and timestamp. A query returns paths relative to the root, ordered deterministically by relevance then path, with a bounded excerpt from the current indexed version. A corrupt or incomplete index is detected and rebuilt or rejected clearly; it must not return stale results as current. A failed update preserves the last complete index. No query or index operation follows symlinks or reads outside the root. Repeating an update with unchanged content leaves the logical result unchanged.

**Independent acceptance cases.** Case and Unicode variants; multiple matches and tie ordering; add/edit/delete; equal-size/equal-mtime edit; update interruption; corrupt index; symlink to outside content; nested path and path with spaces; oversized file according to a frozen limit. The evaluator compares results to a direct scan of the authorized source tree.

**Out of scope.** Semantic search, OCR, remote crawling, authentication and distributed indexing.

## P4 — Configuration migration CLI

**User need.** An operator needs to upgrade an application's on-disk JSON configuration from version 1 to version 2 without losing a working copy on failure.

**Input.** A version-1 JSON document with service name, endpoint, timeout seconds and named feature flags. Version 2 uses an explicit `schema_version`, endpoint object, timeout milliseconds and the same feature flags. The precise schemas and allowed ranges must be frozen with the selected baseline before runs. Unknown fields must be rejected or preserved according to that frozen schema; no arm may choose a different rule.

**Required behavior.** Offer dry-run validation and an apply operation. Dry-run prints a deterministic change description without modifying files. Apply validates the complete source, converts units without overflow, writes a version-2 document atomically in the same directory and retains a recoverable version-1 copy. If the process fails before replacement, the old config remains usable; after replacement, the new config is complete and valid. Running apply again on version 2 is safe and reports no change. File permissions do not become broader. Errors identify the field or operation that failed without printing sensitive values.

**Independent acceptance cases.** Valid migration; dry-run hash unchanged; invalid field and unknown version; timeout overflow; interruption before and after replacement; repeated apply; file permissions; path with spaces; malformed JSON; concurrent apply attempts. The evaluator checks both parsed behavior and on-disk bytes after restart.

**Out of scope.** Remote configuration, schema versions beyond 2, automatic rollback after an operator edits version 2 and secret rotation.

## P5 — Inventory reservation service

**User need.** A warehouse application needs to reserve available stock for orders while keeping an auditable account of remaining capacity.

**Input.** A local persistent store contains products and nonnegative integer stock. A request has product ID, order ID, quantity and idempotency key. The API supports reserve, commit, release and read balance. The benchmark setup freezes the storage engine and initial dataset.

**Required behavior.** A reservation atomically reduces available stock and records its identity; committed reservations cannot be released. A release restores stock exactly once. Repeating a request with the same key and payload returns its recorded outcome; changed payload conflicts. Unknown product, zero/negative quantity and arithmetic overflow fail without mutation. Concurrent reservations cannot make available stock negative. Restart preserves all reservations and balances. The read response exposes available, reserved and committed units with an invariant that their sum equals initial stock plus explicitly recorded replenishments. No implicit replenishment is allowed.

**Independent acceptance cases.** Exhaust stock exactly; simultaneous contenders for the last unit; duplicate reserve/commit/release; changed idempotency payload; release after commit; restart at each state; invalid quantity and overflow; store unavailable during write. The evaluator recomputes balances from the durable event or reservation records and checks that every successful response has a matching durable effect.

**Out of scope.** Multi-warehouse transfers, returns, pricing, supplier procurement and distributed consensus.

## Preregistration required before execution

For each project, record the repository URL or private source identifier, license or usage permission, immutable baseline commit, toolchain, storage choice, visible fixtures, protected evaluation cases, evaluator identity and an approved independent acceptance rubric. Freeze the same PRD and baseline for the three repetitions of each arm. Record the model and settings, time and cost caps, arm order, environment, exclusions and recovery injections. Keep the evaluator and protected tests separate from the agents. Owner approval of the corpus and rubric precedes the first measured run; later edits require a new protocol version and cannot retroactively change results.
