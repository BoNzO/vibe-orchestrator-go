# M5 generalization populations and frozen comparison (T16–T17)

Last updated: 2026-12-26. Offline and hermetic: zero provider calls, zero
model generations, zero cost.

## T16 — Population separation

| Population | Location / use | Access |
|---|---|---|
| Development | `evals/dev` + historical R1–R69 failure catalog; tuning/debug | optimizer/developer |
| Held-out hermetic | `evals/heldout`; regression on never-tuned fixtures | grader, out of prompts |
| Qualification M5 | 15 slots P1–P5 on the same candidate | frozen protocol, sealed evaluator |
| Generalization | `evals/generalization` v1: 15 structural variants across 5 families | curator/evaluator only |

`evals/generalization/manifest.json` versions the dataset, records the
frozen criteria, access roles, history and the next-version policy: exposed
cases move to `evals/dev` and are replaced by new structural variants while
the original set remains tracked by id/digest. `internal/generalization.LoadAs`
refuses hidden payload access to the `optimizer` role and permits only
`curator`/`evaluator`; optimizer-facing recipe prompts contain no hidden
dataset payload (pinned by tests).

Variants change structure and domain, not just names:

- diagnostic format: bank-statement TSV and payroll fixed-width records (P1);
- booking/conflict: campus venue rooms and lab-equipment loans (P2);
- index organization: nested project tree and tenant flat namespace (P3);
- CLI router: nested resource CLI and env-profile CLI (P4);
- inventory ownership: warehouse bins and library copy custody (P5).

## T17 — Frozen comparison and results

Criteria, sampling, configuration, recipes, budget and failure handling are
frozen in `evals/generalization/manifest.json` before evaluation; digest is
reported as `criteria_frozen_digest`. `cmd/m5-generalization` (and the drift
test in `tests/evals/generalization_test.go`) compares the checked-in
`report.json`/`report.md` against a fresh hermetic run.

Results at v1:

- known hermetic corpus: 73/73 (1.0000);
- unseen structural variants: 15/15 (1.0000); gap 0.0000;
- false positives 0, false approvals 0, variability 0;
- provider calls 0, cost 0 USD;
- general contract vs pertinent recipe comparison (P1–P5 × planner,
  developer, reviewer): requirements preserved, deterministic protocol
  decision equal, recipe adds 233–338 chars of public contract reminders
  (see `evals/generalization/report.md` table).

Limits (explicit, not waived):

- This measures deterministic context composition, decisions and graders on
  frozen variants, not the quality of generated solutions; measuring that
  requires a separate authorized live experiment with new generations and
  budget.
- Variants were authored offline in this consolidation; true human
  independence between curator and optimizer is procedural and not proven by
  this dataset.
- Sample is small (15 cases); no release requirement on generalization is
  added or changed here.

## A07 — Name/path/layout invariance and classification limits

The frozen v1 dataset remains 15 cases; its families/domains are semantic, not
P1–P5 project labels. `TestGeneralizationNamePathLiteralAndOrderInvariance`
renames case ids/domains/structures, replaces diagnostic literals, moves
directories (`internal/`→`packages/newlayout/`, `cmd/`→`tools/cli/`), renames
CLI commands/entities/fixture ids/file names, renames review scope paths and
reverses contract order; verdicts stay identical. A generic project
(`ledger-service`) receives only `go-general` and preserves its own paths,
literal and CLI name without P1–P5 recipe markers.

Classification of what is actually demonstrated:

1. instruction composition correctness — shown hermetically (recipes/tests);
2. transcript replay correctness — shown at L1 diagnostic replay;
3. artifact contract correctness — shown at L3 with executable oracles;
4. orchestrator decision behavior — partially shown via productive validators
   and isolated suites; full 15-slot real orchestrator loop is not exercised;
5. generative generalization of the model — **not demonstrated** (no model/
   provider generation occurred; requires a separately authorized live
   experiment with independent evaluator and budget).

v1 cases were authored offline during consolidation, not by an independent
human curator, and were not used to tune the product recipes. If any family is
later used for product correction, it must be moved to dev and replaced by new
independent variants before being used again for verification.
