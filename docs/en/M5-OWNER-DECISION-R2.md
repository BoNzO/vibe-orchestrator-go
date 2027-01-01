# M5 R2 final owner decision — GO

Status: final owner decision recorded on 2026-12-17. This decision records
**GO** for the R2 measured campaign `m5-measured-r2` against exact code commit
`73ae650889c957018f7318f93ec32868d63cb068` and the R2 protocol/freeze digests
below. Live recovery injections `M5-R1`–`M5-R4` remain preparation-only and are
not authorized by this GO. No measured slot was started while recording this
decision. The historical `m5-measured` campaign remains closed and immutable.

## Owner decisions recorded

1. **New benchmark parameters:** PRD corpus P1–P5, 50-criterion rubric,
   evaluator identity Francesco Marconi, models Y/X/R, provider-default
   treatment for non-exposed settings, frozen 45-slot order, campaign cap
   `10.70 USD`, per-run cap `3.21 USD` and twelve-hour deadline remain
   identical. The campaign uses new identity `m5-measured-r2` and new run IDs
   `r2-s<slot>-<project>-r<repetition>-<arm>`.
2. **Final GO:** GO for the 45 measured slots on
   `m5-measured-r2` under the exact frozen R2 protocol, freeze, candidate
   commit, binaries, arm C config manifest and runner script below.
3. **Live recovery:** preparation only for `M5-R1`–`M5-R4`; no live injection
   is approved until a separate protocol/freeze, dedicated budget/window and
   explicit owner GO.
4. **Historical evidence:** `m5-measured` at commit
   `b332a0b7bcf58095c2a52da71a21e710de723d7d` is never reopened, replaced or
   reused; its 45 slots, signed verdicts and metrics remain the historical
   benchmark record.

## Approved R2 commit, protocol and digests

| Artifact | Value |
|---|---|
| Code candidate commit | `73ae650889c957018f7318f93ec32868d63cb068` |
| Protocol body SHA-256 (digest line omitted) | `9d9e881a5cedfee196e7000ded33e61a9bc0ec9557b37b78e235772fac4110af` |
| Protocol file EN SHA-256 | `75a454c4fa3359773c62096a2951b6cec46ff90e000fdf05d2abb9adb51b359b` |
| Freeze draft EN file SHA-256 | `b5f70f0150bbb5d5cc82dba1250c2e248c523ccc35562ba847bfa1b2bd17d5c7` |
| R2 arm C configs manifest SHA-256 | `b01d5b0de395a8579fd53128ba6d4baaabff80c0cf02bd098b5dd0a82c09d59a` |
| Runner script `scripts/m5/run-measured-r2.py` SHA-256 | `a625a8d64f01a7c6cd6ba1a0463a2860660ad3ee4f164bf0dbcbd535f122f136` |
| Host `vibe` SHA-256 | `9bfce49a129799d79622b56dd81dadd2e22077e475ea4f3f776c85bdb8e7c175` |
| Guest controller SHA-256 | `4112665ea8f7487d79ee159e79785dd744c970e7ef626771986350a0918851e1` |
| Relay SHA-256 | `4fd60fa434315db64da1725f34f1be7f3fd0f44ec5fab62bae0b72e7b8c7ac02` |
| Clean-checkout gate | `GOTOOLCHAIN=go1.27.5 make check` → GATE GREEN, coverage `79.7%` (floor `79%`) |
| Campaign / run IDs | `m5-measured-r2` / `r2-s<slot>-<project>-r<repetition>-<arm>` |

## Preparation records

- Protocol: [M5-PROTOCOL-R2](M5-PROTOCOL-R2.md), body SHA-256
  `9d9e881a5cedfee196e7000ded33e61a9bc0ec9557b37b78e235772fac4110af`.
- Freeze: [M5-FREEZE-R2](M5-FREEZE-R2.md), file SHA-256 EN
  `b5f70f0150bbb5d5cc82dba1250c2e248c523ccc35562ba847bfa1b2bd17d5c7`
  (IT `91e26f4d044b2e540312f5b0f809d57d03a5372ba8c5511a8928e18f96e78d23`).
- Live recovery plan:
  [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md).
- The five baseline suites and protected evaluator were re-verified as
  recorded in the freeze; baseline logs and binary/config digests are retained
  in `~/AIorchestrator/m5-remediation/20261217-campaign-roots/`.

## Boundaries retained

- The original `m5-measured` database, logs, snapshots, report and signed
  verdicts stay untouched.
- Arm C slot admission must use the durable `campaign_authorized_roots`
  registry (I149); historical audits map only roots registered for the same
  campaign/run.
- Protected evaluator cases and credentials remain outside worker contexts.
- The release designation remains separate from benchmark results.
