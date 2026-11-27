# Existing-contract conflict register

Baseline: original attached repository, English docs; corresponding Italian docs must be updated in lockstep. These are target-contract amendments, not findings that existing code already enforces them. Existing invariants are changed only with ADR + failing regression + implementation + passing test. Status of every row: agreed / implementation and verification pending.

| Existing contract / source | Target replacement or refinement | Decisions / ADR |
|---|---|---|
| PRD §§2–3, 14; ACCEPTED-RISKS Freeze; PROJECT-CONTRACT S8; RELEASE.md | Personal-first, distinct outcome semantics; explicit hardening exception to feature freeze; technical + empirical release gates | D1–6,13,22,31,39,46,50–52 / 0025 |
| I1, I12, I15; ADR 0011, 0012; `internal/orchestrator/runlock.go` | Preserve per-run lock; add canonical overlapping-root ownership, orphan reconciliation, safe release | D4,7–8,37 / 0020 |
| PRD §§7–10; ADR 0002, 0004, 0011; I5,I8 | SQLite authority for state; Git for source; mandatory clean baseline, per-run worktree, private checkpoints, durable intents, recovery or block | D15–16,23–24,36,44,48 / 0020 |
| ADR 0003; PRD §§8–10; I3,I10,I11; config env allowlist | Add enforceable container isolation and task scope; translate prompt paths to readable sandbox paths; no direct provider credentials; prevent writable Git metadata | D3,9,19,29,32–34,40,42,48 / 0021 |
| I4 vs ACCEPTED-RISKS redaction limitation | Retain redaction, prevent credential exposure via gateway; do not claim arbitrary free-text redaction is perfect | D19,33 / 0021 |
| I14,I16; PRD converter/suggest paths, ADR 0018 | Preserve read-only model-free check and no-overwrite conversion; model-assisted operations require isolation, not merely host temp dir | D19,29 / 0021 |
| I2,I6,I13; ADR 0003,0004; `approval.go`; config `quality_gate_command` | Trusted policy and protected tests; historical evidence retained but reuse conditional on applicable identity; disposable verification; current mandatory final checks; separate outcomes | D2,10–11,14,17,21,26,35,43,49 / 0022 |
| PRD §3 optional plan approval vs config default true; ADR 0004 | Mandatory initial approval; material changes require owner decision; retain immutable PRD, linked successor for changed scope | D17–18,27 / 0022 |
| I9, ADR 0016; PRD §10; ACCEPTED-RISKS wall-time starts at creation | Add independent owner ceilings over additive allocation; cumulative execution and per-invocation limits; document any retained lifetime timer separately | D12,20,41,45 / 0023 |
| PRD §10 auto-commit default false; ADR 0004 approved uncommitted work | Private orchestrator checkpoints allowed; ordinary commits/merge/push not silently authorized; verify integrated result | D24–25,48 / 0020,0024 |
| I18, ADR 0019; `rundelete.go` | Protect sole undelivered output, reconcile active/orphan execution; authorized cleanup of run-owned worktree and refs; original workspace and audit survive | D38 / 0024 |
| RELEASE.md platform scope; ACCEPTED-RISKS Windows not release target | Supported execution Linux-first with feasible isolation; cross-platform build/read-only operations do not imply execution support | D29,32,40,50 / 0021,0025 |
| I19, PROJECT-CONTRACT S1–S5 | Retain 79% floor, no production function at 0%, race and ratchet; extend contracts/tests without weakening checks | D31,39,46 / 0025 |

## Migration guard
Before each implementation change, amend affected existing ADR/invariant wording and bilingual docs, add named failing tests, and update config/schema/CLI/API contracts as applicable. Keep I7 requirement coverage, I17 job failure visibility and other non-conflicting invariants. Review accepted risks involving ignored files, no-op rework, run-scoped files in worktree, legacy DB, conversion fidelity and log parsing against new isolation and provenance requirements; do not silently delete risk entries. Existing historical ADR files are retained; new ADRs supersede only the listed clauses for the target design. No test names for future checks are asserted to exist.
