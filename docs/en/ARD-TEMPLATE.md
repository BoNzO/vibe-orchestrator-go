# Agent Requirement Document — Optional Template

**Status: optional, never a required format.** Adding these sections to a PRD
improves task context; omitting them changes nothing, and every existing PRD
stays valid. They map to fields the platform already reads; nothing here
creates a new state machine or a new service.

## Sections (all optional)

```markdown
## Business problem and impact
What changes if this works; the measurable outcome.

## Current state
How the work is done today, step by step, including the systems used.

## Proposed agent scope
What the agent does, what stays human-only, and what is explicitly out of scope.

## Guardrails and human review
- human-only actions: ...
- irreversible actions: never / require approval
- escalation path: ...

## Evaluation and success criteria
- acceptance criteria per requirement row (the `| ID | priority | requirement | acceptance |` table)
- known hard variants and edge cases
- error tolerance per severity (critical / medium / low)

## Entitlements
- read: ...
- write: ...
- human-only: ...

## Security and governance
Data sensitivity, credential handling, and which gates are mandatory.

## Roles, risks and timeline
Named decision owner, reviewers, and the risks that could block delivery.
```

## Deterministic versus agentic steps

Classify every step before planning (the planner records the split):

| Step type | Owner | Rule |
|---|---|---|
| Fixed-rule transformation, format/schema checks, arithmetic | **code** | never an agent |
| Gates, acceptance, release decisions | **trusted verification** | already deterministic |
| Interpretation, ambiguity, multi-step repair | **agent (Y)** | inside isolation |
| Residual judgement on an irreversible action | agent + human checkpoint | guardrail from this document |

A step marked deterministic that only an agent can satisfy is a review finding,
not a runtime failure: fix the plan, not the definition.

## How the platform uses it

- Readiness (`vibe prd check --strict`, `execution.require_acceptance_criteria`)
  can require an acceptance value on every requirement row; it never rewrites
  the PRD.
- Entitlements map to mounts and role capability; guardrails map to the tool
  policy boundary; error tolerance maps to evaluation weights.
- Nothing in this template is enforced by parsing prose: only the requirement
  table is machine-read.
