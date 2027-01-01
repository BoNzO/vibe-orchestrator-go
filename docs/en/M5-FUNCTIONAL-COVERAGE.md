# Functional coverage traceability

Status: implemented in productive approval and delivery paths; offline only,
no live campaign or provider call is implied.

`internal/traceability` verifies the chain requirement → public interface →
implementation file in mapped task scope → independently observed proof.
Every missing or invalid link produces a `Finding` and a targeted
`RepairAction` (`repair` for plan/scope/interface gaps, `verify` for missing,
failed, unobserved, wrong-candidate or unreferenced proofs).

## Productive integration (F1)

- `BuildApprovalInput` derives a task-scoped functional matrix from persisted
  task requirement mappings, expected files and observed gate or trusted
  verification-manifest proof. Model review text remains advisory and never
  substitutes for observed proof.
- `ApplyTaskApproval` rejects approval when the matrix is missing or
  incomplete; a task without implementation scope, public interface or
  attempt-bound proof cannot be approved.
- `BuildDeliveryManifest` builds a run-level matrix across all plan
  requirements and tasks, so a cross-task requirement requires observed proof
  for every mapped task. Incomplete coverage is declared in `incomplete` and
  `WriteDeliveryManifest` fails closed instead of writing a delivery.
- Candidate-bound observations are rejected when they belong to another
  candidate. Legacy optional paths without requirements remain unaffected.
- No attempt/retry budget, threshold, protected evaluator or recipe changes.
