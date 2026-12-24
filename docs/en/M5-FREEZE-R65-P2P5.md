# M5 R65 targeted C-only P2-P5 freeze record

Status: prospective targeted freeze prepared 2026-12-24 (UTC), covered by R49
standing owner authorization through GO LIVE. R64 completed P2/P3/P4 but P5
failed product review for unsynchronized service capacity checks; prior roots
preserved. Release remains **NO-GO** until final signed C-only qualification
>=135/150 and all release gates pass.

| Artifact | SHA-256 |
|---|---|
| R65 protocol body | `9bc318da225577692283992426d3d4f5c3459755b70f71986f96a8a43bc75d18` |
| R65 protocol file | `4c9a1a3922b27aa07aafefefc3b430b9d7e2bf4c5cc3c717a3c959685cdde62a` |
| Code candidate | `532e6473dfe7e7d9f427b2dba66701ef735ed8ff` (`532e647`; I195 extended service read-check-write serialization + concurrent mock-only test prompt rules; inherited I198/I195/I197/I196/I194/I193/I191/I192 etc; gate GREEN 80.0%, 192 invariants) |
| R65 order | `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb` |
| R65 runner | `6daca10b78bf149e4bda3c240d96fef10bbde57e02c7f9e2d3301c1a8b07b96d` |
| R65 renderer | `6d025158ca145f6b6d6e0018fd452710553bd1182b58bb7cf96ff106c8484f37` |
| R65 package test | `1e4ec65bd02ec98d3b701b2c7a2ac8502b55264b701e2df61f4952fba738a3f9` |
| R64 result | `docs/en/M5-R64-P2P5-RESULT.md` (commit `3054273`) |
| Capacity plan | `cf6c67625b3da167067fe9071aa8da2d118c9f673eb8e4c43082ae56db6ddfa0` |
| Owner decision | `4176cf49ceaa9b6f92e3d799d61c84d17ad1836678edd54f75b989365f9be430` |
| Configs manifest | `52eb22d4f0157b86af229b2081e717c5e11d0470973d2600a89eb8ac2a52b036` |
| Configs manifest.sha256 | `c06fe1b07005fe0420fe21a95af4bf23cc7be35f4f5bdda525c62eecc31ca0a4` |
| P1 config | `04c63dc9bbb73ea58a6b582e25b7baa9776b24e051fa22c21bd9209c57f46a4a` |
| P2 config | `8fc8988c905db55f12eebe56bfdc1c92da84ceb5e021f43c2d4e8baf8a147e4f` |
| P3 config | `8e9d8302f22e21113c6732001ae17bc5f7959052e6b8f08f9088b2cbb4407b6a` |
| P4 config | `4e4d389a48e0cfd948b14cbd7885d4e7bace54e4171e8baa02e6a1a02c8b7d1d` |
| P5 config | `1cf66a2ea566e4a7dd74a4ba636bd36cc477ef41b7874b3ab15e5dd38ca3c7a9` |
| Host vibe | `da15cb7d0e12ae8d07e4eb2b5ce0da5c25abaffcfdf059ad681096bc536cb6d4` |
| Guest controller | `1acd6fdf29cce53b14603f1741ea778f37a18b4ba09a3f99188760313ff2d007` |
| Relay | `987734fb36916ab1fd0a9205607b712f4b6d476f17bb6cc1f2415d7dafe786fa` |
| Clean status | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| Local preflight | `67f45e1948ba22cba8851df24e97ca93ac42836aaa7a78cc3e2667e642bf0834` |
| Public controls | `f2010d6a94804ed43bf2be3e7c6b48db831cf2d961921037e6540c842120bc0e` |

Evidence root `~/AIorchestrator/m5-freeze-r65-p2p5/20261224T001500Z/`; clone/
build `clean-532e647`, `build-532e647`; configs `measured-configs-r65-p2p5`;
baselines `~/AIorchestrator/m5-baselines-20261220` (I170).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign | `m5-measured-r65-p2p5`; root `~/AIorchestrator/m5-measured-r65-p2p5/20261224T001500Z` |
| Runs | `r65-s01-p2-r1-c`, `r65-s02-p3-r1-c`, `r65-s03-p4-r1-c`, `r65-s04-p5-r1-c` |
| Scope/order | 4 targeted C-only P2/P3/P4/P5; digest `5ab0ad80…d8bcb` |
| Caps/deadline | campaign 4.00 USD (1.00 per-run worst-case reserve ×4), per-run 1.00 USD; 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline 4 hours |
| Capacity | preflight ≥80 GiB; floor 48 GiB; retained ≤31 GiB; VM 20 GiB/4 GiB; verifier 3072m + 256m `/tmp` + 768m cache; SQLite ≥10 GiB |
| Probe/evaluator | mandatory fresh probe v3 both models no retry; protected seal unchanged |

Covered by R49 standing owner authorization (`e0df724`). Fresh R65 probe v3
both models and live preflight required before slot 1. R64 and prior roots
never retried/reused. Release NO-GO until positive R65, then final signed
15-slot C-only qualification ≥135/150 on same commit and all release gates
pass.
