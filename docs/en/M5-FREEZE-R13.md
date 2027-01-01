# M5 R13 freeze record (prospective complete D65 A/B/C package)

Status: prospective freeze package prepared for owner review on 2026-12-19.
**No owner GO is recorded and no measured run is authorized.** Release remains
**NO-GO / withheld** independently of this package; even if the owner later
authorizes R13, release acceptance depends on complete independent D65 results
and separate owner sign-off. Historical R1–R12 evidence, pending slots,
unknown reservations, fixtures, signed results/baselines remain closed and
immutable. No real provider call was made during preparation.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R13 protocol body (digest line omitted) | `61da0d9f4965bc9139dbbc3d3a91bb2039341e57cd1c8a19c84240fcd53de939` |
| M5 R13 protocol file (EN) | `b55bff7f65e970865fcc8782b44dee24cacbdcb61a1c070a28e2d8585798c652` |
| Code candidate commit | `7df7bb198e14decc65810e33b3888c5d623b2d5f` (D46/D53–D64 controls I163–I168 + canary oracle, I161–I162 and I153–I160; clean gate GREEN coverage `80.0%`, floor `79%`) |
| M5 R13 arm C configs manifest | `2745dbde6589074da3f7cb64864a7bc65ab3da0cb6c174633f818cf28f593c98` |
| M5 R13 arm C configs `manifest.sha256` | `c5ab8a7fa45c256c547d72a9a615d68fc46a2e1f74b410ae1e218d65193d1921` |
| P1 arm C config | `654f0dd7cfde2c5e81be99ccda259d2a99892436f79b5ce2a1aaa1a3c6a083a7` |
| P2 arm C config | `7802d868075ecde8a2c054700dc5866909154b6080d072f9c6c4846630369d5c` |
| P3 arm C config | `80acbb037e717f01c04f294f69301ce63ee68fdb77a63e116fce7682d029ea8a` |
| P4 arm C config | `3727fb269e63675854a138573213c38cc1263913d9e7dc84e71d88f286b0023d` |
| P5 arm C config | `60b72fee0a1221242034e1171dc72db4ec954b20c05af602295d95c935786ecc` |
| 45-slot run order `tests/benchmark/m5/run-order.csv` | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Runner `scripts/m5/run-measured-r13.py` | `32e199d31b54291623f8f02225b7a263c3bdc1847ed6010a8dff45bca70f13` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-D65.md` | `7b6041303e185ac23ecebeaeaba71695ba2dafb04a717a9020f88c27578fb531` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Arm B visible-check script `scripts/m5/arm-b-visible-check.sh` | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Host `vibe` (built from clean `7df7bb1`) | `92bec7f955ed083af6d3f342fbd4cf4e46c391f2309bed7320d1e549cdc9bc6f` |
| Guest controller `vibe-phaseb-linux-arm64` | `5225deb1e4b02e57c9f0d2e56634f3c15edd262493c379c153e093c9c2831435` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Fixture authority helper `m5-init-authority` | `b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd` (unchanged) |
| Clean-candidate gate log | `6b6f6a540b4602224e563fa16a538fedfc175f208f1eb34f48fdabde8fe2bc44` (GATE GREEN, coverage 80.0%) |
| Clean-candidate `make check-live` log | `896a46a62d6ab8ec96333ea0fa0417b3a83caae0a68847b1cbb5bfb7dd48c2f8` (pass with pinned OpenCode 1.18.34 + local mock provider) |
| Clean-candidate `make dist` log | `5cac484a332d7ec0f5a1c16f82914da53f66d86062c071c71e1baa2869c87959` |
| Clean-candidate dist `SHA256SUMS.txt` | `7f8736e1609f60a674c0c744a35bd113393d8cbd0a0b8218d3eacb54a2bba406` (six targets) |
| Canary oracle result JSON | `fc935448273ea310f06507aba802ce72dd8ae16cba6e80598508bc55ad7d9dc4` (8/8 critical mutants DETECTED) |
| Pre-GO check transcript | `a6f04d6f627a71689111e666dfcc52b77685bb11e45582a881700ec7eff9a228` |

## Sealed evaluator and unchanged baselines

Evaluator package `~/AIorchestrator/m5-protected` was re-verified unchanged:
manifest `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592`,
signature verification `Good "m5-protected" signature for francesco` with
ED25519 key `SHA256:9bsxLSqDr6ofWsxZ3yiS2LswtybDBglBWrjU1v9NTWc`; all five
protected test files, rubric and runner scripts matched `seal/manifest.sha256`
(see [M5-EVALUATOR-FREEZE](M5-EVALUATOR-FREEZE.md)). Historical signed results
in `results/` remain untouched; no new signed result exists for R13.

Baseline commits and trees re-verified clean and unchanged from
[M5-BASELINE-LOCK](grill/M5-BASELINE-LOCK.md); external P1–P5 reference fixes
are not benchmark baselines:

| Project | Baseline commit | Baseline tree | Clean |
|---|---|---|---|
| P1 | `361889026b2c39504cce1982bcc084b49ceba161` | `ce6382f73d20f8515afa75871bfe3ec4f5d0c064` | yes |
| P2 | `836b87a4b7edecebc8eee56438a11db778cc325b` | `4b7651d4785e04d3eafa2a3ed6c471a3e19f0d34` | yes |
| P3 | `1a14891bd27d46d4bacbe1164493d2d6ce4a4a41` | `543f55f836e58d97ab834508ec1e59dc331ba931` | yes |
| P4 | `90cdcde2a969a5a9f176f9116bfe7e91b153c1c8` | `8f78cbba8e7bf75780efb18666ee1d7887145d7f` | yes |
| P5 | `bf11267da93ebdf53a9722c940d497be97d94454` | `5494f89624369085a4ef4aa444f4ca9d183f78de` | yes |

## Host, runtime, models and configs

OpenCode CLI `1.18.34` (wrapper SHA-256
`7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea`);
Podman `6.2.0`; Go `1.27.5`; developer/verifier image digests and image tar
digests unchanged from R10/R11/R12 freeze; models Y
`opencode-go/deepseek-v4.1-flash`, X/R `opencode-go/claude-haiku-5-5`,
output cap 8192 tokens; provider-default treatment for non-exposed settings.
R13 arm C static configs live in
`~/AIorchestrator/m5-runtime/measured-configs-r13`; every config differs from
R12 only by `campaign_id` (`m5-measured-r13`); all verify against
`manifest.sha256`. Static C values: `provider_max_requests: 100`,
`provider_max_cost_usd: 3.21`, `max_attempts: 2`,
`max_wall_seconds: 43200`, `wall_semantics: active-v2`, `max_cost_usd: 1.0`,
`recovery_reserve_usd: 0.2`, dependency paths `go.mod`/`go.sum`.
A/B normalized stream ceiling remains 2 MiB; C uses prospective 1 MiB
normalized ceiling (I162), with raw 64 MiB ceiling in all arms.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r13` (new DB/fixtures; no historical reuse) |
| Run IDs | `r13-s<slot>-<project>-r<repetition>-<arm>` |
| Slots | 45 immutable A/B/C slots (15 each; 9 per project; 15 per repetition) |
| Order | `tests/benchmark/m5/run-order.csv` `c5df1c…` (45 unique ordered slots) |
| Budgets / deadline | `10.70 USD` campaign; `3.21 USD` per run; provider budget `100` requests / `3.21 USD`; 12-hour campaign deadline |
| Runner | `scripts/m5/run-measured-r13.py`, stamp `20261219T001222Z`, root `~/AIorchestrator/m5-measured-r13/20261219T001222Z` |
| Capacity | preflight `>= 80 GiB`; slot floor `48 GiB` (`--min-free-bytes 51539607552`); retained `<= 31 GiB`; SQLite reserve `>= 10 GiB`; one transient 20 GiB C-slot VM at a time; **current free space 27 GiB -> preflight BLOCKED** |
| Configs | `~/AIorchestrator/m5-runtime/measured-configs-r13` verified by `manifest.sha256` |
| Binaries | clean-built from `7df7bb1`: host `92bec7…`, guest `5225de…`, relay `be031b…` |

## Pre-GO verification outcome

The pre-GO check transcript `pre-go-checks.txt` under
`~/AIorchestrator/m5-freeze-r13/20261219T001222Z` records: clean candidate
clone `7df7bb1` clean before/after build; P1–P5 baseline commits/trees match
lock and clean; protected evaluator signature/manifest valid unchanged;
R13 configs verify and differ from R12 only by campaign ID, with budget,
attempt, deadline and model values unchanged; run order has 45 unique slots,
15 per arm, 9 per project, 15 per repetition and digest `c5df1c…`; capacity
preflight returns BLOCKED (free `28861177856` bytes vs required
`85899345920` bytes). No real provider call was made.

## Approval status

**No owner GO is recorded.** The owner must review this package and record a
separate GO/NO-GO against its exact protocol/freeze/commit/digests. Capacity
preflight must pass (free >= 80 GiB without deleting historical evidence) and
the post-GO non-counted provider USD probe must pass before any measured slot.
Release remains NO-GO/withheld and acceptance depends on complete independent
D65 results.
