# M5 T20 diagnostic freeze record (offline preparation)

Date: 2026-12-26. Status: **PREPARED/FROZEN offline; separate owner GO required
before any probe/live execution.** Historical R69 package/evidence is untouched.

| Item | Pin |
|---|---|
| Candidate product commit | `797e331688db8f489ee6993a08aaae6848ecaa92` (`797e331`); packaging-only commits after candidate allowed and verified by preflight |
| Campaign ID | `m5-t20-diagnostic` |
| Protocol version | `M5-T20-DIAGNOSTIC` |
| Protocol file | `docs/en/M5-PROTOCOL-T20-DIAGNOSTIC.md` digest in preflight evidence |
| Run order | `tests/benchmark/m5/run-order-t20-diagnostic-c.csv` SHA-256 `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81` |
| T20 policy | `scripts/m5/t20_policy.py` SHA-256 `7a105dbcbb3cc4014c3e34bd9cedb69f95f9ad123b73aebe187e434727d669ab` |
| Host binary `vibe` | SHA-256 `c4816db819cdb2f53a12af7a2d6a1ec1caf598819b7ef7d3c2488e20f260c908` |
| Guest controller `vibe-phaseb-linux-arm64` | SHA-256 `5329c73a68a7566016aacd879bf467f53518dcd78b90c53b7a50c9e6e9e77595` |
| Relay `vibe-m2-relay` / relay_hash | SHA-256 `37d923e0a180c590545041f964943bd7e3a3f4cf2795633468f01268f993c7e7` |
| Rendered configs manifest | SHA-256 `ea892a535bacb2373cd9abee31ab6e2ef4dbb17792753ff6ebe8edccc537ae05` |
| Rendered configs manifest.sha256 | SHA-256 `28bd54de9378818a4076e1f1864833a90db192aadeda664321b28026a86a66ab` |
| Recipe manifest | SHA-256 `729174de293761a1d7e384629ee568909a191029102e50041263d570b2a7e741` |
| Package manifest SHA-256 | `7cd1ad1ad0574184fe947de82008664d0860e4cf631163a73965a4d17d090c79` |
| Protocol SHA-256 | `43524a3baff99006fa617612cf97581edc124c606239017844a80b25af0cbe8e` |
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
after owner GO and provider quota window reset (see protocol).
