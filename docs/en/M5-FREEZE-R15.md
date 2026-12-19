# M5 R15 freeze record (prospective complete D65 A/B/C package)

Status: prospective freeze package prepared for owner review on 2026-12-19.
**No owner GO is recorded for R15 and no measured slot is authorized by this
file.** R13 remains failed preflight (zero slots/zero DB); R14 remains closed
partial/blocked (4 executed slots, 41 pending, observed cost `0.15322419 USD`,
never resumed or used). Release remains **NO-GO / withheld**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R15 protocol body (digest line omitted) | `3612f21d8bcd622c1b72a4ac682c9da28834ea753e44482b2da8948552297e7c` |
| M5 R15 protocol file (EN) | `4b49e34f28b3369ba034a92f908c20fa3b7f78e874d377d966c9a77a20e3258e` |
| Measured code candidate commit | `47b17db7a4785d16b68720d09f1944be47de5312` (`47b17db`; tracked config renderer + arm C relay/config preflight validator; clean gate GREEN, coverage 79.8%) |
| R15 arm C configs manifest | `a9e47bd6ef13fb237ec1eb44a83f458497e613d01e4564cc4421914a2a44d01d` |
| R15 arm C configs `manifest.sha256` | `0ac40f86f687c63888887268151889189a4e749a3e7122a65ad83de400de5be0` |
| P1 arm C config | `e99d1a17402c6e828365b828a53d975bbafcedca2e9074521467fecaa0b40a83` |
| P2 arm C config | `78c705becb5951173add3e38e8d682f900b833063f553bef6ca1325d867c033a` |
| P3 arm C config | `fa840b03d216cbfdd4098d13414937394d96c2051b635c72fc890297a17c2438` |
| P4 arm C config | `d127a2c87a149fb79697afd48a3ff14816b8c06eaed9a67ff6804d62d60c2156` |
| P5 arm C config | `cf424ab570410de5186b1c6979ada7e5499693713b59e6415223563c0dfffda5` |
| Run order `tests/benchmark/m5/run-order.csv` | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| R15 runner `scripts/m5/run-measured-r15.py` | `ea5827d64af8fb17cbb423f353bafd3db6b2d0b9602e0fd036a44404ae4dd8cb` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Arm C config renderer `scripts/m5/render_arm_c_configs.py` | `2fe67c74ea837b960fdf383d41d37f0ea273a0fda2595790007a180a8175cb50` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R15.md` | `3b92dd2368591e028244b3f83df5fc488eddf8ac03f7d94aff51b7e53edeb631` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Arm B script | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Host `vibe` | `92bec7f955ed083af6d3f342fbd4cf4e46c391f2309bed7320d1e549cdc9bc6f` |
| Guest controller `vibe-phaseb-linux-arm64` | `5225deb1e4b02e57c9f0d2e56634f3c15edd262493c379c153e093c9c2831435` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Clean-candidate gate log | `120aa1d46e6fcf6abf87166ca8ba61a691a4154b45ae627889f45f3dc133444b` |
| Clean-candidate `make check-live` log | `cbf829988cc97d8f3cfea2d94cbb4552118700de033e5eab65b80fa95a160561` |
| Clean-candidate `make dist` log | `f51e2e40cb9decac854ba7e16493149a62bd799cc4c9ce6170037d7da263b8d0` |
| Clean-candidate dist `SHA256SUMS.txt` | `7603e46e3f9486950aec288f327f21b5c32b03837bf691139a6a14830cbef022` |
| Canary oracle result JSON | `fc935448273ea310f06507aba802ce72dd8ae16cba6e80598508bc55ad7d9dc4` |

Evidence root: `~/AIorchestrator/m5-freeze-r15/20261219T132623Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-47b17db` and
`build-47b17db`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r15`.

## Root cause and source correction

The old `relay_hash` `4a45a625…a83d` was the SHA-256 of the R12 relay Linux
ARM64 recorded in [M5-FREEZE-R12](M5-FREEZE-R12.md); R13/R14 configs were
copied from the R12 static set changing only `campaign_id`, so the old value
entered their manifests. The actual R14/R15 relay binary built from
`8c4fde1`/`47b17db` is `be031bd7…5fb`; the slot-3 fixture binary hash matched
it, while the R14 config did not, causing fail-closed rejection before provider
calls.

R15 adds tracked `scripts/m5/render_arm_c_configs.py`, which derives
`relay_hash` directly from the actual relay binary passed to it (and writes
P1–P5 + manifest + manifest.sha256), plus `scripts/m5/arm_c_preflight.py`
with regression test `TestArmCPreflightRejectsWrongRelayHash`. The R15 runner
calls the validator in `verify_preflight` over all P1–P5 configs against the
frozen relay digest before initialization or any slot/provider call. R14
partial evidence remains preserved and is never resumed.

## Host, runtime, models and configs

OpenCode CLI `1.18.34` (wrapper SHA-256 `7b63b34f…69eea`); Podman `6.2.0`; Go
`1.27.5`; developer/verifier image digests and tar digests unchanged; models Y
`opencode-go/deepseek-v4.1-flash`, X/R `opencode-go/claude-haiku-5-5`, output
cap 8192; provider-default treatment. R15 configs differ from R14 only by
`campaign_id` and the derived `relay_hash`; budgets unchanged (`10.70 USD`
campaign, `3.21 USD` per-run, `100` requests / `3.21 USD`, `max_attempts=2`,
`max_wall_seconds=43200`, active-v2, 12h deadline). A/B stream cap 2 MiB; C
1 MiB normalized ceiling (I162), raw 64 MiB overall. Evaluator seal re-verified
unchanged (`7baffd04…a592`, signature good for francesco); pinned P1–P5
baselines unchanged.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r15` (new DB/fixtures; R13/R14/historical roots never reused) |
| Run IDs | `r15-s<slot>-<project>-r<repetition>-<arm>` |
| Slots / order | 45 immutable A/B/C slots; `run-order.csv` `c5df1c…` |
| Runner / stamp | `scripts/m5/run-measured-r15.py`; root `~/AIorchestrator/m5-measured-r15/20261219T132623Z` |
| Capacity | live preflight `>= 80 GiB`; slot floor `48 GiB`; retained `<= 31 GiB`; SQLite reserve `>= 10 GiB`; observed ~115 GiB free passes preparation check, re-check live before init/slot 1 |
| Podman policy | stopped default + exact stopped R12 only; no unknown/running machines; no active R12 processes; per-slot VMs `vibe-m5r15-s<NN>` (<=30 chars) |
| Helper | protected `~/AIorchestrator/m5-freeze-inputs/m5-init-authority` SHA-256 `8b1bbf68…c1049` |
| Configs | `~/AIorchestrator/m5-runtime/measured-configs-r15`; renderer-derived relay hash `be031bd7…5fb`; `arm_c_preflight` PASS |

## Approval status

**No R15 owner GO is recorded.** The owner must review this prospective package
and record a separate GO/NO-GO against its exact protocol/freeze/commit/helper/
runner/config digests. After any R15 GO: fresh non-counted provider USD probe
for both models and live capacity + Podman + arm C config preflight immediately
before slot 1 must pass; any failure blocks all slots. Release remains
NO-GO/withheld.
