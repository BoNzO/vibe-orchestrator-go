# M5 T20 diagnostico R6 (sintesi)

Stato: **package prospettico verificato offline; non autorizzato live**.
R2–R5 preserved; R5 classified `T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET`.
Candidate `3bb826aabe7fc1d435116fcce1ed0ae340ee3892` fixes repair prompt
description/finding duplication (P1 11299→9579, margin 421), adds structured
budget diagnostics (largest/determining section, duplicates/recoverable bytes,
bytes/runes/tokens), normalizes/bounds repair finding (512 bytes, explicit
digest marker), adds explicit bounded feedback reduction for tight P3–P5
budgets; E verifier and launchd launcher unchanged.

- Campaign ID: `m5-t20-diagnostic-r6`
- Package: `~/AIorchestrator/m5-t20-package-r6`
- Package manifest SHA-256: `76802755f92c2d319a76189da9bd7d9867f02076462848b12d2642cd6bf03ce4`
- Launcher SHA-256: `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3`
- Protocol R6 SHA-256: `f9e685e2fae43b72407aef736a6f127b304c68b7ea2340ec17b9577e7f0fe2a5`
- Runner SHA-256: `d9d4a26ade250f41a07a2611e11b1e62de8c7970c209ce3265fa6b7d2740ca84`
- Policy SHA-256: `2b75444cb7e9bc9814409bc20ee1c610707eb5ab6231dabad8f7ea19a0eb38ae`
- Configs manifest SHA-256: `db517aebf902cc1cc268e615267de5e56c66447f0dc450dc4c1b6fc5d04fb285`
- Heartbeat: baseline flaky confirmed under GOMAXPROCS=2 (baseline & candidate
  identical test fail; GOMAXPROCS=1 and full suite pass; candidate diff only CLI).
- Performance: direct Podman build 32.1 s vs productive-like nested/env/cidfile
  30.4 s; live R5 5–9× amplification not reproduced/attributed; residual risk.
- **Owner decisions required before GO:** (1) deterministic policy for confirmed
  out-of-scope baseline flake (proposal in `M5-T20-R6-REPAIR-REMEDIATION.md`);
  (2) acceptance of unexplained live verifier amplification residual risk.
- GO R6 draft remains **NOT APPROVED**; no live call/probe/VM/spend.
