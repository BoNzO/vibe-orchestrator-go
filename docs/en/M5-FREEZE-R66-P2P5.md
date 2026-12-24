# M5 R66 targeted C-only P2-P5 freeze record

Status: prospective targeted freeze prepared 2026-12-24 (UTC), covered by R49
standing owner authorization through GO LIVE. R64 completed P2/P3/P4 but P5 failed product review for unsynchronized service
capacity checks; R65 was interrupted before slot authority and preserved; prior
roots preserved. Release remains **NO-GO** until final signed C-only qualification
>=135/150 and all release gates pass.

| Artifact | SHA-256 |
|---|---|
| R66 protocol body | `77a5295b97530cb33859a66fdc0ae0941eedc3e73576612b6ddadf9a38aba821` |
| R66 protocol file | `8066bcb93de23a60b5367e20f5c2cff18c7e804fdee01c8dfc09a05fc69120d0` |
| Code candidate | `532e6473dfe7e7d9f427b2dba66701ef735ed8ff` (`532e647`; I195 extended service read-check-write serialization + concurrent mock-only test prompt rules; inherited I198/I195/I197/I196/I194/I193/I191/I192 etc; gate GREEN 80.0%, 192 invariants) |
| R66 order | `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb` |
| R66 runner | `c644d77ad85303e9ab7e4cbb725c1bbff12ac822d831ca0f61f673535eda3d87` |
| R66 renderer | `b3144493cde6fecbd91868d4b327f25b8121efc0fb5b1e2eb73acf7aba25b53f` |
| R66 package test | `24ddd68b78a4238bc43e0620495970962d11825d245c449dbf60dc26a374569a` |
| R64 result | `docs/en/M5-R64-P2P5-RESULT.md` (commit `3054273`) |
| Capacity plan | `96dd893feaf81fd9b2f18ba3a3b4d59282b2135c0e0644ebb6433f6a517c324a` |
| Owner decision | `59b2ff01025da3637a29507d69ef296ef811e1a74ef11a7b67645f5d824a7eb7` |
| Configs manifest | `d85204216e32e121c9854e68d185d0d842f66fae44b31a365da7771032c4dc02` |
| Configs manifest.sha256 | `8fb36f28f9c3f3c49030036cb33a45631c32775116fac9e543be5fc3a14108d1` |
| P1 config | `dbbd0d079301978d50802fa19455d0700d193f6efc231843564648c9a0d58acc` |
| P2 config | `0da6acd5bb2351b416fec8f99d46163550b6240199fef8ba61609a74e348b4b9` |
| P3 config | `1dd228bbe96a6dda91b55dd88152dbcb9285fbf0d955cd77206b42c841dc9f37` |
| P4 config | `9714bf4659709affb1110135497007cce9bec40a761fb83a8530df8dccc07502` |
| P5 config | `67d699fdc56731cc6722c0bbfed0620a8c4ebecf7635e60765770ae208f58d24` |
| Host vibe | `da15cb7d0e12ae8d07e4eb2b5ce0da5c25abaffcfdf059ad681096bc536cb6d4` |
| Guest controller | `1acd6fdf29cce53b14603f1741ea778f37a18b4ba09a3f99188760313ff2d007` |
| Relay | `987734fb36916ab1fd0a9205607b712f4b6d476f17bb6cc1f2415d7dafe786fa` |
| Clean status | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| Local preflight | `eebee1b0457c140f89ba688ae117ccc33aeced51ef36749defcb8fd74bb30214` |
| Public controls | `18a766d4e8a57c7e3da94d85646dc79c0e093e3bd58994dba36319ee69fa737d` |

Evidence root `~/AIorchestrator/m5-freeze-r66-p2p5/20261224T082000Z/`; clone/
build `clean-532e647`, `build-532e647`; configs `measured-configs-r66-p2p5`;
baselines `~/AIorchestrator/m5-baselines-20261220` (I170).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign | `m5-measured-r66-p2p5`; root `~/AIorchestrator/m5-measured-r66-p2p5/20261224T082000Z` |
| Runs | `r66-s01-p2-r1-c`, `r66-s02-p3-r1-c`, `r66-s03-p4-r1-c`, `r66-s04-p5-r1-c` |
| Scope/order | 4 targeted C-only P2/P3/P4/P5; digest `5ab0ad80…d8bcb` |
| Caps/deadline | campaign 4.00 USD (1.00 per-run worst-case reserve ×4), per-run 1.00 USD; 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline 4 hours |
| Capacity | preflight ≥80 GiB; floor 48 GiB; retained ≤31 GiB; VM 20 GiB/4 GiB; verifier 3072m + 256m `/tmp` + 768m cache; SQLite ≥10 GiB |
| Probe/evaluator | mandatory fresh probe v3 both models no retry; protected seal unchanged |

Covered by R49 standing owner authorization (`e0df724`). Fresh R66 probe v3
both models and live preflight required before slot 1. R64 and prior roots
never retried/reused. Release NO-GO until positive R66, then final signed
15-slot C-only qualification ≥135/150 on same commit and all release gates
pass.
