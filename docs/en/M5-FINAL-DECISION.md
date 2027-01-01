# M5 final decision record

Status: final M5 measurement decision recorded on 2026-12-18. No further
campaign, replay, recovery injection, cleanup or release is authorized by this
record. Historical evidence and signed verdicts remain immutable.

## Preserved campaigns and verdicts

All historical M5 campaigns and their signed verdicts remain preserved and
closed: `m5-measured`, `m5-measured-r2`, `m5-measured-r3`, preparation-aborted
`m5-measured-r4`, C-blocked `m5-measured-r5`, closed/evaluated `m5-measured-r6`
(30 signed A/B results, C not scored), preparation-aborted `m5-measured-r7`,
blocked `m5-measured-r8`, blocked `m5-measured-r9`, blocked
`m5-measured-r10`, blocked `m5-measured-r11` and blocked/partial
`m5-measured-r12`. No historical campaign, result, pending slot, reservation or
verdict is reused, replaced, reset or edited. Recovery live R1 remains a
separate 4/4 PASS record.

## R12 outcome

`m5-measured-r12` is `closed` as partial/blocked. Its six executed terminal
slots (1–6) were independently evaluated through the sealed evaluator; six
signed results were verified for Francesco Marconi. Those six evaluated slots
fulfilled **20 of 60 criteria (33.3%)**, below the 90% threshold. This is the
result of the six evaluated slots, **not** the final acceptance result for a
complete 15-slot campaign: slots 7–15 remain `pending` and **unvalued**.

R12 totals remain recorded without adjustment:

| Field | Value |
|---|---:|
| Scheduled slots | 15 |
| Executed terminal slots evaluated | 6 (slots 1–6) |
| Pending, unvalued slots | 9 (slots 7–15) |
| Calls | 440 |
| Observed calls | 439 |
| Unknown calls | 1 |
| Measured cost | 0.464090 USD |
| Unknown reservation | 0.108134 USD |

Slot 6 hit the arm C explicit provider response ceiling: the normalized chat
stream was `524358` bytes against the `524288`-byte (`512 KiB`) limit, 70 bytes
over. The gateway failed closed, kept the request expected, and the campaign
guard recorded one `unknown` call with its reservation; no cost was fabricated.
The terminated worker was contained, but gateway revocation reported upstream
outcome uncertainty, so the incident remained fail-closed `launch_uncertain`
and the unknown reservation was never cleared. This is a distinct
infrastructure incident, not a criterion of the 40 failed protected criteria.

## Threshold and release

The 90% functional acceptance threshold was not reached by arm C in the
evaluated R12 slots. R12 cannot establish complete 15-slot C acceptance because
nine slots remain unexecuted. Release designation remains separate and
withheld.

## Authorization boundary

No new measured campaign, R13, dry run, recovery injection, retry of R12
slots, or cleanup of preserved R12 fixtures/VM is authorized at this time.
Prospective code fixes and their hermetic regression tests may be prepared
without running a new campaign; any future measurement requires a new explicit
owner decision, frozen protocol/configs/commit and GO.
