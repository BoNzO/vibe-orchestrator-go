# M5 R34 owner decision — NO-GO for R34, P2-only package directed

Status: final owner decision recorded on 2026-12-21 after the owner reviewed
the prospective frozen R34 package (`29f70a2` candidate, `a5ac43d` freeze
package) and answered **NO-GO per R34** with direction to prepare a new
prospective **P2-only** package with a new freeze and explicit GO, same limits
and mandatory probe/preflight. If P2 passes, proceed with P3–P5; P1 returns in
the final 15-slot qualification of the definitive candidate, and its prior
live results remain diagnostic evidence that is not transferable to the new
campaign.

R34 was **never executed**: its GO was refused before any probe, campaign
root, database, VM or provider call. Its protocol/freeze/capacity package
remains recorded as an unrun prospective package and is not retried or reused.
R33 is closed FAIL and preserved (DB `open`, never resumed); R32/R31/R30/R29/
R28/R27/R26/R25/R24/R23 are closed and preserved; R22 remains closed and
preserved; R21/R20/R19 remain stopped/failed untouched; R18/R17/R16/R15/R12
and all historical evidence remain preserved. Release remains **NO-GO /
withheld**.

## Recorded owner decisions

1. **NO-GO R34:** no R34 P1/P2 two-slot run is authorized. R34 remains
   unrun and untouched; no R34 root/state.db exists.
2. **New P2-only package directed:** prepare a prospective single-slot
   P2-only C-only package with new campaign identity, root, run ID, order,
   configs, runner, anti-drift test, capacity plan and freeze, subject to the
   same caps (1.00 USD campaign/per-run), frozen `max_attempts=2`, token caps
   `max_input_tokens=16000000`/`max_output_tokens=393216`, 2-hour deadline,
   mandatory post-GO probe v3 for both models and live preflight before the
   slot. No P1 slot in this package; no A/B.
3. **Post-P2 direction:** if P2 passes, proceed with P3–P5 (each under a new
   frozen package and explicit owner GO). P1 live results from R29/R30/R31/
   R32/R33 are diagnostic evidence only and are not transferable to the final
   C-only 15-slot qualification of the definitive candidate; P1 returns in
   that final qualification.
4. **Preservation:** R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/
   R19/R18/R17/R16/R15/R12 roots, fixtures, probes, results and the stopped
   R12 VM remain untouched.

## Approved artifacts for the directed P2-only package

The directed package is frozen in `M5-FREEZE-R35-P2ONLY.md` on the unchanged
candidate `29f70a24b85999f5bbceea0dd27f294032523880`; a new explicit owner GO
for `m5-measured-r35` / `r35-s01-p2-r1-c` must be recorded separately before
any probe or live slot.
