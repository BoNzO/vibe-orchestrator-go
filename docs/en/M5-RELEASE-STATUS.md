# M5 release status — release remains withheld

Status: current candidate assessment recorded 2026-12-19. **Release is NO-GO /
withheld.** No complete 15-slot A/B/C measured campaign is authorized or
executed; historical results are not modified, rescored or replaced.

## Blocking conditions

1. **Measurement threshold not demonstrated.** R12 evaluated only six executed
   terminal slots (1–6), fulfilling 20/60 criteria (33.3%), below the 90%
   threshold. Slots 7–15 remain pending and unvalued. R12 is closed
   partial/blocked and cannot establish complete C acceptance.
2. **Complete A/B/C campaign not run.** A valid release decision requires the
   owner-approved frozen protocol/evaluator/environment, a new explicit GO and
   complete independently evaluated A/B/C results for all scheduled slots. No
   such GO exists for the current candidate; no campaign is started by this
   status. A prospective R13 45-slot freeze package
   ([M5-PROTOCOL-R13](M5-PROTOCOL-R13.md),
   [M5-FREEZE-R13](M5-FREEZE-R13.md)) is prepared for owner review only: no
   owner GO is recorded, capacity preflight is currently BLOCKED (27 GiB free
   < 80 GiB required), and release remains NO-GO regardless of any future
   campaign authorization; acceptance depends on complete independent D65
   results and separate owner sign-off.
3. **D46 and D53–D64 acceptance evidence recorded; D65 benchmark still open.**
   [M5-D46-D53-D65-EVIDENCE](M5-D46-D53-D65-EVIDENCE.md) records proof, outcome
   and limit per requirement on `7df7bb1`: clean-candidate `make check` green,
   pinned-OpenCode mock-provider `make check-live` pass, `make dist` six-target
   checksums and 8/8 preregistered critical canary mutants detected on disposable
   copies, plus new hermetic controls I163–I168 and existing invariant/live-card
   evidence. D46 and D53–D64 cases are closed; the complete D65 A/B/C
   benchmark, empirical thresholds and owner sign-off remain open.
4. **Operational rehearsal completed within declared limit.** The runbook in
   [M5-OPERATIONS-RUNBOOK](M5-OPERATIONS-RUNBOOK.md) and
   [M5-EXTERNAL-FIX-REHEARSAL](M5-EXTERNAL-FIX-REHEARSAL.md) record a clean
   fixture-root rehearsal of backup/restore, versioned install, digest-checked
   upgrade and rollback. It ran on the current host in an isolated root, not a
   separate physical clean host; it does not authorize a campaign or change the
   NO-GO status.

## What is verified on the current commit

- Functional/rework integration: `TestHermeticReworkSecondAttemptCompletes`
  proves persisted R/X feedback reaches attempt 2 in the full hermetic cycle and
  the run reaches verification, delivery and completion; invalid plans with
  unsafe expected files or verification commands are refused before any worker
  (`TestHermeticInvalidPlannerOutputStopsBeforeWorker`).
- Stream/accounting: the prospective 1 MiB arm C explicit ceiling is wired
  through worst-case budget validation and durable gateway accounting; complete
  under-ceiling usage is observed, over-ceiling streams remain
  expected/unknown with reservation and uncertain revoke, and the raw 64 MiB
  ceiling is separate.
- Reliability/operational controls: targeted hermetic tests for unknown cost,
  SQLite write failure, crash consistency, contained worker exit, invalid
  stream, two consecutive slots same domain, deadline during second review,
  disk preflight and backup collision pass.
- `GOTOOLCHAIN=go1.27.5 make check`, pinned-CLI mock-provider `make check-live` and `make dist` are green on clean clone `7df7bb1`; evidence is under `~/AIorchestrator/m5-release-gates/20261218T235759Z`.

These close specific technical checks only; they do not satisfy the release
threshold or authorize a campaign. Release requires a new owner decision and
full independent evidence; any failed threshold keeps release NO-GO.

## Post-R35 additive reference (2026-12-29)

R35 completed one diagnostic P5 slot with `GO_DIAGNOSTIC` on frozen candidate
`368681c` (see `M5-T20-R35-RESULT.md` and `M5-POST-R35-READINESS.md`).
Original verdicts R8–R35, historical release criteria and R69 exposure remain
preserved. **Release remains NO-GO**: P1–P5 repeatability on one candidate,
signed T21 ≥135/150 and T22 unseen-repository generalization remain open.
