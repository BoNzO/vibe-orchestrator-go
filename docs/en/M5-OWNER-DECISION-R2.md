# M5 R2 owner planning decision

Status: owner planning decision recorded on 2026-12-17. **Final GO/NO-GO for
the R2 measured campaign and for live recovery injections remains pending.**
No measured run, provider call or live injection was started while recording
this decision. The historical `m5-measured` campaign remains closed and
immutable.

## Owner decisions recorded

1. **New benchmark parameters:** keep PRD corpus P1–P5, the 50-criterion
   rubric, evaluator identity Francesco Marconi, models Y/X/R, provider-default
   treatment for non-exposed settings, the frozen 45-slot order, campaign cap
   `10.70 USD`, per-run cap `3.21 USD` and twelve-hour deadline identical. Use
   a new campaign identity `m5-measured-r2`, new run IDs
   `r2-s<slot>-<project>-r<repetition>-<arm>`, the code candidate commit
   `73ae650889c957018f7318f93ec32868d63cb068` (I149 authorized-root registry),
   new clean-built binaries/digests and a new dated protocol/freeze record.
2. **Live recovery:** preparation only for `M5-R1`–`M5-R4`; no live injection
   is approved until the owner records a separate protocol/freeze, dedicated
   budget/window and explicit GO.
3. **Historical evidence:** `m5-measured` at commit
   `b332a0b7bcf58095c2a52da71a21e710de723d7d` is never reopened, replaced or
   reused; its 45 slots, signed verdicts and metrics remain the historical
   benchmark record.

## Preparation records

- Protocol draft: [M5-PROTOCOL-R2](M5-PROTOCOL-R2.md), body SHA-256
  `9d9e881a5cedfee196e7000ded33e61a9bc0ec9557b37b78e235772fac4110af`.
- Freeze draft: [M5-FREEZE-R2](M5-FREEZE-R2.md), file SHA-256 EN
  `b5f70f0150bbb5d5cc82dba1250c2e248c523ccc35562ba847bfa1b2bd17d5c7`
  (IT `91e26f4d044b2e540312f5b0f809d57d03a5372ba8c5511a8928e18f96e78d23`).
- Live recovery plan: [M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md).

The owner must review the exact candidate commit, protocol/freeze digests,
binary digests, new arm C static config manifest and recovery plan, then record
an explicit final GO or NO-GO before any live call.
