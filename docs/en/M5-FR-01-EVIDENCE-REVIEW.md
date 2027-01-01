# M5 FR-01 evidence review (R9 attempt 1)

Status: root cause confirmed and fixed by a deterministic reviewer-prompt change
with a hermetic regression test, 2026-12-17. No live rerun was performed; R9
remains the final dry run and the NO-GO for the 45 measured runs remains in
force until the remaining protocol prerequisites and a new owner decision are
recorded.

## Observed evidence

R9 fixture: `phaseb-r9-20261217T083932Z` (non-counted dry run, arm C). The
planned task `rZHJ5LWM.v1.tVDE` maps `requirement_ids: ["FR-01"]`. Attempt 1
(`att_01400wyr7dg94amgbvmg`) passed the trusted task-scope verification
manifest `vman_45xtkwc2d8r4w3t85ywg`, produced candidate
`d51d76c1c000eae53a6489a4fd9a75b6b2f670bf`, and reached R/X review.

| Review | Verdict | Persisted `requirement_evidence` | Observation |
|---|---|---|---|
| R `rev_cnqpsexgc76273ja04pg` (`plan`) | `APPROVE` | `{"detection": "...", "error_code": "...", "flag": "...", "no_output_before_failure": "..."}` | Keys are acceptance-criteria labels, not the mapped requirement ID `FR-01`. |
| X `rev_8ced09e6hnz8xkg24cg0` (`build`) | `APPROVE` | `{}` | Rationale states: `The task supplied no requirement IDs, so requirement_evidence is an empty object.` |

The approval gate then recorded `task.rework` with
`approval gate failed: orchestrator: missing evidence for requirement FR-01`.
No approval or delivery was issued.

## Root cause

The actual persisted R9 prompts
`run/prompts/review-rZHJ5LWM.v1.tVDE-1-plan.md` and
`...-1-build.md` contained only the task ID/title, expected task files and gate
summary. They omitted the task description, acceptance criteria, mapped
requirement IDs and PRD context.

In `internal/orchestrator/reviewer.go` at the R9 revision:

- `BuildReviewPrompt` never listed requirement IDs and never instructed the
  reviewer to map `requirement_evidence` to requirement IDs;
- `BuildSupervisorPrompt` said to map requirement evidence for every mapped
  requirement ID without ever naming the mapped IDs.

The model therefore could not know that `FR-01` was the required key. This was
a deterministic harness prompt omission, not a model refusal and not a missing
plan mapping. The approval invariant I2 worked as designed: `CanApproveTask`
rejected the approval because the persisted evidence lacked `FR-01`, which
triggered rework. Attempt 2 received the same incomplete prompt; R/X returned
grounded REWORK and the task blocked before the 15-minute boundary, so no
timeout occurred.

## Fix and pinning tests

- Both reviewer prompts now include the shared authorized task contract
  (`writeReviewTaskContract`): description, acceptance criteria and mapped
  requirement IDs.
- Both prompts require `requirement_evidence` to use each mapped requirement ID
  as a key with non-empty evidence. Scope exclusion, untrusted-data framing and
  schema validation are unchanged.
- `TestReviewPromptsCarryRequirementEvidenceMapping` failed before the fix and
  passes after it; `TestReviewPromptScopeIsTheTask` keeps the out-of-scope
  guardrail pinned.
- Invariant `I148` records the prompt contract.

R9 was not modified. The fix is verified hermetically only; no provider call or
live dry run was made to observe a post-fix approval.
