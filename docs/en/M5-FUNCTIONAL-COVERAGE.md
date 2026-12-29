# Functional coverage traceability

Status: implemented offline; no live campaign or provider call is implied.

`internal/traceability` verifies the chain requirement → public interface →
implementation file in mapped task scope → independently observed proof.
Every missing or invalid link produces a `Finding` and a targeted
`RepairAction` (`repair` for plan/scope/interface gaps, `verify` for missing,
failed, unobserved or unreferenced proofs).

Delivery approval (`orchestrator.CanApproveTask`) accepts an optional
`Functional *traceability.Matrix`; when supplied it must be complete or the
approval is refused. `Matrix.RequireComplete` is the independent pre-delivery
check. Missing evidence never degrades to a warning and never triggers a
broad replan: it triggers targeted verification or scoped repair.
