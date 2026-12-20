# M5 R16 freeze record (prospective C-only two-slot validation package)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No owner GO is recorded for R16 and no measured slot is authorized by this
file.** R15 is closed/evaluated from existing artifacts (C failed 15/15; A/B
not rerun); R16 is a new targeted C-only check of I169 on fresh fixtures and
never reuses R15 fixtures, roots, slots or results. Release remains
**NO-GO / withheld**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R16 protocol body (digest line omitted) | `6cc4612873886a93137eb8a1fc64371a92c0da54d2ef56496c451eb89ca98741` |
| M5 R16 protocol file (EN) | `9bbf4cc0afb02a6ceb8458a2b10940ae0ca6beddd63fb0ac0da8dca24d612174` |
| Measured code candidate commit | `a4c29af2495e750de6c7005f24caf59f8e146d9b` (`a4c29af`; includes I169 `92767a3`, R15 outcome and R16 C-only caps/order/stop policy; clean gate GREEN, coverage `79.8%`) |
| R16 C-only run order `tests/benchmark/m5/run-order-r16-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R16 runner `scripts/m5/run-measured-r16.py` | `1a91fd9a84f116a2c6d9afcf673f5e9da35a2477f100522efa68862fa7f7932c` |
| R16 stop/cap policy `scripts/m5/c_only_policy.py` | `86ba406ae26e8c1dd7ccad75af312c82b6a315bf1c5952da3585e54a7f9e6095` |
| R16 policy tests `tests/c_only_policy_test.go` | `043531083e075c03d6e7119eef126ce0652f909e22f1b6686098df03c20aadef` |
| R16 budget bound test `internal/recovery/podmanruntime/c_only_budget_internal_test.go` | `fcdf8868644043723936748920a420b0d130d423d19bd15b1cc11546593eb9` |
| R16 arm C configs manifest | `6c2fc6bf759075a3a1f90bdfc32e3446f06959eed60d39c7d4b32ebd9bf35f5f` |
| R16 arm C configs `manifest.sha256` | `223c7fa2acea5cacfae855ec13563914a6efbf7f3fc2f46776391d10202f6bef` |
| P1 arm C config | `c13de00ab17f5756ea2566468126de2f7f9d65de7798ec90d496d577214472f4` |
| P2 arm C config | `98930d04d8277fd88a6eb4d6d8d9613b5fd6cfeab03e1c83c4eabae7c6ff9b43` |
| P3 arm C config | `ae7e0761801dfa53401d7805f4cb14b020b196c2ecb75172df21b7acc0e1ac6c` |
| P4 arm C config | `9773b939bb623952a6926fac99858b319b32d4e991498b657ecb3457c27a5270` |
| P5 arm C config | `0b79c9f70e0157323d5650d7c391e17afe47dee9b3fdba60eafc0dd070cf485e` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Arm C config renderer `scripts/m5/render_arm_c_configs.py` | `2fe67c74ea837b960fdf383d41d37f0ea273a0fda2595790007a180a8175cb50` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R16.md` | `0173236c6750e34e0296f8f56fad6914c20ba9ef6f4cf0a7baca8412ffa82cfb` |
| Host `vibe` | `9bed073d8a261909c8fbe1807fb7fc1a3c3d3bc19aa4cfcaa35b73567f4d53ce` |
| Guest controller `vibe-phaseb-linux-arm64` | `e85dd2d8dc156ae5856f11fa4012e5526cdede93663ae78496f32561c2e8941a` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean-candidate gate log | `5b2cf139c87f5fa457b9fd1545cb908f332b568d18c58169199fbe0188a5ee7d` |
| Clean-candidate `make check-live` log | `1984938c0a63a1e06261e21ab88b99219f580ae3be5ac03bf0c21b9fec046ddd` |
| Clean-candidate `make dist` log | `b2f123052086bebc04ebcbe022e0e2e563053f0a8737098e46884c31d211f90b` |
| Clean-candidate dist `SHA256SUMS.txt` | `b4ae6f25b3496616f7900569b2cc4daf53dc947866cb7bce8d8b0ad19fd3e937` |
| Canary oracle result JSON | `fc935448273ea310f06507aba802ce72dd8ae16cba6e80598508bc55ad7d9dc4` (8/8 critical mutants DETECTED) |

Evidence root: `~/AIorchestrator/m5-freeze-r16/20261220T000000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-a4c29af` and
`build-a4c29af`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r16`.
Baselines, evaluator seal/signature, `opencode` CLI, protected helper,
historical R12 VM and all R1–R15 evidence are unchanged.

## Scope and correction context

R15's 15 C failures were classified in [M5-R15-OUTCOME](M5-R15-OUTCOME.md):
12 were the shared campaign journal's historical container audit requiring a
disposed per-slot VM's containers in a fresh VM, fixed by I169 (`92767a3`);
2 were invalid planner output paths; 1 was a review attach/gateway 502. R16
does not rerun R15 or any A/B slot. It runs exactly two C slots
(`P1-R1-C` then `P2-R1-C`) on fresh fixture roots and fresh per-slot VMs to
exercise the cross-domain history transition. Product failure of slot 1
continues to slot 2 if a settled intent observed a container in slot 1's own
domain and no audit/unknown/incident/budget/infrastructure stop applies;
I169 is live-verified only when slot 2 passes historical admission and reaches
the execution-repository lifecycle. Later planner/relay/product defects are
recorded separately without starting A/B.

## Caps and configs

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r16` (new DB/root; R15 and historical roots never reused) |
| Run IDs | `r16-s<slot>-<project>-r<repetition>-<arm>` (`r16-s01-p1-r1-c`, `r16-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots: P1-R1-C then P2-R1-C; order digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r16.py`; root `~/AIorchestrator/m5-measured-r16/20261220T000000Z` |
| Campaign / per-run caps | `1.00 USD` global / `1.00 USD` per run; per-run <= global enforced; runner preflight checks model reservations (`0.557056` Haiku, `0.1081344` DeepSeek) fit both caps |
| Static arm C budget | `100` requests / `3.21 USD` config unchanged, effective campaign guard caps at `1.00 USD`; `max_attempts=2`, `max_wall_seconds=43200`, active-v2, C 1 MiB normalized ceiling (I162), raw 64 MiB |
| Deadline | 12-hour campaign timeout |
| Capacity | live preflight >= `80 GiB`; slot floor `48 GiB`; retained evidence <= `31 GiB`; one transient `20 GiB` VM at a time; SQLite/system reserve >= `10 GiB` |
| Podman policy | stopped default + exact stopped R12 only; no unknown/running machines; no active R12 processes; per-slot VMs `vibe-m5r16-s<NN>` (<=30 chars) |
| Configs | `measured-configs-r16`; rendered from frozen relay `be031bd7…5fb`, campaign `m5-measured-r16`, protocol version `M5-R16`; preflight PASS |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`); signed results go to protected store |

## Approval status

**No R16 owner GO is recorded.** The owner must review this prospective
package and record a separate explicit GO/NO-GO against its exact protocol
body/file, freeze record, candidate commit, binaries, helper, runner, policy,
configs, order, evaluator and capacity digests. After any R16 GO, a fresh
non-counted provider USD probe for both models and live capacity + Podman +
config/cap/order/preflight checks immediately before slot 1 must pass; any
failure blocks both slots. R16 authorizes at most two C slots and no A/B
measurement; release remains NO-GO.
