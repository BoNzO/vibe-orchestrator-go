# M5 T20 diagnostic R5 summary

Status: **prospective offline-verified package; not live authorized**.
R2/R3/R4 remain preserved, closed and never resumed. R4 is recorded as
`T20_R4_FAILED_VERIFICATION_RUNTIME_TIMEOUT`; R5 candidate
`02b8edb382300a6b337239d52fd0621ff5e9f8b5` changes only the verifier runtime
(bounded 2 CPUs, GOMAXPROCS=2, GOFLAGS=-p=2, private `/go-cache` tmpfs 1536m,
persistent sanitized per-check telemetry); prompts, planner, developer, reviewer,
recipes, models, budgets and evaluator are unchanged.

- Campaign ID: `m5-t20-diagnostic-r5`
- Package: `~/AIorchestrator/m5-t20-package-r5`
- Package manifest SHA-256: `a236f91a38b824b4df9730d2686291f0355f8fabab81fe044e8dded0d028f946`
- Launcher SHA-256: `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3` (R4 launchd rehearsal still applicable)
- Protocol R5 SHA-256: `f63c6f938ae71812c5f127889d1410124e4148ad4b9d992319f4141cd30d0aaa`
- Runner SHA-256: `3853df8e433ec44aec11de280dd8ae9d04ddf00a685300fc948458c7f5c8b989`
- Policy SHA-256: `de9c1a36b567e38e614d2232f1b24e83481236b24ef2022f2a65ba39a750e358`
- Configs manifest SHA-256: `c41fa2e3aaebbc77ac715bd8d525acb218f6a7511651a2737361e4ec35ce6218`
- Benchmarks: final E candidate P1 156.9/152.8/166.1 s (worst check 90.1 s vs 600 s); baseline P1–P5 all pass; P3 190.4 s. See `M5-T20-VERIFIER-BENCHMARK-RESULTS.md`.
- GO R5 draft remains **NOT APPROVED**; no live call/probe/VM/spend.
