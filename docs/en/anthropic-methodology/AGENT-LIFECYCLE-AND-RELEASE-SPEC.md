# Agent Lifecycle and Release — Specification

**Status: PROPOSED — owner approval required. No production change.**
Date: 2026-12-09. Covers gap-analysis areas 11–14.

## 1. Configuration versioning (area 11)

Today: `internal/phaseb` Config carries agents, models, attempts, replans;
changes are ADR-governed and git-versioned. Gap: no per-run fingerprint.

Additive rule: every run record carries a **config fingerprint** — a stable
hash over the effective planner/developer/reviewer agents and models, max
attempts/replans, prompt variant id (if any), toolchain pin, and corpus version.
It is metadata only: no state transition, no new store.

Acceptance tests: two different configs ⇒ different fingerprints; same config
across restarts ⇒ identical fingerprint; an upgrade is attributable from the
delivery manifest alone.

## 2. Evidence-based sign-off (area 12)

Already implemented; document the mapping, do not rebuild:

| Article step | Vibe component | Evidence |
|---|---|---|
| Mechanical go/no-go | owner acceptance + trusted verification | H04, I95 |
| Decision recorded with evidence | delivery manifest | I100/ADR 0043, checksummed criteria |
| Independent grading | trusted verification plane | ADR 0032, `internal/verification` |
| Bar locked before testing | frozen criteria at approval | §4 of the PRD spec |

Additive: the manifest gains the config fingerprint (area 11) and the heldout
score reference (evaluation spec). No second sign-off system.

## 3. Sustain: owner and maintenance (areas 12–13)

- **Named owner** per deployment (owner already is the decision authority).
- **Runbook + rollback trigger**: the existing release docs (`docs/en/RELEASE.md`,
  `SMOKE.md`) are the home; a rollback trigger is a documented threshold, not a
  service.
- **Continuous measurement**: sampled QA + regression eval on every change,
  including model upgrades (evaluation spec §4); cost per accepted requirement
  always measured, unknown never passes (OB-11).
- **SOP ↔ instructions in step**: when a procedure changes, prompts/skills and
  the corresponding docs change in the same commit (current rule, extended to
  eval corpus rationale).

## 4. Evaluation Center (area 14) — DEFERRED

Not built now. If ever built, it must be a **read-only projection** over
existing tables/artifacts (chronicle, delivery manifests, eval reports), with
no new state, no new scheduler, no write path. Preconditions: corpus (areas
5–7) and shadow mode (area 10) exist and are actually used. Until then, the
cluster report CLI is the interface.

## 5. Release gates (unchanged, extended additively)

`make check` remains the single gate. Additive steps allowed only when they are
hermetic and never replace a step: eval corpus (dev+heldout), manifest
checksum, config fingerprint presence. Coverage floor unchanged; a missing tool
is still a red gate.

## 6. Acceptance tests (suite-level)

1. Manifest carries criteria checksum + config fingerprint + heldout reference.
2. A release with a heldout regression is blocked with evidence attached.
3. A model upgrade produces a new fingerprint and a full eval record.
4. Rollback trigger documented and referenced by the runbook.
5. No new service, no new state machine, no mandatory ARD.

## 7. Decision requests

1. Approve fingerprint + manifest extensions (additive, M5-ready).
2. Approve documenting sign-off mapping instead of building a second system.
3. Keep the Evaluation Center DEFERRED (read-only projection only, if ever).
4. Confirm the gate stays single and the floor untouched.

## Implementation status

- Config fingerprint: recorded as `run.config` on every run and cited in the
  delivery manifest alongside `criteria_digest` (I104).
- Sign-off mapping: unchanged, now with both digests as evidence.
- Evaluation Center: deferred; the CLI cluster report is the interface.
