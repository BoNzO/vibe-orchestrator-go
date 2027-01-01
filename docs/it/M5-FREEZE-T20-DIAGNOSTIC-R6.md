# Freeze M5 T20 diagnostico R6 (prospettico, verificato offline; nessun GO live)

Date: 2026-12-27. Status: **PROSPECTIVE PACKAGE — OFFLINE VERIFIED; NOT LIVE
AUTHORIZED. No live GO is registered; explicit owner decisions remain.**

R2–R5 remain preserved, closed and never resumed/reused. R5 is recorded as
`T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET`. R6 candidate
`3bb826aabe7fc1d435116fcce1ed0ae340ee3892` fixes deterministic repair prompt
description/finding duplication (11299→9579 bytes P1), structured prompt budget
diagnostics, bounded/traceable repair finding normalization, explicit bounded
feedback reduction, and retains E verifier and launchd launcher. Acceptance
policy for confirmed out-of-scope baseline flake and residual live verifier
amplification are **separate owner decisions** documented in
`M5-T20-R6-REPAIR-REMEDIATION.md`; no policy change or timeout/deadline increase
is silently included.

| Item | Pin |
|---|---|
| Campaign ID | `m5-t20-diagnostic-r6` (new independent identity) |
| Candidate product commit | `3bb826aabe7fc1d435116fcce1ed0ae340ee3892` |
| Packaging head in package manifest | `3bb826aabe7fc1d435116fcce1ed0ae340ee3892` |
| Package location | `~/AIorchestrator/m5-t20-package-r6` (new; R2–R5 packages preserved) |
| Package manifest SHA-256 | `76802755f92c2d319a76189da9bd7d9867f02076462848b12d2642cd6bf03ce4` |
| Protocol version | `M5-T20-DIAGNOSTIC` |
| Protocol SHA-256 | `f9e685e2fae43b72407aef736a6f127b304c68b7ea2340ec17b9577e7f0fe2a5` |
| Runner SHA-256 | `d9d4a26ade250f41a07a2611e11b1e62de8c7970c209ce3265fa6b7d2740ca84` |
| Launcher SHA-256 | `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3` (unchanged R4 launchd rehearsal) |
| Policy SHA-256 | `2b75444cb7e9bc9814409bc20ee1c610707eb5ab6231dabad8f7ea19a0eb38ae` |
| Configs manifest SHA-256 | `db517aebf902cc1cc268e615267de5e56c66447f0dc450dc4c1b6fc5d04fb285` |
| Configs manifest.sha256 SHA-256 | `775d19412457f120799727d9006de753a90636f4c2107ec346ae4b028def9c4d` |
| Run order SHA-256 | `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81` |
| Recipe manifest SHA-256 | `83c4ba7bca1d034726a66e7b28c2a08c217c394a4bf7e282048363ba44533f1c` |
| Relay SHA-256 / relay_hash | `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Binaries | `vibe` `4363d1679f66715c409717d418503bba6f803cff63942d1ccc466d3de4a5cde5`; `m5-quota-probe` `85f88e01089397fffd3afd090965f5fd653ded074467c624351cc6e645b9fd85`; guest controller `63d5c6f0a63cddb9fccd80c0fac27b6a2c44886434604579cdf6319e4c19ea65`; relay `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Caps/deadline/quota | 5.00 USD global / 1.00 USD per-run / 5h; max_attempts 2; max_replans 0; quota mandatory TTL 900s / min-free 10%; ADR 0050/0051; replicas automatic off |
| R6 single-attempt lock (future, not created) | `~/AIorchestrator/m5-t20-diagnostic-r6-attempt.lock` |
| R6 owner GO draft | `M5-OWNER-DECISION-T20-R6-GO.md` (NOT APPROVED; no live GO registered) |

## Module digests

| Module | SHA-256 |
|---|---|
| capacity | `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2` |
| evaluator | `57021b98082700624014ec5dc56ce3b68a6b5df70b6ec388efbd23fcbdda0bd7` |
| isolation | `a74276166e5961d0acbfec26c3bcb5aaeddeb2da4b1c8f86cb1a3874faecc179` |
| launcher | `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3` |
| policy | `2b75444cb7e9bc9814409bc20ee1c610707eb5ab6231dabad8f7ea19a0eb38ae` |
| preflight | `317ea41af9f934ed941a0513757fcab45cf711ed1d01f9c7543db66c13d97499` |
| protocol | `f9e685e2fae43b72407aef736a6f127b304c68b7ea2340ec17b9577e7f0fe2a5` |
| renderer | `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef` |
| runner | `d9d4a26ade250f41a07a2611e11b1e62de8c7970c209ce3265fa6b7d2740ca84` |
| vm_lifecycle | `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5` |
| subprocess | `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48` |
