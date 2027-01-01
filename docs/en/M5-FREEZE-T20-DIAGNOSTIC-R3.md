# M5 T20 diagnostic R3 freeze (prospective, offline verified; no live GO)

Date: 2026-12-27. Status: **PROSPECTIVE PACKAGE — OFFLINE VERIFIED; NOT LIVE
AUTHORIZED. No live GO is registered; a new explicit owner GO is required.**

R2 failed deterministically before developer launch
(`T20_R2_FAILED_MANDATORY_PROMPT_BUDGET`); its root/DB/journal/log/evidence,
package, lock and GO draft remain preserved unchanged and are never resumed or
reused. R3 is a new independent campaign identity and new package location.
No new Podman rehearsal is required because the VM lifecycle infrastructure is
unchanged; R2 real rehearsal PASS remains the recorded infrastructure evidence.

| Item | Pin |
|---|---|
| Campaign ID | `m5-t20-diagnostic-r3` (new independent identity) |
| Candidate product commit | `d953a792994a3dcd1a816f4cebcf2b3e8061e21d` |
| Packaging head in package manifest | `d953a792994a3dcd1a816f4cebcf2b3e8061e21d` |
| Package location | `~/AIorchestrator/m5-t20-package-r3` (new; R2 package preserved) |
| Package manifest SHA-256 | `60f16dc4d0b016014ba163fad27c07ce90bb42975f144daae85899d23c2322cb` |
| Protocol version | `M5-T20-DIAGNOSTIC` |
| Protocol SHA-256 | `430a7c152960d47fe89449a54d7425a67c572075fe5754a63aa26ec715e9cda1` |
| Runner SHA-256 | `711ea08e80458de6e1ced0e64598c232b891b7fd1854f2a6da496f972d677800` |
| Policy SHA-256 | `c52424b1553a134c72bc702ce131622a48c175cddd62b3412096a981b6ccf860` |
| Configs manifest SHA-256 | `07dd356ab4878ffed1906e8990078377302f1582951a3b087824b61b8d10af39` |
| Configs manifest.sha256 SHA-256 | `e227f2d9b4e52c17818be53855d50fdf7923d428595ddebaba1892ddc6f1c4a0` |
| Run order SHA-256 | `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81` |
| Recipe manifest SHA-256 | `83c4ba7bca1d034726a66e7b28c2a08c217c394a4bf7e282048363ba44533f1c` |
| Relay SHA-256 / relay_hash | `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Binaries | `vibe` `fe7e6b949c7a3bee28b52d4fa170f8b97eae03e464e13ee1a7c6489648ae1149`; `m5-quota-probe` `85f88e01089397fffd3afd090965f5fd653ded074467c624351cc6e645b9fd85`; guest controller `e161ce29a11b29fe6a03253665ed53d91ead7dcce549b005e767c5a67b958b3d`; relay `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Caps/deadline/quota | 5.00 USD global / 1.00 USD per-run / 5h; max_attempts 2; quota mandatory TTL 900s / min-free 10%; ADR 0050/0051; replicas automatic off |
| R3 single-attempt lock (future, not created) | `~/AIorchestrator/m5-t20-diagnostic-r3-attempt.lock` |
| R3 owner GO draft | `M5-OWNER-DECISION-T20-R3-GO.md` (DRAFT — NOT APPROVED; no live GO registered) |

## Module digests

| Module | SHA-256 |
|---|---|
| capacity | `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2` |
| evaluator | `8682bc6d2608af57a653517d4a52c0fbc993584819a391d57427c85fb626cf8c` |
| isolation | `092ee9624071c24f8ea3c12eb1771d37ca2b82f8c4f65b1a372140a4058efd2e` |
| policy | `c52424b1553a134c72bc702ce131622a48c175cddd62b3412096a981b6ccf860` |
| preflight | `62842f97afb6a871b1e0187bcfe515ae5b9902e4da6f646d3e3e114fd96b48a3` |
| protocol | `430a7c152960d47fe89449a54d7425a67c572075fe5754a63aa26ec715e9cda1` |
| renderer | `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef` |
| runner | `711ea08e80458de6e1ced0e64598c232b891b7fd1854f2a6da496f972d677800` |
| vm_lifecycle | `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5` |
| subprocess | `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48` |
