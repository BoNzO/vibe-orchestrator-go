# M5 consolidation final report

Date: 2026-12-26. Worktree: `~/AIorchestrator/vibe-rc3-integration`, branch
`rc3-integration`. Scope: offline consolidation F0–F5 per
`M5-PIANO-CONSOLIDAMENTO-C.md`; no live qualification, real provider call,
spend, deploy, publication or A/B was executed. **Release remains NO-GO.**

## 1. Task status and commits

| Task | Status | Commit(s) | Primary evidence |
|---|---|---|---|
| T01–T02 | DONE | `e70d456`, `e07e2d0` | `evals/failures/catalog.json`, `docs/en/M5-FAILURE-CATALOG.md` |
| T08 ADR 0050 | DONE ratified | `d7a5d90`, `25592c5` | `docs/en/M5-OWNER-DECISION-ADR0050.md`, ADR 0050 EN/IT ACCEPTED |
| T03–T07 corpus | DONE | `2190867` | `internal/evaluation/{importer,graders,report}.go`, `cmd/m5-eval`, `evals/report.json`/`.md` |
| T09 journal isolation | DONE | `65be977` | migration `0027`, `internal/campaign/isolation.go` |
| T10 global accounting | DONE | `3e70d95` | migration `0028`, `internal/campaign/execution_ledger.go`, `internal/gateway/refusal.go`, quota readiness doc |
| T11 fault injection | DONE | `4dceb3c` | `docs/en/M5-FAULT-INJECTION.md`, `internal/campaign/fault_injection_internal_test.go` |
| T12–T15 recipes | DONE | `8f50189` | `docs/en/M5-I195-CLASSIFICATION.md`, `verification-recipes/`, `internal/recipe`, prompt size test |
| T16–T17 generalization | DONE (hermetic) | `eca878f` | `evals/generalization/`, `internal/generalization`, `cmd/m5-generalization`, `docs/en/M5-GENERALIZATION.md` |
| T18 shadow reviewer | DEFERRED (optional) | — | Optional, no real model spend; deterministic decisions unchanged; does not block T19–T22 |
| T19 15-slot simulation | PARTIALLY_VERIFIED / SIMULATED_ONLY (audit A03) | `02bc308` | `internal/m5sim`, `docs/en/M5-T19-SIMULATION.md` |
| T20 live P1–P5 | BLOCKED | — | Not authorized during consolidation; requires owner decision, freeze, quota readiness |
| T21 signed qualification | TODO | — | Requires T20 PASS and fresh signed >=135/150 |
| T22 release/rollout | TODO | — | Requires T21 PASS and all release gates; release NO-GO |
| Q01 quota readiness | DONE | `3e70d95` | `docs/en/M5-PROVIDER-QUOTA-READINESS.md` |

`GOTOOLCHAIN=go1.27.5 make check` GREEN at every commit; coverage 79.6% vs
floor 79%, 197 invariants (I105, I132, I133, I199, I200, I201, I202, I203
added/extended), no unexecuted production functions, gitleaks/govulncheck
green.

## 2. Corpus, failures covered and gaps

- Failure catalog: 14 campaigns, 29 events, 12 families, 25 fingerprints,
  8 gaps; 45 executed slots (23 completed/22 failed), 60 pending slots,
  3,612 calls (3,605 observed, 7 unknown = 0.194%). R1–R55 out of v1 scope;
  R65 has no provider failure event.
- Hermetic corpus: 73 cases (56 dev / 17 heldout), 70 new sanitized cases
  from 12 families and catalog events: 36 transcript, 24 artifact, 5
  decision, 5 lifecycle; all pass with 0 critical/heldout regressions,
  0 false approvals, 0 provider calls. Baseline never auto-updated; every
  case file is pinned per-file by `files_sha256`; importer preview/schema/
  digest deterministic and rejects secrets, protected paths, absolute paths,
  unknown fields, duplicates and existing destinations.
