# M5 T20 diagnostic R4 summary

Status: **prospective offline-verified package, real launchd supervision
rehearsal PASS; not live authorized**. R2 and R3 remain closed/preserved and are
never resumed or reused. R4 introduces only launch/supervision/observability
corrections outside the unchanged product candidate `d953a792994a3dcd1a816f4cebcf2b3e8061e21d`.

- Campaign ID: `m5-t20-diagnostic-r4`
- Package: `~/AIorchestrator/m5-t20-package-r4`
- Package manifest SHA-256: `8301f92e864fe28b6119085d9942351a7b174978713f84d0029300d8545e9d1f`
- Launcher SHA-256: `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3`
- Protocol R4 SHA-256: `430884fc5b95ef12b6ff622f313ec8ca93d10cc9f17d5e952a6afd250e280dad`
- Runner SHA-256: `9ea3f366916e00e5333e1aa57dae12461b6120e13e490fe4d6cb841f8f289e29`
- Policy SHA-256: `8b28a0e3f0dacf50895b748a71c4884f17fa598c1d3038a0d3af1a4e55d77140`
- Configs manifest SHA-256: `c5dc8da4f7940c7d6ed89c90da4636ae9bb173f9d7d3a3797e194eb737f90698`
- New R4 root/DB/journal/VM names (`vibe-m5t20-r4-sXX`) and future lock.
- Live launch MUST use `scripts/m5/t20_launcher.py start` (launchd; short
  caller-independent start, atomic single-use lock, caffeinate, persistent
  unbuffered log, atomic status/exit, read-only monitor, no KeepAlive/restart,
  no login/reboot plist persistence).
- Required pre-existing R2 Podman rehearsal remains applicable: `vm_lifecycle`
  and `subprocess` digests unchanged; no new VM rehearsal performed.
- GO R4 draft remains **NOT APPROVED**; no live call/probe/VM/spend occurred.
