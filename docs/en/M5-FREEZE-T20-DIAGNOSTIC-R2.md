# M5 T20 diagnostic R2 freeze (prospective, rehearsal pending)

Date: 2026-12-27. Status: **PROSPECTIVE PACKAGE — OFFLINE VERIFIED, REAL PODMAN REHEARSAL
PASS; NOT LIVE AUTHORIZED. No live GO is registered; a new explicit owner GO
is required.**

Previous freeze `M5-FREEZE-T20-DIAGNOSTIC-QUOTA-CLIENT-FIX.md`, previous
campaign root/DB and `T20 PRE_EXECUTION_VM_PREPARATION_FAILED` evidence are
preserved unchanged. The previous campaign initialized its DB, so this is a new
independent campaign identity and new package location.

| Item | Pin |
|---|---|
| Campaign ID | `m5-t20-diagnostic-r2` (new independent identity) |
| Candidate product commit | `eca7fbbec72b638974c0f60c4083697702679e21` (unchanged; runner/scripts/tests/docs only) |
| Packaging head in package manifest | `9d78792db358629dbd9b9ac461ae96a3f6158c79` |
| Package location | `~/AIorchestrator/m5-t20-package-r2` (new; previous package preserved) |
| Package manifest SHA-256 | `f322d56a61ef693f197668cf6819d1202f0d8db2b3f7d14b98af899138b753e6` |
| Protocol version | `M5-T20-DIAGNOSTIC` |
| Protocol SHA-256 | `015661e37792cb34425793a4011407aebb72e7127654bbeb33f29975dbe0514d` |
| Runner SHA-256 | `b19142f59a0274ad13d6607ed2fb520aaefe32a0c03517ebca5b0db69c4a7f45` |
| VM lifecycle module SHA-256 | `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5` |
| Policy SHA-256 | `04fc42239151bd5654c6f5a19d57c4aca0811ab6438327ce112570a32c8470ad` (campaign-id change only; caps/quotas unchanged) |
| Configs manifest SHA-256 | `dbd20546fcddf0eff51f7ef471af1e811ccffd59544c644a9bc6d14cfa7070f9` |
| Configs manifest.sha256 SHA-256 | `044e5a38ace821a1fd19653a0d616f8a3f4ae28a8efe3c169e258b743d9e3130` |
| Run order SHA-256 | `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81` |
| Recipe manifest SHA-256 | `729174de293761a1d7e384629ee568909a191029102e50041263d570b2a7e741` |
| Relay SHA-256 / relay_hash | `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Binaries | `vibe` `87020a48d61184f7489c7021e20a0ac65855a5f5b044785fb67daab96af81ab1`; `m5-quota-probe` `85f88e01089397fffd3afd090965f5fd653ded074467c624351cc6e645b9fd85`; guest controller `e319bcbb6997843f624075f7904f1b1ac006f458d74f3d0f529fda94c0f12c39`; relay `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Caps/deadline/quota | 5.00 USD global / 1.00 USD per-run / 5h; max_attempts 2; quota mandatory TTL 900s / min-free 10%; ADR 0050/0051; replicas automatic off |
| R2 single-attempt lock (future, not created) | `~/AIorchestrator/m5-t20-diagnostic-r2-attempt.lock` |
| R2 owner GO draft | `M5-OWNER-DECISION-T20-R2-GO.md` (DRAFT — NOT APPROVED; no live GO registered) |

## Module digests

| Module | SHA-256 |
|---|---|
| capacity | `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2` |
| evaluator | `be3a5edd4c526758e47efe1d090d6d4a40e335b61ccea907c663695b6875dd56` |
| isolation | `cc1ba5faf5837f06634efc3c6c3bd39168f4d6f8ff2f6268df054175971e84ca` |
| policy | `04fc42239151bd5654c6f5a19d57c4aca0811ab6438327ce112570a32c8470ad` |
| preflight | `47b459eeedfa5f32e0e435a36d67aca2855e4d89f39596a67ddbc5a4c8557df9` |
| protocol | `015661e37792cb34425793a4011407aebb72e7127654bbeb33f29975dbe0514d` |
| renderer | `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef` |
| runner | `b19142f59a0274ad13d6607ed2fb520aaefe32a0c03517ebca5b0db69c4a7f45` |
| vm_lifecycle | `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5` |
| subprocess | `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48` |
