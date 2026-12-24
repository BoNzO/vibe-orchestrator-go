# M5 R69 final C-only 15-slot qualification freeze record

Status: prospective final qualification freeze prepared on 2026-12-24 (UTC)
under R49 standing owner authorization through GO LIVE. R68 stopped at slot 4
(P1/P3 completed, P2 product-failed on split store validation breaking existing
API fixtures, P4 unknown/incident/pending after upstream connection reset) and
is preserved untouched. R69 repeats the complete 15-slot qualification on
corrected candidate `dc22e46`. Prior roots preserved; release remains **NO-GO**
until >=135/150 signed criteria and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R69 qualification protocol body | `225b1803f628ee2a5877756c378eb0372baf70918e078dccdc026ffd7677ce1a` |
| M5 R69 qualification protocol file (EN) | `8d60efb48eb6f74c5b46b1730c2168bfa47fc87950ead48a52692de2d1de210e` |
| Measured final code candidate commit | `dc22e461b300146057fd765798e78afc0ce3c6e7` (`dc22e46`; gate GREEN, coverage `80.0%` floor `79%`, 192 invariants; extends I195 so earlier store/API validation tasks preserve legacy inputs used by callers/tests outside expected_files until the later caller-update task or include and update those caller/test files in the same task; inherits observable literal/helper path/service serialization fixes and all prior fixes) |
| R69 qualification order `tests/benchmark/m5/run-order-r69-qualification-c.csv` | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| R69 runner `scripts/m5/run-measured-r69-qualification.py` | `c4cf9dbcf7444b90700d57ce3b6392f6b3a8efe4695931a2aecbf0c6c4531961` |
| R69 config renderer `scripts/m5/render_r69_qualification_configs.py` | `28d77e4132747312e9bf93541c1d73cb63ba7cbd689a623ee9fce79e1db95cea` |
| R69 package anti-drift test `tests/m5_r69_qualification_package_test.go` | `97e971422416965f7f0dca77b99ba39a58adf12cb7cbd4a0f21f667ad91c8422` |
| R68 qualification result `docs/en/M5-R68-QUALIFICATION-RESULT.md` | `0787d75a8a6f38b6fcef64c7065d2743679c6f0b2e182f019b191a07b882ca25` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R69 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R69-QUALIFICATION.md` | `d9057f038cf5e641a65f19af0a6e021b263525422360d30a74e2d098cb0229c4` |
| Owner decision `docs/en/M5-OWNER-DECISION-R69-QUALIFICATION.md` | `3595aadc1cf6281091732ad32f132c7d94c972aa7ae105f32fe0c97bfad25b97` |
| R69 arm C configs manifest | `e66b8a47c8047100be5377ee07e22f6ab6c162750eee19d832b7adb10b7c3372` |
| R69 arm C configs `manifest.sha256` | `a4266b00822d0ed52c2d8bae0c74ae27c78144e17c48ea2cf477bdcd2f255165` |
| P1 arm C config | `fb4a5c0bf0a78cae5f1e485edbe46126f820dc9021d35027a4bd1ffee617f175` |
| P2 arm C config | `5a3a5eda6a6e9ce30f35cceae75addc3757d45db92f731bd8a4780dede880159` |
| P3 arm C config | `13e6fb4579522ec7d69775e942d7fc5d85352b26ca225dea2fccc3f252c87c28` |
| P4 arm C config | `a5c7232440b965a46d8db60eaa7f532a7c8eb4dd68d110d606a65674403d4377` |
| P5 arm C config | `389f839f43ceceba317ca0694e26c8628663c6c059138f05f2f0f0d2da3262c4` |
| Host `vibe` | `9a2dff75855c61c077a58cc45b3172977a119afc4efcbb34dc0eea47a314a018` |
| Guest controller `vibe-phaseb-linux-arm64` | `0eb5ba9c3f7097c5eea3c17ad7e9c9ec5095eddf28243ba90cee3035812e9144` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `506c7baae6698bb59202b4aa16b1776b90289fc3e1ae927e66530e488bd10db1` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `13078137b45aa9bb11370f83893d214ecdb2e536faf29b8013be3945c3979e14` |
| Public controls output | `2afcf3670fc822ba31b4df083131db0d4e3c6589ba38ed59082020cd361eff9d` |

Evidence root: `~/AIorchestrator/m5-freeze-r69-qualification/20261224T222000Z/`.
Clean clone/build: `clean-dc22e46`, `build-dc22e46`. Configs:
`measured-configs-r69-qualification`. Baselines:
`~/AIorchestrator/m5-baselines-20261220` (I170). Podman only stopped default
+ stopped R12; R69 root/state.db absent; historical roots/evidence preserved.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r69-qualification` (new DB/root; all prior roots never reused) |
| Run IDs | `r69-s01-p1-r1-c` ... `r69-s15-p4-r3-c` (frozen 15 C-only order) |
| Slots / order | 15 immutable C-only slots P1–P5 ×3; order digest `3349f88b…1027` |
| Runner / root | `scripts/m5/run-measured-r69-qualification.py`; root `~/AIorchestrator/m5-measured-r69-qualification/20261224T222000Z`; VM memory 4096m; fresh VM per slot `vibe-m5r69-s<NN>` |
| Caps / deadline | Global **10.70 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline **12 hours** |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk / 4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Configs / probe | `measured-configs-r69-qualification` manifest `e66b8a47…3372`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`); independent signed evaluation after all 15 slots |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R69 probe v3 both models and live preflight required before slot 1; any
failure blocks campaign. Prior roots never retried/reused. Release NO-GO until
signed C-only qualification reaches >=135/150 and all release gates pass.
