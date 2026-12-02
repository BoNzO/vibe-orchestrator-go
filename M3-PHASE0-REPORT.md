# M3 Phase 0 — baseline and M2 reconciliation

**Date:** 2026-12-01
**Status:** Phase 0 complete. **M3 production implementation NOT started** — an owner
decision is required before it can proceed (see §7). No code, schema, provider call,
domain, journal or operational database was changed. No commit was made.

## 1. Sources read

`AGENTS.md`, `AGENTS.it.md`, D1–D52 (`docs/en/grill/DECISIONS.md`), ADR 0001–0026
(`docs/en/adr/`), `HARDENING-SPEC.md`, `CONTRACT-CONFLICTS.md`,
`RELEASE-ACCEPTANCE.md`, `ROADMAP.md`, `STATUS.md`, `M1-FINAL-REPORT.md`,
`M2-FINAL-REPORT.md`, `docs/en/M2-SECURITY-ISOLATION.md`,
`VIBE-EVOLUTION-PROPOSAL.md`, plus `PROJECT-CONTRACT.md`, `INVARIANTS.md`,
`ACCEPTED-RISKS.md` and `SECURITY.md` for the enforced contracts.

## 2. Documentary reconciliation

| Source | Claim found | Resolution |
|---|---|---|
| `VIBE-EVOLUTION-PROPOSAL.md` | "M2 closed" | Corrected to **bounded-verified, NOT accepted**; added the NO-GO and residual gaps. |
| `README.md` / `README.it.md` | "M2 Security Isolation is in progress" | Consistent with NO-GO; retained. In progress means not accepted. |
| `M2-FINAL-REPORT.md` | One bounded real run verified; **NO-GO for unrestricted traffic** | Authoritative. "Verified" refers to that perimeter only, not to M2 acceptance. |
| `M2-FINAL-REPORT.md` §14 | `gateway_transitions_test.go` omitted from `94712be` | **Resolved:** the file is tracked (5164 bytes) in `c156057`; dated addendum added to the report. |

No source authorizes treating M2 as accepted, and none was found that authorizes
unrestricted provider traffic, remote runtime reconciliation or general agentic ingress.

## 3. M2 criteria matrix

Verdicts: **PASS** = demonstrated for the stated perimeter; **PARTIAL** = demonstrated
only for attested surfaces; **NOT DEMONSTRATED** = no valid evidence; **FAIL /
NON-ENFORCEABLE** = the guarantee cannot be provided by the current mechanism.

| # | Criterion | Verdict | Evidence / perimeter | M3 relevance |
|---|---|---|---|---|
| 1 | M1 scheduler, authority, attempt, checkpoint, importer, evidence, result | PASS | Mock product + real run | Reused, no second authority |
| 2 | Pinned rootless image and backend isolation | PASS | Image pinned by local ID; create/inspect attestation | Runner must reuse it |
| 3 | Pre-existing project config/plugin rejection | PASS | Root/nested/symlink static tests; hostile live tests | Runner must keep it fail-closed |
| 4 | Private worker network and fixed relay | PASS | Live canary/foreign-container probes | Runner network policy |
| 5 | Relay SSE and failure semantics | PASS | Unit tests | Unchanged |
| 6 | Durable gateway reservation/accounting | PASS | Real run: 3 reservations, all observed | Not used for gate-only verification |
| 7 | Bearer vs provider credential separation | PASS | Key absent from worker; upstream saw provider bearer | Trusted tests must not inherit credentials |
| 8 | Idempotent resume and two sequential runs | PASS | Mock product | Lifecycle integration |
| 9 | Crash recovery: deterministic windows | PASS | 3 live SIGKILL windows settle and admit | Recovery of verification state |
| 10 | Crash containment: ambiguous windows | PASS | 4 live SIGKILL windows quarantine and block | Runner must respect quarantine |
| 11 | Real OpenCode Go bounded run | PASS | 3 requests, included allowance, cost 0, candidate `a77b585…`, evidence `0246925…` | No further call authorized |
| 12 | Provider session authority | PASS | Absent/invalid/worker-chosen tests | Unchanged |
| 13 | Real request allowlist (cost integrity) | PASS | Allowlist + rejection tests | Unchanged |
| 14 | Dynamic project plugin during a run | PASS | Agent-created plugin/config not loaded | Runner must also reject |
| 15 | Persistence across runs | PASS | Candidate excludes; export from checkpoint | Manifest source identity |
| 16 | Alternative configuration sources | PARTIAL | Attested env/surfaces only; not exhaustive | Runner env attestation |
| 17 | Full hostile worker/product ingress matrix | **NOT DEMONSTRATED** | Only supported OpenCode 1.18.34 surfaces tested | M2 exit evidence missing |
| 18 | Remote runtime fencing (ADR 0026) | **NOT DEMONSTRATED** | Ambiguous effects remain quarantined by design | Governs containment, not bypass |
| 19 | Domain evidence retention | PASS | Four journals, stages, candidates, outputs, incidents retained | Historical evidence preservation |
| 20 | Authority continuity across reset/new dir/new journal | PASS | Locked identity-aware registry; atomic rename; SIGKILL/replacement/WAL tests | Dashboard cannot read it (see §5) |
| 21 | Real-domain reconciliation / fencing | **NOT DEMONSTRATED** | Three historical journals `unresolved`; account blocked | Blocks live M3 admissions |
| 22 | Billing preventive guarantee | **FAIL / NON-ENFORCEABLE** | `billing_source` is post-hoc; Extra Usage state not provable via public API | No provider calls in M3; do not claim a monetary guarantee |
| 23 | Owner budget ceilings (M4) | NOT IMPLEMENTED | Local request/byte/time caps only; M4 scope | Not an M3 entrance criterion |
| 24 | General agentic CLI/Web ingress | PASS (fail-closed) | Entries disabled/refused, not capability-complete | M3 must preserve |
| 25 | Quality gate | PASS | Current baseline: GATE GREEN, 79.9% (floor 79), 0 uncovered production functions, UI 33/33 | Ratchet retained |

