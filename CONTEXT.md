# Domain glossary

Terms agreed during the design interview; proposed future contract, not a claim of current implementation.

- **Owner**: Person authorized to decide scope, acceptance, waivers and resource ceilings.
- **Workspace**: Canonical filesystem root within which a run operates.
- **Run**: One execution of an immutable PRD snapshot.
- **Task approval**: Recorded decision that a task satisfied configured verification at a particular source version.
- **Run completion**: Satisfaction of mandatory orchestration conditions; does not imply product acceptance.
- **Product acceptance**: Owner decision that the delivered software meets the original intent.
- **Evidence validity**: Applicability of recorded verification to the current material verification inputs.
- **Checkpoint**: Recoverable source snapshot associated with execution progress.
- **Acceptance criteria**: Owner-authorized conditions for functional acceptance.
- **Waiver**: Explicit owner decision to excuse fulfillment of a requirement, without claiming fulfillment.
- **Execution budget**: Resources allocated to execution within the owner budget.
- **Owner budget**: Owner-controlled ceiling on execution resources.
- **Candidate change set**: Proposed source changes awaiting integration.
- **Delivery package**: Source version, requirement outcomes, verification evidence, resource accounting and decision history associated with a run.
- **Trusted check**: Owner-controlled verification condition that agents cannot authorize changes to.
- **Project check**: Repository-owned verification condition that may evolve through reviewed development.
- **Execution environment**: Isolated context in which agents or gates perform authorized work.
- **Provider gateway**: Trusted intermediary that grants controlled model access without exposing underlying provider credentials to agents.

- **Verification identity**: Versioned description of the material inputs to a verification result.
- **Infrastructure failure**: Failure of a supporting execution capability rather than of the implementation being attempted.
- **Integrity failure**: Loss of confidence in an execution boundary, recorded state or evidence.
- **Manual intervention**: Owner-authorized modification while automated execution is safely paused.

- **Requirement outcome**: Fulfilled, waived or unfulfilled disposition of an individual requirement; distinct from a task state.
- **Execution integrity**: Confidence that work occurred within authorized ownership, resource and state boundaries.
- **Implementation failure**: Failure of attempted work to meet its implementation or verification requirements.
- **Integration**: Incorporation of a candidate change set into a target source version.
- **Trusted infrastructure**: Execution capabilities whose configuration is controlled by the owner rather than agents.
- **Recovery**: Reconciliation of interrupted work and recorded state before further execution is authorized.
