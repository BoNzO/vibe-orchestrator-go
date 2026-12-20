# M5 R20 freeze record (prospective targeted C-only settlement verification)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R20 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R19 remains stopped before slot 1 after its failed probe, untouched (zero
slots, zero campaign spend, no state.db); R18/R17/R16/R15/R12 and all
historical evidence remain preserved. R20 uses new IDs/root/fixtures and a
fresh probe via the corrected curl client. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R20 protocol body (digest line omitted) | `bfd34be21f88837c9493e84e0bfde7b07df9dcfbe1441c226cfc2ab5215048bc` |
| M5 R20 protocol file (EN) | `3d04b518003afb1a552f6ed0d49e5df5ed97505459cbfa8e4b66628e0cb7d108` |
| Measured code candidate commit | `f8bb299217fc1c3c7b1733454f83e6bdc58107a9` (`f8bb299`; corrected curl USD probe client/sanitized diagnostics/hermetic request test + inherited `2b3a2fc` I172/I173 settlement/policy fixes; clean gate GREEN on commit, coverage `79.8%`, floor `79%`) |
| R20 C-only run order `tests/benchmark/m5/run-order-r20-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R20 runner `scripts/m5/run-measured-r20.py` | `cfb04718c9849bc8371da47b3e033a6b12c2bb7112ead4ab9f2cc11cf91067dd` |
| Corrected USD probe client `scripts/m5/usd_probe.py` | `37caf4ca87a76529559dcdfa494941288a15967f1f40f0ad6ca0574b055791c3` |
| R20 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R19 comparison `docs/en/M5-R19-PROBE-COMPARISON.md` | `0842b8b4515cbf142c28431ec27caf258b2c023b323efc5162dfc327872caa28` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C config renderer `scripts/m5/render_arm_c_configs.py` | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R20.md` | `74cf70b561e0465364ad0a65dbf76e6d0651a9ecc2e9dadf61ecd56c4553dacf` |
| R20 arm C configs manifest | `e1c72e1ad3e642a6d6a62b5afc28571f43bab4010ddca604633446b87901652c` |
| R20 arm C configs `manifest.sha256` | `eadfec69b6089a9000d351258f580b0464e7074b0358d48439f911b74fb8b068` |
| P1 arm C config | `9682e21af5483d71deef2ab0ac37f94afcd9b7739a651dab0603725dd0a2c67b` |
| P2 arm C config | `e28f929cddc480eaeddc9790005972d475918f2bd4c2eb1b312c1355ed557422` |
| P3 arm C config | `d5ef31b9130caf2ff778f5f8d2a2a3516af8faeded501d6b15a677d4e0f64d9b` |
| P4 arm C config | `a1c331408c9201c256b58fb49bd3439d19473d676b9d51fa292a74a6ccaeb336` |
| P5 arm C config | `f76baf5263424d6aa974af43643fb7ade967f34c49c01b9e54a5292563c10c5b` |
| Host `vibe` | `ef079efbb6d68e21636af03a7f13c03ab6f8ac4d9e8a531a9b412e997fe0038b` |
| Guest controller `vibe-phaseb-linux-arm64` | `34cbd634308dfb867978f6040653ce4a0cda329c4b323e67977f04246d82fb5b` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `cb52fe965a6fe500ea35f6e94d2abd4cd4ed47a24ad8090b30ef2a2acd54ab89` |

Evidence root: `~/AIorchestrator/m5-freeze-r20/20261220T170000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-f8bb299` and
`build-f8bb299`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r20`.
Persistent baselines remain unchanged at
`~/AIorchestrator/m5-baselines-20261220` (I170; live preflight recorded
`90489462784` bytes free, above the 80 GiB minimum). Local Podman machines are
only stopped default and exact stopped historical R12; R20 root/state.db do
not exist. R19 root remains untouched with its empty `probe/` and `logs/`.

## Defect targeted and source correction

R19 stopped before slot 1 because its ad-hoc Python-urllib probe request was
rejected by Cloudflare HTTP 403 `error code: 1010` (`CF-RAY` recorded in
[R19 comparison](M5-R19-PROBE-COMPARISON.md) and sanitized
[M5-R19-PROBE-FAILED](evidence/M5-R19-PROBE-FAILED.json)); R18's client/headers/
proxy were not preserved, so the exact trigger is unproven but the observed
client/User-Agent difference is addressed prospectively. Commit `f8bb299`
adds the single-attempt system-curl probe client with explicit headers,
private stdin config, sanitized diagnostics for every outcome (status, code,
Cloudflare ray, non-secret headers, no credentials) and hermetic loopback
request/diagnostic test. R20 also inherits the `2b3a2fc` I172/I173 settlement
and policy fixes verified by the R18 hermetic regression and tamper tests.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r20` (new DB/root; R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r20-s<slot>-<project>-<repetition>-<arm>` (`r20-s01-p1-r1-c`, `r20-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r20.py`; root `~/AIorchestrator/m5-measured-r20/20261220T170000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r20-s<NN>` |
| Configs / probe | `measured-configs-r20` manifest `e1c72e1a…1652c`; mandatory probe via `scripts/m5/usd_probe.py`, one attempt per model, sanitized diagnostic saved for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R20 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/policy/
probe/order/config/baseline/evaluator digests. After GO, the fresh R20 probe
via `usd_probe.py` (both models; sanitized success/failure diagnostics kept)
and live capacity/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R19 is not retried or reused. R20 is only a targeted
C-only settlement/admission verification; release remains NO-GO and the
functional threshold must be demonstrated later.
