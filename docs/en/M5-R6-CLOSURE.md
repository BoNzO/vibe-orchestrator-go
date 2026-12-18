# M5 R6 closure and A/B evaluation record

Date: 2026-12-18. Status: `m5-measured-r6` is **closed** and immutable; its C
arm is failed and not scored. Its 30 A/B runs were independently evaluated
into signed protected results and never count as R7 C results.

## Campaign facts

- Root: `~/AIorchestrator/m5-measured-r6/20261218T075930Z`
- Campaign DB status: `closed`; slots/logs/fixtures/DB/report preserved.
- Slots: 30 completed (all A and B), 15 failed (all C).
- Calls: 1339 observed, 0 expected, 0 unknown; observed cost `2.510447 USD`
  (`A 0.938051`, `B 1.171732`, `C 0.400665`) under the `10.70 USD` cap.
- I156 containment worked as designed: no `launch_uncertain` incident and no
  domain-wide quarantine. C failures exposed two runner/budget defects fixed
  prospectively by I157 and I158.

## Signed A/B evaluation

All 30 signed result files in `~/AIorchestrator/m5-protected/results/r6-*`
were produced by the sealed evaluator and verified/signed for Francesco
Marconi; evidence raw logs and copies live under
`~/AIorchestrator/m5-measured-r6/20261218T075930Z/evaluation/`.

| Arm | Runs | Criteria fulfilled | Criteria failed |
|---|---:|---:|---:|
| A | 15 | 100 / 150 | 50 / 150 |
| B | 15 | 111 / 150 | 39 / 150 |

Arm C has no completed run in R6 (slot 3 blocked on the pre-fix attempt cap;
later slots failed historical audit after per-slot VM teardown) and is not
scored. R6 evidence is never reused for R7.

## Defects fixed prospectively

- **I157** (`e128a1a`): accepted-plan attempt cap now scales from the validated
  owner per-task allowance (`max_attempts × tasks`) rather than the planner
  request placeholder; existing decided caps are preserved.
- **I158** (`9f840d7`): the R7 C-only runner uses one persistent VM, one
  shared campaign fixture root mounted at `/fence` and one shared Stages tree
  across slots, keeping historical containers visible for cross-slot audits;
  a hermetic test pins positive retention and fail-closed missing-container
  behavior.

R7 is a new C-only protocol/campaign; no historical campaign is replaced.
