# M5 R3 final owner decision — GO

Status: final owner decision recorded on 2026-12-17. This decision records
**GO** for the R3 measured campaign `m5-measured-r3` against exact code commit
`fc43c3cc529c8ccd1363cdad02c75ae5065cad19` and the R3 protocol/freeze digests
below. It also records a separate owner approval to preregister and execute
live recovery injections `M5-R1`–`M5-R4` with total cap `3.21 USD` and per-case
cap `1.00 USD`, under the separate recovery protocol/freeze prepared before
execution. No measured R3 slot or live injection was started while recording
this decision.

The historical `m5-measured` and partial `m5-measured-r2` campaigns remain
closed and immutable; the R2 GO did not transfer to the corrected candidate.

## Owner decisions recorded

1. **R3 benchmark:** same PRD P1–P5, 50-criterion rubric, evaluator Francesco
   Marconi, models Y/X/R, provider-default treatment, frozen 45-slot order,
   campaign cap `10.70 USD`, per-run cap `3.21 USD` and twelve-hour deadline.
   New identity `m5-measured-r3` and run IDs
   `r3-s<slot>-<project>-r<repetition>-<arm>`.
2. **R3 final GO:** GO for all 45 measured slots on `m5-measured-r3` under the
   exact R3 protocol, freeze, candidate commit, clean-built binaries, arm C
   config manifest and runner script below.
3. **Live recovery:** approve separate protocol/freeze and execution of
   `M5-R1`–`M5-R4` with total cap `3.21 USD`, per-case cap `1.00 USD`, new
   fixture namespace `m5-recovery-r1`, zero reuse of measured slots and hard
   stop on unknown cost. Each outcome is independently evaluated; a failure is
   fixed with a failing test and repeated only with a new ID.
4. **Historical evidence:** never reopen, replace or reuse `m5-measured` or
   `m5-measured-r2`; their signed verdicts and pending slots stay untouched.

## Approved R3 commit, protocol and digests

| Artifact | Value |
|---|---|
| Code candidate commit | `fc43c3cc529c8ccd1363cdad02c75ae5065cad19` |
| Protocol body SHA-256 (digest line omitted) | `e49d0577978f2459ca7e768bf463ac9273d81b62eb52d0e79c8ecfc28dc62a6f` |
| Protocol file EN SHA-256 | `e6547695e7e327f73a39816766df70b839a51847a93963d5efe5743df8717075` |
| Freeze draft EN file SHA-256 | `200a83231796cf46e64f8faab1b2d71da3e9a82f190ed16753af6bb0292c78df` |
| R3 arm C configs manifest SHA-256 | `da66235f014ae2c7aa11fb3f949c1403acb19c92e3cc6b0f225be8a1d55a255a` |
| Runner script `scripts/m5/run-measured-r3.py` SHA-256 | `5ee147f16a48d9086afddb1cd4699fde9f337adf76c5f3879aabf3a38f0496bc` |
| Host `vibe` SHA-256 | `e2c03e51d4ae01daf056df697d384ee79736b2b2301096a1f743c618fab43a9b` |
| Guest controller SHA-256 | `cbf3d39d0d2fdd6c72e7d6e5193de258dc5678004b0f7d1219c17a77f8e7f77c` |
| Relay SHA-256 | `4fd60fa434315db64da1725f34f1be7f3fd0f44ec5fab62bae0b72e7b8c7ac02` |
| Clean-checkout gate | `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79.7%` (floor `79%`) |
| Campaign / run IDs | `m5-measured-r3` / `r3-s<slot>-<project>-r<repetition>-<arm>` |
| Recovery budget | total `3.21 USD`, per case `1.00 USD`, namespace `m5-recovery-r1` |

## Preparation records

- Protocol: [M5-PROTOCOL-R3](M5-PROTOCOL-R3.md).
- Freeze: [M5-FREEZE-R3](M5-FREEZE-R3.md), file SHA-256 EN
  `200a83231796cf46e64f8faab1b2d71da3e9a82f190ed16753af6bb0292c78df`
  (IT `b9c81348267dd567f9847d7c341bbd6c7b66a71d52e15e9b8123f327c04dacdf`).
- Recovery plan:
  [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md).

## Boundaries retained

- The original `m5-measured` and partial `m5-measured-r2` databases, logs,
  snapshots, reports and signed verdicts stay untouched.
- Arm C slot admission uses the durable `campaign_authorized_roots` registry
  (I149); reviewer retries use candidate parent baseline (I150); planner
  verification remains shell-free and rejects `=`/flags such as `-count=1`
  (I151); measured A/B normalized chat ceiling is 2 MiB with raw 64 MiB cap and
  unchanged preventive reservation/unknown behavior (I152).
- Protected evaluator cases and credentials remain outside worker contexts.
- Release designation remains separate from benchmark and recovery results.
