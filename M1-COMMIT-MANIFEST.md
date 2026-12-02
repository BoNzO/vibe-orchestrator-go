# M1 baseline — proposed commit manifest

Status: proposed for owner approval; no files staged and no commit created.

Proposed Conventional Commit message:

```text
feat(m1): establish accepted offline execution integrity baseline
```

The list below names every proposed file explicitly. It includes the M1 implementation and regression tests, bilingual status and contracts, ADR 0020–0026, normative design source documents, and the accepted final report. The `.gitignore` change covers SQLite sidecars and the private execution-domain directory introduced by M1. The pre-commit hook clears Git's inherited relative index path before running the full gate, so temporary worktree tests use their own indexes; no check is skipped. No release acceptance rule or coverage floor is changed.

## Include (153 files)

```text
.githooks/pre-commit
.gitignore
M1-FINAL-REPORT.md
README.it.md
README.md
docs/en/INVARIANTS.md
docs/en/PROJECT-CONTRACT.md
docs/en/adr/0020-workspace-checkpoint-authority.md
docs/en/adr/0021-execution-isolation.md
docs/en/adr/0022-verification-authority.md
docs/en/adr/0023-owner-budget.md
docs/en/adr/0024-delivery-lifecycle.md
docs/en/adr/0025-hardening-release.md
docs/en/adr/0026-remote-runtime-fencing.md
docs/en/grill/CONTRACT-CONFLICTS.md
docs/en/grill/DECISIONS.md
docs/en/grill/HARDENING-SPEC.md
docs/en/grill/M1.1-WORKSPACE-LOCK.md
docs/en/grill/M1.2-GIT-WORKTREE.md
docs/en/grill/M1.3-GIT-CHECKPOINT.md
docs/en/grill/M1.4-SAFE-CANDIDATE-IMPORT.md
docs/en/grill/M1.5-EXECUTION-INTENTS.md
docs/en/grill/M1.6-CRASH-RECOVERY.md
docs/en/grill/M1.6B-PODMAN-RECONCILIATION.md
docs/en/grill/M1.6C1-EVIDENCE-STORE.md
docs/en/grill/M1.6C2-EVIDENCE-RESOLVER.md
docs/en/grill/M1.6C3-EXECUTION-ADMISSION.md
docs/en/grill/M1.6C4-ENGINE-BRIDGE.md
docs/en/grill/M1.6C4B-OFFLINE-LAUNCHER.md
docs/en/grill/M1.6C4C-EFFECT-DISCOVERY.md
docs/en/grill/M1.7A-EFFECT-LEDGER.md
docs/en/grill/RELEASE-ACCEPTANCE.md
docs/en/grill/ROADMAP.md
docs/en/grill/STATUS.md
docs/it/INVARIANTS.md
docs/it/PROJECT-CONTRACT.md
docs/it/adr/0026-remote-runtime-fencing.md
docs/it/grill/M1.1-WORKSPACE-LOCK.md
docs/it/grill/M1.2-GIT-WORKTREE.md
docs/it/grill/M1.3-GIT-CHECKPOINT.md
docs/it/grill/M1.4-SAFE-CANDIDATE-IMPORT.md
docs/it/grill/M1.5-EXECUTION-INTENTS.md
docs/it/grill/M1.6-CRASH-RECOVERY.md
docs/it/grill/M1.6B-PODMAN-RECONCILIATION.md
docs/it/grill/M1.6C1-EVIDENCE-STORE.md
docs/it/grill/M1.6C2-EVIDENCE-RESOLVER.md
docs/it/grill/M1.6C3-EXECUTION-ADMISSION.md
docs/it/grill/M1.6C4-ENGINE-BRIDGE.md
docs/it/grill/M1.6C4B-OFFLINE-LAUNCHER.md
docs/it/grill/M1.6C4C-EFFECT-DISCOVERY.md
docs/it/grill/M1.7A-EFFECT-LEDGER.md
docs/it/grill/STATUS.md
internal/cli/cli.go
internal/cli/cli_test.go
internal/cli/legacy_internal_test.go
internal/cli/offline.go
internal/cli/offline_crash_test.go
internal/cli/offline_domain.go
internal/cli/offline_domain_internal_test.go
internal/cli/offline_domain_journal.go
internal/cli/offline_fixture_internal_test.go
internal/cli/offline_live_test.go
internal/cli/offline_test.go
internal/cli/prdcheck.go
internal/orchestrator/attempt_start.go
internal/orchestrator/developer.go
internal/orchestrator/loop.go
internal/orchestrator/offline_execution.go
internal/orchestrator/offline_execution_test.go
internal/orchestrator/offline_plan_test.go
internal/orchestrator/planner.go
internal/recovery/admission/admission.go
internal/recovery/admission/admission_test.go
internal/recovery/discovery/discovery.go
internal/recovery/discovery/discovery_test.go
internal/recovery/enginebridge/bridge.go
internal/recovery/enginebridge/bridge_test.go
internal/recovery/evidence/store.go
internal/recovery/evidence/store_test.go
internal/recovery/finalize/finalize.go
internal/recovery/finalize/finalize_test.go
internal/recovery/offline/crash_test.go
internal/recovery/offline/pipeline.go
internal/recovery/offline/pipeline_live_test.go
internal/recovery/offline/pipeline_test.go
internal/recovery/offline/settlement_crash_test.go
internal/recovery/podmanruntime/effects.go
internal/recovery/podmanruntime/effects_test.go
internal/recovery/podmanruntime/launcher.go
internal/recovery/podmanruntime/launcher_live_test.go
internal/recovery/podmanruntime/launcher_test.go
internal/recovery/podmanruntime/live_test.go
internal/recovery/podmanruntime/runtime.go
internal/recovery/podmanruntime/runtime_test.go
internal/recovery/podmanruntime/testdata/offline/Containerfile
internal/recovery/podmanruntime/testdata/offline/fixture.sh
internal/recovery/recovery.go
internal/recovery/recovery_test.go
internal/recovery/resolver/file_other.go
internal/recovery/resolver/file_unix.go
internal/recovery/resolver/resolver.go
internal/recovery/resolver/resolver_test.go
internal/recovery/sqlitejournal/admission.go
internal/recovery/sqlitejournal/admission_test.go
internal/recovery/sqlitejournal/enginebridge_test.go
internal/recovery/sqlitejournal/journal.go
internal/recovery/sqlitejournal/journal_test.go
internal/recovery/sqlitejournal/settlement.go
internal/recovery/sqlitejournal/settlement_test.go
internal/recovery/transitions.go
internal/recovery/transitions_test.go
internal/storage/domain_incidents.go
internal/storage/effects.go
internal/storage/effects_test.go
internal/storage/intents.go
internal/storage/intents_test.go
internal/storage/migrate.go
internal/storage/migrations/0005_execution_intents.sql
internal/storage/migrations/0006_execution_effects.sql
internal/storage/migrations/0007_execution_output.sql
internal/storage/migrations/0008_execution_attempt_claims.sql
internal/storage/migrations/0009_offline_run_scope.sql
internal/storage/migrations/0010_offline_invocations.sql
internal/storage/migrations/0011_runtime_operations.sql
internal/storage/results.go
internal/web/api.go
internal/web/legacy_internal_test.go
internal/web/prdconvert.go
internal/web/runloop_internal_test.go
internal/web/server.go
internal/web/web_test.go
internal/workspace/admission_baseline.go
internal/workspace/baseline_export.go
internal/workspace/baseline_export_internal_test.go
internal/workspace/baseline_export_test.go
internal/workspace/candidate.go
internal/workspace/candidate_other.go
internal/workspace/candidate_test.go
internal/workspace/candidate_unix.go
internal/workspace/candidate_verify.go
internal/workspace/checkpoint.go
internal/workspace/checkpoint_test.go
internal/workspace/effect_inventory.go
internal/workspace/effect_inventory_test.go
internal/workspace/journaled_inventory.go
internal/workspace/lock.go
internal/workspace/lock_other.go
internal/workspace/lock_test.go
internal/workspace/lock_unix.go
internal/workspace/worktree.go
internal/workspace/worktree_test.go
scripts/new-project
tests/tooling_test.go
```

## Exclude from this commit

- `ADGR/`: separate project/fixture tree, including an executable.
- `CONTEXT.md`: source-overlay glossary; not needed to enforce or document the M1 implementation baseline.
- `M1-FINAL-DIFF.patch`: review artifact duplicating the proposed commit contents.
- `PREMIUM_UX_V4.md`: unrelated UI release note.
- `README-HARDENING.md`: source-overlay introduction with obsolete M0-first wording; normative design documents are listed individually above.
- `vibe-hardening-final.zip`: duplicate source archive.
- `M1-COMMIT-MANIFEST.md`: this approval artifact; excluded by design.

No operational database, credential, personal file, retained Podman fixture, or temporary live evidence is listed. Paths were checked as regular text files with no NUL bytes and no file larger than 1 MiB. The full quality gate, including `gitleaks`, must be GREEN on the final baseline before any owner-authorized commit. Stage only the named files, not a broad path or wildcard.
