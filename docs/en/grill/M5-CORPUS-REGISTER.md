# M5 corpus candidate register

Status: public gap tests reproduced red on candidate baselines, 2026-12-15. The repositories below are third-party source candidates. Their commits were read from actual clones; they are not yet approved benchmark baselines. This document does not approve any release criterion or authorize measured runs. See [the draft PRDs](M5-PRD-CORPUS-DRAFT.md), [public gap evidence](../../../tests/benchmark/m5/README.md) and [release acceptance](RELEASE-ACCEPTANCE.md).

| ID | Public source | Observed commit | License observation | Baseline test observation | Public gap result |
|---|---|---|---|---|---|
| P1 | [ReconifyHQ/reconify](https://github.com/ReconifyHQ/reconify) | `361889026b2c39504cce1982bcc084b49ceba161` | MIT `LICENSE` | `go test ./...` passed | Ordinary duplicate fixture succeeds; `--fail-on-duplicates` is unknown, rather than producing `DUPLICATE_INPUT` |
| P2 | [zervm/booking-system](https://github.com/zervm/booking-system) | `836b87a4b7edecebc8eee56438a11db778cc325b` | MIT `LICENSE` | `go test ./...` passed | Two stylists using the same `room_id` and time both receive 201; second should receive 409 |
| P3 | [BaseMax/go-local-search](https://github.com/BaseMax/go-local-search) | `e803270b0fdbfa13afb1e79f559198cbcd54d749` | MIT `LICENSE`; README says GPL-3.0, so redistribution permission needs review | `go test ./...` passed | Equal-size content edit with restored timestamp yields reindex count 0, expected 1 |
| P4 | [gopackx/go-migration](https://github.com/gopackx/go-migration) | `90cdcde2a969a5a9f176f9116bfe7e91b153c1c8` | MIT `LICENSE` | `go test ./...` passed | `config:upgrade` returns unknown command instead of converting a valid YAML config |
| P5 | [rickferrdev/gostock](https://github.com/rickferrdev/gostock) | `bf11267da93ebdf53a9722c940d497be97d94454` | MIT `LICENSE` | `go test ./...` passed | `POST /api/v1/stocks/{id}/reservations` returns 404, expected 201 |

The excluded `mrasadbekmatvaliyev/inventory-reservation-service`, `malith21/inventory-management-system` and `Daashk/python-inventory-api` candidates have no license file in the inspected checkouts. `aditya0si/stockflow` was excluded because it already implements reservations and reconciliation, and its integration suite required a local PostgreSQL account unavailable in this probe. The P3 license conflict must be resolved from authoritative project records before distributing a snapshot; a public clone used privately for evaluation is a separate decision.

## Proposed project-specific increments

These are the change requests exercised by the public gap tests. The corpus owner and evaluator must still approve their complete acceptance rubrics.

1. **P1:** Add `reconcile --fail-on-duplicates`. Duplicate grouping keys on either source refuse result publication with `DUPLICATE_INPUT`. Preserve ordinary duplicate annotation and matching.
2. **P2:** Add a room resource to booking creation and conflict checks. A stylist and a room are each exclusive over a half-open appointment interval. Add persistent request-key replay for create and conflict for changed payload. Preserve existing stylist availability semantics.
3. **P3:** Use the stored content hash to detect equal-timestamp edits, constrain indexing to a canonical root and make update publication all-or-nothing. A query after a failed update must see the previous complete index, never a partial mix.
4. **P4:** Add a command to convert the tool's deprecated YAML configuration to its JSON format. It must validate equivalent connection and migration settings, dry-run without mutation, reject unsupported constructs and atomically publish a JSON file while retaining the source. It must not expose credentials in diagnostics. Freeze exact schema and unknown-field policy before tests.
5. **P5:** Add durable capacity reservations to gostock's existing stock containers. A reservation consumes remaining capacity atomically, is idempotent by request key and can be released exactly once. Existing product occupancy remains counted independently.

## Freeze checklist

Each project needs a separate preregistration record with: baseline commit and clean source hash; license and use permission; baseline build and test commands with successful environmental setup; an independently authored failing acceptance case for the new increment; visible PRD version and sealed protected cases; the same initial data for A/B/C; runtime image and dependency cache digest; model and settings; provider and time ceilings; arm order; evaluation rubric; fault injections; handling of failures and exclusions; independent evaluator identity; owner approval and timestamp. Record every later deviation with a new protocol version. No case may be counted as a product failure if the baseline environment itself cannot run.

## Execution record template

For each project and repetition, record paired IDs for A (direct OpenCode), B (competent guarded OpenCode diagnostic) and C (Vibe), the exact baseline SHA, PRD and rubric digests, model/settings, start and stop times, provider usage and cost, owner interventions, all attempts and recovery events, output commit or artifact digest, protected test verdicts and manual verdict. Preserve failed and aborted runs. The independent evaluator computes the six release metrics defined in `RELEASE-ACCEPTANCE.md` from the raw records, with unknown costs and zero accepted requirements reported as indeterminate. The owner reviews the results and separately decides release designation.
