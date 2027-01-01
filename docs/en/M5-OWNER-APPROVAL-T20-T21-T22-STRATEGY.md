# Owner approval — T20/T21/T22 strategy (APPROVED)

Status: **APPROVED — owner decision 2026-12-29** ("Procediamo").
Owner: Francesco Marconi. Accepted ADR:
`docs/en/adr/0053-t20-t21-t22-generalization-qualification.md`.

Approved strategy: T20 diagnostic/regression on known P1–P5 projects with
frozen recipes; T21 frozen-candidate qualification at ≥135/150 signed plus
release gates; T22 independent generalization test on unseen repositories as
an additional production-GO condition, so 135/150 alone is insufficient.
Development, validation and blind populations stay disjoint and the
A/B/C0/C1/C2 comparison design is unchanged.

This approval authorizes the strategy and the separately requested next step.
Every live campaign (including any T20 verification such as R31, T21 or T22)
still requires its own separate explicit owner GO, frozen package and dedicated root.
Historical R8–R30 packages, verdicts and unknown exposures remain untouched.
