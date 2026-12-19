# M5 R14 owner decision — GO for complete D65 A/B/C measurement

Status: final owner decision recorded on 2026-12-19. **GO** for the complete
45-slot A/B/C measured campaign `m5-measured-r14` on measured code commit
`8c4fde13386d9ba88138e5e599ab5354e3584f5c` (`8c4fde1`) under the frozen R14
protocol, freeze, configs, rebuilt protected helper, binaries, preflight
policy, evaluator, baselines and runner below. R13 remains a closed failed
preflight attempt with zero measured slots and zero campaign DB. Release remains
**NO-GO / withheld** until complete independent D65 results are evaluated and a
separate owner sign-off.

## Recorded owner decisions

1. **R14 GO:** authorize all 45 measured slots (P1–P5 × three repetitions ×
   arms A/B/C) in the frozen 45-slot order, campaign `m5-measured-r14`, run IDs
   `r14-s<slot>-<project>-r<repetition>-<arm>`, on candidate `8c4fde1` and the
   exact R14 artifacts below. Historical campaigns, R13 failed attempt and
   previous GOs do not authorize R14.
2. **Provider spend authorized:** campaign ceiling **10.70 USD**, per-run
   ceiling **3.21 USD**, provider budget `100` requests / `3.21 USD` per arm C
   run, twelve-hour campaign deadline, plus the non-counted USD metering probe
   after this GO. Missing/unverifiable cost stays unknown and fails closed; no
   spend may exceed the recorded ceilings.
3. **Mandatory gates before slot 1:** (a) fresh non-counted direct provider
   USD probe for both `opencode-go/deepseek-v4.1-flash` and
   `opencode-go/claude-haiku-5-5` showing positive `usage.opencode.list_cost`
   under `go`/`go-plus` and `cost=0` separately; (b) live capacity preflight
   >= 80 GiB free plus R14 Podman policy allowing only stopped
   `podman-machine-default` and exact stopped historical R12 VM, rejecting
   unknown/running machines and active R12 processes. If either gate fails no
   measured slot starts.
4. **R12 VM and retention:** the exact historical R12 VM remains stopped and
   preserved, never removed or modified by R14; helper lives under protected
   `~/AIorchestrator/m5-freeze-inputs/` with new digest; compact retention
   policy stays as registered. No further cleanup/VM action is part of this GO.
5. **Release separation:** this GO authorizes measurement only. Release
   remains NO-GO until complete independent D65 evaluation and a separate owner
   decision; no threshold is waived or revised.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code commit | `8c4fde13386d9ba88138e5e599ab5354e3584f5c` |
| Freeze package docs commit | `bc4e3f7` |
| Protocol body SHA-256 | `60ee7122eed33f6fd3b0e87cde8b51257dcc98887cf04f6b44fe5c6c6c39f3bc` |
| Protocol file EN SHA-256 | `cbe6b934e30cebfcaba0a82a1ff0e01963bbf83c689b0f558ed72647ead69ce4` |
| Freeze record EN SHA-256 | `6e11e71e70fa700e3b0c1805ce6e9055f49ca0a931715dec31121c935e6cade1` |
| Arm C configs manifest | `1d21dca30d95586ec97769dbc24c569624272564e37317776b66b9e7dfb53134` |
| Arm C `manifest.sha256` | `26ae5c99b107c8ba4c60abba54cfdd381133233e875e2e7a6cd3a01285d58637` |
| Run order `run-order.csv` | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Runner `scripts/m5/run-measured-r14.py` | `64a039afbf7c4d445a7b78ba5e8bcc193cca1b029bcbf5bcfcab4cc6bdb7c3c0` |
| Preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R14.md` | `8fed25bd03cbb684c28f89e1cb1071cb01b50949e167712b3fe1144b0cb9c5b3` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Arm B script | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Host `vibe` | `92bec7f955ed083af6d3f342fbd4cf4e46c391f2309bed7320d1e549cdc9bc6f` |
| Guest controller | `5225deb1e4b02e57c9f0d2e56634f3c15edd262493c379c153e093c9c2831435` |
| Relay Linux ARM64 | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Rebuilt protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Helper source `cmd/m5-init-authority/main.go` | `4c515953c625374b0addad89cf002a07a122618d9d81e7e39d5da7d9d23a78c2` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, verified) |
| Campaign / run IDs | `m5-measured-r14` / `r14-s<slot>-<project>-r<repetition>-<arm>` |
| Budgets / deadline | `10.70 USD` campaign; `3.21 USD` per-run; 12-hour deadline |

Preparation records: [M5-PROTOCOL-R14](M5-PROTOCOL-R14.md),
[M5-FREEZE-R14](M5-FREEZE-R14.md),
[M5-CAPACITY-PLAN-R14](M5-CAPACITY-PLAN-R14.md),
[M5-R13-PREFLIGHT-FAILED](M5-R13-PREFLIGHT-FAILED.md),
[M5-RETENTION-REGISTER](M5-RETENTION-REGISTER.md).

This decision authorizes measurement only; release remains NO-GO.
