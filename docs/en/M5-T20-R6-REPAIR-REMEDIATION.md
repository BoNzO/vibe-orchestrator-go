# M5 T20 R6 repair prompt and diagnostics remediation

Date: 2026-12-27. Scope: offline structural remediation of R5; no provider
calls, no live campaign. R5 preserved as
`T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET`.

## Confirmed root cause and hypotheses dismissed

Confirmed: `buildDeveloperAssembler` added the full repair task description
(1719 bytes in R5, including failed-check finding) once as `task_description`
and again as `repair_context`; the duplicate pushed the P1 developer prompt
from 9579 to 11299 bytes against the 10000-byte budget. The R5 fixture rebuilt
from DB/config/recipes reproduces exactly `actual_bytes=11299`,
`overflow_bytes=1299`, with sections `task_description=1733` and
`repair_context=1720` (the latter exactly the description plus newline).

Dismissed: a P1-specific budget defect or a requester-size defect alone is not
the cause; removing the duplicate recovers exactly 1720 bytes (9579 total,
421-byte margin) with all requirement IDs, expected files, acceptance
criteria, finding, security constraints, role instructions, recipes, trust
boundaries and feedback retained.

## Before/after prompt (R5 actual fixture)

| Section | Before bytes | After bytes | Note |
|---|---:|---:|---|
| role_instructions | 103 | 103 | unchanged |
| task_description | 1733 | 1733 | full repair description/finding once; provenance `engine.repair-task` for run-repair |
| security_constraints | 380 | 380 | unchanged |
| acceptance_criteria | 123 | 123 | unchanged |
| metadata | 187 | 187 | requirement IDs + expected files preserved |
| verification | 32 | 32 | unchanged |
| prd_requirements | 0 | 0 | 805 original bytes deduplicated against trusted project message |
| repair_context | 1720 | **0** | duplicate removed |
| global_instructions | 1672 | 1672 | unchanged |
| offline role instructions | 509 | 509 | unchanged |
| project_instructions | 2683 | 2683 | unchanged |
| metadata_and_framing | 103 | 103 | unchanged |
| recipe_go-general | 1413 | 1413 | unchanged |
| recipe_p1 | 299 | 299 | unchanged |
| recipe_checks | 179 | 179 | unchanged |
| **Total** | **11299** | **9579** | budget 10000, margin 421 |

## Diagnostics

`PromptBudgetError` now distinguishes:
- `largest_section` / `largest_section_bytes` (largest single included section);
- `overflow_bytes` and `total_mandatory_bytes` and `budget_bytes`;
- `determining_section` = first section whose cumulative included bytes push
  the mandatory prompt over budget; `responsible_section` is compatible and
  equals `determining_section` (no longer silently claims semantic cause from
  the largest section alone);
- `duplicate_sections`, `duplicates` (section + duplicate_of +
  recoverable_bytes) and `recoverable_bytes`, detected by exact contained
  section text;
- original/included bytes and chars per section, provenance and reduction
  reason;
- `actual_chars` from recipe meta Unicode rune count (distinct from UTF-8
  bytes) and `estimated_tokens = ceil(actual_chars/4)`.

## Repair finding and feedback normalization

`manifestFinding` now filters passed-package `ok`/`?` lines, bounds each
finding line, and bounds the whole repair finding to 512 bytes with an
explicit `[finding truncated: original_bytes=N sha256=...]` marker. The full
output/evidence hash remains unchanged in the manifest; gate verdict is never
reinterpreted. `checkOutputExcerpt`/manifest evidence remain separate from the
repair prompt reduction.

For feedback-heavy repair/rework cases where feedback alone causes overflow,
the shared developer composer performs an explicit deterministic reduction of
review/gate feedback blocks (marker `[feedback reduced for context budget:
original_bytes=N sha256=...]`, telemetry reduction reason
`feedback_reduced_for_context_budget`), never silent truncation and never a
budget increase. If mandatory content (excluding optional feedback) would still
overflow, composition fails closed with the structured budget error.

## P1–P5/generic matrix (bytes; budget; margin)

Cases: ordinary initial/rework/gate-failure, bounded max-finding repair,
repair with review+gate feedback, multibyte finding, hostile untrusted finding,
and actual R5 repair for P1. All compose successfully with production recipes.
Key worst margins:

| Project | Budget | Ordinary initial | Rework | Repair max finding | Repair + review+gate feedback | Actual R5 repair |
|---|---:|---:|---:|---:|---:|---:|
| P1 | 10000 | 8613 (m 1387) | 9027 (m 973) | 8861 (m 1139) | 9684 (m 316) | 9579 (m 421) |
| P2 | 12000 | 10477 (m 1523) | 10891 (m 1109) | 10197 (m 1803) | 11020 (m 980) | — |
| P3 | 7600 | 6439 (m 1161) | 6853 (m 747) | 6958 (m 642) | 7536 (m 64, explicit reduction) | — |
| P4 | 7600 | 6430 (m 1170) | 6844 (m 756) | 6949 (m 651) | 7535 (m 65, explicit reduction) | — |
| P5 | 7700 | 6524 (m 1176) | 6938 (m 762) | 7043 (m 657) | 7635 (m 65, explicit reduction) | — |
| generic | 8000 | 5263 (m 2737) | 5677 (m 2323) | 6219 (m 1781) | 7042 (m 958) | — |

Previous synthetic R3 fixtures used short repair descriptions (220–366 bytes),
so they missed the real 1719-byte R5 repair/finding case; the new matrix includes
the real R5 fixture and bounded/long/multibyte/hostile findings.

## Heartbeat failure investigation (baseline vs R5 candidate)

