# M5 T20 R6 offline preflight and synthetic GO evidence

Date: 2026-12-27. Offline/hermetic only; no provider, quota probe, spend,
campaign init, VM creation or arm C execution. R4 launchd rehearsal remains
applicable and R2 Podman rehearsal remains applicable (module digests
unchanged); E verifier benchmark/heartbeat/performance evidence recorded in
`M5-T20-R6-REPAIR-REMEDIATION.md`.

- Campaign ID: `m5-t20-diagnostic-r6`
- Candidate: `3bb826aabe7fc1d435116fcce1ed0ae340ee3892`
- Package: `~/AIorchestrator/m5-t20-package-r6`
- Package manifest SHA-256: `76802755f92c2d319a76189da9bd7d9867f02076462848b12d2642cd6bf03ce4`
- Protocol SHA-256: `f9e685e2fae43b72407aef736a6f127b304c68b7ea2340ec17b9577e7f0fe2a5`
- Runner SHA-256: `d9d4a26ade250f41a07a2611e11b1e62de8c7970c209ce3265fa6b7d2740ca84`
- Launcher SHA-256: `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3`
- Policy SHA-256: `2b75444cb7e9bc9814409bc20ee1c610707eb5ab6231dabad8f7ea19a0eb38ae`
- Configs manifest SHA-256: `db517aebf902cc1cc268e615267de5e56c66447f0dc450dc4c1b6fc5d04fb285`

Verification: R5 preserved and classified `T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET`;
repair duplication fixed (11299→9579); P1–P5/generic prompt matrix passes;
heartbeat baseline flake confirmed (baseline=candidate under GOMAXPROCS=2,
candidate diff only CLI); performance productive-like 30.4 s vs direct 32.1 s;
E2E hermetic repair positive/exhausted covered; gate green (219 invariants,
coverage floor unchanged); preflight/validate-only and synthetic GO recorded
after freeze; no live GO; owner decisions on out-of-scope baseline flake policy
and residual live verifier amplification remain required.

Final preflight at clean HEAD `cb074f1ab2f0283ad2191eeda92b58aad8694125`:
`t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r6` **PASS**
(no errors; candidate/product pin, package/protocol/launcher/runner/policy/
configs/recipes/inputs/baselines/capacity/isolation, no campaign DB; free bytes
55948947456); `--validate-only` **PASS**; synthetic GO probe in temporary
fixture (not registered) **GO_SCHEMA_VALIDATION_PASS**, mutated candidate
rejected. Gate final: GATE GREEN, 220 invariants, coverage 79.7% (floor 79%).
Readiness state: **READY_FOR_OWNER_GO_T20_R6** with the two explicit owner
decisions documented above required before any live GO.