- Dev/heldout split: historical regression cases stay dev; heldout contains
  defect/edge artifacts and rework-exhaustion/lifecycle/quarantine/timeout
  decisions never used for tuning.
- Gaps carried forward: transport reset/timeout dominance, explicit 429
  pending/unknown reconciliation, model length recurrence (R60→R62),
  generated-test/compatibility prompt-only limits, R59 payload hash review
  gap, R60 flaky performance budget, provider weekly quota observability.
  R69 remains unresolved unknown (0.557056 USD reservation, pending intent,
  attach failed, no incident row).

## 3. Fault injection and recovery (T11)

Matrix in `docs/en/M5-FAULT-INJECTION.md` covers before send, after
reservation, before headers, mid-stream reset, terminal usage, settlement
before binding, attach active/terminated, lost journal response, disk full,
incoherent inventory, historical artifact tamper, relay/VM cleanup failure.
Asserted across restarts: gateway request expected, authorization uncertain,
campaign call unknown with reservation, no observed cost, no extra upstream
send/replay, no false completion; deterministic invalidation/replica refused
when any call/unknown/quarantine exists; SQLite rollback preserves expected
reservation; observed rows immutable at DB triggers.

## 4. Recipes and prompt before/after (T12–T15)

I195 clauses classified; global prompt kept unchanged to preserve pinned
invariants; additive schema-validated recipes `go-general` + P1–P5 with
manifest SHA-256, approved check IDs only, baseline compatibility, role/
project isolation, mandatory-data blocking, bounded feedback tracing.
Measured P1 prompt sizes: planner 3766→4746 (+980), developer 3982→5058
(+1076), reviewer 2729→3694 (+965), all within 6000 budget. Adding a new
recipe leaves existing project prompts/digests unchanged.

## 5. Generalization (T16–T17)

Frozen v1 dataset: 15 structural variants across 5 families (diagnostic TSV
vs fixed-width, venue vs equipment booking, nested tree vs flat tenant index,
nested vs env-profile router, warehouse bins vs library custody). Optimizer
role denied hidden payload access; criteria digest pinned. Hermetic result:
known corpus 73/73 (1.0), unseen 15/15 (1.0), gap 0.0, false positives 0,
false approvals 0, variability 0, cost 0, provider calls 0; general-vs-recipe
composition preserves requirements with identical deterministic decisions.
Limits: authored offline in consolidation, human independence procedural,
small sample, replay/composition is not a generative generalization claim.

## 6. 15-slot simulation (T19)

Nominal: 15/15 C-only slots completed with admission, execution domains,
recipe prompts, plan validation (3 staged fallbacks), review approval,
simulated provider call through real durable gateway, settlement, completion.
Counts: 15 executions, 15 calls, 0 unknown/expected/quarantine/incidents,
simulated cost 0.75 USD under 5/1 caps, coherent DB/manifest,
`SIMULATION_GO` means only the hermetic simulation contract passed (partial-orchestrator fidelity; not live/qualification/release evidence). All 8 isolated fault scenarios A–H pass
(staged planner, incomplete scope/rework exhaustion, positive
review/repair/binding/delivery, stream reset/timeout/attach/restart,
cross-domain/tamper/cleanup quarantine, near-cap/concurrency/disk/rollback,
bounded replicas vs unauthorized, manifest coherence). Limits: provider is
loopback simulated; guest/runtime/VM lifecycle is simulated with real
ledger/quarantine consequences; real hermetic Podman/offline tests remain
the runtime evidence.

## 7. Provider quota readiness (Q01)

`docs/en/M5-PROVIDER-QUOTA-READINESS.md` separates global USD cap, per-run
cap, reservations, observed cost, provider weekly/rolling/monthly plan quota,
rate limit, token limits and deadline. R69 429 `GoUsageLimitError` was weekly
quota exhaustion despite USD headroom. `/v1/usage` is point-in-time: no
atomic quota reservation or reconciliation API is documented; HTTP 429 and
refusals stay unknown/non-replayable (`ClassifyProviderRefusal` is diagnostic
only, `HeadroomOK` adds conservative preflight margin). No invented billing
reconciliation rule; live continuation stays suspended.

