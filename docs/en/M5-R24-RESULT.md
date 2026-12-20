# M5 R24 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-20. Status: **R24 FAIL (NO PASS)**. Slot 1 stopped at `failed`
after an infrastructure/budget stop (`offline launcher: attach failed`), with
root cause traced to the run output-token cap exhaustion and a task-review
rework cycle. Slot 2 remained pending and was not started. Release remains
**NO-GO / withheld**. R23/R22 remain closed and preserved; R21/R20/R19/R18/
R17/R16/R15/R12 and all historical evidence remain preserved. R24 is not
retried or resumed automatically; no A/B is authorized and the 15-slot C-only
qualification was not started.

## Recorded run

- Campaign: `m5-measured-r24`, root
  `~/AIorchestrator/m5-measured-r24/20261220T210000Z`, DB status `open`;
  slot 1 `r24-s01-p1-r1-c` failed, slot 2 `r24-s02-p2-r1-c` pending.
- Frozen code commit `4ea3628`; freeze package `e309a13`; owner GO `eef485d`.
- Probe v3 after GO passed both models (`ok`, `status=200`, `go`;
  claude-haiku-5-5 `list_cost=3.8e-06`, deepseek-v4.1-flash `list_cost=1.665e-05`).
- Accounting: 190 observed calls, **0 unknown**, **0 expected/uncertain**,
  **0 incidents**, **0 pending intents**, observed cost **0.263531 USD**
  (within 1.00 USD caps/deadline). Slot 1 VM torn down (`teardown_ok=true`);
  lifecycle intents 10, bound results 9, one aborted intent.
- Policy snapshot slot 1: `action=stop`, `public_checks_passed=false`,
  `run_status=failed`, reason `infrastructure/budget failure: offline
  launcher: attach failed`. Slot 2 not started.

## What worked and what failed

- **Gate split worked:** P1 active plan tasks: task 1 (`--fail-on-duplicates`
  flag/DUPLICATE_INPUT) approved, task 2 (strict duplicate pre-scan) approved,
  both with task-scope `p1-task-build`/`p1-task-vet` passed. No R23 task-scope
  public-test deadlock occurred.
- **Task 3 test task rework:** task 3 (`Add strict-mode tests...`) attempt 1
  passed task build/vet and R reviewer approved, but supervisor X returned
  REWORK because the acceptance criterion "existing test suite passes" had no
  test-run evidence: task scope only ran build/vet, not repository tests.
- **Output token cap exhausted on attempt 2:** attempt 2 of task 3 started,
  made 43 gateway requests (30,691 output tokens), then the gateway reserve
  returned `storage: gateway authorization conflict` because
  `used_output_tokens=124182` plus the per-request reservation 8192 exceeded
  `max_output_tokens=131072`; subsequent requests were denied `intent_failed`
  and the worker exited 1; launcher surfaced attach failure and policy stopped
  before slot 2. This was budget-cap exhaustion, not a transient VM failure.
- **Naming fixed:** run ID `r24-s01-p1-r1-c` and VM `vibe-m5r24-s01` matched
  the frozen package; no stale `r22`/`r23` prefix appeared.

## Pass criteria verdict

R24 fails: slot 1 did not complete, no run-scope manifest/public check ran,
and slot 2 was not started. No retry/resume/A-B/qualification is authorized.

## Corrective actions carried to R25

1. `afe239f` adds `run_only_protected_paths` so task-scope verification
   restores repository tests but excludes the public PRD acceptance file;
   task scope now runs `go test ./...` (repository tests) providing reviewer
   test evidence without the R23 deadlock, while run scope restores and runs
   the public acceptance test.
2. R25 raises prospective run token headroom to `max_input_tokens=16000000`
   and `max_output_tokens=393216` while keeping the **1.00 USD** campaign and
   per-run cost caps unchanged; a new explicit owner GO is required for R25.
