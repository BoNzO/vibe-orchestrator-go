# M5 dry-run evidence register and NO-GO decision

Status: dry-run phase closed by the owner on 2026-12-17. R9 is the final
non-counted dry run; no R10 is scheduled. This record does not amend the frozen
protocol, freeze or ratification digests in `M5-PROTOCOL.md`, `M5-FREEZE.md` and
`M5-RATIFICATION.md`.

## Owner decision

**NO-GO for the 45 measured runs at the current state (2026-12-17).** The
non-counted dry-run phase is closed with R9 as its final entry. This decision
authorizes no measured slot and does not replace the remaining frozen-protocol
gates.

Reopening this phase requires:

1. a targeted review of the FR-01 evidence; and
2. consolidation of the runtime deltas into a reproducible commit.

No additional dry run is required now. Any future measured campaign still
requires the frozen protocol's remaining prerequisites and a new owner record.

## Verified

- Arms A and B completed under the frozen caps and accounting. USD accounting
  keeps observed, unknown and reserved amounts explicit; an unknown cost is
  never reported as zero. In R9, all 201 calls were `observed`/`measured`
  (`0` unknown, `0` expected), campaign cost was `0.428299 USD`, and the
  campaign cap (`10.70 USD`), per-run cap (`3.21 USD`) and explicit provider
  budget (`100` requests / `3.21 USD` per run) were respected.
- Arm C crossed verification, review and a second attempt. Grounded REWORK
  blocked approval instead of producing a false approval; no delivery manifest
  or `run.completed` was emitted for a blocked run.
- Hermetic tests verify the positive review-to-delivery path (commit `4d9b844`),
  coordinator-deadline propagation and second-review deadline behavior (commit
  `9bcb81b`), and the campaign caps/recovery paths. Named tests include
  `TestHermeticPositiveReviewApprovalDeliveryCompletion`,
  `TestCommandDeadlinePolicy`,
  `TestComposeGuestCommandCarriesCoordinatorDeadline`,
  `TestGuestMainHonorsSuppliedDeadline`,
  `TestCampaignDeadlineDuringSecondReviewRecordsUnknownAndPreservesCandidate`,
  `TestM5ArmCPropagatesCoordinatorDeadline`,
  `TestCampaignPerCallAccountingAndCaps`,
  `TestCampaignGlobalCapAndConcurrency` and `TestCampaignDeadlineTransition`.

## Not demonstrated live

- Arm C completion and delivery were not observed live.
- Arm C execution beyond 15 minutes was not observed live. In the final R9 dry
  run, the C slot ran from `2026-12-17T09:02:25Z` to `2026-12-17T09:15:42Z`
  (`13m17s`, `797.45s`). After `max_attempts: 2`, it ended in a grounded REWORK
  on attempt 2 before the old 15-minute boundary; no timeout or context kill
  occurred. This is a limitation, not a success. Continuation beyond 15 minutes
  is supported only by hermetic tests.

## Evidence register R2–R9

Evidence root: `~/AIorchestrator/m5-dry-run` (private, outside the repository).
The campaign report status `open` is the non-counted
`m5-dryrun` campaign state; it is not a measured campaign result.

| Run | Evidence directory | Result | Calls observed/unknown | Cost USD (reserved) provenance |
|---|---|---|---|---|
| R2 | `evidence-20261216T191736Z` | A/B completed; C failed on recorded gates red (no legacy gate rows) | 114 / 0 | 0.141192 (0.000000) `measured` |
| R3 | `evidence-r3-20261216T204322Z` | A completed; B failed on upstream 503, one unknown call; C pending | 67 / 1 | 0.148499 (0.250000) `unknown` |
| R4 | `evidence-r4-20261216T211555Z` | A/B completed; C failed on reviewer schema host path | 110 / 0 | 0.130779 (0.000000) `measured` |
| R5 | `evidence-r5-20261216T214608Z` | A failed on upstream 503, one unknown call; B/C pending | 42 / 1 | 0.078473 (0.250000) `unknown` |
| R6 | `evidence-r6-20261216T224117Z` | A/B completed; C reached verification/reviews; grounded REWORK blocked at `max_attempts: 1` | 136 / 0 | 0.204329 (0.000000) `measured` |
| R7 | `evidence-r7-20261216T231614Z` | A/B completed; C attempt 1 grounded REWORK, attempt 2 blocked before worker launch by historical checkpoint effect | 123 / 0 | 0.153666 (0.000000) `measured` |
| R8 | `evidence-r8-20261217T001340Z` | A/B completed; C attempt 2 worker completed a candidate and review started, then hardcoded 15-minute guest context deadline killed it; one in-flight unknown call | 202 / 1 | 0.579486 (0.294912) `unknown` |
| R9 | `evidence-r9-20261217T083932Z` | A/B completed; C attempt 1 approval gate failed for missing FR-01 evidence, attempt 2 R/X grounded REWORK and task blocked; 13m17s, no timeout, no delivery | 201 / 0 | 0.428299 (0.000000) `measured` |

