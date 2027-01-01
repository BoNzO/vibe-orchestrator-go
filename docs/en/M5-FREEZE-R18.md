# M5 R18 freeze record (prospective short C-only two-slot validation)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R18 owner GO is recorded and no measured slot or provider probe is
authorized by this file.** R17 remains preserved as stopped at slot 1 with
slot 2 pending and zero release effect; R16 remains a preflight failure with
zero slots. R18 uses new IDs/root/fixtures and a new probe; no historical
evidence or result is reused. Release remains **NO-GO / withheld**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R18 protocol body (digest line omitted) | `775b2b0dc65a2d53e9f814ea1c4a71ee631553f22c5899a74811c6b1886810e8` |
| M5 R18 protocol file (EN) | `d152753b1e08085ca3b652e5d7951620ffd681420a919c60dee513e39ca0dd3f` |
| Measured code candidate commit | `9bf06567be10b4081f0ede33f1e3d174162a5271` (`9bf0656`; I171 permission ask fix, explicit invalid-stream cause/diagnostic, policy v2, real R17 stream hermetic regression; clean gate GREEN, coverage `79.8%`) |
| R18 C-only run order `tests/benchmark/m5/run-order-r18-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R18 runner `scripts/m5/run-measured-r18.py` | `ac915e71cad95361877ad1d01cf9bd275cc49f7a4dd59d6cb479bd1af13af849` |
| R18 explicit-cause policy `scripts/m5/c_only_policy_v2.py` | `9ea08d0928626b09658d53aaf5311991bde89a17dc0a841b0749ca768a6122bc` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Updated arm C config renderer `scripts/m5/render_arm_c_configs.py` | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| R18 policy/package tests `tests/c_only_policy_test.go` | `ba635965dc7fe14cadb203d21324b3f089e56b45c1a11215e1a64bda50567e16` |
| Frozen CLI permission-loop live test `tests/live/permission_loop_test.go` | `552d367cf21e04f448eb327cc6fdaee21b4a3b5b61bc367ac6e0b0c76fef226e` |
| Captured R17 worker stream regression `internal/recovery/podmanruntime/testdata/r17-s01-worker-stream.jsonl` | `06dc54c8b5cd4ab92a868b860ee5bb6db87a414f9569a06163308057e4482cc7` (655478 bytes) |
| R18 arm C configs manifest | `be2a97000c75b1d91659e14fa949083c38d6438f3b5a0941ae29fee131a792fb` |
| R18 arm C configs `manifest.sha256` | `71328eeef8bbd51c8a9d704d6b72c1622b039963d52250241787efaff7c91083` |
| P1 arm C config | `02d24a97820cff07d636e9cbfba925e76e34cabd2bc07abd831f895d5ceff96c` |
| P2 arm C config | `ce7c8f59a12e747c056c9906085313e9bb6b0a59aba23394d037dcef03f61e5d` |
| P3 arm C config | `9148c0bfd63e9ae2bcf3dd8e385784e28ff87556bf2e24128143fc9ac6fe66d3` |
| P4 arm C config | `997235c06a0034022c7b807f7fd03ffa8af8c8c24f7da79fcc2e4a1b032fa1d4` |
| P5 arm C config | `db337f0cb54d1a528b1767ce1ada4e82d2de875b05a61391242550a85f3d89d8` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R18.md` | `f7adf1548ab888ede0afa1072b4a1ad00e4ea99587a66f36080a574a32a2c756` |
| Host `vibe` | `d4fd711a52a8b62b72ccfe631e8db6b6601075ec7456e380356e28ae7fc42892` |
| Guest controller `vibe-phaseb-linux-arm64` | `c74ae7d9cdc591ffda0325aebdd02e1723bf05f98918a8f7f9d9d3642ea3236c` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Persistent baseline validation record | `26070b222716849ed281687553be9a5e274a9aeae22e8b9f60d76efd79c01127` |
| Local no-provider preflight record before new GO | `1282c8c85dc258d216f4f80ab3caf9637869197ee6d49ab7edaf0f34bc7fd6e6` |
| Clean-candidate gate log | `cb3b500adc02916349a2ca37f7a6e3be973530e966f8e0b07be9fba191d32eab` |
| Clean-candidate `make check-live` log | `75568be4035d550db8d42bb195b035e959a315752cc04739a7f95e5df86b5c61` |
| Clean-candidate `make dist` log | `174118dec33595f3ce8f3ed2080fc94df677e0951baf9bf2143a9fb05e9fcae9` |
| Clean-candidate dist `SHA256SUMS.txt` | `9cf7de9c5d3c54d00540672bcf6a8e51f3fac8d9b87719b0a2df9f434fcbd229` |
| Canary oracle result JSON | `fc935448273ea310f06507aba802ce72dd8ae16cba6e80598508bc55ad7d9dc4` (8/8 critical mutants DETECTED) |

