# M5 R22 freeze record (prospective targeted C-only settlement verification)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R22 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R21 remains stopped before slot 1 after its HTTP 400 prefixed-model probe,
untouched (zero slots, zero campaign spend, no state.db); R20/R19 remain
failed/untouched; R18/R17/R16/R15/R12 and all historical evidence remain
preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R22 protocol body (digest line omitted) | `d3f790f0fbd899df32e1231cccb5895342f0b4f8f91992ec126b0ae69a5a2dbb` |
| M5 R22 protocol file (EN) | `e419815362e28b0c6b1bb25d1d4c4ef9cf9b002d060d91fb3ce4ae6216fbdcc6` |
| Measured code candidate commit | `cebfc7abd2041a8f253eaae11da2e9e3dbf0fffc` (`cebfc7a`; probe v3 bare API model + local full-request hermetic test for both models; inherits `b93edac` session identity, `f8bb299` curl diagnostics, `2b3a2fc` I172/I173; clean gate GREEN on commit, coverage `79.8%`, floor `79%`) |
| R22 C-only run order `tests/benchmark/m5/run-order-r22-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R22 runner `scripts/m5/run-measured-r22.py` | `e46c51c0c6851f27bb1f59141f59ffd5b35de1699c33f07a1d29b8b109ef80fe` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| Frozen v1/v2 probe clients | `37caf4ca…91c3` / `53c4f3cb…136d` (unchanged) |
| R22 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Local full-request test record `docs/en/M5-R21-PROBE-LOCAL-TEST.md` | `69be786a8ce0651d45d7212de614ee2796f12b526c50ca0787d8cc07938fc43d` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C config renderer `scripts/m5/render_arm_c_configs.py` | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R22.md` | `7a786621638090641997476b1ba38a6d646bdb7e3d0f936b818461164badc25b` |
| R22 arm C configs manifest | `9c2ca92cf3f88a3e43cf94ffb638322776e61f68a4ace9c65f77a1485d768424` |
| R22 arm C configs `manifest.sha256` | `25e3e05feffb181231196c856c06815db90087854bb53b140bb4a8fd33da9a8a` |
| P1 arm C config | `92401055cdc21adc442db71626374029271b41b89606ca8bde1944bb47b8d69c` |
| P2 arm C config | `3d9b173357e57e4173cfb3ca5ac596897c8e388a9ddae08d78814f35959bd3ee` |
| P3 arm C config | `c45c27eb9408629c2c054a9585becd3c1808fd5f9d5c40a488b63852e7b5c000` |
| P4 arm C config | `dda4079f90d1524e667da1df1517574c1dc9b966bf81dd2df1304ad1c920472d` |
| P5 arm C config | `d9a8e0a651319bd374293d529006dbd07344f09ae59210a908b4b4acfe69a373` |
| Host `vibe` | `ef079efbb6d68e21636af03a7f13c03ab6f8ac4d9e8a531a9b412e997fe0038b` |
| Guest controller `vibe-phaseb-linux-arm64` | `34cbd634308dfb867978f6040653ce4a0cda329c4b323e67977f04246d82fb5b` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `52c93a0caf3e1d8af7ddd2c63a9f87c39e4d27f29546584b2f1606a3643f8463` |

Evidence root: `~/AIorchestrator/m5-freeze-r22/20261220T190000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-cebfc7a` and
`build-cebfc7a`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r22`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; live preparation observed `88938389504` bytes free, above 80 GiB).
Local Podman machines are only stopped default and exact stopped historical
R12; R22 root/state.db do not exist. R21/R20/R19 roots remain untouched.

## Defect targeted and source correction

R21's diagnostic showed curl and gateway-derived `x-opencode-session` were
accepted, but the provider rejected prefixed body model id. Probe v3
(`scripts/m5/usd_probe_v3.py`) keeps canonical label for own identity/session
and sends bare API model id (`deepseek-v4.1-flash`, `claude-haiku-5-5`).
`TestUSDProbeV3EntireRequestBothModelsAndDiagnostics` locally exercises the
full HTTP request for both models (endpoint path, method, body, session
derivation, headers, `usage.opencode.list_cost` parsing, sanitized 403
diagnostics) before any live probe.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r22` (new DB/root; R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r22-s<slot>-<project>-<repetition>-<arm>` (`r22-s01-p1-r1-c`, `r22-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r22.py`; root `~/AIorchestrator/m5-measured-r22/20261220T190000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r22-s<NN>` |
| Configs / probe | `measured-configs-r22` manifest `9c2ca92c…68424`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics saved for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R22 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/policy/
probe/order/config/baseline/evaluator digests. After GO, fresh R22 probe via
`usd_probe_v3.py` for both models (sanitized success/failure diagnostics kept)
and live capacity/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R21/R20/R19 are not retried or reused. R22 is only a
targeted C-only settlement/admission verification; release remains NO-GO and
the functional threshold must be demonstrated later.