## 8. Risks and residual gaps

1. No fresh signed C-only qualification ≥135/150 and zero unknown exists;
   R69 unknown is unresolved and cannot be cleared by inference/new root/VM.
2. Historical campaigns remain untouched and unavailable for score transfer;
   any live campaign starts fresh under owner authorization.
3. T18 optional shadow reviewer is not implemented; no consultative model
   evidence.
4. T19 runtime/guest/VM is simulated; live gating/runtime behavior still
   needs T20/T21 evidence under freeze.
5. Generalization v1 is small/offline; no generative transfer evidence.
6. Provider weekly quota may exhaust mid-campaign; fail-closed stop remains
   mandatory and may end a live attempt without GO.
7. Coverage 79.6% near floor 79%; future changes must keep ratchet and avoid
   unexecuted functions.

## 9. Prerequisites before any T20 live work

- Explicit owner GO for live diagnostic P1–P5 (R49 standing authorization does
  not override the current consolidation suspension).
- Frozen single clean candidate: commit/build/binaries/images/helpers/models,
  prompts, recipe manifest/digests, corpus/baseline, PRD, checks, evaluator
  seal, recovery procedure, runner, order, probe and manifest digests all
  persistent and verified against config/binaries.
- Provider weekly window reset and `UsageStatus.HeadroomOK` with sufficient
  margin; point-in-time probe recorded before start and between slots.
- R69 governance is decided (owner decision + ADR 0051): preserved historical
  exposure/unknown, excluded from qualification, no artificial reconciliation;
  independent future campaign requires proven ADR 0050 isolation and separate
  GO.
- Fresh roots/fixtures/VM/journal, 5 USD global / 1 USD per-run caps,
  15 logical C-only slots mapping, deadline without reset, recovery and
  bounded replica limits (max 1/slot, 2/campaign) pre-registered.

## Audit A08 corrections

See `docs/en/M5-CONSOLIDATION-EFFECTIVENESS-AUDIT.md` for the verified matrix,
real defects fixed, residual limits and resolved contradictions. Key updates:
artifact graders are input-driven; recipes are integrated in productive
prompts; HeadroomOK/quota evidence gates admission when policy is frozen;
production reconciliation is unavailable/fail-closed (simulated authority only
in tests); T19 is PARTIALLY_VERIFIED/SIMULATED_ONLY; T20 is 5 diagnostic slots,
T21 is 15 signed qualification slots; R69 remains preserved unknown.

## 10. Recommendation for T20 and release

**T20 now: NOT READY / NO-GO for live execution without a new explicit owner decision.** T20 diagnostic = 5 slots P1–P5 once; T21 qualification = 15 slots P1–P5 ×3.
The consolidation deliverables are complete and green offline; release is
**NO-GO**. Conditionally, the owner may authorize a single frozen live
diagnostic P1–P5 run after the prerequisites above, especially quota reset/
headroom; R69 remains historical exposure under ADR 0051. Do not proceed to T21/T22 until that live
diagnostic succeeds, a fresh independent signed C-only qualification reaches
≥135/150 on the frozen candidate with zero critical/open/unknown/pending
items, and all release gates pass.

## Closing preparation A09–A11

T19 final corrections and owner R69 governance are complete (A09/A10). The
frozen T20 diagnostic package is prepared with offline preflight PASS (A11);
live T20 requires a separate explicit owner GO and is not started. Release is
NO-GO; T21/T22 remain unstarted.

## A11 final operational completion

T20 package is operationally complete offline: runner --execute path, strict
GO digest binding, quota pipeline integration, capacity/isolation checks,
evidence/evaluator and hermetic positive/negative tests all pass; freeze
candidate `93ceb4b`, executable packaging `4805ab4`, preflight PASS. Only
separate owner GO is missing; release remains NO-GO.
