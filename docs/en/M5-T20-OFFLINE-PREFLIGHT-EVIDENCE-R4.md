# M5 T20 R4 offline preflight and synthetic GO evidence

Date: 2026-12-27. Offline/hermetic verification only; no provider call, quota
probe, spend, campaign init, VM creation or arm C execution. No new Podman VM
rehearsal: R2 rehearsal remains applicable (`vm_lifecycle` and `subprocess`
digests unchanged). Real launchd canary rehearsal PASS is recorded in
`M5-T20-R4-REHEARSAL.md`.

## Candidate/package identity

- Campaign ID: `m5-t20-diagnostic-r4`
- Candidate: `d953a792994a3dcd1a816f4cebcf2b3e8061e21d` (unchanged)
- Package: `~/AIorchestrator/m5-t20-package-r4`
- Package manifest SHA-256: `8301f92e864fe28b6119085d9942351a7b174978713f84d0029300d8545e9d1f`
- Protocol SHA-256: `430884fc5b95ef12b6ff622f313ec8ca93d10cc9f17d5e952a6afd250e280dad`
- Runner SHA-256: `9ea3f366916e00e5333e1aa57dae12461b6120e13e490fe4d6cb841f8f289e29`
- Launcher SHA-256: `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3`
- Policy SHA-256: `8b28a0e3f0dacf50895b748a71c4884f17fa598c1d3038a0d3af1a4e55d77140`
- Configs manifest SHA-256: `c5dc8da4f7940c7d6ed89c90da4636ae9bb173f9d7d3a3797e194eb737f90698`
- Recipe manifest SHA-256: `83c4ba7bca1d034726a66e7b28c2a08c217c394a4bf7e282048363ba44533f1c`

## Verification

- Launcher hermetic suite: `TestM5T20LauncherHermeticPath` PASS.
- Real launchd canary rehearsal 720.196 s PASS; caller SIGTERM at 08:42:13Z
  survived; duplicate start rejected; monitor read-only/reopened; no residual
  processes; no restart.
- R3 preserved and registered as `T20_R3_INTERRUPTED_EXTERNAL_HARNESS_TIMEOUT`;
  R2 preserved; product candidate unchanged.
- `GOTOOLCHAIN=go1.27.5 make check`: GATE GREEN, 216 invariants, coverage floor
  79%, no unexecuted production function.
- `t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r4`: **PASS**
  (worktree clean at `de77e6e9135736c657ea43cdcde66b5906fd872a`, candidate/product pin,
  package/protocol/launcher/runner/policy/configs/recipes/inputs/baselines/capacity/isolation
  evidence, no campaign DB; free bytes `66058797056`).
- `run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r4`:
  **PASS** (`offline_checks: PASS`, zero errors).
- Synthetic GO compatibility probe in temporary fixture only (not registered):
  **GO_SCHEMA_VALIDATION_PASS**; mutated candidate binding rejected.
- No live GO registered; `M5-OWNER-DECISION-T20-R4-GO.md` remains NOT APPROVED.
- Final prospective readiness: **READY_FOR_OWNER_GO_T20_R4**.