Diff candidate `cfdb83c6...` vs pinned baseline P1: only
`internal/cli/reconcile.go`, `internal/cli/reconcile_strict_duplicates.go`,
`internal/cli/reconcile_strict_duplicates_test.go`; engine/reconcile and
`telemetry_test.go` are byte-identical/unmodified.

Real isolated Podman VM configuration E (2 CPU, memory 3072m, tmpfs 1536m,
GOMAXPROCS variant, cold cache, no test cache, no provider):
- Targeted `go test ./engine/reconcile -run ^TestTelemetryHeartbeatUsesWallClockCadence$ -count=500`:
  - baseline GOMAXPROCS=1: exit 0 (pass; 500/500 observed);
  - baseline GOMAXPROCS=2: exit 1, multiple failures (library semaphore evidence: timestamp/sleep scheduling; exact count not captured because output was tail-bounded);
  - candidate GOMAXPROCS=1: exit 0;
  - candidate GOMAXPROCS=2: exit 1, multiple failures identical to baseline.
- Full suite `go test ./...` single run: baseline exit 0; candidate exit 0.
- Failure mode: `TestTelemetryHeartbeatUsesWallClockCadence` starts a goroutine
  ticker with `HeartbeatEvery: time.Millisecond`, sleeps 5 ms, closes, expects
  a heartbeat; under `GOMAXPROCS=2`/VM scheduling the ticker goroutine may not
  be scheduled before Close. It is a pre-existing baseline timing flake
  exposed by the environment, NOT a candidate regression.
- Classification: **BASELINE_FLAKY_CONFIRMED** + **ENVIRONMENT_SENSITIVE**
  (overlap); candidate regression not confirmed.

## Repair scope mismatch

R5 repair task was authorized to modify only:
`internal/cli/reconcile.go`, `internal/cli/reconcile_strict_duplicates.go`,
`internal/cli/reconcile_strict_duplicates_test.go`.
The failing test is `engine/reconcile/telemetry_test.go:184`, outside that
scope. The candidate diff does not touch engine/reconcile. Therefore the
observed failure is a pre-existing/environment-sensitive baseline failure
outside the repair scope; retrying repair with the same scope cannot honestly
fix it. Extending `expected_files` automatically, editing protected tests,
ignoring failed gates, auto-promoting runs or retry-until-green are not
introduced. A policy decision for out-of-scope baseline flake handling is
presented to the owner separately; R5 evidence is unchanged.

## End-to-end hermetic repair evidence

Existing production E2E harness (`TestHardenedRunRepairShowsFindingAndCompletesAfterGreen`,
`TestHardenedRunRepairExhaustedNeverCompletes`) exercises approved task ->
run-scope failure -> finding -> repair task -> prompt composition with P1
project message -> BeginTaskAttempt -> simulated developer candidate ->
task verification -> review -> run-scope green -> completed, and covers
exhausted repair/no false completion. Added assertions: repair description/
finding appears exactly once, no `repair_context` duplicate, project message
preserved; R5 duplication would have failed these assertions.


## Performance amplification investigation

Real isolated Podman VM E (2 CPU, memory 3072m, tmpfs /go-cache 1536m,
GOMAXPROCS=2, GOFLAGS=-p=2, cold cache, read-only /work and module cache) on
the same isolated P1 candidate input:
- direct Podman command (SSH shell, `/fence/input`, cidfile `/var/tmp`): `go build ./...` **32.1 s**, exit 0;
- productive-like command (guest shell with `env -i PATH=/usr/local/bin:/usr/bin:/bin`, snapshot under `/fence/verification-scratch/investigation-input`, cidfile on `/fence/verification-scratch/cid/cid`): `go build ./...` **30.4 s**, exit 0.

Thus the nested virtiofs path, minimal PATH-only environment and cidfile on
virtiofs do not reproduce the R4/R5 ~7–9× live amplification. R5 telemetry
shows the verifier-measured container spans (build 295.99 s, vet 266.42 s,
task test 394.48 s, run test 458.08 s) were ~5–9× the benchmark E direct
spans, while the isolated productive-like path is 30.4 s. The exact cause of
the live amplification remains **not attributable** from available evidence to
Go command, snapshot preparation, cidfile, env, or transport directly; it is
likely an external VM/host scheduling/contention or Phase B/guest runtime
effect outside the measured container command, but that is not proven. No
timeout, limit or deadline was changed to mask it. Residual risk remains for
R6 and must be considered by the owner.

## Repair policy proposal for out-of-scope baseline flake (owner decision required)

Evidence: test `TestTelemetryHeartbeatUsesWallClockCadence` is identical in
pinned baseline and R5 candidate; candidate diff touches only `internal/cli`
files; using GOMAXPROCS=2 it fails repeatedly in both baseline and candidate;
GOMAXPROCS=1 and single full-suite runs pass. Proposed deterministic policy
(not implemented, no acceptance/rubric/baseline change):
1. classify a run-scope failure whose failing test/file is outside the repair
   task's authorized `expected_files` and is confirmed present unchanged in the
   pinned baseline (with reproducible targeted evidence) as
   `OUT_OF_SCOPE_BASELINE_FLAKE/BASELINE_DEFECT`;
2. never auto-extend `expected_files`, never edit protected tests, never
   ignore a red gate or auto-promote completion; keep run blocked and record
   the classification/digest evidence;
3. for a confirmed baseline timing flake, require an explicit owner decision
   for a new pinned baseline/candidate set or an explicit protocol waiver
   (no retry-until-green); until then the run stays blocked by stop policy.
This policy is presented separately to the owner and is not applied to R5
evidence or current acceptance criteria.
