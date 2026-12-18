# M5 R12 failure triage (40 failed criteria)

Status: read-only triage recorded 2026-12-18. Scope: the 40 failed criteria of
the six evaluated R12 slots (20/60 fulfilled; slots 7–15 remain pending and
unvalued). This document separates a **reproduced defect** (directly observed
in a failing test, artifact, prompt or log) from a **hypothesized cause**
(inferred explanation that was not experimentally isolated). The R12 stream-cap
incident is recorded separately and is not one of the 40 failed criteria.

## Criterion groups and verified causes

Primary-cause assignment is exclusive and sums to 40:

| Primary cause | Criteria | Slots | Reproduced defect (observed) | Cause hypothesis / evidence limit |
|---|---:|---|---|---|
| **Plan** | 22 | P3 slots 3 and 6 (12), P5 slot 5 (10) | P3: default `Reconcile()` still takes the mtime/size fast path and fails equal-size/equal-mtime edits (`P3.01/.02/.03/.06/.07`, both candidates); `P3.10` reports `updated=0` for slot 3 and slot 6 lacks task 3. P5: planner output used the glob `expected_files` `internal/database/migrations/*_reservations.up.sql`; I153 rejected it before execution, leaving the baseline unevaluated. | The plan/reviewer trail explains the P3 design: slot 3 made verification an opt-in mode and proposed `ResetCache` work that review rejected as out of task scope, ending in REPLAN; slot 6 plan retained an "ordinary" fast path and task 3 was interrupted by the distinct stream incident. P5 cause is attributed to planner output quality; the I153 rejection itself is correct and not weakened. |
| **Execution** | 12 | P2 slot 2 (6), P4 slot 4 (6) | Both runs stopped at task 1 after two attempts: tasks 2+ stayed pending, so P2 lacked room/API/idempotency/SQLite behavior in the final artifact and P4 lacked the `config:upgrade` command. Persisted attempt-2 prompts omitted all prior R/X review findings. | Hypothesis: without persisted R/X findings, the second developer attempt could not target the blocking major findings (P2 unknown room validation; P4 environment interpolation), exhausted the two-attempt allowance and blocked the whole run. The direct harness defect is reproduced by the rework-prompt regression; the counterfactual pass of later tasks was not re-run. |
| **Verification** | 6 | P1 slot 1 (6) | Protected checks for duplicate refusal (`P1.01/.02/.03/.08/.09`) failed because the returned/stderr text lacked `DUPLICATE_INPUT`; `P1.10` failed because the duplicate failure exit status equaled `ErrCodeUsage` (`2`). Candidate tests and reviewers checked the structured `DiagnosticEnvelope` code instead of the observable error text/status. | Hypothesis: the verification contract in task tests/review did not pin the raw error text and distinct failure status expected by the protected criteria. Review findings in P1 were minor (first duplicate key only, map growth, test gaps) and did not catch this mismatch. |
| **Missing functionality** | 0 as independent primary cause | symptom in P2/P4/P5 | The missing features are real (P4 `config:upgrade` is `unknown command`; P5 is the baseline; P2 tasks 2–3 never ran), e.g. protected `TestM5ProtectedP4_01ValidYAMLEquivalentJSON` fails. | Missing functionality is a **consequence**, not an independent root cause here: each absent feature follows a blocked/aborted run already assigned to plan or execution. It is therefore not double-counted. |
| **Infrastructure** | 0 among the 40 criteria | distinct R12 slot-6 incident | Arm C explicit response cap `512 KiB`: normalized stream `524358` bytes exceeded `524288` by 70 bytes; gateway failed closed, one call remained `unknown` with reservation `0.108134 USD`, revocation stayed uncertain, worker containment left `launch_uncertain`. | This incident interrupted slot 6 task 3 and is handled as a separate stream-cap intervention. Slot-6 protected criteria that already fail due the plan defect are not counted as infrastructure failures; the incident is not used to excuse or rescore any criterion. |

Per-slot detail of the 40 failed criteria:

