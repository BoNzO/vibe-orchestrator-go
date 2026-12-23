# M5 R61 targeted C-only P2-P5 freeze record

Status: prospective targeted freeze prepared 2026-12-23 (UTC), covered by R49
standing owner authorization through GO LIVE. R60 P4 completed, P2/P3/P5
failed functionally (FAIL preserved, never resumed/reused); R59/R58/R57 and
prior roots preserved. Release remains **NO-GO** until final signed C-only
qualification >=135/150 and all release gates pass.

| Artifact | SHA-256 |
|---|---|
| R61 protocol body | `61a096c5f2abae0a3d8f4cc46fd403d0e29cd222475044a1bb2a97039e74830a` |
| R61 protocol file | `09655007df30a16887fe40b833b008f1929382b1317e0741dd7744a9088f8e9d` |
| Code candidate | `bf6bf1438b7fbcca384ac97b4a0afe771327b161` (`bf6bf14`; I197 productive-budget contained requeue, I195 import/CLI/fixture prompt rules, inherited I194/I196/I171/I191/I192/I193 etc; gate GREEN 80.0%, 191 invariants) |
| R61 order | `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb` |
| R61 runner | `7069c6e0e91818ebd0fe46f8ef7252b56ad5315e803954d9b23fac33b4330ec8` |
| R61 renderer | `d06536f7217d0d30830410420971efcad5323928154d0abe66e01c2a0e6ed71b` |
| R61 package test | `cb5d23f41422af204275fe4e93f125d94ffc7dd7a2798f26333948d1fa81d631` |
| R60 result | `907081cf3105827b326f937013cb78c290621eb9f4517d3969afee4f76e8f78e` |
| Capacity plan | `1387168a07c1859a08a73fe2c48b4172aaee94f33a62c49720088b98be9ce9c8` |
| Owner decision | `e4078342bf8aed614ec7a21060346840ddb96fc47657e1a4bb98757aa63a0f83` |
| Configs manifest | `4f8dbaec98e21a9dbb012010ce6a28c1ba44de8ba4fb5555c1e4dd65d944844e` |
| Configs manifest.sha256 | `f859c1922c01a2cb187311df1db5c8984f403f76b523359a8c2ac1f2652d540e` |
| P1 config | `a32cb7768589521fc30e6484f3c6391dc891b2ef35aca75442a304c0283fce77` |
| P2 config | `6bd10129bfd53a52e465c80908745d81a0a274597be50f9589aa397502edd0ad` |
| P3 config | `928f1110612ef7940f5f23923ad1ade297a071935a7b2cb36167641f8268e63a` |
| P4 config | `6964826b080867036cc7521e23b4483370bc3aac7d2973e794054d7fd896ad2d` |
| P5 config | `5b2b112cc4ec028e06de32b6ec565c22624cfbdb89888a9e3240c02ba12bc42f` |
| Host vibe | `27ea1c2e9989c0b78ef01d9a5b19b7ab7fa686202be15034b4abf97e4147f29b` |
| Guest controller | `ce6c92a66288760842beb5ec136f31caf8d052d5043c2b05cbe4e5b63e1a25b4` |
| Relay | `fb7601a835c2abd4126f9ff9ca637988022b7dc4c5daf3700d56b1b946e537d0` |
| Clean status | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| Local preflight | `70b4e5e57908b452ca07cc9bbcd9641b0b7a0559fab9c9db510a88be0cc188fd` |
| Public controls | `a39fc87105b66b7e74bdfd3da50ef0bfe4e21ea8bdf8ff7bcdc8262acd5e032f` |

Evidence root `~/AIorchestrator/m5-freeze-r61-p2p5/20261223T160000Z/`; clone/
build `clean-bf6bf14`, `build-bf6bf14`; configs `measured-configs-r61-p2p5`;
baselines `~/AIorchestrator/m5-baselines-20261220` (I170).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign | `m5-measured-r61-p2p5`; root `~/AIorchestrator/m5-measured-r61-p2p5/20261223T160000Z` |
| Runs | `r61-s01-p2-r1-c`, `r61-s02-p3-r1-c`, `r61-s03-p4-r1-c`, `r61-s04-p5-r1-c` |
| Scope/order | 4 targeted C-only P2/P3/P4/P5; order digest `5ab0ad80…d8bcb` |
| Caps/deadline | Campaign 1.00 USD, per-run 1.00 USD; 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline 2 hours |
| Capacity | preflight >=80 GiB; floor 48 GiB; retained <=31 GiB; VM 20 GiB/4 GiB; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Probe/evaluator | mandatory fresh probe v3 both models no retry; protected seal/signature unchanged |

Covered by R49 standing owner authorization (`e0df724`). Fresh R61 probe v3
both models and live preflight required before slot 1. Prior roots never
retried/reused. Release NO-GO until positive R61, then final signed 15-slot
C-only qualification >=135/150 on same commit and all release gates pass.
