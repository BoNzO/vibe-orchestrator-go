# M5 T20 diagnostic R4 freeze (prospective, offline verified and launcher-rehearsed)

Date: 2026-12-27. Status: **PROSPECTIVE PACKAGE — OFFLINE VERIFIED AND REAL
LAUNCHD SUPERVISION REHEARSAL PASS; NOT LIVE AUTHORIZED. No live GO is
registered; a new explicit owner GO is required.**

R2 (`T20_R2_FAILED_MANDATORY_PROMPT_BUDGET`) and R3
(`T20_R3_INTERRUPTED_EXTERNAL_HARNESS_TIMEOUT`) remain preserved, closed and
never resumed/reused. R4 is a new independent campaign identity and package
location. The product candidate is unchanged. The single-use lock is acquired by
the launcher before any live effect; the launchd wrapper removes caller/session
lifetime while the 5-hour campaign deadline is unchanged. No new Podman VM
rehearsal is required: `vm_lifecycle` and `subprocess` module digests match the
R2 rehearsal PASS package.

| Item | Pin |
|---|---|
| Campaign ID | `m5-t20-diagnostic-r4` (new independent identity) |
| Candidate product commit | `d953a792994a3dcd1a816f4cebcf2b3e8061e21d` (unchanged) |
| Packaging head in package manifest | `e3f02a41836381cc80ffb21754ea716551c53784` |
| Package location | `~/AIorchestrator/m5-t20-package-r4` (new; R2/R3 packages preserved) |
| Package manifest SHA-256 | `8301f92e864fe28b6119085d9942351a7b174978713f84d0029300d8545e9d1f` |
| Protocol version | `M5-T20-DIAGNOSTIC` |
| Protocol SHA-256 | `430884fc5b95ef12b6ff622f313ec8ca93d10cc9f17d5e952a6afd250e280dad` |
| Runner SHA-256 | `9ea3f366916e00e5333e1aa57dae12461b6120e13e490fe4d6cb841f8f289e29` |
| Launcher SHA-256 | `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3` |
| Policy SHA-256 | `8b28a0e3f0dacf50895b748a71c4884f17fa598c1d3038a0d3af1a4e55d77140` |
| Configs manifest SHA-256 | `c5dc8da4f7940c7d6ed89c90da4636ae9bb173f9d7d3a3797e194eb737f90698` |
| Configs manifest.sha256 SHA-256 | `80f326dff62463b95adbb4c37214cca9c9aff6a4c0a38dfe42f0cff1a656cb20` |
| Run order SHA-256 | `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81` |
| Recipe manifest SHA-256 | `83c4ba7bca1d034726a66e7b28c2a08c217c394a4bf7e282048363ba44533f1c` |
| Relay SHA-256 / relay_hash | `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Binaries | `vibe` `fe7e6b949c7a3bee28b52d4fa170f8b97eae03e464e13ee1a7c6489648ae1149`; `m5-quota-probe` `85f88e01089397fffd3afd090965f5fd653ded074467c624351cc6e645b9fd85`; guest controller `e161ce29a11b29fe6a03253665ed53d91ead7dcce549b005e767c5a67b958b3d`; relay `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Caps/deadline/quota | 5.00 USD global / 1.00 USD per-run / 5h; max_attempts 2; max_replans 0; quota mandatory TTL 900s / min-free 10%; ADR 0050/0051; replicas automatic off |
| R4 single-attempt lock (future, not created) | `~/AIorchestrator/m5-t20-diagnostic-r4-attempt.lock` |
| R4 owner GO draft | `M5-OWNER-DECISION-T20-R4-GO.md` (NOT APPROVED; no live GO registered) |
| Launcher rehearsal | `M5-T20-R4-REHEARSAL.md` — PASS, 720.196 s, caller killed at 08:42:13Z, duplicate rejected, no residual processes |
| R2 Podman rehearsal applicability | unchanged `vm_lifecycle` `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5` and `subprocess` `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`; no new VM rehearsal needed |

## Module digests

| Module | SHA-256 |
|---|---|
| capacity | `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2` |
| evaluator | `95023c3acaca027c27083ee7fa7f8856ba558d3f30173468af343a7fc8d14194` |
| isolation | `d12154a0bb7df9c363081fffc93a6e7f39038580983b92883fe071e78778c940` |
| launcher | `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3` |
| policy | `8b28a0e3f0dacf50895b748a71c4884f17fa598c1d3038a0d3af1a4e55d77140` |
| preflight | `69010346789099d1909c2515de976ac3b8d6e222a941ae69e92068d63cb4856e` |
| protocol | `430884fc5b95ef12b6ff622f313ec8ca93d10cc9f17d5e952a6afd250e280dad` |
| renderer | `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef` |
| runner | `9ea3f366916e00e5333e1aa57dae12461b6120e13e490fe4d6cb841f8f289e29` |
| vm_lifecycle | `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5` |
| subprocess | `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48` |
