# M5 R68 final C-only 15-slot qualification freeze record

Status: prospective final qualification freeze prepared on 2026-12-24 (UTC)
under R49 standing owner authorization through GO LIVE. R67 stopped at slot 6
(P2–P5 completed, P1 product-gate failure on observable literal and helper
path rules, P3-R2 unknown/incident/pending after upstream connection reset)
and is preserved untouched. R68 repeats the complete 15-slot C-only
qualification on corrected candidate `4c4367d`. All prior roots preserved;
release remains **NO-GO** until >=135/150 signed criteria and all release gates
pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R68 qualification protocol body | `8d047d2f8c9e32da3325b1b35c09782907038d424218a4bf3074fe255e109b3e` |
| M5 R68 qualification protocol file (EN) | `8e38285c094162e41a5f1a9df0f9ff599f5588ce617ea1b3744f81cab828134d` |
| Measured final code candidate commit | `4c4367d7ecab5855be0d84a9ea3a695984729659` (`4c4367d`; gate GREEN, coverage `80.0%` floor `79%`, 192 invariants; extends I195 with exact observable diagnostic/flag/JSON literals in actual returned error text or output plus real-router assertions, and correct declared helper parameter meanings with resolved t.TempDir file paths; inherits all prior fixes) |
| R68 qualification order `tests/benchmark/m5/run-order-r68-qualification-c.csv` | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| R68 runner `scripts/m5/run-measured-r68-qualification.py` | `c0911ce1ec77885f1d3e626b3a89c8bdea15efd1b607bd76c1e8510160f55033` |
| R68 config renderer `scripts/m5/render_r68_qualification_configs.py` | `ffb70093c0380db2c926a1a3f26e3735f9a53f2329e118b85ffa5bec9890deb7` |
| R68 package anti-drift test `tests/m5_r68_qualification_package_test.go` | `964a1321be003295a60a2543361e55f3f3c842ff0d5a1fecf5618bd6bdd97f2e` |
| R67 qualification result `docs/en/M5-R67-QUALIFICATION-RESULT.md` | `01f3135e44950df9c24f710443f639981b003377d2c61a7830d6a9c18761b481` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R68 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R68-QUALIFICATION.md` | `a82673da0045f4584c4ccbfe30606a417bf7e700142577204ca2ccbdc4d6f5be` |
| Owner decision `docs/en/M5-OWNER-DECISION-R68-QUALIFICATION.md` | `d5dfb6bbbf61cf7cd396ae4c500e6c71c658d8c7cc194b24791301319dd7848a` |
| R68 arm C configs manifest | `3ca7e57d367880cd6597cc4b8e9821bda42af34d5981be4ff2f6867eedbd1094` |
| R68 arm C configs `manifest.sha256` | `be8c2fdd5d5dd364647ab9e529af239cca70c55b5c6ddce8465200e46b888295` |
| P1 arm C config | `93095c781c0583c5a09a40b5f2691d9056ccb326924cc21b58a7deade1cdd6a5` |
| P2 arm C config | `a2d976ab775142a5525d69cb9bdc0598ae876867181761b63dc0d19cd391c1ae` |
| P3 arm C config | `0ddf1cc3f038f97b80cd41a3f2d5a10d19b072f621dae5eef0e79d409af9b8ae` |
| P4 arm C config | `c338ace7a1a65bd396eed528cd5afafcd69492e9cc46b3f1c305815087260bb2` |
| P5 arm C config | `4e858579bfc4e5fa4646b46398c5446f9f18081e60481bbfe260ee1db00e6de0` |
| Host `vibe` | `c2ee8f254e0f5762a5d5a28070ac6c0b412da978a0a0de77cd478b48d2751eb6` |
| Guest controller `vibe-phaseb-linux-arm64` | `a11ca3fb0b55004e66475d3b1f38d9f482a3c4a9fb636030c998d6f495327922` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `330639a00d08bfa344c06bfa4ab0f879c7ee68240bb43b74d9646f56c48f669e` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `0671ee2f53fc23b12ca3a94733842f658c6819144c00aa05a96376a94580287a` |
| Public controls output | `484cb820d22998ae3c5c79a650d6f6e7ff9b7ba208dfced02a1b8f375e313825` |

Evidence root: `~/AIorchestrator/m5-freeze-r68-qualification/20261224T205000Z/`.
Clean clone/build: `clean-4c4367d`, `build-4c4367d`. Configs:
`measured-configs-r68-qualification`. Baselines:
`~/AIorchestrator/m5-baselines-20261220` (I170). Podman only stopped default
+ stopped R12; R68 root/state.db absent; historical roots/evidence preserved.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r68-qualification` (new DB/root; all prior roots never reused) |
| Run IDs | `r68-s01-p1-r1-c` ... `r68-s15-p4-r3-c` (frozen 15 C-only order) |
| Slots / order | 15 immutable C-only slots P1–P5 ×3; order digest `3349f88b…1027` |
| Runner / root | `scripts/m5/run-measured-r68-qualification.py`; root `~/AIorchestrator/m5-measured-r68-qualification/20261224T205000Z`; VM memory 4096m; fresh VM per slot `vibe-m5r68-s<NN>` |
| Caps / deadline | Global **10.70 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline **12 hours** |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk / 4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Configs / probe | `measured-configs-r68-qualification` manifest `3ca7e57d…1094`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`); independent signed evaluation after all 15 slots |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R68 probe v3 both models and live preflight required before slot 1; any
failure blocks campaign. Prior roots never retried/reused. Release NO-GO until
signed C-only qualification reaches >=135/150 and all release gates pass.
