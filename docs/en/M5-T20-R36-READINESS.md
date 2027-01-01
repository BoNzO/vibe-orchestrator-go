# M5 T20 R36 prospective readiness — full development diagnostic

Recorded 2026-12-29. Offline preparation only: **no R36 owner GO exists, no
campaign was started, no probe/provider call/VM/campaign lock/root was created.
Release remains NO-GO.**

## Frozen identity

- Campaign: `m5-t20-diagnostic-r36`
- Candidate product commit: `beb9cf89e698aafb05f04b3003df025a9130e6df`
- Package: `~/AIorchestrator/m5-t20-package-r36`
- Package manifest SHA-256: `69ea430aaa96d5e5f6a9555c38042bd362c95956f61e63ebb67d8f47202b8a95`
- Order: `tests/benchmark/m5/run-order-t20-diagnostic-r36.csv`
  (5 slots: P1..P5, blocks P1-R1..P5-R1, repetition 1, position 1..5, arm C)
- Order SHA-256: `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- Configs manifest SHA-256: `36c3c4d3781563aa768abe6478f33ba2a494279a777cfef91ad6cb0732a9b939`
- Recipe manifest SHA-256: `0243af8e0fbd884c1d13e69eae1f5488d57a533a709c28b75d5bd31235b37c80`
  (frozen P1-P5 recipes unchanged; `git diff 368681c -- verification-recipes/` empty)
- Evaluator sealed root was not modified; preparation creates no evaluation
  results or credential.

## Parameters

P1-P5 once each, arm C with frozen recipes; 5.00 USD global / 1.00 USD per
slot; 5-hour absolute deadline; mandatory provider quota TTL 900 s and minimum
free margin 10%; attempt/replan caps unchanged; automatic replicas disabled;
Standard-QoS supervised launcher; verifier timeout 600 s; fail-closed
stop/quarantine and no automatic restart.

## Offline readiness results

- `python3 -B scripts/m5/t20_vm_lifecycle.py --preflight` → account and Podman
  inventory read-only accessible (2 machines; no VM start/stop).
- `t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r36` →
  `PASS`, no errors; free disk `46,400,552,960` bytes > 30 GiB policy floor.
- `run_t20_diagnostic.py --validate-only --package ...` → `PASS`, no errors.
- Synthetic GO, altered candidate/digest/order/identity/missing slot,
  historical root/lock/deadline/quota/evaluator/superseded negatives and
  five-slot hermetic delivery/evaluation binding are covered by the existing
  hermetic and operational suites (`TestM5T20PackageFrozenPolicyOrderAndDocs`,
  `TestM5T20RunnerHermeticExecutionPath`,
  `TestM5T20OperationalLiveDependenciesIntegration`).
- `GOTOOLCHAIN=go1.27.5 make check` GREEN (coverage 80.0% vs floor 79%, no
  zero-coverage production functions, gitleaks and govulncheck green).

## Historical integrity

All R8-R35 manifests, packages, roots, verdicts, supplemental reevaluations,
owner GO records, locks, DB/WAL/SHM and sealed evaluator remain untouched.
R35 remains a single P5 `GO_DIAGNOSTIC`; no score transfers to T21/T22.
F8/F9 were out of this mandate and were not executed.

## Decision

`READY_FOR_OWNER_GO_T20_R36` for offline preflight only. The next required
action is an explicit separate owner GO for the live R36 campaign; do not
launch without it.
