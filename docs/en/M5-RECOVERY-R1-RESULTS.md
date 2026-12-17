# M5 recovery R1 results

Date: 2026-12-17. Candidate commit `63851a940b12e2bcd93ecf4235545afff360c83c`.

| Case | Original run ID | Verdict | Evidence summary |
|---|---|---|---|
| M5-R1 | `rec-r1c` | PASS | SIGKILL after durable plan material/config before approval; `awaiting_plan_approval`, same plan version/material digest/config fingerprint; 1 pending approval; 0 attempts; restarts refused without approval; earlier attempts `rec-r1`, `rec-r1b` preserved. |
| M5-R2 | `m2-first` | PASS | SIGKILL at `after.m2.gateway.reserve`; grant `uncertain`, gateway request `expected`, open `m2_runtime_unacked` quarantine; replay and fresh admission refused; synthetic cost 0; no duplicate call. |
| M5-R3 | `crashrun` | PASS | SIGKILL at `before.evidence` and `after.completion`; candidates `dfadc3c5…` and `f574ca0a…` preserved; idempotent resume; no re-execution or false delivery/completion. |
| M5-R4 | `rec-r4` | PASS (earlier separate record, same approved criterion) | 3s coordinator deadline; active `timed_out`, pending `campaign_timeout`, campaign `expired`, zero calls/cost/reservation, no post-stop admission; signed verdict verified. |

- Evidence: `~/AIorchestrator/m5-recovery-r1/20261217T-live` (R1–R3) and
  `~/AIorchestrator/m5-recovery-r1/20261217T-R4` (R4), each with
  `manifest.sha256`, `verdict.json` and `verdict.json.sig`; all four signatures
  verified (`Good "m5-protected" signature for francesco`) and registered in
  `~/AIorchestrator/m5-recovery-r1/RECOVERY-REGISTER.md`.
- Actual recovery spend: `0.00 USD` of the approved `3.21 USD` total /
  `1.00 USD` per-case ceiling; R2 used a synthetic/mock provider path with
  synthetic 0 USD cost (not real provider consumption) and no cost was
  fabricated; R4 also used zero-call coordinator deadline execution.
- Recovery roster registration: **M5-R1–R4 = 4/4 PASS** on the approved
  recovery criteria (R4 uses the same approved M5-R4 outcome criterion; its
  candidate commit is `fc43c3c`, R1–R3 use `63851a9`). This is not a 45-slot
  functional acceptance result; release designation remains separate and
  withheld.
