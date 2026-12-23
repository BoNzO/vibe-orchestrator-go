# M5 R63 targeted C-only P2-P5 freeze record

Status: prospective targeted freeze prepared 2026-12-23 (UTC), covered by R49
standing owner authorization through GO LIVE. R62 P5 failed product review;
R61 P2-P4 completed on prior candidate; prior roots preserved. Release remains
**NO-GO** until final signed C-only qualification >=135/150 and all release
gates pass.

| Artifact | SHA-256 |
|---|---|
| R63 protocol body | `5f9f1772aa27fe4b5ee5128cce96eb125bb6048238c9f0176c0eaf87465c2eb5` |
| R63 protocol file | `4132ba07fecef0516aa684e149db407296a28e816349f13f8cf004eac6338c50` |
| Code candidate | `b733400a93a545f4fad9b446de6b8a425d7fb8d1` (`b733400`; service invariant prompt rules I195 + inherited I197/I196/I194/I193/I191/I192 etc; gate GREEN 80.0%, 191 invariants) |
| R63 order | `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb` |
| R63 runner | `4da084c2defcc2cadcacbf16ed37d736a39d8e148ddbdac6dae2cbdab95a2fb7` |
| R63 renderer | `e7e773e8bf4dcafe82bc571d9ec2053dbc61c5e6d3e976df52ab885e5dbb4d1e` |
| R63 package test | `53afacba386c368d9cedb3df4b0a7685797adfe0ad325831beccc07581e6ac25` |
| R62 result | `docs/en/M5-R62-P5ONLY-RESULT.md` (existing commit) |
| Capacity plan | `3663a0c742276e36a33e49f8c170964778dd811074ad57987169007eab9ee3e7` |
| Owner decision | `671a11c3908f19c549846647e0c46c54580d15c6697b01f2c9c9ac480cf6a8a0` |
| Configs manifest | `8aa41996786d26781ca4450149ac0bcb8b4d399197ce397e55b761364bbeb5b9` |
| Configs manifest.sha256 | `f2238d09cd079f00dd91756109efd5084dc1d3c236fe4068b9217f5cb7f80ac5` |
| P1 config | `eedb7aa953e92bc87300530172a910b07071d8f8e4241c50e9b47923c5e4e97f` |
| P2 config | `72ed9e06087b46df463223e10dc29c0699fdc3fe8037dc43052698cd27dd2ca6` |
| P3 config | `b86d1ab2649a93a4e2bfb6ae798ca0f0265d37fc7cb888e0d995437107522b74` |
| P4 config | `321ba1d8bd130e5239460d53136f8fda5d0682a46d4347cfad29ba54d9c21d3e` |
| P5 config | `b850362f47de8e414b509c9903d9fd1eced17b5a98e7e7b51a7e54c3f0201906` |
| Host vibe | `29268d7815693ba93f988486d2e6ce6e34a93aec5f5e8e5a497586fa2af0306e` |
| Guest controller | `6b8b43ba57e3ce49642bb66c41173bb200e5c777dfeb74af19437ab1217c3d81` |
| Relay | `fb7601a835c2abd4126f9ff9ca637988022b7dc4c5daf3700d56b1b946e537d0` |
| Clean status | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| Local preflight | `3ef6d12a00bdf7fd37ae413781a6030abc1b50c66a759b353694dba4bee6d23f` |
| Public controls | `255c5a7592bd5f57dae5417f790ad61ddf8a877d15df308e740869427e707b08` |

Evidence root `~/AIorchestrator/m5-freeze-r63-p2p5/20261223T210000Z/`; clone/
build `clean-b733400`, `build-b733400`; configs `measured-configs-r63-p2p5`;
baselines `~/AIorchestrator/m5-baselines-20261220` (I170).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign | `m5-measured-r63-p2p5`; root `~/AIorchestrator/m5-measured-r63-p2p5/20261223T210000Z` |
| Runs | `r63-s01-p2-r1-c`, `r63-s02-p3-r1-c`, `r63-s03-p4-r1-c`, `r63-s04-p5-r1-c` |
| Scope/order | 4 targeted C-only P2/P3/P4/P5; digest `5ab0ad80…d8bcb` |
| Caps/deadline | campaign 4.00 USD (1.00 per-run worst-case reserve ×4), per-run 1.00 USD; 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline 4 hours |
| Capacity | preflight >=80 GiB; floor 48 GiB; retained <=31 GiB; VM 20 GiB/4 GiB; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Probe/evaluator | mandatory fresh probe v3 both models no retry; protected seal unchanged |

Covered by R49 standing owner authorization (`e0df724`). Fresh R63 probe v3
both models and live preflight required before slot 1. Prior roots never
retried/reused. Release NO-GO until positive R63, then final signed 15-slot
C-only qualification >=135/150 on same commit and all release gates pass.
