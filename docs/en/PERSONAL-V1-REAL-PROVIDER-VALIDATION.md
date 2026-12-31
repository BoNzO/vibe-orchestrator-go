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

## Repeatability on `8f051ca`

After the fix, three consecutive real-provider runs completed on commit
`8f051ca` from fresh fixtures, state and run identities with the same fixed
profile above. Each run met every success criterion:

| Run | Candidate | Delivery manifest SHA-256 | Intents (completed/aborted) | Requests | Observed USD | Grants revoked |
| --- | --- | --- | --- | --- | --- | --- |
| `personal-09` | `553ddb62db53d0b2885721c2b4a8be2d68b87a3e` | `2405a67816fcd1f70c77307ebb141aeb5f080fe4bd6734482e0f12424a8a6e40` | 7 (6/1) | 30 | 0.0064325 | 7 |
| `personal-10` | `a9a9ac52fbaebde0a7be2bc791f2487817e883f6` | `401a2cb5b7ea8bfc346e0ef0351a630a4e162abdf2f6c2c61ad1e646d4590238` | 9 (6/3) | 38 | 0.0103471 | 9 |
| `personal-11` | `038c4c3245170f985de1f8ab108400c20bf4e979` | `738723d78e189a8681d676ae435735345eaaa48d199742ea326e9c59d1f4c854` | 9 (8/1) | 38 | 0.0092392 | 9 |

FR-01 and FR-02 were VERIFIED in all three delivery manifests, with 0 open
incidents, 0 expected effects and 0 pending approvals in each journal. The
repeatability count on `8f051ca` is 3/3; `personal-06` and `personal-07`
remain valid evidence for the preceding commit `2ec4e00`.

## First real-repository task

A small real bug was used for the first development task on a real Go
repository: `github.com/spf13/pflag` at baseline
`c0c50b8b06a4356ae30eb663acf99017bf26d88b`, where `BoolSlice` accepts padded
boolean values in `Set` but not in `SliceValue.Append` and
`SliceValue.Replace`. OpenCode produced the read-only task card from the
repository; the protected acceptance tests failed on the baseline and passed
on the upstream fix. The fixture, policy, protected tests and fixed profile
above were reused with new run identities and state.

| Run | Commit | Outcome | Candidate | Manifest SHA-256 |
| --- | --- | --- | --- | --- |
| `real-pflag-01` | `e8a37b7` | blocked (fail-closed) | none | none |
| `real-pflag-02` | `6ddca24` | completed | `765f49e93be599e00632f16688aebe56945b053d` | `4a64e2c4337d186dc66e381011be2fdb351de1f69828393d12bc2ca5d6d1da77` |

`real-pflag-01` stopped at the approval gate with `proof_tampered for FR-01:
invalid or conflicting evidence binding`: the two approval reviews cited the
same proof and test file but different implementation references for FR-01
(`(*boolSliceValue).Append` versus `boolSliceValue.fromString`), and the
claim check saved both. Commit `6ddca24` validates implementation references
against the verified task candidate, including receiver-qualified Go
references, and requests one bounded correction when an approval review
conflicts with the independent review; a persistent conflict stays blocked.
The correction path is covered by the offline regression test.

`real-pflag-02` completed with one attempt and 3 passed verification
manifests. FR-01 and FR-02 are VERIFIED on candidate
`765f49e9`; both approval reviews were already concordant on the
receiver-qualified references, so no live correction was needed. Journal:
8 intents (5 completed, 3 aborted), 34 requests, observed cost 0.0173183 USD,
8 revoked grants, 0 open incidents, 0 expected effects, 0 pending approvals.
The candidate diff is one line in `bool_slice.go` plus two regression tests
in `bool_slice_test.go`; OpenCode reviewed it read-only and accepted it for
the real repository. Preparation after the fix took about 3 minutes and the
run took 1 minute 55 seconds (23:08:16–23:10:11).

A second real task came from the open issue backlog of the same repository
(issue #582: multi-record CSV flag values dropped after the first record).
The protected tests `TestStringSliceMultilineCSVAcceptance` (FR-01) and
`TestIPSliceMultilineCSVAcceptance` (FR-02) failed on the baseline and passed
on the delivered candidate.

| Run | Commit | Outcome | Candidate | Manifest SHA-256 |
| --- | --- | --- | --- | --- |
| `real-pflag-03` | `29caf07` | completed | `a5a592435b261fc855ca1f96d627cb5296365635` | `884325ad3a2525e02c535234fcb9d4adda71b12f74dcd54fb4d810dc1ebbf052` |

FR-01 and FR-02 are VERIFIED on candidate `a5a59243`; 1 attempt and 3 passed
verification manifests. The candidate changes `readAsCSV` in
`string_slice.go` to read every CSV record and adds tests in
`string_slice_test.go` and `ip_slice_test.go`; the two approval reviews were
concordant and OpenCode's read-only review accepted the diff. Journal: 6
intents (3 completed, 3 aborted), 35 requests, observed cost 0.0294 USD,
6 revoked grants, 0 open incidents, 0 expected effects, 0 pending approvals.
Execution took 1 minute 41 seconds (23:20:42–23:22:23). Active work around it
took about 10–11 minutes: issue selection and draft tests about 2 minutes,
OpenCode card about 1 minute, fixture configuration about 3.5 minutes, plan
and approval about 2 minutes, delivery verification about 2.5 minutes.

A direct OpenCode run on the same task was then measured: a fresh headless
session on a clean baseline copy, given the same PRD and acceptance tests and
no Vibe diff, finished in 12 seconds end to end with green tests and an
equivalent one-file fix. It did not add regression tests because the PRD did
not ask for them; the Vibe plan did. Test preparation, about 2 minutes, is
common to both flows and reported separately. The comparison covers two flows
with different delivery requirements: for small fixes like #582 direct
OpenCode is the practical choice, while Vibe fits tasks that need explicit
approval, isolation and verifiable delivery proofs.

## Evidence

- `~/VibeTrial-personal-06` — full state, configuration, delivery manifest
  and logs of the first success (originally created in `~/VibeTrial`).
- `~/VibeTrial-personal-07` — full state, configuration, delivery manifest
  and logs of the second success.
- `~/VibeTrial-personal-09`, `~/VibeTrial-personal-10`,
  `~/VibeTrial-personal-11` — full state, configuration, delivery manifest
  and logs of the three repeatability successes on `8f051ca`.
- `~/VibeTrial-personal-08-failed` — preserved state and logs of the
  fail-closed rejection, with `SHA256SUMS` for the archived logs.
- `~/VibeTrial-real-pflag-01-failed`, `~/VibeTrial-real-pflag-02` and
  `~/VibeTrial-real-pflag-03` — full state, configuration, stages, candidate,
  delivery manifest and logs of the real-repository tasks, with `SHA256SUMS`
  for the archived logs.
- `~/VibeTrial-direct-opencode-03` — direct OpenCode comparison for issue
  #582: prompt, run log, candidate diff and `SHA256SUMS`.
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
