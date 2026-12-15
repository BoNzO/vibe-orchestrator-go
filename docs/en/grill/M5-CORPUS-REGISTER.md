# M5 corpus candidate register

Status: candidate selection, 2026-12-15. The repositories below are third-party source candidates. Their commits were read from actual clones; they are not yet approved benchmark baselines. This document does not approve any release criterion or authorize measured runs. See [the draft PRDs](M5-PRD-CORPUS-DRAFT.md) and [release acceptance](RELEASE-ACCEPTANCE.md).

| ID | Public source | Observed commit | License observation | Baseline test observation | Gap to establish before freeze |
|---|---|---|---|---|---|
| P1 | [ReconifyHQ/reconify](https://github.com/ReconifyHQ/reconify) | `361889026b2c39504cce1982bcc084b49ceba161` | MIT `LICENSE` | `go test ./...` passed | Strict one-invoice/one-transaction mode may already be expressible; prove a specific missing workflow |
| P2 | [zervm/booking-system](https://github.com/zervm/booking-system) | `836b87a4b7edecebc8eee56438a11db778cc325b` | MIT `LICENSE` | `go test ./...` passed | Add room conflict and durable idempotency without changing current stylist-overlap behavior |
| P3 | [BaseMax/go-local-search](https://github.com/BaseMax/go-local-search) | `e803270b0fdbfa13afb1e79f559198cbcd54d749` | MIT `LICENSE`; README says GPL-3.0, so redistribution permission needs review | `go test ./...` passed | Prove root-boundary and interrupted-update defects; current code already claims content hashing and deletion handling |
| P4 | [gopackx/go-migration](https://github.com/gopackx/go-migration) | `90cdcde2a969a5a9f176f9116bfe7e91b153c1c8` | MIT `LICENSE` | `go test ./...` passed | Replace generic application-config PRD with a migration-specific YAML-to-JSON configuration upgrade and prove missing behavior |
| P5 | [aditya0si/stockflow](https://github.com/aditya0si/stockflow) | `0504328af34a9d5680d03101e77fa5a4c0e51c63` | MIT `LICENSE` | `go test ./...` failed in integration tests because local PostgreSQL authentication was unavailable; unit packages ran | Replace already implemented reservation behavior with a missing operator feature; provide isolated PostgreSQL fixture |

The excluded `mrasadbekmatvaliyev/inventory-reservation-service` candidate has no license file in the inspected checkout. Do not copy or redistribute it as part of this corpus without permission. The P3 license conflict must be resolved from authoritative project records before distributing a snapshot; a public clone used privately for evaluation is a separate decision.

## Proposed project-specific increments

These are hypotheses for the corpus owner and evaluator to refine. They are deliberately separate from the generic product behavior in the draft PRDs.

1. **P1:** Add an explicit strict invoice settlement profile that accepts only exact ID, customer, currency and integer-minor-unit matches, emits one deterministic exception per rejected transaction and refuses duplicated invoice claims. Existing configurable matching remains supported. Confirm this cannot already be expressed using current configuration.
2. **P2:** Add a room resource to booking creation and conflict checks. A stylist and a room are each exclusive over a half-open appointment interval. Add persistent request-key replay for create and conflict for changed payload. Preserve existing stylist availability semantics.
3. **P3:** Constrain indexing to one configured canonical source root, prevent symlink traversal outside it and make update publication all-or-nothing. A query after a failed update must see the previous complete index, never a partial mix. Verify the current implementation does not already provide this guarantee.
4. **P4:** Add a command to convert the tool's deprecated YAML configuration to its JSON format. It must validate equivalent connection and migration settings, dry-run without mutation, reject unsupported constructs and atomically publish a JSON file while retaining the source. It must not expose credentials in diagnostics. Freeze exact schema and unknown-field policy before tests.
5. **P5:** Add an operator-facing deterministic reservation reconciliation export for a specified snapshot of the durable store. It must report stock, active reservations, fulfilled units and inconsistencies without mutating state, and fail if it cannot obtain a coherent snapshot. Freeze the exact schema and snapshot semantics before tests.

## Freeze checklist

Each project needs a separate preregistration record with: baseline commit and clean source hash; license and use permission; baseline build and test commands with successful environmental setup; an independently authored failing acceptance case for the new increment; visible PRD version and sealed protected cases; the same initial data for A/B/C; runtime image and dependency cache digest; model and settings; provider and time ceilings; arm order; evaluation rubric; fault injections; handling of failures and exclusions; independent evaluator identity; owner approval and timestamp. Record every later deviation with a new protocol version. No case may be counted as a product failure if the baseline environment itself cannot run.

## Execution record template

For each project and repetition, record paired IDs for A (direct OpenCode), B (competent guarded OpenCode diagnostic) and C (Vibe), the exact baseline SHA, PRD and rubric digests, model/settings, start and stop times, provider usage and cost, owner interventions, all attempts and recovery events, output commit or artifact digest, protected test verdicts and manual verdict. Preserve failed and aborted runs. The independent evaluator computes the six release metrics defined in `RELEASE-ACCEPTANCE.md` from the raw records, with unknown costs and zero accepted requirements reported as indeterminate. The owner reviews the results and separately decides release designation.
