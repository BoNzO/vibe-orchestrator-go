# M5 R21 freeze record (prospective targeted C-only settlement verification)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R21 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R20 remains stopped before slot 1 after its HTTP 400 `MissingSessionID` probe,
untouched (zero slots, zero campaign spend, no state.db); R19 remains
failed/untouched; R18/R17/R16/R15/R12 and all historical evidence remain
preserved. R21 uses new IDs/root/fixtures and a fresh probe via probe v2 with
its own per-campaign/model gateway-derived session identity. Release remains
**NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R21 protocol body (digest line omitted) | `d71a67f50d148fd75d85a84b500508a19acbf285925a654a9343103fac6d7d12` |
| M5 R21 protocol file (EN) | `37352705ae6f780bd42d2d8e21fb594b212dfbca92d795fac6078256165a7fdf` |
| Measured code candidate commit | `b93edacebee5a1541562bad249d8f135c24d35f0` (`b93edac`; probe v2 own per-campaign/model identity + gateway session derivation + hermetic test, inherits `f8bb299` curl diagnostics and `2b3a2fc` I172/I173 fixes; clean gate GREEN on commit, coverage `79.8%`, floor `79%`) |
| R21 C-only run order `tests/benchmark/m5/run-order-r21-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R21 runner `scripts/m5/run-measured-r21.py` | `5b5aa2f3294fd4e7136efb6c14313338038d73622349b7a0fbb7b6df244b4bce` |
| Probe v2 client `scripts/m5/usd_probe_v2.py` | `53c4f3cbd2f22b521b113c2d49e245b17be7027ebce18ff66f729f2d54dab36d` |
| Frozen R20 probe v1 `scripts/m5/usd_probe.py` | `37caf4ca87a76529559dcdfa494941288a15967f1f40f0ad6ca0574b055791c3` (unchanged) |
| R21 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Probe comparison `docs/en/M5-R19-PROBE-COMPARISON.md` | `a12fb6b224a0ecb577a368db6f48ad940246e96e839f5db82c78b11de46dce99` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C config renderer `scripts/m5/render_arm_c_configs.py` | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R21.md` | `dff3335b15e18288955314ba2e836eec3b89fa3bff8893ee432e1dcc39e680f8` |
| R21 arm C configs manifest | `ad95e15812084093e36d9f4466e73f81a2f723d1d6faf35eaaa9b0d4cfe0392b` |
| R21 arm C configs `manifest.sha256` | `c894ae04fc43520da0c8a5053a35659a1763eb3893b742f79947df81d3f2f0ea` |
| P1 arm C config | `f2c3e6e31dcacb84ddc7fb3810aef6f54ba1c12b08fc7b20dc91219c23560293` |
| P2 arm C config | `e91e8899798f8e31b0b4cec2141f032dcd64753d318750945a240e779de3396a` |
| P3 arm C config | `28df5c6a5e90dcdb60026266da5a7fda318cd48c800358f608f718782328d620` |
| P4 arm C config | `1fe358ebe46a402270fcd78506ec056a99bba5baa92367a6aa3cdf2c9bf11cf6` |
| P5 arm C config | `179af4f8ae812bc7ccb11afdacf7ab0c65ab41ad2f5dbbdf23a3dc66222989c2` |
| Host `vibe` | `ef079efbb6d68e21636af03a7f13c03ab6f8ac4d9e8a531a9b412e997fe0038b` |
| Guest controller `vibe-phaseb-linux-arm64` | `34cbd634308dfb867978f6040653ce4a0cda329c4b323e67977f04246d82fb5b` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `8b9bb25d54c52eff59c41b96eebcdf3f0e1313d7c2884b408ff852db6ec907cf` |

Evidence root: `~/AIorchestrator/m5-freeze-r21/20261220T180000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-b93edac` and
`build-b93edac`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r21`.
Persistent baselines remain unchanged at
`~/AIorchestrator/m5-baselines-20261220` (I170; live preflight recorded
`90292375552` bytes free, above the 80 GiB minimum). Local Podman machines are
only stopped default and exact stopped historical R12; R21 root/state.db do
not exist. R20 and R19 roots remain untouched.

## Defect targeted and source correction

R20's curl probe passed Cloudflare but the provider rejected it with HTTP 400
`MissingSessionID` because `x-opencode-session` was absent. The production
gateway derives that non-secret header from a trusted intent identity as
`sha256("vibe-provider-session:" + intent)[0:16]` hex. Probe v2 uses its own
identity `probe:<campaign>:<model>` (never a measured slot ID or R20) and the
same derivation; for R21 the pinned session headers are
`60f25474a7bbc3f1f9af794bd5660f90` for DeepSeek and
`df2157eceba025e29ccdbe072c7cb290` for Haiku. Hermetic test
`TestUSDProbeV2SessionDerivationAndDiagnostics` pins the curl request headers,
gateway-equivalent derivation, per-model uniqueness and sanitized diagnostics.
R21 inherits the I172/I173 settlement/policy fixes and the corrected curl
diagnostic client.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r21` (new DB/root; R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r21-s<slot>-<project>-<repetition>-<arm>` (`r21-s01-p1-r1-c`, `r21-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r21.py`; root `~/AIorchestrator/m5-measured-r21/20261220T180000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r21-s<NN>` |
| Configs / probe | `measured-configs-r21` manifest `ad95e158…0392b`; mandatory probe via `scripts/m5/usd_probe_v2.py`, one attempt per model, sanitized diagnostics saved for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R21 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/policy/
probe/order/config/baseline/evaluator digests. After GO, the fresh R21 probe
via `usd_probe_v2.py` (both models; sanitized success/failure diagnostics
kept) and live capacity/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R20/R19 are not retried or reused. R21 is only a
targeted C-only settlement/admission verification; release remains NO-GO and
the functional threshold must be demonstrated later.