## 4. Verified perimeter

One macOS ARM64 host; rootless Podman 6.2.0 (libkrun); pinned image
`sha256:9e2522…`; OpenCode 1.18.34; cooperating controllers under one OS account;
loopback-only dashboard; single writer; synthetic provider plus **one** bounded
OpenCode Go run. No remote fencing, no hostile-administrator protection, no
simultaneous rollback protection, no general agentic ingress.

## 5. Residuals that remain explicit

1. **Three historical real journals stay `unresolved`** in the account continuity
   registry. `run-plan` is refused in that account; they must not be described as
   clean, reconciled or deleted.
2. **Remote fencing is absent.** Ambiguous remote operations stay quarantined
   indefinitely (ADR 0026); no automatic replay or clearing.
3. **The full hostile matrix is not demonstrated** (criterion 17), so M2 release
   remains NO-GO for unrestricted traffic.
4. **Billing has no preventive guarantee.** Local caps are real; provider Extra
   Usage is not API-provable, and `billing_source` is observed after the call.
5. **General agentic entries stay fail-closed.** The verified capability is the
   offline product path, not unrestricted CLI/Web agent execution.
6. **Account-level continuity is not exposed to the dashboard through a trusted
   read path.** The UI must show "not verifiable", never infer cleanliness.

## 6. M3 precondition map (H04 / ADR 0022)

| WP | Can start hermetically? | Depends on M2 preconditions | Notes |
|---|---|---|---|
| A — verification authority | Yes | No live execution | Criteria versioning, trusted policy, immutable input identity, owner authorization, decision history. Check existing contracts before new schema. |
| B — isolated runner | Partially (fakes) | **Live disposable execution is blocked**: the account is contained and admissions are refused | Must reuse Podman/admission/quarantine; no host fallback; live demonstration needs a trusted reconciliation/fencing path or an owner-authorized separate account. |
| C — manifest and evidence | Yes | Trusted, limited evidence read path | Bind candidate, criteria, policy, protected tests, runtime, dependencies, results, provenance/hash; validity vs applicability; conservative invalidation. |
| D — lifecycle integration | Yes | No provider | Execution completed / verification passed / task approved / run completed / owner acceptance stay distinct; red mandatory gate cannot be waived to green; fresh final gate. |
| E — Mission Control | Yes (read-only) | Account continuity is **not verifiable** from the web process | Changes projection, manifest/applicability display, provenance filters; no replay, no privileged FS access, no fake controls. |

## 7. Blocking findings and owner decision required

M2 is **not accepted**, and two mandatory M2 release blockers remain open
(criteria 17 and 18). In addition, the current account **cannot admit a new live
execution**, so a live isolated verification runner cannot be demonstrated without
either a trusted ADR 0026 procedure or an owner-authorized separate account
untouched by the three unresolved journals.

**No production M3 implementation was started, by design.** The owner must choose:

1. **Authorize M3 within the hermetic/local perimeter (recommended for progress):**
   implement A, C, D, and the E read-only projections now; build B behind the
   existing admission boundary with hermetic fakes only; keep the account
   quarantined and untouched; no provider calls. The M3 report will state plainly
   that live disposable gate execution is NOT DEMONSTRATED. This does **not**
   accept M2.
2. **Require M2 exit first:** no M3 code until the hostile matrix and ADR 0026
   fencing/reconciliation are demonstrated. This preserves strict sequencing but
   blocks all M3 progress now.
3. **Authorize a separate clean account/home for live disposable gates** (new
   scope decision), leaving the three unresolved journals contained. No provider
   calls; still no M2 acceptance claim.

If the owner does not choose explicitly, the work stays at Phase 0 and the
fail-closed paths remain unchanged.

## 8. Files changed in Phase 0

- `VIBE-EVOLUTION-PROPOSAL.md` — M2 status corrected (untracked design document).
- `M2-FINAL-REPORT.md` — dated consolidation addendum (tracked file; not committed).
- `M3-PHASE0-REPORT.md` — this report (untracked).

No Go code, SQL schema, migration, configuration, release criterion, quarantine or
operational database was modified.
