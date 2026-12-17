# Risultati M5 recovery R1

Date: 2026-12-17. Candidate commit `63851a940b12e2bcd93ecf4235545afff360c83c`.

| Case | Original run ID | Verdict | Evidence summary |
|---|---|---|---|
| M5-R1 | `rec-r1c` | PASS | SIGKILL after durable plan material/config before approval; `awaiting_plan_approval`, same plan version/material digest/config fingerprint; 1 pending approval; 0 attempts; restarts refused without approval; earlier attempts `rec-r1`, `rec-r1b` preserved. |
| M5-R2 | `m2-first` | PASS | SIGKILL at `after.m2.gateway.reserve`; grant `uncertain`, gateway request `expected`, open `m2_runtime_unacked` quarantine; replay and fresh admission refused; synthetic cost 0; no duplicate call. |
| M5-R3 | `crashrun` | PASS | SIGKILL at `before.evidence` and `after.completion`; candidates `dfadc3c5…` and `f574ca0a…` preserved; idempotent resume; no re-execution or false delivery/completion. |
| M5-R4 | `rec-r4` | PASS (separate earlier record) | 3s coordinator deadline; active `timed_out`, pending `campaign_timeout`, campaign `expired`, zero calls/cost. |

- Evidence root: `~/AIorchestrator/m5-recovery-r1/20261217T-live` with
  `closure.md`, per-case `manifest.sha256`, `verdict.json` and
  `verdict.json.sig` (verified `Good "m5-protected" signature for francesco`).
- Actual recovery spend: `0.00 USD` of the approved `3.21 USD` total /
  `1.00 USD` per-case ceiling; no real provider key was used.
- Homogeneous recovery roster: 4/4 PASS (R4 recorded separately); release
  designation remains separate and withheld from this result alone.
