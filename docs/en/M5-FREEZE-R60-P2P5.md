# M5 R60 targeted C-only P2-P5 freeze record

Status: prospective targeted freeze prepared 2026-12-23 (UTC), covered by R49
standing owner authorization through GO LIVE. R59 targeted P2 passed, P3/P4
failed functionally and P5 stopped on provider HTTP/2 reset (FAIL preserved,
never resumed/reused); R58 stopped slot 6 (FAIL preserved); R57 P5-only PASS
diagnostic; previous roots preserved. Release remains **NO-GO** until final
signed C-only qualification >=135/150 and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| R60 protocol body | `56b6371da7945a7b9d61904d061e7587e8ded9b27fc8c9f50ac2daeb12fa97e1` |
| R60 protocol file | `a996499e22848c274ebd4d24cd1003eb7cf59927b55f718aa24f20e4ac5a793d` |
| Code candidate | `09f8f13fbae5793b2de97923d2a9b0875dfa2d2f` (`09f8f13`; I194 gateway wall deadline + production HTTP/1.1, I195 search/import/help prompt rules, I196 bounded complete-plan fallback to staged; inherited I171/I191/I192/I193 and earlier fixes; gate GREEN 80.0%, 190 invariants) |
| R60 order | `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb` |
| R60 runner | `48c047dabda093c4b2d226ff8a1577c220c9b565ad9f4bba6465dfb5f0feec61` |
| R60 renderer | `f38488fdaf0847179ffb4b981b5cefac5c477ae9b0dc2fccf41bbec688778581` |
| R60 anti-drift test | `1d80ddcc424b84c6de2b7bb8e14111a2d850d7f6bccc9a91642c9f14ef8a2aa7` |
| R59 result | `ffaf1282595e7f8ccb2160552ed3cb8d6eb8cdc2d48cfd63945c0fa138783e74` |
| Capacity plan | `c224ae33c601cb036e55bcd220666d70814389a852cdc4a801552638ab5c657f` |
| Owner decision | `bf964d1be3d121408bccfa7418ddab5551c212158f80d39bd7d734db1e481536` |
| Configs manifest | `65f3db0cf2c7e0aefd996dc773676f76328b677bbd2853b5be93466357386081` |
| Configs manifest.sha256 | `490a52af8aabf497c148f0749923fbdd303397e971f22128eb9b804c3fb986a9` |
| P1 config | `5062d6ab15730e7c69c6b950eae34733dc7fb05a1c0b1c292d5d909ad9f5aaad` |
| P2 config | `235aa7bb0c36bc78970f5935075f60fde1ea23699b98b491e47415351bd02e2a` |
| P3 config | `8bddd44b840aa7dbe2b24f832a782e6c2c166c2fdd89e05f5c7eb85f5105a2d0` |
| P4 config | `f5019299299bb090889b088072580c2d0902e78417f31511ba56651633451b2e` |
| P5 config | `ce1efe0de22affc1466ed49129010ef7b4e4859427d467083dd97f9c4302555e` |
| Host vibe | `f23e25fe0ccdff72816fe77ed0aa30ed170876a765aa81d70ac1693581686c69` |
| Guest controller | `c31502da1331232766a206d46bda6f152aede52bf2a63cbad345f34622f551a7` |
| Relay | `fb7601a835c2abd4126f9ff9ca637988022b7dc4c5daf3700d56b1b946e537d0` |
| Clean status before/after | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| Local preflight | `30b0eed51b02841d55bd1bc3e5d05ec08e4552cd62f95e8b61b238a9e23695da` |
| Public controls | `95279d0370a28f5cd3cc96b84c2e847d8980838107198b8c27e432b79d6dc864` |

Evidence root `~/AIorchestrator/m5-freeze-r60-p2p5/20261223T150000Z/`; clone/
build `clean-09f8f13`, `build-09f8f13`; configs `measured-configs-r60-p2p5`;
baselines `~/AIorchestrator/m5-baselines-20261220` (I170).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign | `m5-measured-r60-p2p5`; root `~/AIorchestrator/m5-measured-r60-p2p5/20261223T150000Z` |
| Runs | `r60-s01-p2-r1-c`, `r60-s02-p3-r1-c`, `r60-s03-p4-r1-c`, `r60-s04-p5-r1-c` |
| Scope/order | 4 targeted C-only P2/P3/P4/P5 slots; order digest `5ab0ad80…d8bcb` |
| Caps/deadline | Campaign 1.00 USD, per-run 1.00 USD; 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline 2 hours |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB/4 GiB; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Probe/evaluator | mandatory fresh probe v3 both models no retry; protected seal/signature unchanged |

## Approval status

Covered by R49 standing owner authorization (`e0df724`). Fresh R60 probe v3
both models and live preflight required before slot 1. Prior roots never
retried/reused. Release NO-GO until positive R60, then final signed 15-slot
C-only qualification >=135/150 on same commit and all release gates pass.
