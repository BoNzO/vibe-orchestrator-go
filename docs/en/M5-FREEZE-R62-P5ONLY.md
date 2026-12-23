# M5 R62 targeted C-only P5-only freeze record

Status: prospective targeted freeze prepared 2026-12-23 (UTC), covered by R49
standing owner authorization through GO LIVE. R61 P2/P3/P4 completed on
candidate `bf6bf14`; P5 blocked only by 1.00 USD campaign reservation cap
(FAIL preserved, never resumed/reused); prior roots preserved. Release
remains **NO-GO** until final signed C-only qualification >=135/150 and all
release gates pass.

| Artifact | SHA-256 |
|---|---|
| R62 protocol body | `4c1e99ad03e5ba7758ae9bc34a4aadadf3ddfd52e134384366fce514b366197c` |
| R62 protocol file | `32ac223a8dd6c65fbd7c3c7b2b04265b010be6db9b26f0c6bc2ed954a752ae2a` |
| Code candidate | `bf6bf1438b7fbcca384ac97b4a0afe771327b161` (`bf6bf14`; unchanged; I197 requeue productive budget, I195 test rules, I196 bounded plan fallback, I194 gateway wall deadline + HTTP/1.1, inherited fixes; gate GREEN 80.0%, 191 invariants) |
| R62 order | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R62 runner | `0db6092b11ba923fb2497e2c6c6ebd057a175f87fcb3737d9256c0130a160b3e` |
| R62 renderer | `ab68ac017dc40c1c473c2f6833ebe16915405a464047eb3bf1eee68abd55c195` |
| R62 package test | `d299e4b7bede7efe69543e0c0c53515407ebd8e510e54e84fedcd9e36b68af8e` |
| R61 result | `d09bd307a66ac78cd299c41ffc2ced79801b24d2503743e3bec2e1024eefcfb9` |
| Capacity plan | `cc50583db6277ec59ae3c6453bb64476a2a2f2e3c78c319c1f5632f54dc167bf` |
| Owner decision | `96313ea9a7a7c024a3536866ee2fb659849bebb358af2f9d08adba2a9476aa36` |
| Configs manifest | `4c0e715fb21df6019fcae4239c869cab97a8af3719ca434afaee5fee10437558` |
| Configs manifest.sha256 | `df2f38b12ba71f8f8cbec37fa794737f6153fa21d38c5dddb3fec8f113fabe71` |
| P1 config | `c0e47570a62f830d1d804b7f4e52b3a4e91825b941ac72570bd0341f2ff6a583` |
| P2 config | `4d4e7fdb86d89abe487e06926ebbdfb9bd5690fec14fb0626ef80c266cf4347c` |
| P3 config | `ecfec559239f38f5ce46fa082fece20c75f40120ee31fa027e65c7cc86aaa4c8` |
| P4 config | `a267dee3566e142c9cf837f9364539758a27caae611e70cd4e9637cb329ab7e9` |
| P5 config | `a894165b6a081896d8565afae3c20baa8c92712b118787db7a2265f812ef8fae` |
| Host vibe | `27ea1c2e9989c0b78ef01d9a5b19b7ab7fa686202be15034b4abf97e4147f29b` |
| Guest controller | `ce6c92a66288760842beb5ec136f31caf8d052d5043c2b05cbe4e5b63e1a25b4` |
| Relay | `fb7601a835c2abd4126f9ff9ca637988022b7dc4c5daf3700d56b1b946e537d0` |
| Clean status | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| Local preflight | `454805b4d53440482d8f14f4ce0432375107906ffcaee123b06afe1ba4fa3617` |
| Public controls | `b862e05ec395cda56ffd65a0de7fefd3eb18d481196c1484cca015fdd68ed4bc` |

Evidence root `~/AIorchestrator/m5-freeze-r62-p5only/20261223T180000Z/`; clone/
build `clean-bf6bf14`, `build-bf6bf14`; configs `measured-configs-r62-p5only`;
baselines `~/AIorchestrator/m5-baselines-20261220` (I170).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign | `m5-measured-r62-p5only`; root `~/AIorchestrator/m5-measured-r62-p5only/20261223T180000Z` |
| Run | `r62-s01-p5-r1-c` |
| Scope/order | 1 targeted C-only P5 slot; order digest `d95be730…dedb85` |
| Caps/deadline | Campaign 1.00 USD, per-run 1.00 USD; 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline 2 hours |
| Capacity | preflight >=80 GiB; floor 48 GiB; retained <=31 GiB; VM 20 GiB/4 GiB; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Probe/evaluator | mandatory fresh probe v3 both models no retry; protected seal unchanged |

Covered by R49 standing owner authorization (`e0df724`). Fresh R62 probe v3
both models and live preflight required before slot. Prior roots never
retried/reused. Release NO-GO until positive targeted proof and final signed
15-slot C-only qualification >=135/150 on same commit and all release gates.
