# M5 R27 owner decision — NO-GO for targeted C-only P1/P2 trial

Status: final owner decision recorded on 2026-12-21. After review of the
prospective R27 package (`4a79228` code candidate, `27ea908` freeze package)
and the R26 failure result (`M5-R26-RESULT.md`), the owner answered
**NO-GO**: no live R27 slot, provider probe, retry, resume or new campaign is
authorized. R27 remains frozen, unrun and pending; release remains
**NO-GO / withheld**.

## Recorded decision

- **No R27 live authorization:** neither `r27-s01-p1-r1-c` nor
  `r27-s02-p2-r1-c` may start; no provider probe or preflight provider call is
  authorized for R27. No R27 campaign root, database, probe output or slot
  evidence was created.
- **R26 remains closed FAIL and preserved:** root
  `~/AIorchestrator/m5-measured-r26/20261220T230000Z`, DB `open`, never
  resumed; slot 1 failed in planning on non-canonical `schemas/`, slot 2
  blocked when a developer test contradicted the P2 PRD and the red task gate
  hit the frozen `max_attempts=2`.
- **R25/R24/R23/R22 and historical evidence remain untouched:** R12 VM stays
  stopped and preserved; no A/B or 15-slot qualification is authorized.
- **Fix status:** `4a79228` adds canonical planner `expected_files` prompt
  guidance with I178 and tests; `79720b4`, `c903178`, `94a347a`, `afe239f`,
  `4ea3628` remain valid earlier fixes. Freezing R27 does not imply approval to
  run it.

## Package status

| Artifact | Value |
|---|---|
| Measured code candidate commit | `4a7922859afd4c35f11238733b359695147359a5` |
| Freeze package docs commit | `27ea908` |
| R27 protocol body SHA-256 | `36e6733f86a9f2524c10f71734fb0ed1c71b6da203f4d5d7d03ebbdf69980913` |
| R27 freeze record SHA-256 | `69a057e187ac4bff1c72845a83e61affec41ddb76b92b938eab2356607f31978` |
| R27 runner SHA-256 | `8d1abe4bc98e61bc62b71b28fe0bc2cdf654a68e26cbd20e6d9355de70910094` |
| R27 config renderer SHA-256 | `6b4c279fbcd7253cacc3e02e1b0163ab9bcb0738adce84e981c90e226e5c39ee` |
| R27 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R27 arm C configs manifest | `787eb73191e8f15d5eed09b1b968be3332bf5aef19cc685e0e15fa5f65b22ae1` |
| R27 preparation evidence | `~/AIorchestrator/m5-freeze-r27/20261221T000000Z/` |
| R27 live campaign evidence | none (not authorized, not created) |

Release remains NO-GO; any future live run requires a new explicit owner GO
referencing the frozen package or a new package.
