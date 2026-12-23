# M5 R59 targeted C-only P2-P5 freeze record

Status: prospective targeted freeze prepared on 2026-12-23 (UTC), covered by
R49 standing owner authorization for all frozen iterations/slots through GO
LIVE. R58 stopped at slot 6 (FAIL, 9 pending, 1 unknown/incident/pending,
preserved and never resumed/reused); R57 P5-only PASS diagnostic; earlier
roots preserved. Release remains **NO-GO** until final signed C-only
qualification >=135/150 and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R59 targeted P2-P5 protocol body | `2da1527e6d3365e8ff3adb04bbdd51f4137d930e253524af702d044277d4e072` |
| M5 R59 protocol file (EN) | `b34a29310c34532a6bb9063dca47c5c20dbeae38df7a6ac12d12e7865aa262fe` |
| Measured code candidate commit | `a0a544943aaba0fe33778bf0613e73315e415c70` (`a0a5449`; R58 gateway/server sleep stream fix I194 + R59 planner/developer task-scope/CLI rules I195; inherited worker shell/doom-loop I171/I193, DeepSeek low reasoning/ADR 0049 I191, staged planner I182/I190, scoped prompt I192, reviewer/recovery fixes I177-I189; gate GREEN coverage `80.0%` floor `79%`, 189 invariants) |
| R59 order `tests/benchmark/m5/run-order-r59-p2p5-c.csv` | `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb` |
| R59 runner `scripts/m5/run-measured-r59-p2p5.py` | `390bc9d8780f4c2f14cf12018bc91dd6a93d2bbe8d4f812aa369dffdcf588e05` |
| R59 renderer `scripts/m5/render_r59_p2p5_configs.py` | `5def6276fa3a88308c232d937cb18fe86cf16a0535a3f1bd489598857af6afae` |
| R59 anti-drift test `tests/m5_r59_p2p5_package_test.go` | `a1cf8efb5a3657fd790146b209733fc021bc8266f5a5a4bd891136b6958dba41` |
| R58 result `docs/en/M5-R58-QUALIFICATION-RESULT.md` | `a344371ee2e023ffa0e2ab7ba886860b2ddd9065fe93f585733e75360b85930a` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R59-P2P5.md` | `e057f5f7e90bd44395c3cb42f3cbe8999d4247a67ff98512dc669ecdb03710e2` |
| Owner decision `docs/en/M5-OWNER-DECISION-R59-P2P5.md` | `6bec5cbb1471355b3aaa5b6ff32d55761550a307ba3b47938abf85b67a30b459` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| Policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Disk guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| R59 arm C configs manifest | `95b2ed89429b829ca77cf9a00d2739d82c8d13b132981488d321f68dd1f1cec4` |
| R59 arm C configs `manifest.sha256` | `143b7dba746e8959b4cb675add74492aea9d741dfc4e54229859dfb4c0e3056b` |
| P1 arm C config | `0f47c7f00f46a86f65f70786949771c7f991c0de886a65b7e567d640db10c8cf` |
| P2 arm C config | `2b3ce7be05a428c0ad4c8de65f03b7a449d4a092447b4884245357ee5d18644a` |
| P3 arm C config | `0ff83eeacf265ef3e55cb4345731f2a1c6b9c39c2f42728dc782938637bf928f` |
| P4 arm C config | `861581778dfdab6eb96e4765253264244e0c65499259ce658ed86d0a0d1e5419` |
| P5 arm C config | `9bd0286922fd3ce6116374a35c83077316966e1cde5205ac37cb26e57935a595` |
| Host `vibe` | `dc0177d3cfbc01f1d8fafb5b1a886894ea73cdbf03352992f36c5d29bd707787` |
| Guest controller `vibe-phaseb-linux-arm64` | `560e848632cbf1b2801229b7628aaf645483f90ff575fd8fe9377965d28b1dcd` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `20bf4331fa2b865cfb9fb997117956256ecfbf611dfb87ec099e8ab3bc2c164b` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `3f8a2892853fa224f6009e51354375d23cde05d3f0f9c31a21fa90573973cbaf` |
| Public controls output | `b1d8a209e132b12392a15982ee4f95b7d29c1cda7d08040b10475a38b0ebf388` |

Evidence root: `~/AIorchestrator/m5-freeze-r59-p2p5/20261223T120000Z/`.
Clean clone/build: `clean-a0a5449`, `build-a0a5449`. Configs:
`measured-configs-r59-p2p5`. Baselines:
`~/AIorchestrator/m5-baselines-20261220` (I170). Podman only stopped default
+ stopped R12; R59 root/state.db absent; historical roots preserved.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r59-p2p5` (new DB/root; all prior roots never reused) |
| Run IDs | `r59-s01-p2-r1-c`, `r59-s02-p3-r1-c`, `r59-s03-p4-r1-c`, `r59-s04-p5-r1-c` |
| Slots / order | 4 immutable targeted C-only slots P2-R1, P3-R1, P4-R1, P5-R1; order digest `5ab0ad80…d8bcb` |
| Runner / root | `scripts/m5/run-measured-r59-p2p5.py`; root `~/AIorchestrator/m5-measured-r59-p2p5/20261223T120000Z`; VM memory 4096m; fresh VM per slot `vibe-m5r59-s<NN>` |
| Caps / deadline | Campaign **1.00 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline **2 hours** |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk / 4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Configs / probe | `measured-configs-r59-p2p5` manifest `95b2ed89…cec4`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R59 probe v3 both models and live preflight required before slot 1; any
failure blocks campaign. Prior roots never retried/reused. Release NO-GO until
positive R59, then final signed C-only 15-slot qualification >=135/150 and all
release gates pass.
