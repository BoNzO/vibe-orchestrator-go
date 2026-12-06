# Domain glossary — v1.2

Target contract; not a claim about implemented behavior.

- **Owner**: authority for scope, acceptance, permissions, waivers, budgets and policy changes.
- **Workspace**: canonical filesystem root subject to exclusive write ownership.
- **Run**: execution of one immutable PRD snapshot.
- **Task approval**: historical decision on task verification at a particular source version.
- **Run completion**: mandatory orchestration conditions satisfied; independent of product acceptance.
- **Product acceptance**: owner's determination that software meets original intent.
- **Requirement outcome**: fulfilled, waived or unfulfilled; a skip is not fulfillment.
- **Evidence validity**: applicability of recorded evidence to current material inputs.
- **Verification identity**: versioned manifest of material verification inputs.
- **Checkpoint**: recoverable source snapshot associated with execution progress.
- **Acceptance criteria**: owner-authorized functional conditions.
- **Waiver**: explicit owner exception without fabricated fulfillment or passing evidence.
- **Execution budget**: dynamic allocation subordinate to owner ceiling.
- **Owner budget**: owner-controlled resource limits.
- **Candidate change set**: proposed source changes awaiting integration.
- **Delivery package / Run Receipt**: evidence-backed source identity, outcomes, accounting and decisions; receipt is a concise projection, not a second store.
- **Trusted check**: owner-controlled verification policy or check.
- **Project check**: repository-owned verification that can evolve through reviewed changes.
- **Execution environment**: isolated context for agent or gate work.
- **Provider gateway**: trusted intermediary holding credentials and granting scoped model access.
- **Infrastructure failure**: failure of supporting execution capability.
- **Implementation failure**: attempted work fails its implementation or verification conditions.
- **Integrity failure**: loss of confidence in boundaries, evidence or recorded state.
- **Manual intervention**: owner-authorized modification while safely paused.
- **Execution integrity**: confidence in ownership, resource and state boundaries.
- **Integration**: incorporation of candidate changes into target source.
- **Trusted infrastructure**: execution capabilities configured by owner, not agents.
- **Recovery**: reconciliation of interrupted work before further execution.
- **Context Manifest**: versioned role-specific index of mandatory context and discoverable authorized sources (D53).
- **Executable Task Contract**: immutable execution projection of an authorized PlanTask and its trusted conditions (D54).
- **Tool Policy Boundary**: model-independent authorization integrated into the execution boundary, not a replacement for OS isolation (D55).
- **Failure fingerprint**: normalized diagnostic signature of a failure and material execution conditions, not proof of identical root cause (D56).
- **Corrective strategy**: explicit materially different approach to a recurring implementation failure (D56).
- **Harness Improvement Loop**: owner-authorized process for turning observed recurring failure into durable regression protection (D57).

- **Correctness oracle**: owner-approved invariants and independent deterministic verification suite, itself checked by critical canary mutants (D58).
- **Canary mutant**: deliberately defective disposable implementation used to test whether verification detects a known violation.
- **Evidence provenance**: verified observation, claimed assertion or recorded human decision; not a guarantee of truth (D59).
- **Operation identity**: durable logical invocation key with effective-input digest (D60).
- **Budget reservation**: outstanding allocated quota held before dispatch until reconciled (D61).
- **Configuration snapshot**: immutable version of effective settings, policy and execution identity, excluding raw secrets (D62).
- **Delta Feedback**: bounded relevant failure evidence and correction constraints (D63).
- **No-progress stop**: halt automatic repair when recurring failure lacks observable improvement (D63).
- **Capability registry**: versioned evidence-backed inventory of supported, unsupported or unknown execution capabilities (D64).
- **Competent baseline**: OpenCode with credible guardrails but without Vibe orchestration (D65).
