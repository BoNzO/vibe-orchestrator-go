# Freeze M5 T20 diagnostico R5 (prospettico, verificato offline; nessun GO live)

Data: 2026-12-27. Stato: **PACKAGE PROSPETTICO — VERIFICATO OFFLINE; NON
AUTORIZZATO LIVE. Nessun GO live registrato; serve nuovo GO owner esplicito.**

R2, R3 and R4 remain preserved, closed and never resumed/reused. R4 is recorded
as `T20_R4_FAILED_VERIFICATION_RUNTIME_TIMEOUT`; the verifier performance
remediation is the only product change in R5 (candidate
`02b8edb382300a6b337239d52fd0621ff5e9f8b5`): bounded 2-CPU verifier parallelism,
private `/go-cache` tmpfs 1536m, persistent sanitized per-check telemetry.
The R4 launchd launcher (`scripts/m5/t20_launcher.py`) is unchanged and its
720.196 s real launchd rehearsal remains applicable; R2 Podman rehearsal remains
applicable through unchanged `vm_lifecycle`/`subprocess` digests. No live
campaign, provider call or VM rehearsal is registered here.

| Item | Pin |
|---|---|
| Campaign ID | `m5-t20-diagnostic-r5` (new independent identity) |
| Candidate product commit | `02b8edb382300a6b337239d52fd0621ff5e9f8b5` |
| Packaging head in package manifest | `02b8edb382300a6b337239d52fd0621ff5e9f8b5` |
| Package location | `~/AIorchestrator/m5-t20-package-r5` (new; R2–R4 packages preserved) |
| Package manifest SHA-256 | `a236f91a38b824b4df9730d2686291f0355f8fabab81fe044e8dded0d028f946` |
| Protocol version | `M5-T20-DIAGNOSTIC` |
| Protocol SHA-256 | `f63c6f938ae71812c5f127889d1410124e4148ad4b9d992319f4141cd30d0aaa` |
| Runner SHA-256 | `3853df8e433ec44aec11de280dd8ae9d04ddf00a685300fc948458c7f5c8b989` |
| Launcher SHA-256 | `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3` (unchanged R4 rehearsal) |
| Policy SHA-256 | `de9c1a36b567e38e614d2232f1b24e83481236b24ef2022f2a65ba39a750e358` |
| Configs manifest SHA-256 | `c41fa2e3aaebbc77ac715bd8d525acb218f6a7511651a2737361e4ec35ce6218` |
| Configs manifest.sha256 SHA-256 | `e2be21c0c2ac94c3af79127ed8c69e47e45f9a8bb6c5b30ceb655f5092454f8c` |
| Run order SHA-256 | `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81` |
| Recipe manifest SHA-256 | `83c4ba7bca1d034726a66e7b28c2a08c217c394a4bf7e282048363ba44533f1c` |
| Relay SHA-256 / relay_hash | `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Binaries | `vibe` `fc754e5784addc48ad0e57fa8447d98ebe1ef8f3ed1ed922e5b0171fd5e3855a`; `m5-quota-probe` `85f88e01089397fffd3afd090965f5fd653ded074467c624351cc6e645b9fd85`; guest controller `eda54de68f217c2b4328749bf8d807eaab76d8744586973db0dcd4c54f829e26`; relay `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` |
| Caps/deadline/quota | 5.00 USD global / 1.00 USD per-run / 5h; max_attempts 2; max_replans 0; quota mandatory TTL 900s / min-free 10%; ADR 0050/0051; replicas automatic off |
| Verifier benchmark | `M5-T20-VERIFIER-BENCHMARK-RESULTS.md`; final E candidate P1 156.9/152.8/166.1 s (max check 90.1 s), baseline P1–P5 all pass, P3 190.4 s |
| R5 single-attempt lock (future, not created) | `~/AIorchestrator/m5-t20-diagnostic-r5-attempt.lock` |
| R5 owner GO draft | `M5-OWNER-DECISION-T20-R5-GO.md` (NOT APPROVED; no live GO registered) |

## Module digests

| Module | SHA-256 |
|---|---|
| capacity | `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2` |
| evaluator | `8de220e0c89bc0bac7355251907f3506852b892656251a3339c74934577bb01b` |
| isolation | `26feb21e0bf45dfc7ae7664c084230c71fdbbaabc17249fe00d4ad75da64b37f` |
| launcher | `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3` |
| policy | `de9c1a36b567e38e614d2232f1b24e83481236b24ef2022f2a65ba39a750e358` |
| preflight | `014dadf3ba5f0d69829395a4c35a20db0cb39204ab620d52c2af6b3c37a33ca2` |
| protocol | `f63c6f938ae71812c5f127889d1410124e4148ad4b9d992319f4141cd30d0aaa` |
| renderer | `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef` |
| runner | `3853df8e433ec44aec11de280dd8ae9d04ddf00a685300fc948458c7f5c8b989` |
| vm_lifecycle | `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5` |
| subprocess | `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48` |
