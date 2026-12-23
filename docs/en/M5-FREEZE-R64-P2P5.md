# M5 R64 targeted C-only P2-P5 freeze record

Status: prospective targeted freeze prepared 2026-12-23 (UTC), covered by R49
standing owner authorization through GO LIVE. R63 failed P2 public-check
visibility and P4 unknown stream timeout; prior roots preserved. Release
remains **NO-GO** until final signed C-only qualification >=135/150 and all
release gates pass.

| Artifact | SHA-256 |
|---|---|
| R64 protocol body | `72096942f731f41c51a7232d33707b926c39882f0170f0d9aceed50cf59f844d` |
| R64 protocol file | `a783dde8da56bf82b4e2ac3848b7d73ea60d1bd621840e2972314fb157d7cc05` |
| Code candidate | `f3c3794d104a7c483ac7c211cdd0f7b71427cb2c` (`f3c3794`; I198 visible public check retained in offline developer prompt; inherited I195/I197/I196/I194/I193/I191/I192 etc; gate GREEN 80.0%, 192 invariants) |
| R64 order | `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb` |
| R64 runner | `dee2158314bf14b730d6fac6aa1602306d626dd2ec3fd835e30f098385e879aa` |
| R64 renderer | `fcfb76c2cea2e2de72016f2cd2167292069fc4a2f44384b21666ee56a834e8d5` |
| R64 package test | `bdb1b2458730d032bc5f0d6731423f799ba0735b5e05c65a5822005265da5a29` |
| R63 result | `docs/en/M5-R63-P2P5-RESULT.md` (commit `a48d8db`) |
| Capacity plan | `a50d5ac376d3c4a4ebb32bc6e54c552ff252280ecf994d509a511ccf43b85859` |
| Owner decision | `838c71274c4f3e0d3b06a77513d14fe1fc2eaef9cc76b3ec39263c98e90d5c53` |
| Configs manifest | `59c6a1f6c99f72873f24af33661e7e9325282e695b91d053cb92ea964001e60c` |
| Configs manifest.sha256 | `0aa180b1906acebb27c317dbed3fdf60b07e1ef9a422a9125c4fbcee813e91bd` |
| P1 config | `08eb79f2edc9021d069493f706da5bd8f0446e47f5037dad452d7d1af16e3868` |
| P2 config | `b6bb65154c9081f265a56d5002f4356d0cf3698ad52813016cdf3a2bef7dfbd2` |
| P3 config | `e646a7e22137fb2909f78733cf8b8099ebfaa13cbd2c6f3c3058a0315a2e68c5` |
| P4 config | `3ec8791903e60b69b3bdaa6e7e088f441fdb0d05c772dc20e0989eda34787775` |
| P5 config | `dff82b08f9e90c6ea1aba80c003d8a7659f7e2b664b25c0fe422d15f9dc9ae2f` |
| Host vibe | `25b45d55fb59220bdb8e898ea504d6a7eedf5e9cd723acb04d384f2160dfd0e7` |
| Guest controller | `0449f4c5dc81198438dbe0bacc405c9a7b969747e1528efa31fb1dd7688b668f` |
| Relay | `6d786ad8d9dac8f3509a01b99e080b2396e532412ad4721979e72139548ce717` |
| Clean status | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| Local preflight | `4d39cf88758aeeca80c2697fac9df5736b3418dd6d135c51159e934c127e08e0` |
| Public controls | `762ce75954df543bd0773946d1564066084a24faf25af0a83dbd3bff6aaf55ce` |

Evidence root `~/AIorchestrator/m5-freeze-r64-p2p5/20261223T220000Z/`; clone/
build `clean-f3c3794`, `build-f3c3794`; configs `measured-configs-r64-p2p5`;
baselines `~/AIorchestrator/m5-baselines-20261220` (I170).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign | `m5-measured-r64-p2p5`; root `~/AIorchestrator/m5-measured-r64-p2p5/20261223T220000Z` |
| Runs | `r64-s01-p2-r1-c`, `r64-s02-p3-r1-c`, `r64-s03-p4-r1-c`, `r64-s04-p5-r1-c` |
| Scope/order | 4 targeted C-only P2/P3/P4/P5; digest `5ab0ad80…d8bcb` |
| Caps/deadline | campaign 4.00 USD (1.00 per-run worst-case reserve ×4), per-run 1.00 USD; 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline 4 hours |
| Capacity | preflight ≥80 GiB; floor 48 GiB; retained ≤31 GiB; VM 20 GiB/4 GiB; verifier 3072m + 256m `/tmp` + 768m cache; SQLite ≥10 GiB |
| Probe/evaluator | mandatory fresh probe v3 both models no retry; protected seal unchanged |

Covered by R49 standing owner authorization (`e0df724`). Fresh R64 probe v3
both models and live preflight required before slot 1. R63 and prior roots
never retried/reused. Release NO-GO until positive R64, then final signed
15-slot C-only qualification ≥135/150 on same commit and all release gates
pass.
