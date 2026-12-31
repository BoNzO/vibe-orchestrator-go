# Hardening status ledger

**M1 technical acceptance:** 2026-11-28, approved by the Architect for the verified personal-first offline scope. This is milestone acceptance, not hardened v1 release or product acceptance. The [M1 final report](https://github.com/BoNzO/vibe-orchestrator-go/blob/ef603b855a02759d420fe40964b0df80ec0116c4/M1-FINAL-REPORT.md) contains the requirement/test/evidence matrix and full final `make check` output: **GATE GREEN, 80.8% coverage, 79% floor**.

D1–D65 are recorded as agreed design decisions; this does not extend the M1 technical acceptance. Existing ADRs 0020–0028 remain in place (0020–0025 received v1.2 refinement notes); new hardening ADRs 0029–0036 describe future target changes. [HARDENING-SPEC](HARDENING-SPEC.md) and [RELEASE-ACCEPTANCE](RELEASE-ACCEPTANCE.md) now include the revision 1.2 targets, while preserving the original release thresholds.

| Requirement | Current status | Accepted M1 evidence | Remaining work |
|---|---|---|---|
| H01 — authority and plan lifecycle | Offline slice technically accepted | Existing scheduler creates run, authorized plan, task and attempt; resume uses durable scope and keeps task acceptance separate | Full agentic lifecycle and owner verification in later milestones |
| H02 — workspace and checkpoint integrity | **M1 technically accepted in offline scope** | Canonical ownership, isolated workspace, private checkpoint, durable intent/ledger, 11 result recoveries, 11 verified aborts with fresh admission, six ambiguous cases blocked, tampered history refused | Remote fencing is not demonstrated; uncertain remote operations stay quarantined |
| H03 — execution isolation | Offline Podman fixture verified; full requirement pending M2 | Rootless live execution and post-abort second run; no host-runner fallback | Gateway and isolated Planner/Reviewer/gates require M2–M3 |
| H04 — verification and outcome | Pending M3 | Execution outcome is durable and distinct from task approval | Trusted verification and functional acceptance |
| H05 — resources and failure handling | M1 uncertainty containment verified; full requirement pending M4 | Persistent admission block survives crash/restart for unacknowledged runtime operations | Budget controls and any mandatory recovery of remote uncertainty remain open |
| H06 — delivery, integration and deletion | Pending M4 | No automatic merge, push or destructive recovery in M1 | Delivery and integration lifecycle |
| H07 — release policy | Pending M5 | M1 gate and milestone tests accepted | Release benchmark and independent acceptance criteria remain mandatory |

**Boundaries retained:** no verified remote fencing; no automatic adoption of unregistered legacy journals; local authority covers cooperating controllers under one OS account; no guarantee against simultaneous rollback of all trusted resources. Remote uncertainty remains quarantined indefinitely without verified fencing under ADR 0026 and is a release blocker wherever recovery is mandatory. M2–M5 are neither implemented nor validated by this M1 acceptance. No release criteria were changed.

## Revision 1.2 target status (D53–D65)

The imported overlay was written against the original baseline and assessed no implementation. The statuses below do not erase the accepted M1 evidence above. No H08–H20 requirement is claimed complete or independently verified by this documentation integration. The 2026-12-19 evidence inventory in [M5-D46-D53-D65-EVIDENCE](../M5-D46-D53-D65-EVIDENCE.md) maps each target to existing hermetic/offline evidence and still-open release evidence; it does not tick any acceptance checkbox.

**Current priority:** native Linux/Windows host portability is secondary. Pre-commit validates the current host and the required security invariants; platform-specific builds and live fixtures are separate checks. This does not relax the Linux guest isolation required by H03.

| Requirement | Design agreed | Implementation | Independent verification |
|---|---|---|---|
| H08 | Yes, D53 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H09 | Yes, D54 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H10 | Yes, D55 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H11 | Yes, D56 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H12 | Yes, D57 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H13 | Yes, D58 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H14 | Yes, D59 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H15 | Yes, D60 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H16 | Yes, D61 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H17 | Yes, D62 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H18 | Yes, D63 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H19 | Yes, D64 | Hermetic evidence recorded 2026-12-19; see M5-D46-D53-D65-EVIDENCE | Pending owner release review |
| H20 | Yes, D65 | Not assessed against current implementation | Pending |

## Evidence snapshot 2026-12-09 (recorded)

M2 H.1 and F.2 are accepted (M2 §21/§22); M4 delivered ADR 0040–0044 and
I98–I102. Live campaigns FM-08/09/10-L/12-L, FM-22 and H.2–H.5 were executed
with the limits declared per card; the M3.5 real-provider baseline is PASS
within owner caps; the FreeHand pilot closed with a NO-GO on role switching.
RC1 findings AUD-01/02/03/10/11 are closed. The H01–H07 table above is not
changed by this evidence: H04, H06 and H07 still depend on M3–M5, and
[RELEASE-ACCEPTANCE](RELEASE-ACCEPTANCE.md) keeps every checkbox open.
