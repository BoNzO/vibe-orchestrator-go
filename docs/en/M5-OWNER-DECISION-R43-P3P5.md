# M5 R43 owner decision — NO-GO for R43 as frozen; P3-only then structural P5 fix

Status: final owner decision recorded on 2026-12-22 (UTC) after the owner
declined GO for the frozen R43 P3-P5 package (`2a6d932` candidate, `c1de411`
freeze package). R43 was **never run**: no probe, campaign root, database, VM
or provider call. R43 remains frozen-only and is not retried or reused.

Owner rationale: R43 repeated P4 (already three consecutive successes: R37,
R40, R42) and for P5 only added another concision instruction to retries,
which R40–R42 showed does not avoid the 8192-token planner limit. Direction:

1. **P3-only trial next:** do not repeat P1, P2 or P4 in diagnostic trials;
   they return only in the final C-only 15-slot qualification on the same
   frozen commit.
2. **P5 requires a structural planner change:** for example split bounded
   plan construction into limited parts and then approve the complete plan.
   Before a P5 live trial, prove **hermetically** on the P5 case that
   currently saturates all planner attempts that the new bounded construction
   path succeeds without hitting the output cap and yields a valid complete
   plan.
3. **Short path:** P3-only → structural P5 fix with hermetic P5-case proof →
   P5-only trial → one frozen candidate → C-only 15-slot qualification.
4. Preserve all historical runs and evidence; release remains **NO-GO**.