Evidence root: `~/AIorchestrator/m5-freeze-r18/20261220T120000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-9bf0656` and
`build-9bf0656`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r18`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; commits/trees/locked files clean verified). R15/R16/R17/R12 and
historical evidence remain unchanged.

## Defect and source correction

R17 slot 1 ended with worker stdout containing 22 `step_finish` events all
with reason `tool-calls` and exit 0 after the model read outside the
workspace; frozen-OpenCode mock reproduction showed the built-in
`external_directory: ask` permission is auto-rejected in non-interactive
`opencode run`, and the CLI then breaks the loop and exits 0 with last step
`tool-calls`. I171 fixes the worker configuration to explicitly deny
`external_directory` and `doom_loop` (normal tool error, loop continues to
terminal `stop`), keeps fail-closed containment of any incomplete exit-0
stream with exact raw stdout preservation and precise cause/diagnostic
(`exit 0 with last step tool-calls` plus parser detail and bounded stderr),
and adds policy v2 that classifies the inner cause rather than the
`guest authority session` wrapper. Hermetic regression uses the exact R17
worker stream (`06dc54c8…2cc7`), a permission config test, the frozen-CLI
mock-provider check-live reproduction, policy v2 explicit-cause/two-slot
transition tests, and the existing per-slot fresh-domain I169 audit tests.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r18` (new DB/root; R17/R16/historical roots never reused) |
| Run IDs | `r18-s<slot>-<project>-r<repetition>-<arm>` (`r18-s01-p1-r1-c`, `r18-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots: P1-R1-C then P2-R1-C; order digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r18.py`; root `~/AIorchestrator/m5-measured-r18/20261220T120000Z` |
| Campaign / per-run caps | `1.00 USD` global / `1.00 USD` per run; model reservations `0.557056` Haiku / `0.1081344` DeepSeek validated <= caps |
| Deadline | `2 hours` (short trial) |
| Static arm C budget | `100` requests / `3.21 USD` config unchanged; campaign guard enforces `1.00 USD` caps; `max_attempts=2`, `max_wall_seconds=43200`, active-v2, C 1 MiB ceiling (I162), raw 64 MiB |
| Capacity | live preflight >= `80 GiB`; slot floor `48 GiB`; retained <= `31 GiB`; one transient `20 GiB` VM at a time; SQLite reserve >= `10 GiB` |
| Podman policy | stopped default + exact stopped R12 only; no unknown/running machines; no active R12 processes; per-slot VMs `vibe-m5r18-s<NN>` |
| Baselines | persistent `~/AIorchestrator/m5-baselines-20261220`; exact commits/trees/files/clean status; no `/private/tmp` |
| Configs | `measured-configs-r18`; rendered with persistent `baseline_root`, campaign `m5-measured-r18`, protocol `M5-R18`, relay `be031bd7…5fb`; arm C preflight PASS |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`); signed results go to protected store |

## Approval status

**No R18 owner GO is recorded.** The owner must review this prospective
package and record a new explicit GO/NO-GO against this exact protocol/freeze/
candidate/binaries/helper/runner/policy/order/config/baseline/evaluator
digests. R17's prior GO or probe cannot be reused. All local no-provider
checks passed before any new GO; after a new GO a fresh R18 non-counted
provider USD probe for both models and live capacity + Podman + config/
baseline/order/cap/preflight checks immediately before slot 1 must pass; any
failure blocks both slots. R18 authorizes at most two C slots and no A/B
measurement; release remains NO-GO.