### Report and log digests

| Run | Report SHA-256 | Log SHA-256 |
|---|---|---|
| R2 | `94023a0b11c4b40a05858c77e830965285e90f4da45398285afa6abf440781a2` | `8130ef9df40dd41b4f68e5718d89581254c3f8ef55e80a6bcb54cc3cb7899f22` |
| R3 | `13038d192ef33cd7b5bb52fa0e50a9fb95a3ab5e60dccffccdb1eb07e5593306` | `3ad12a1dc96d8e48c1129944d5f552b58fc850152e6093ce9d6998fd38113033` |
| R4 | `f7edcd238b62c0afdeaa149b728d231c37cfc9d3ad501e9ba4219d15f0c24a0e` | `514104182b526a169b713fa91fbf13e2c588168c1350a977fe99289e22a0e412` |
| R5 | `b330de87947ab3065d9547a77d4ca8842c2bf755826065c62aa5656be3843636` | `54fbb7e73db261c6bbf291b9120ccdb30c77890468bc5ebdf2108a1373b41c5b` |
| R6 | `a598714b75d24b150d741ac610d0165200ca6bf122fe6de5adf01905f18ad774` | `16dec201819583374308c75d7b371b96594a7e7a3576c4dd0bd95835fe73d9a8` |
| R7 | `dd3df948dabb069b7bbd03eb73c6461f735488f0551e0e1e458c2e3b84bcd2a1` | `9999138fd8b069e5320d8dbddd531a43e8717800e17a4c22db109e91b65bfcf7` |
| R8 | `0aeea1e123a5a99d569c437f12688c2b38e72b1c3e82dd09e1b43bbcb30edf0e` | `7be5832b689ac01695ed6edae40e11c74d4ab371c3fd2014a11a8935acad7d01` |
| R9 | `d643824ff7158326ebfaf459aba0e22248514653037532b576a8d0520f062e17` | `a329b4aa5a70dd55d6c6cf0bf7913ea3843d9b9f804de1b147408a8ee3e7adfb` |

Each evidence directory also retains its verification summary, and where
applicable its classification/config-change record. R9's state database
SHA-256 is `f16478e056332d66b8f55482862b608c3e9d9bc361c9256abb1088d10e7f8f7d`.

## R9 provenance and limits

- Frozen OpenCode CLI `1.18.34`:
  `~/AIorchestrator/m5-runtime/opencode-1.18.34/node_modules/.bin/opencode`,
  SHA-256 `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea`.
- Guest controller SHA-256
  `a189c15ec9be0b5d5f753cd4c65f56127a380568e2fad6c2ca2cf26d411418f0`;
  host `vibe` SHA-256
  `61c021935233987981284f7acc220e195c0dd4996d573f0755b8c1c99e40794a`;
  relay SHA-256
  `83b35b5f844f8398d5460e48a23b2c6ec295e7a737abcde2414b4dbae21ec612`.
- The R9 controller was rebuilt from the gate-verified working tree at
  `9bcb81b` plus the already-present, gate-verified runtime deltas used by R8
  (required by the frozen arm C configuration, including the explicit provider
  budget and output-cap changes); the isolated commit alone does not contain
  those deltas. The actual `git diff HEAD --binary` SHA-256 at R9 close and
  verification was
  `2474be7972fa895a8090dce3578aad9174bb47db47ef7ff4c9a00dd840451d3a`.
  The R9 `config-change.txt` preserved the same record with the transcription
  typo `2474be7972fa895a8090d807d3578aad9174bb47db47ef7ff4c9a00dd840451d3a`;
  the original file was left unchanged.
- R9 used a fresh fixture and VM; no R7/R8 state was reused. R7 and R8
  evidence directories were preserved unchanged.
