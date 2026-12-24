# M5 R67 final C-only 15-slot qualification freeze record

Status: prospective final qualification freeze prepared on 2026-12-24 (UTC)
under R49 standing owner authorization through GO LIVE, after R66 targeted
P2–P5 PASS on candidate `532e647`. All prior roots/results are preserved
(R66 PASS targeted; R65 interrupted partial preserved; R64 failed at P5 review;
R63 stopped P2/P4; R58–R62 and all earlier evidence unchanged). Release remains
**NO-GO** until this 15-slot qualification reaches >=135/150 signed criteria
and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R67 qualification protocol body | `5c701e76f2f579a2f883b2db8bf56f4169fe8592072cd52c4b4eb6782fadcf8a` |
| M5 R67 qualification protocol file (EN) | `ec4602f633b32afa2f93e8bd2b8f9b23f1614ba0d913a1a953087c735c4304d1` |
| Measured final code candidate commit | `532e6473dfe7e7d9f427b2dba66701ef735ed8ff` (`532e647`, R66 P2–P5 PASS candidate; gate GREEN, coverage `80.0%` floor `79%`, 192 invariants; includes I198 visible public check and I195 extended service read-check-write serialization + mock-only concurrent test prompt rules and all prior fixes) |
| R67 qualification order `tests/benchmark/m5/run-order-r67-qualification-c.csv` | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| R67 runner `scripts/m5/run-measured-r67-qualification.py` | `c3cb21a42565be7ee098e4f0ef24c250fbbbb7a0ba4e94b1f1e99bd550523db9` |
| R67 config renderer `scripts/m5/render_r67_qualification_configs.py` | `74442202a69a7be1c0ddcf9e74541e0941e62e8daa327d50d6bdbf6564b49392` |
| R67 package anti-drift test `tests/m5_r67_qualification_package_test.go` | `d00bd0a321cdd92c638faf99bc4937add4aaf9d9ad93376fec618eda3f09bd0d` |
| R66 result `docs/en/M5-R66-P2P5-RESULT.md` | `79170da6bd8f4baf09c07897afc662aa34ef65566bc606799c43c3ecb3b19dc4` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R67 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R67-QUALIFICATION.md` | `c5cff580db8f569fd4ee9861fa5babbc1966112c5475f311e62718d732571404` |
| Owner decision `docs/en/M5-OWNER-DECISION-R67-QUALIFICATION.md` | `536797f3d38bbd53563c7da5296e143da6dfbb3a6bb2766e431ecc3c892471c4` |
| R67 arm C configs manifest | `8cf4024ec995282ea660c2c07468fbe1b576556851a209fa66771c220237c084` |
| R67 arm C configs `manifest.sha256` | `c85635b46c9c98e5d2c1f2a1853927f259a74986d382d0e9225e8049e802390f` |
| P1 arm C config | `7097da3bbfb479a212a9d6abefb54ded692a3a84ca9150f245832e855b6daad0` |
| P2 arm C config | `917039fa40163058e8b28f144360daf2dae699719084e3f1714fa02d9ac0f3ca` |
| P3 arm C config | `0e6e57fb58b3558bec16cd59a56c0357c12c8aa67585fd7c3f6d98fe5744a9bd` |
| P4 arm C config | `0ede2c4659ef5b06694dcc6b1591c276b5cabed19b2ca82d75f4f3022dbd25c0` |
| P5 arm C config | `2defe4edf20a0bf9c09515f055410f854547e90843c5b5249ba70a29c6019659` |
| Host `vibe` | `da15cb7d0e12ae8d07e4eb2b5ce0da5c25abaffcfdf059ad681096bc536cb6d4` |
| Guest controller `vibe-phaseb-linux-arm64` | `1acd6fdf29cce53b14603f1741ea778f37a18b4ba09a3f99188760313ff2d007` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `987734fb36916ab1fd0a9205607b712f4b6d476f17bb6cc1f2415d7dafe786fa` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `1157d016138c16fab7714dd1e9163a3614c93e475f9a2078ebfcb5f55d299bd0` |
| Public controls output | `d634e7c13288742ea9cdc5ea7d12037adf35605d549495b453ff237be02bfa6d` |

Evidence root: `~/AIorchestrator/m5-freeze-r67-qualification/20261224T124000Z/`.
Clean clone/build: `clean-532e647`, `build-532e647`. Configs:
`measured-configs-r67-qualification`. Baselines:
`~/AIorchestrator/m5-baselines-20261220` (I170). Podman only stopped default
+ stopped R12; R67 root/state.db absent; historical roots/evidence preserved.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r67-qualification` (new DB/root; all prior roots never reused) |
| Run IDs | `r67-s01-p1-r1-c` ... `r67-s15-p4-r3-c` (frozen 15 C-only order) |
| Slots / order | 15 immutable C-only slots P1–P5 ×3; order digest `3349f88b…1027` |
| Runner / root | `scripts/m5/run-measured-r67-qualification.py`; root `~/AIorchestrator/m5-measured-r67-qualification/20261224T124000Z`; VM memory 4096m; fresh VM per slot `vibe-m5r67-s<NN>` |
| Caps / deadline | Global **10.70 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline **12 hours** |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk / 4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Configs / probe | `measured-configs-r67-qualification` manifest `8cf4024e…c084`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`); independent evaluation after all 15 slots |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R67 probe v3 both models and live preflight required before slot 1; any
failure blocks campaign. Prior roots never retried/reused. Release NO-GO until
signed C-only qualification reaches >=135/150 and all release gates pass.

## Pre-release blockers outside the qualification

The 15-slot campaign and signed evaluator score are necessary but not
sufficient for GO LIVE: release also requires all applicable security/
recovery gates green on the frozen candidate, updated documentation/contracts
with truthful evidence, and final owner release sign-off. Any recall/QA
limitation recorded in SMOKE/ACCEPTED-RISKS still applies.
