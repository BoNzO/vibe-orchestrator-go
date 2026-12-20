# M5 R17 freeze record (prospective C-only two-slot validation, persistent baselines)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R17 owner GO is recorded and no measured slot or provider probe is
authorized by this file.** R16 remains closed as a preflight failure with zero
slots and no `state.db` ([M5-R16-PREFLIGHT-FAILED](M5-R16-PREFLIGHT-FAILED.md));
R16 IDs, roots, fixtures and its post-GO probe are never reused. Release
remains **NO-GO / withheld**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R17 protocol body (digest line omitted) | `bfe85108dd4cb98c70fee6ad81417b189e721cd63ef12fa7443ec325d86cfef3` |
| M5 R17 protocol file (EN) | `7d6fdd8767aa53b705a0d0b523e9c467bf2ecb1a705127ede35882c20715cace` |
| Measured code candidate commit | `4849345c24efd87acd8e59565997483fda05c869` (`4849345`; includes I169 `92767a3`, R16 stop/cap policy, persistent baseline preflight/renderer and I170 tests in `2cab312`, plus R17 C-only run order; clean gate GREEN, coverage `79.8%`) |
| R17 C-only run order `tests/benchmark/m5/run-order-r17-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R17 runner `scripts/m5/run-measured-r17.py` | `322885ba3ac5a3f2da277505ba6247677eb799a1b52f5698a3a16c15baff0fb5` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Updated arm C config renderer `scripts/m5/render_arm_c_configs.py` | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| R16/R17 stop/cap policy `scripts/m5/c_only_policy.py` | `86ba406ae26e8c1dd7ccad75af312c82b6a315bf1c5952da3585e54a7f9e6095` |
| R16/R17 policy tests `tests/c_only_policy_test.go` | `e4b481ff1afb965bf93c85e994026ed0362508568b6df69fb5bc9e2bcb0793f0` |
| Persistent baseline regression tests `tests/baseline_preflight_test.go` | `7d33b8167102a55f743e13ac3b9ea4e6674f55b66c76d8a8f02cebf0e4fd06d3` |
| R16 budget bound test `internal/recovery/podmanruntime/c_only_budget_internal_test.go` | `fcdf8868644043723936748920a420b0d130d423dde19bd15b1cc11546593eb9` |
| R17 arm C configs manifest | `1e872fa8282fbe32cc117ffc6a894dfe9e7589c7ca3f32dc6abd60fce1abb1de` |
| R17 arm C configs `manifest.sha256` | `2241cee2788ff3c3cbbb02cdd0e29d7878073dc87a40025a0e0ee24ef70f44ac` |
| P1 arm C config | `fd6553f2e747fb19f356641e7396f889366105cdfb214b59bccfc297ffed1525` |
| P2 arm C config | `9ae2c2d6e1936a74402138550788055a50c0946f918c4f18c55f043c2de8a520` |
| P3 arm C config | `a2a47f77036e47e99309e017f1c52b133f1169f255499c0a3becbc832c57f97d` |
| P4 arm C config | `57503cfb359da96e59aa6b01578be874272f733c10f6a34066a42aee451abddc` |
| P5 arm C config | `5b0ec5b5ecc4b40ede3c74d1dbaebf7b87b0f235da615fe0a6bec6ac9140d35a` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R17.md` | `ca98249f22f9a3334e2deae4bda727adf43d6aa8623ac4aff7c42ff3367dad98` |
| Host `vibe` | `9bed073d8a261909c8fbe1807fb7fc1a3c3d3bc19aa4cfcaa35b73567f4d53ce` |
| Guest controller `vibe-phaseb-linux-arm64` | `e85dd2d8dc156ae5856f11fa4012e5526cdede93663ae78496f32561c2e8941a` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Persistent baseline validation record | `26070b222716849ed281687553be9a5e274a9aeae22e8b9f60d76efd79c01127` |
| Baseline P1 suite log | `9b33f1c4426c8632f57ebd4bd84359d7f5eb669e58797e6a596317bfdb17bb19` |
| Baseline P2 suite log | `99e5f5670cc697088af6023ae93f5197212da047a73f84f53c469cda2db159ae` |
| Baseline P3 suite log | `40f789030f92fd5d9d07ffee5d6284b23fb0ab0f5f35d9d11551d3666fe82acb` |
| Baseline P4 suite log | `0e657aad2d28e3410bd000f402b581c7a7d10a172ee972cae66f945c78030f5f` |
| Baseline P5 suite log | `23977385a81b4530e740cf8bec2033cb7fd422d9ce7ba7655406625c8f116abd` |
| Clean-candidate gate log | `1c9f20c6640ed053d911b0dfbf8228485f27d68a772f49762b79d5d6eedabcb6` |
| Clean-candidate `make check-live` log | `f9da193be5994cea9a0b6227dcf3715390a68fabb1523da6ec35d3c0eac9a13d` |
| Clean-candidate `make dist` log | `45bea27b73165fabda4214b96d8cd1c990d979af00b809da62cf0784ce64e16a` |
| Clean-candidate dist `SHA256SUMS.txt` | `b0c405df9367f27fe8160e3f846800a3af3d03bfa09210bcd3885f1f9305592c` |
| Canary oracle result JSON | `fc935448273ea310f06507aba802ce72dd8ae16cba6e80598508bc55ad7d9dc4` (8/8 critical mutants DETECTED) |
| Local no-provider preflight record before new GO | `c8e4eb11a2a634d1139f9cc2f65331d1c3146c585f50ef0ca2f6b6d2e13d0e37` |