| Slot | Project | Primary cause | Failed criteria |
|---:|---|---|---|
| 1 | P1 | Verification (6) | P1.01, P1.02, P1.03, P1.08, P1.09, P1.10 |
| 2 | P2 | Execution (6) | P2.01, P2.05, P2.06, P2.07, P2.09, P2.10 |
| 3 | P3 | Plan (6) | P3.01, P3.02, P3.03, P3.06, P3.07, P3.10 |
| 4 | P4 | Execution (6) | P4.01, P4.02, P4.03, P4.06, P4.09, P4.10 |
| 5 | P5 | Plan (10) | P5.01–P5.10 |
| 6 | P3 | Plan (6) | P3.01, P3.02, P3.03, P3.06, P3.07, P3.10 |

## One selected reproducible defect and failing test per cause

| Cause | Selected reproducible defect | Failing test / evidence |
|---|---|---|
| Plan | P3 default `Reconcile()` preserves the mtime/size fast path instead of detecting equal-size/equal-mtime content edits; P5 planner emitted an invalid glob expected file. | `TestM5ProtectedP3_01FullReconcileDetectsEqualSizeEqualMtimeEdit` on R12 candidates `368c687...` and `6107980...`; slot-5 log `unsafe expected_files[0] ... unsupported candidate path`. No prompt/limit tuning is made from score alone. |
| Execution | Rework attempt prompt contains no persisted R/X findings for the task's latest reviewed attempt. | New hermetic regression `TestOfflineReworkPromptReceivesPersistedReviewFeedback` (red before the fix): seeded R/X findings must appear with provenance; obsolete/other-plan, missing, discordant and hostile/newline cases are covered separately. |
| Verification | CLI duplicate refusal exposes `DUPLICATE_INPUT` only in the structured diagnostic envelope and reuses usage exit code `2` in the observable failure. | `TestM5ProtectedP1_03DiagnosticIdentifiesKeyAndCountWithoutRawRows` and `TestM5ProtectedP1_10HelpAndDistinctFailureStatus` fail on R12 candidate `15c0f94...`. |
| Missing functionality | Feature absent because its task never ran; selected example: `config:upgrade` command missing. | `TestM5ProtectedP4_01ValidYAMLEquivalentJSON` fails with `unknown command "config:upgrade"`; root cause accounted under execution. |
| Infrastructure | Arm C normalized response cap is 512 KiB while a legitimate stream reached 524,358 bytes; separate from the 40 criteria. | Slot-6 log `gateway: response limit: normalized=524358 limit=524288 raw=524358`; fail-closed unknown/reservation evidence. Handled by the separate prospective 1 MiB intervention/tests (2 MiB rejected by worst-case budget verification), not R12 rescoring. |

## Priority and prospective prompt change

The largest criterion cluster is plan, but its candidate remedies are planner
prompt/model tuning or changing limits based on score, which are not performed.
The highest actionable deterministic defect is **execution**: forwarding
persisted R/X review feedback to the next attempt of the reworked task. R12
persisted the findings, but the attempt-2 prompt did not include them; P2 and
P4 each stopped before later tasks could run.

The feedback fix changes the prompt received by Developer Y **prospectively**:

- it includes only R and X reviews from the latest reviewed attempt of the same
  task and same current plan version, with reviewer/verdict provenance, a
  deterministic size bound and explicit truncation marker;
- prior feedback is untrusted data: newlines are flattened, hostile
  instructions cannot alter role instructions, expected-file scope or gates,
  and no new permission or approval is granted;
- missing feedback produces no feedback section; stale feedback from another
  attempt/plan/task is excluded; discordant R/X findings are both retained;
- historical R12 prompts, results and verdicts are unchanged and not rescored.
- no model, role instruction, attempt allowance, wall/cost cap or gate is
  modified by this fix.

The stream-cap intervention is separate: a prospective 1 MiB normalized arm C
ceiling was selected after budget verification rejected 2 MiB (Claude Haiku
5.5 worst-case per-request reservation 1.081344 USD above the 1 USD
gateway/storage bound), keeping the 64 MiB raw ceiling and fail-closed unknown
accounting unchanged. Detailed rationale and tests are in
[M5-STREAM-CAP-INTERVENTION](M5-STREAM-CAP-INTERVENTION.md). No new campaign is
started to close either intervention.
