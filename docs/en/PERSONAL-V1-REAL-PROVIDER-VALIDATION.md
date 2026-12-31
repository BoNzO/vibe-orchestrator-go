# Personal-v1 real-provider validation

This note records the first real-provider validation of the standalone
`personal-v1` lifecycle produced from commit `2ec4e00` (stabilization Phase 3,
branch `rc3-integration`). It changes no product code: it records observed
results, the successful runs, one fail-closed rejection and the operational
steps required by the environment.

## Fixed configuration

Both successful runs used the same baseline
`a067f47dfca0ff90c59342c954efc14a9be64ede`, the same PRD (greeting fixture),
the same protected acceptance tests and policy, and this fixed profile:

| Setting | Value |
| --- | --- |
| Planner, developer, reviewer | `vibe-gateway/deepseek-v4.1-flash` |
| `provider_max_requests` | 20 per intent |
| `provider_max_cost_usd` | 3.21 per intent |
| `max_cost_usd` | 10.0 per run |
| `recovery_reserve_usd` | 0.01 |
| `max_input_tokens` / `max_output_tokens` | 2000000 / 100000 |
| `max_attempts` / `max_replans` | 1 / 0 |
| `max_wall_seconds` | 900 |
| `wall_semantics` | `active-v2` |

The 10.0 USD run ceiling bounds conservative per-request reservations; the
observed monetary cost of each successful run was below 0.008 USD.

## Results

| Run | Outcome | Candidate | Delivery manifest SHA-256 | FR-01 / FR-02 |
| --- | --- | --- | --- | --- |
| `personal-06` | completed | `ea7d9bbfed403b47ee9a13b7cc56f4ca3cd04873` | `2c103968b0cdf5c3474084beb12b9d5de24ba6212575ace25b0bcc10273ee4c4` | VERIFIED / VERIFIED |
| `personal-07` | completed | `3ed692ac3338c12b51ce5652c045cc3b8f3aad9d` | `667b0bc157367e451c2a9dac4018b2d69dbbe84f433503fa7bbb40e482005f46` | VERIFIED / VERIFIED |
| `personal-08` | blocked (fail-closed) | none | none | rejected |

Successful-run journal counts for both `personal-06` and `personal-07`:
7 intents (6 completed, 1 initially aborted), 29 requests, 7 revoked grants,
0 open incidents, 0 expected effects, 0 pending approvals. Observed cost:
0.0078136 USD for `personal-06` and 0.0075229 USD for `personal-07`.
Criteria digests: `0f3b54edf3d8aeba8356fe4fcb751f939866ef4defb9305ede2ab78aa5c3de5b`
(`personal-06`) and `fb66726b703aa6ed8198c623214481c7af4aa666dcaf10abcc2489aba139666c`
(`personal-07`).

`personal-08` stopped at `blocked` after one iteration with the exact error
`orchestrator: task approval requires complete functional coverage:
proof_tampered for FR-01: invalid or conflicting evidence binding`. The
policy correctly required the FR-01 binding to the run-scope check
`trial-fr01`. The reviewer reported the correct requirement proof; the build
supervisor copied the task-gate reference instead. The check rejected the
inconsistent claim fail-closed. The review-response handling was corrected in
commit `7b3ff67` with a regression reproducing the exact claim and a bounded
correction request under the authorized retry budget. The repeatability check
of three consecutive successes remains open and restarts on a new commit with
a fixed configuration.

## Evidence

- `~/VibeTrial-personal-06` — full state, configuration, delivery manifest
  and logs of the first success (originally created in `~/VibeTrial`).
- `~/VibeTrial-personal-07` — full state, configuration, delivery manifest
  and logs of the second success.
- `~/VibeTrial-personal-08-failed` — preserved state and logs of the
  fail-closed rejection, with `SHA256SUMS` for the archived logs.
- `~/VibeTrial-personal-attempt1` through `~/VibeTrial-personal-attempt5` —
  startup attempts kept as evidence; they document the configuration
  adjustments (input budget above the request cap, cost ceiling covering
  per-request reservations, and cheaper worst-case model reservations).
- `~/VibeTrial-run1`, `~/VibeTrial-run2`, `~/VibeTrial-run3`,
  `~/VibeTrial-negative` — earlier synthetic `trial-v1` vertical trial and
  negative proof, untouched.

## Operational interventions observed

1. A freshly created fixture requires restarting the `vibe-trial-01` VM so
   the `/fence` mount follows the recreated shared directory.
2. Between clean runs the VM runtime (containers and networks in the
   dedicated storage) and the shared staging output directory
   `stages/.outputs` must be emptied; the journal, authority and continuity
   state are recreated for each run identity.
3. The provider key used for the runs was a temporary private file outside
   the shared root and was removed at the end; no configuration with tokens
   is stored in the repository.
4. The OpenCode pane session was confined by the macOS sandbox and could not
   write the worktree or home directories; VibeGO executed these operational
   runs directly under the owner's GO. No product code was changed.