Evidence root: `~/AIorchestrator/m5-freeze-r17/20261220T000000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-4849345` and
`build-4849345`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r17`.
Persistent baselines: `~/AIorchestrator/m5-baselines-20261220` (`p1` P1
`3618890…161` / tree `ce6382f…064`; `p2` P2 `836b87a…325b` / tree
`4b7651d…d34`; `p3b` P3 `1a14891…a41` / tree `543f55f…931`; `p4` P4
`90cdcde…1c8` / tree `8f78cbb…d7f`; `p5` P5 `bf11267…454` / tree
`5494f89…8de`), all locked file hashes and clean status verified; original
baseline suites pass. R15/R16/R12, evaluator seal/signature, OpenCode,
protected helper and historical evidence are unchanged.

## Correction context

R16 was blocked before slot 1 because its baselines lived under ephemeral
`/private/tmp` and were missing metadata/worktree files at live preflight
([M5-R16-PREFLIGHT-FAILED](M5-R16-PREFLIGHT-FAILED.md)). R17 reconstructs the
same pinned P1–P5 commits/trees in persistent
`~/AIorchestrator/m5-baselines-20261220`, adds I170 baseline preflight (missing,
incomplete, dirty, wrong-path or `/private/tmp` baselines rejected before any
output/manifest or provider call; valid pinned baselines pass), records
`baseline_root` in the rendered manifest and validates config baseline pins.
R17 keeps the same two-slot C-only design, stop/continue policy, caps and
I169 live-verification criteria as R16; R16 IDs/probe are not reused. All local
no-provider checks passed before any new owner GO; no R17 provider probe has
been made.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r17` (new DB/root; R16 and historical roots never reused) |
| Run IDs | `r17-s<slot>-<project>-r<repetition>-<arm>` (`r17-s01-p1-r1-c`, `r17-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots: P1-R1-C then P2-R1-C; order digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r17.py`; root `~/AIorchestrator/m5-measured-r17/20261220T000000Z` |
| Campaign / per-run caps | `1.00 USD` global / `1.00 USD` per run; runner preflight validates model reservations (`0.557056` Haiku, `0.1081344` DeepSeek) fit both caps |
| Static arm C budget | `100` requests / `3.21 USD` config unchanged; effective campaign guard caps `1.00 USD`; `max_attempts=2`, `max_wall_seconds=43200`, active-v2, C 1 MiB normalized ceiling (I162), raw 64 MiB |
| Deadline | 12-hour campaign timeout |
| Capacity | live preflight >= `80 GiB`; slot floor `48 GiB`; retained evidence <= `31 GiB`; one transient `20 GiB` VM at a time; SQLite/system reserve >= `10 GiB` |
| Podman policy | stopped default + exact stopped R12 only; no unknown/running machines; no active R12 processes; per-slot VMs `vibe-m5r17-s<NN>` (<=30 chars) |
| Baselines | persistent `~/AIorchestrator/m5-baselines-20261220`; exact commits/trees/files/clean status; no `/private/tmp` |
| Configs | `measured-configs-r17`; rendered with persistent `baseline_root`, campaign `m5-measured-r17`, protocol version `M5-R17`, relay `be031bd7…5fb`; arm C preflight PASS |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`); signed results go to protected store |

## Approval status

**No R17 owner GO is recorded.** The owner must review this prospective
package and record a new separate explicit GO/NO-GO against this exact
protocol/freeze/candidate/binaries/helper/runner/order/config/baseline/evaluator
digests. R16's prior GO or probe cannot be reused. After any R17 GO a fresh
non-counted provider USD probe for both models (new R17 evidence) and live
capacity + Podman + config/baseline/order/cap/preflight checks immediately
before slot 1 must pass; any failure blocks both slots. R17 authorizes at most
two C slots and no A/B measurement; release remains NO-GO.
