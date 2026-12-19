# M5 R13 owner decision — GO for complete D65 A/B/C measurement

Status: final owner decision recorded on 2026-12-19. **GO** for the complete
45-slot A/B/C measured campaign `m5-measured-r13` on measured code commit
`7df7bb198e14decc65810e33b3888c5d623b2d5f` (`7df7bb1`) under the frozen R13
protocol, freeze, configs, binaries, evaluator, baselines and runner below.
Release remains **NO-GO / withheld** until complete independent D65 results are
evaluated and a separate owner decision records acceptance.

## Recorded owner decisions

1. **R13 GO:** authorize all 45 measured slots (P1–P5 × three repetitions ×
   arms A/B/C) in the frozen 45-slot run order, campaign `m5-measured-r13`,
   run IDs `r13-s<slot>-<project>-r<repetition>-<arm>` on code candidate
   `7df7bb198e14decc65810e33b3888c5d623b2d5f` and the exact frozen artifacts
   below. Previous GOs do not authorize R13.
2. **Provider spend authorized:** campaign ceiling **10.70 USD**, per-run
   ceiling **3.21 USD**, provider budget 100 requests / 3.21 USD per arm C
   run, twelve-hour campaign deadline, plus the non-counted USD metering probe
   required after this GO. Missing/unverifiable cost remains unknown and fails
   closed; no spend may exceed the recorded ceilings.
3. **Mandatory gates before slot 1:** (a) one non-counted direct provider USD
   probe per model (`opencode-go/deepseek-v4.1-flash` and
   `opencode-go/claude-haiku-5-5`) must show `usage.opencode.list_cost`
   present and positive under the Go allowance, with `usage.cost=0` recorded
   separately; (b) live capacity preflight (`disk_guard_d65.require_preflight`,
   >= 80 GiB free) must pass immediately before the first slot. If either gate
   fails, no measured slot may start.
4. **Retention and historical evidence:** compact historical retention policy
   `docs/en/M5-RETENTION-REGISTER.md` and its Group 1 removal remain as
   recorded; R1–R12 evidence, signed verdicts, evaluator seal, R12 VM and all
   R13 inputs remain preserved. No further cleanup or VM action is part of
   this GO.
5. **Release separation:** this GO covers measurement only. Release acceptance
   requires complete independent D65 evaluation and a separate owner decision;
   no threshold is waived or revised.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code commit | `7df7bb198e14decc65810e33b3888c5d623b2d5f` |
| Freeze package docs commit | `c7c66f3` (reviewed in `ebd94e3`; later retention docs commits `6077840`, `c5b2f84` do not change code/binaries/frozen artifacts) |
| Protocol body SHA-256 | `61da0d9f4965bc9139dbbc3d3a91bb2039341e57cd1c8a19c84240fcd53de939` |
| Protocol file EN SHA-256 | `b55bff7f65e970865fcc8782b44dee24cacbdcb61a1c070a28e2d8585798c652` |
| Freeze record EN SHA-256 | `b982e214e21366cffb327c09573b398350eb57c12fb3d570228ab5ce62a5bf0b` |
| Arm C configs manifest | `2745dbde6589074da3f7cb64864a7bc65ab3da0cb6c174633f818cf28f593c98` |
| Arm C `manifest.sha256` | `c5ab8a7fa45c256c547d72a9a615d68fc46a2e1f74b410ae1e218d65193d1921` |
| Run order `run-order.csv` | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Runner `scripts/m5/run-measured-r13.py` | `32e199d31bda54291623f8f02225b7a263c3bdc1847ed6010a8dff45bca70f13` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-D65.md` | `7b6041303e185ac23ecebeaeaba71695ba2dafb04a717a9020f88c27578fb531` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Arm B script | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Host `vibe` | `92bec7f955ed083af6d3f342fbd4cf4e46c391f2309bed7320d1e549cdc9bc6f` |
| Guest controller | `5225deb1e4b02e57c9f0d2e56634f3c15edd262493c379c153e093c9c2831435` |
| Relay Linux ARM64 | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, verified) |
| Campaign / run IDs | `m5-measured-r13` / `r13-s<slot>-<project>-r<repetition>-<arm>` |
| Budgets / deadline | `10.70 USD` campaign; `3.21 USD` per-run; 12-hour deadline |

Preparation records: [M5-PROTOCOL-R13](M5-PROTOCOL-R13.md),
[M5-FREEZE-R13](M5-FREEZE-R13.md),
[M5-CAPACITY-PLAN-D65](M5-CAPACITY-PLAN-D65.md),
[M5-R13-PREFLIGHT-REVIEW](M5-R13-PREFLIGHT-REVIEW.md),
[M5-RETENTION-REGISTER](M5-RETENTION-REGISTER.md).

This decision authorizes measurement only; release remains NO-GO.
