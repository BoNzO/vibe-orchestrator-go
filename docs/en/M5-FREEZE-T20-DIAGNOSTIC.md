# M5 T20 diagnostic freeze record (offline preparation)

Date: 2026-12-26. Status: **PREPARED/FROZEN offline; separate owner GO required
before any probe/live execution.** Historical R69 package/evidence is untouched.

| Item | Pin |
|---|---|
| Candidate product commit | `93ceb4b0007e9bf4149cb98e129a3ff62c05272c` (full 40-hex candidate read from package manifest); final executable packaging commit `bf535f12e5c414b81bf96845a93cdcd3c5a20a42` (`bf535f1`); prior packaging commit `6bfc963e3ec7b6c94fc34e88faa76152a0e9b31c` (`6bfc963`); packaging-only commits after candidate allowed and verified |
| Campaign ID | `m5-t20-diagnostic` |
| Protocol version | `M5-T20-DIAGNOSTIC` |
| Protocol file | `docs/en/M5-PROTOCOL-T20-DIAGNOSTIC.md` digest in preflight evidence |
| Run order | `tests/benchmark/m5/run-order-t20-diagnostic-c.csv` SHA-256 `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81` |
| T20 policy | `scripts/m5/t20_policy.py` SHA-256 `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016` |
| Host binary `vibe` | SHA-256 `f53126979303859738a73a32cd22cfd0442297b0c07746bcee1c526969f546f5` |
| Guest controller `vibe-phaseb-linux-arm64` | SHA-256 `5329c73a68a7566016aacd879bf467f53518dcd78b90c53b7a50c9e6e9e77595` |
| Relay `vibe-m2-relay` / relay_hash | SHA-256 `37d923e0a180c590545041f964943bd7e3a3f4cf2795633468f01268f993c7e7` |
| Quota probe helper binary `m5-quota-probe` | SHA-256 `1d6f246dbabc82d68a8a3cea1a36dc8f34c35566e63658ac008a079b2629b7f4` |
| Rendered configs manifest | SHA-256 `ea892a535bacb2373cd9abee31ab6e2ef4dbb17792753ff6ebe8edccc537ae05` |
| Rendered configs manifest.sha256 | SHA-256 `28bd54de9378818a4076e1f1864833a90db192aadeda664321b28026a86a66ab` |
| Recipe manifest | SHA-256 `729174de293761a1d7e384629ee568909a191029102e50041263d570b2a7e741` |
| Package manifest SHA-256 | `9f8583388afb7bb59e45f576b8e7ebb62db28b1b8c999dc05dc21dbc51ec5e71` |
| Protocol SHA-256 | `b45055de49e6fa186fb4ff59556f9ae7ceb2ed9f2be8d050af64fc85123c24c0` |
| Persistent opencode | SHA-256 `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` (historical persistent input, verified) |
| Helper | SHA-256 `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Images golang / opencode | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` / `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Protected evaluator seal manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` |
| Baselines | persistent P1–P5 root `~/AIorchestrator/m5-baselines-20261220`, existing pinned commit/tree/digests validated |
| Caps/deadline | 5.00 USD global / 1.00 USD per-run / 5 hours |
| Quota policy | mandatory, TTL 900s, min-free 10% | 
| Replica policy | ADR 0050 max 1/slot, 2/campaign, automatic off, global budget shared |
| Package location | `~/AIorchestrator/m5-t20-package` (new persistent dir; no live DB/root), sanitized copy `tests/benchmark/m5/t20-package.json` |

Package files are prepared offline; live preflight and probe will be rerun only
after owner GO and provider quota window reset (see protocol). The package
manifest contains only the normalized full candidate commit
`93ceb4b0007e9bf4149cb98e129a3ff62c05272c`; a synthetic GO generated in a
temporary fixture against the definitive package passed `load_owner_go`
(`GO_SCHEMA_VALIDATION_PASS`) and 21 single-field binding mutations were
rejected. The synthetic document was not recorded as an owner GO and is not in
the repository.


## Executable module digests (frozen)

| Module | SHA-256 |
|---|---|
| capacity | `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2` |
| evaluator | `79803699e13d5ab16c19d8192456120e642b202c515ba492876cae0ff8f6410c` |
| isolation | `f547606a462a5c5861acc1de9fde5533748eb2d5c07c4477ee6fc363f0c00751` |
| policy | `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016` |
| preflight | `47b459eeedfa5f32e0e435a36d67aca2855e4d89f39596a67ddbc5a4c8557df9` |
| protocol | `b45055de49e6fa186fb4ff59556f9ae7ceb2ed9f2be8d050af64fc85123c24c0` |
| renderer | `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef` |
| runner | `0349094f12e3ed3712c327c2db41807b704d46cbce1641f8b72409327f40547b` |
