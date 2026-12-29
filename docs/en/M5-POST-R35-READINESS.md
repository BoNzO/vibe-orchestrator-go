# M5 post-R35 readiness and evidence consolidation

Recorded 2026-12-29. This document consolidates preserved R8–R35 evidence and
states the offline readiness; no live campaign or provider call is authorized
here. Historical reports such as `M5-CONSOLIDATION-FINAL-REPORT.md` and
`M5-RELEASE-STATUS.md` remain preserved; this is an additive reference.

## Manifest verification

- All 28 campaigns R8–R35 have a package manifest whose stored SHA-256
  sidecar matches the actual `package-manifest.json`: **28/28 verified**.
- R35 evidence manifest was rehashed: `d87aa737…f767bd5` matches the stored
  sidecar and the runner result binding.
- The development evidence matrix is
  `tests/benchmark/m5/development-evidence-matrix.json` (28 rows, candidate,
  projects, original status/verdict, cost, duration, evidence class,
  supplemental notes, explicit `diagnostic_score_transferred_to_t21=false`).

## Outcome summary

- Original verdicts remain immutable: R15/R16/R17/R25/R30/R31/R32/R33/R34
  retain their recorded NO_GO/STOPPED outcomes even where supplemental
  diagnostics exist.
- R35 is recorded as `COMPLETED` / `GO_DIAGNOSTIC` on P5 only, preserved with
  its package/root/lock/owner GO evidence.
- Aggregate observed cost across the matrix rows that expose call rows is
  `~4.161941 USD`; durations/costs absent from preserved roots are left null
  rather than inferred.
- No diagnostic score is transferred to T21 or T22.

## Contradictions and boundaries

- Historical release documents (e.g. `M5-RELEASE-STATUS.md`, dated earlier)
  describe older candidates and the D65 benchmark requirement; they are not
  rewritten retroactively. ADR 0053 adds T21 frozen-candidate qualification
  and T22 unseen-repository generalization. Release remains **NO-GO**.
- R35 proves one P5 diagnostic delivery chain; it does not prove P1–P5
  repeatability on one candidate, T21 ≥135/150, T22 generalization, or
  productive integration of traceability/recovery controls (audited in F1/F2).
- R69 unknown exposure remains separately preserved under ADR 0051.

## Readiness decision

`GO_DIAGNOSTIC` for R35 P5 only; `READY_FOR_OFFLINE_F1_F4_AND_R36_PREPARATION`;
release **NO-GO** and no T21/T22 promotion.
