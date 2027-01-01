# M5 R14 partial measurement result — closed/blocked after four executed slots

Status: closed as **partial/blocked**, 2026-12-19. Campaign `m5-measured-r14`
was not resumed or completed and must not be used to complete the D65
benchmark. R13 remains a failed preflight attempt. Release remains **NO-GO /
withheld**.

## Preserved R14 outcome

Root: `~/AIorchestrator/m5-measured-r14/20261219T113615Z` (preserved intact).

| Metric | Value |
|---|---:|
| Scheduled slots | 45 |
| Executed terminal slots | 4 (slots 1–4) |
| Completed | 3 — `r14-s01-p1-r1-a`, `r14-s02-p1-r1-b`, `r14-s04-p2-r1-b` |
| Failed | 1 — `r14-s03-p1-r1-c` |
| Pending | 41 (unexecuted, unvalued) |
| Observed calls | 117 |
| Observed cost | 0.15322419 USD |
| Unknown calls | 0 |
| R12 VM | stopped/preserved unchanged |

## Failure cause established

`relay_hash` in the R13/R14 configs was `4a45a62548681241630422ea9903beb5938f9393aed2e6019f79626e73aaa83d`,
the SHA-256 of the R12 relay Linux ARM64 recorded in
[M5-FREEZE-R12](M5-FREEZE-R12.md). R13/R14 config rendering had copied the R12
static configs and changed only `campaign_id`; it did not re-derive
`relay_hash`. The R14 relay binary actually built from candidate `8c4fde1` and
placed in the slot-3 fixture is
`be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb`, so the
launcher rejected it before planning or provider calls. The runner was stopped
before further C slots; R14 is preserved as a distinct partial result, never
rescored or resumed.

R15 fixes the source of the configuration with a tracked renderer deriving
`relay_hash` from the actual relay Linux ARM64 binary and adds a preflight
validator/test over all P1–P5 arm C configs. See
[M5-PROTOCOL-R15](M5-PROTOCOL-R15.md) and
[M5-FREEZE-R15](M5-FREEZE-R15.md).
