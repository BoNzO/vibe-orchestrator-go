# M5 T20 diagnostic protocol R46 — full development P1-P5 C-only diagnostic (prepared, not executed)

Status: **PREPARED — separate owner GO required; no live action authorized.**
Campaign ID: `m5-t20-diagnostic-r46`. Protocol version: `M5-T20-DIAGNOSTIC`.
Previous campaigns `m5-t20-diagnostic-r2`..`m5-t20-diagnostic-r40` remain preserved,
closed and never resumed; R5 is recorded as `T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET`.
R6 stays frozen and unused. R7 through R30 are preserved with their recorded outcomes and original verdicts; no resume or replay. R15 completed P2 and its signed supplemental offline reevaluation on the verified delivery candidate passed P2.01-P2.10 while the original R15 verdict remains NO_GO. R16 completed P3 and stopped at P4 with NO_GO; its original verdict is preserved; the repaired P3 offline diagnosis passed P3.01-P3.10 as unsigned non-qualifying evidence. R17 completed P4 with a valid delivery (`7c452e62d4861c2aab214fcdf52181989fcba440`) and stopped before P5 because disk capacity was insufficient; its original STOPPED/NO_GO verdict and evidence remain preserved, and P4 remains available for separate offline supplemental diagnosis. R18 stopped at P5 with NO_GO because the planner detail response exceeded the former 400-character description limit; its evidence remains preserved. R19 passed planning but stopped at P5 with NO_GO after repeated worker length aborts; its evidence and original verdict remain preserved. R20 stopped before delivery with NO_GO because the read-only launcher classified an invalid planner event stream; its evidence remains preserved. R21 stopped before delivery with NO_GO because the P5 prompt budget rejected the offline developer prompt at 7848 bytes against 7700 bytes; its evidence remains preserved. R22 stopped at P5 with NO_GO after the task reached review rework and the run blocked without delivery; its evidence remains preserved. R23 stopped before delivery with NO_GO when the outline planner hit a confirmed length termination; its evidence remains preserved. R24 stopped before slot P5 with NO_GO because capacity admitted at the old floor left 15658385408 bytes free against the 17179869184-byte slot requirement; its evidence remains preserved. R25 completed P5 with a valid delivery (`5b137e8e36729962353d223f54060e9433480e24`) but its original verdict remains NO_GO because the independent evaluator process failed; its evidence remains preserved. R26 stopped at P5 with NO_GO because a campaign budget denial became an invalid 502 response at the relay; its evidence remains preserved. R27 stopped at P5 with NO_GO after task 2 blocked with supervisor requested task split; its evidence remains preserved. R28 stopped at P5 with NO_GO after task 1 blocked with supervisor requested rework; its evidence remains preserved. R29 stopped at P5 with NO_GO after task 2 reviewer attach failed when a chat stream ended without final usage; its evidence remains preserved, including one unknown call exposure recorded separately and not transferred to R30. R30 is preserved with its recorded outcome and original verdict, untouched and read-only. R31 is preserved with its recorded failed outcome (mandatory prompt exceeded context budget in the supervisor) and original verdict, untouched and read-only, including its package, root, lock, owner GO and evidence. R32 is preserved with its recorded failed outcome (task 2 blocked after three consecutive execution.worker_length aborted attempts) and original verdict, untouched and read-only, including its package, root, lock, owner GO and evidence. R33 is preserved with its recorded failed outcome (VM inventory/init/inspect passed, Podman machine start returned 125 without preserved stderr; EPERM sandbox causality was not demonstrated; lock preserved and no pre-existing VM removed) and original verdict, untouched and read-only, including its package, root, lock, owner GO and evidence. R34 is preserved with its recorded outcome and original verdict, untouched and read-only, including its package, root, lock, owner GO and evidence. R35 is preserved with its recorded GO_DIAGNOSTIC outcome on P5 and original evidence, untouched and read-only. R36 is preserved with its recorded STOPPED/NO_GO outcome on slot 1 P1 (public gate evidence incomplete and VM start failure before execution) and original evidence, untouched and read-only, including its package, root, lock, owner GO and evidence. R37 is preserved with its recorded STOPPED/NO_GO outcome (P1 and P2 completed; P3 failed in repair/rework) and original evidence, untouched and read-only, including its package, root, lock, owner GO and evidence. R38 is preserved with its recorded STOPPED/NO_GO outcome (slot 1 P1 failed exit 1) and original evidence, untouched and read-only, including its package, root, lock, owner GO and evidence. R39 is preserved with its recorded STOPPED/NO_GO outcome (P1 and P2 completed; P3 failed in repair/rework after supervisor requested rework) and original evidence, untouched and read-only, including its package, root, lock, owner GO and evidence. R40 is preserved with its recorded STOPPED/NO_GO outcome (P1-P4 completed; P5 failed exit 1) and original evidence, untouched and read-only, including its package, root, lock, owner GO and evidence. R41 is preserved with its recorded outcome and original evidence, untouched and read-only, including its package, root, lock, owner GO and evidence; no resume or replay. R42 is preserved with its recorded STOPPED/NO_GO outcome at slot 1 P1 (offline project prompt budget rejected after embedding full v2 public test source in the project message; exit 1, 29 calls, $0.04370033, teardown verified, no incidents/pending) and original evidence, untouched and read-only; no resume or replay. R43 is preserved with its recorded STOPPED/NO_GO outcome at slot 1 P1 (task T1 blocked after 4 attempts because task-scope v2 checks demanded the complete FR behavior while the wiring task T2 was still pending; exit 1, 40 calls, $0.04713208, teardown verified, no incidents/pending) and original evidence, untouched and read-only; no resume or replay. R44 is preserved with its recorded STOPPED/NO_GO outcome at slot 1 P1 (task T1 blocked after 2 attempts because the task-scope generic `go test ./...` gate restored and executed the protected run-scope functional v2 test requiring the pending T2 wiring; exit 1, 61 calls, $0.07819528, teardown verified, no incidents/pending) and original evidence, untouched and read-only; no resume or replay. R45 is preserved with its recorded STOPPED/NO_GO outcome at slot 1 P1 (task gates passed with protected run-scope tests isolated, then task approval blocked after 2 attempts with `proof_tampered for FR-01` because the two reviewers emitted different nonempty interface descriptions for the same run-scope binding; exit 1, 92 calls, $0.10628883, teardown verified, no incidents/pending) and original evidence, untouched and read-only; no resume or replay. R46 is the full development C-only diagnostic of frozen candidate `e1b1556822118517b418d06438fb92fb6819c4f1` (I323 reconciles reviewer descriptions for the same run-scope binding without weakening proof bindings: each description is nonempty and version, implementation path/ref, check ID and test file still must agree, task approval defers the named proof to integrated verification, conflicting structured fields remain proof_tampered, and local/task-scope claims still require exact agreement; I322 run-only test isolation, I321 integrated requirement verification, I318-I320 v2 policies/tests and I305/I303/I301/I299 guidance retained; P1-P5 frozen recipes; legacy public-test source blocks remain stripped and prompt budgets enforced) across P1-P5 once on one candidate under owner-accepted ADR 0053: migration tasks receive production schema and error-contract advice only within remaining base budget, missing schema gate feedback never authorizes suppressing storage failures or expanding scope, prior reviewer test-identifier history remains advisory only, and offline workers keep candidate scope guidance. R8-R44 historical evidence remains preserved and read-only; R45 failed evidence remains preserved and read-only. T20 remains diagnostic/regression only and never transfers to T21/T22 scores; any production qualification still needs separate T21 frozen-candidate qualification (≥135/150 signed plus release gates) and T22 unseen-project generalization as an additional condition. R42 introduces the new package identity `m5-functional-v2` with versioned functional verification policies v2 and protected public behavioral tests for P1-P5 (`P1.json`..`P5.json`, `manifest.json`, `tests/benchmark/m5/public-v2/p1..p5`), derived exclusively from public PRDs including the previously missing P4 `config:upgrade` material. Each policy binds FR-01 and FR-02 explicitly to requirement-level task- or run-scope checks that execute named tests in protected `*_functional_v2_test.go` files; generic `go test` or C1-to-FR mapping never certifies coverage. The verifier records actual named-test execution evidence, task approval never claims whole-requirement verification, integrated delivery requires observed run-scope evidence on the final candidate, legacy policies remain readable without inventing coverage, and `scripts/m5/functional_preflight.py` rejects incomplete bindings before any campaign. R42 configs are new digests rendered from the new package, preserve the existing run-scope public checks alongside the task-scope v2 behavioral checks, and use new package/config identities; frozen R8-R41 evidence, recipes, baselines, evaluator, rubrics, thresholds and packages remain untouched.
I229 checks worker output before creating a candidate effect. Only verified aborted attempts may enter bounded rework under existing limits.
I231 reserves 8192 UTF-8 bytes for developer rework feedback separately from the project base and consolidates paired review findings while retaining attribution and divergent evidence.
I232 preserves eligible predecessor candidate work across isolated rework attempts with provenance, settlement and scope checks, never promoting failed work or increasing max_attempts.
I233 keeps corrective feedback advisory and preserves implicit recipes, context handling and validation contracts within the reserved budget.
I235 pins the canonical task ID in supervisor review prompts, uses a neutral guest instructions filename and rejects review responses targeting another task.
I238 validates every historical delivery result against its own intent, observed candidate/output effects and Git commit, requiring ancestry to the final candidate only for approved integrated tasks while preserving superseded attempts as historical evidence.
I239 records the P3 fileInfo reference repair using named fields with unchanged TestBigNote thresholds; guest performance remains to be verified.
I242 keeps the launchd T20 launcher at Standard QoS (no ProcessType=Background) so the verified 600 s timeout, fail-closed quarantine and container profile are not masked by background throttling; offline p1-go-test runs measured 94-129 s and P1-P5 baseline checks 23-114 s.
I244 validates planner output against the schema requested for the exact stage and retries bounded staged failures with sanitized allowlisted correction guidance; the R14 P1-P5/boundary matrix verifies task limits, description/criteria/total boundaries, retry exhaustion and payload exclusion.
I246 requires staged detail retries to use one to four consecutive named criteria fields (first-fourth), rejects duplicate/missing-intermediate/extra fields, validates ordered criteria against the original contract before merging and preserves existing retry budgets.
I248 isolates diagnostic evaluation from checkout HEAD: the sealed evaluator bridge reconstructs the delivery manifest candidate via git archive into a temporary copy, checks commit and artifact digest and binds the signed result to that digest; historical reevaluation is bound to a pinned evidence manifest SHA-256 without opening historical SQLite.
I250 pins historical diagnosis to a unique slot/run record, paired delivery digest and candidate without opening historical SQLite.
I251 injects the digest-pinned P3 incremental CLI count test at run scope only, and requires JSON reindex counts to match incremental text behavior.
I252 freezes R17 targeted P4-P5 with the P3 reference repair/trusted check, preserved R8-R16 evidence and the corrected evaluator bridge.
I253 freezes R18 targeted single P5 preserving R8-R17, original verdicts and historical evidence, with disk-capacity preflight enforced before admission and standard caps/quota/lock/launcher/verifier/fail-closed protections unchanged.
I254 aligns planner detail budget limits to Unicode code points (512-character descriptions within 900 total, 1-4 criteria of at most 160 each) with named retry feedback and trusted guidance under ADR 0052.
I255 freezes R19 targeted single P5 with candidate ad3b737, preserved R8-R18 evidence and original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I256 binds progressive 3/2/1 targeted read guidance to durable workerLengthStreaks and loop journal evidence after proven contained worker length aborts, without raising prompt/token/retry limits.
I257 freezes R20 targeted single P5 with candidate c2c5f45, preserved R8-R19 evidence and original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I258 varies bounded planner retry guidance for contained stream failures and classifies read-only stream failures without raw event data, accepting no partial plan.
I259 freezes R21 targeted single P5 with candidate b2d881b, preserved R8-R20 evidence and original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I260 sizes P5 recipe v1.2.0 base prompts for mapped requirements and runtime task IDs within 10000 UTF-8 bytes while keeping the separate 8192-byte feedback reserve independent.
I261 freezes R22 targeted single P5 with candidate 58eac40, preserved R8-R21 evidence and original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I262 requires P5 service tests for full stock and resolves replay/payload conflicts before insufficient-capacity rejection, with no stock mutation.
I263 freezes R23 targeted single P5 with candidate a7259c8, preserved R8-R22 evidence and original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I264 isolates remaining outline retries after a confirmed length termination to a bounded baseline path index, PRD, current instructions and schema while details retain source access and limits stay unchanged.
I265 freezes R24 targeted single P5 with candidate c5db41a, preserved R8-R23 evidence and original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I266 reserves the 16 GiB slot admission floor plus 12 GiB transient VM growth and 2 GiB system margin before T20 launch; the 10 GiB retained cap remains independent.
I267 rotates only private completed gate log directories, retaining the five most recent and excluding active/legacy/foreign/unexpected entries.
I268 freezes R25 targeted single P5 with candidate 2448ccd, preserved R8-R24 evidence and original verdicts, the 30 GiB preflight capacity reservation and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I269 injects a digest-pinned run-only HTTP check of P5 stock detail balance fields for empty stock, occupied stock and reservations while preserving legacy used_capacity.
I270 freezes R26 targeted single P5 with candidate afa0616, preserved R8-R25 evidence and original verdicts, the P5 v1.4.0 stock balance run gate and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I271 preserves campaign budget denials through the relay as sanitized HTTP 403 campaign_budget_exhausted with worst-case reservation threshold and no upstream traffic/pending reservation/unknown cost.
I272 freezes R27 targeted single P5 with candidate c8a2a7c, preserved R8-R26 evidence and original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I273 aligns P5 planning and both review paths on atomic reservation boundaries with explicit service checks and transactional proof before delegated capacity enforcement.
I274 freezes R28 targeted single P5 with candidate ad88b82, preserved R8-R27 evidence and original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I275 requires P5 planner, developer including rework, and both reviewers to test real SQLite migrations and changed-quantity conflict without mutation on a reused caller hash.
I276 freezes R29 targeted single P5 with candidate 149c137, preserved R8-R28 evidence and original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I277 requests terminal usage for campaign chat streams before reservation within bounded options; intermediate usage is diagnostic only and missing terminal usage retains unknown reservation without replay.
I278 freezes R30 targeted single P5 with candidate 68502b9 (including 2e77011), preserved R8-R29 evidence including R29 separate unknown exposure, original verdicts, and unchanged caps/quota/lock/launcher/verifier/fail-closed protections.
I285 reserves bounded supervisor input for independent review feedback so supervisor prompts keep review content within the 8192-byte feedback envelope without truncating mandatory context or losing resume evidence.
I286 freezes R32 targeted single P5 diagnostic verification with frozen candidate 3c65703 (supervisor review-feedback budget fix, P5 v1.7.0 release gate), preserved R8-R31 packages/evidence/verdicts/reevaluations/sealed evaluator, frozen recipes, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I287 batches worker edit paths after proven contained length stops with progressively shorter read guidance, without extra attempts, budget growth or partial approval.
I288 freezes R33 targeted single P5 diagnostic verification with frozen candidate 2c4f661 (worker length batching fix, P5 v1.7.0 release gate), preserved R8-R32 packages/evidence/verdicts/reevaluations/sealed evaluator, frozen recipes, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I289 checks OS account resolution before Podman inventory in read-only preflight and reports sanitized VM failure categories; exit 125 alone never proves lock denial and never permits lock removal or retry.
I290 freezes R34 targeted single P5 diagnostic verification with frozen product candidate 2c4f661 and R34 packaging commit 9a3358d (VM diagnostics/preflight fix, P5 v1.7.0 release gate), preserved R8-R33 packages/evidence/verdicts/reevaluations/sealed evaluator, frozen recipes, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I291 prioritizes missing-member compiler diagnostics in developer rework feedback and triggers advisory checks of pinned API, effect scope and fixture boundaries without altering recorded evidence or expectations.
I292 freezes R35 targeted single P5 diagnostic verification with frozen candidate 368681c (missing API evidence/effect scope rework fix, P5 v1.7.0 release gate), preserved R8-R34 packages/evidence/verdicts/reevaluations/sealed evaluator, frozen recipes, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I293 consumes task-scoped functional proof in approval and run-level cross-task coverage in delivery; missing interface/implementation/attempt/candidate-bound proof blocks approval or delivery without changing budgets or protected evaluator.
I294 persists typed recovery decisions before contained worker-length rework/block; exhausted budgets block and duplicate abort bookkeeping is idempotent without changing caps or quarantine.
I295 extends cross-project isolation invariance and production anti-overfitting checks without modifying frozen P1-P5 recipes.
I296 freezes R36 full development P1-P5 C-only diagnostic on frozen candidate beb9cf8, preserving R8-R35 packages/evidence/verdicts/reevaluations/sealed evaluator, frozen recipes, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I297 preflights OS account, VM backend and Podman inventory before consuming the single-use lock and retains sanitized start diagnostics/observed state before teardown without restart or promotion.
I298 freezes R37 full development P1-P5 C-only diagnostic on unchanged frozen product candidate beb9cf8 with R37 packaging at 0d2dba9 (VM preflight/diagnostics fix and successful real launchd rehearsal), preserving R8-R36 packages/evidence/verdicts/reevaluations/sealed evaluator, frozen recipes, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I299 accounts newly admitted run repair tasks atomically with creation under max(previous cap, productive attempts spent + per-task allowance), without renewing unused headroom, doubling grants or changing wall/token/cost/replan limits.
I300 freezes R38 full development P1-P5 C-only diagnostic on frozen candidate 90b20d2 (I299 repair accounting fix, P1-P5 frozen recipes), preserving R8-R37 packages/evidence/verdicts/reevaluations/sealed evaluator, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I301 clarifies candidate scope in initial and length-retry worker prompts (only listed edits reach gates; test current behavior without future wiring) and guides missing/invalid gate API evidence toward fixed candidate_scope advisory without expanding scope or altering expectations.
I302 freezes R39 full development P1-P5 C-only diagnostic on frozen candidate 9d6456b (I301 candidate scope/missing-API guidance fix, P1-P5 frozen recipes), preserving R8-R38 packages/evidence/verdicts/reevaluations/sealed evaluator, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I303 preserves bounded test identifiers from the last tested attempt of the same task and run across interrupted repair attempts in both reviewer prompts; history is advisory only and cannot displace current proof or findings.
I304 freezes R40 full development P1-P5 C-only diagnostic on frozen candidate 58073ad (I303 prior gate evidence preservation across repair reviews, I301 retained, P1-P5 frozen recipes), preserving R8-R39 packages/evidence/verdicts/reevaluations/sealed evaluator, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I305 guides migration tasks with production schema and error-contract advice only within remaining base budget; missing schema gate feedback never authorizes suppressing storage failures or expanding scope.
I306 freezes R41 full development P1-P5 C-only diagnostic on frozen candidate 0c36213 (I305 migration verification and schema failure recovery guidance, I303 retained, I301 retained, P1-P5 frozen recipes), preserving R8-R40 packages/evidence/verdicts/reevaluations/sealed evaluator, separate package/root/GO/lock and unchanged caps/quota/launcher/verifier/fail-closed protections.
I319-I320 define the v2 functional verification policies/public behavioral tests and preflight; I321 verifies split requirements only on the integrated candidate; I322 keeps run-scope protected v2 tests out of task gates while preserving protected identity, run-only restoration and fail-closed red task gates; I323 reconciles differing reviewer interface descriptions for run-scope bindings while preserving exact structured fields and proof deferral. R42, R43, R44 and R45 failed evidence is preserved. R46 freezes the full development P1-P5 C-only diagnostic on frozen candidate e1b1556 (I318-I323) with run-only v2 test isolation, run-scope description reconciliation and new package/config identity preserving R8-R45 evidence and unchanged standard caps/quota/launcher/verifier/fail-closed protections.
Compact feedback retains the review and failed check details, with a hard
512-byte limit for the repair finding including its truncation marker.
Baseline comparisons are offline advisory diagnostics only. A red gate
remains blocking regardless of classification. No automatic repetitions
or changes to the scope, acceptance criteria or pinned baselines are allowed.
Residual verifier latency risk remains open for production.
The live runner MUST be launched through the
session-independent `scripts/m5/t20_launcher.py start` launchd wrapper (bound in the
package manifest launcher digest); the launcher keeps the authorized 5-hour campaign
deadline unchanged and only removes external caller/session lifetime from the chain.
Candidate code commit: `e1b1556822118517b418d06438fb92fb6819c4f1` (I323 run-scope reviewer description reconciliation without weakening proof bindings; I322 run-only isolation retained; I321 integrated requirement verification retained; I318-I320 retained; I305 migration verification and schema failure recovery guidance retained; I303 prior gate evidence preservation retained; I301 candidate scope/missing-API guidance retained; I299 repair accounting retained; P1-P5 frozen recipes; product tree frozen at candidate, only packaging/docs/scripts/tests added on dedicated R46 branch, verified by preflight).

## Scope

- Arm exclusively C; five logical development slots: **P1-P5**
  (slots 1-5, blocks `P1-R1`..`P5-R1`, repetition 1) once on frozen candidate,
  order `tests/benchmark/m5/run-order-t20-diagnostic-r46.csv`.
- Frozen P1-P5 recipes are used only as development regression artifacts; no
  project-specific optimization is introduced in R46.
- No A/B, no reuse of historical campaigns/requests/authorizations/DB/journal/
  VM/budget; new independent campaign/root/DB/journal/execution IDs.
- Frozen candidate, recipes, evaluator seal, baselines, configs, policy.
- T20 is **diagnostic only**; its results never transfer to T21 qualification
  score. R69 remains historical excluded exposure under ADR 0051.

## Budgets and deadline

Global cap proposed **5.00 USD**, per-run cap **1.00 USD**, deadline **5 hours**
(`max_wall_seconds=18000`, never reset). `max_attempts` unchanged (2),
max_replans 0; token caps unchanged (`max_input_tokens=16000000`,
`max_output_tokens=393216`); models unchanged (developer deepseek-v4.1-flash,
planner/reviewer claude-haiku-5-5). Worst-case per-request reservations:
deepseek 0.1081344 USD, haiku 0.557056 USD, both fit per-run 1.00 and global
5.00; the five P1-P5 slot worst-case cumulative is bounded by ledger reservations under the 5.00 USD global cap, not by adding caps. Replicas (ADR 0050, max 1/slot and 2/campaign) do not
increase budgets; all physical costs count in the same global 5.00 cap and
no automatic replica is performed by the runner; any replica requires separate
owner authorization and fresh quota evidence, and a missing/invalid replica
does not fabricate slot completion.

## Provider quota policy (mandatory)

`--require-provider-quota --provider-quota-ttl 15m --provider-quota-min-free 10`
must be frozen at `m5 init`. Evidence uses only real `/v1/usage` point-in-time
meters (rolling/weekly/monthly, status/percent/resetsAt). TTL 15 minutes
(matches the window between probe and admission and per-slot freshness checks;
the runner records a fresh probe before each slot/replica and whenever prior
evidence is expired). Minimum free margin 10% in *all three* windows.

Decision behavior:
- sufficient -> `quota_available`, admission may proceed;
- insufficient margin or percentage/status exhaustion -> `quota_insufficient`
  (block slot/replica; stop);
- missing/invalid/meters unknown -> `quota_unknown` (fail closed, stop);
- observation older than TTL/future timestamp -> `quota_stale` (probe again;
  if unobservable stop);
- HTTP 429 quota (`GoUsageLimitError`/quota markers) -> `quota_insufficient`;
- HTTP 429 rate-only -> `rate_limited` (block/stop);
- auth 401/403 -> `auth_failed` (block/stop);
- timeout -> `timeout`; reset -> `connection_reset`; pre-send failure ->
  `refused_before_send`; potentially received/relay error ->
  `potentially_received`/unknown (block/stop).
No provider availability, API, quota reservation or zero-cost rule is invented.
The probe itself sends no prompt and is not authorized in this preparation.

## Stop policy and quarantine

Stop the campaign fail-closed on any: unresolved unknown call, open incident,
pending intent, quota blocked/unknown/stale/rate/auth/timeout/reset, provider
429, budget exhausted, deadline reached, VM teardown failure, digest drift,
historical contamination/global quarantine bypass, workspace/runtime integrity
failure. A stop preserves all evidence/reservations; no replay/resume; runner
refuses an existing campaign DB.

## Podman VM lifecycle safety

Before creating a slot VM, the runner acquires a valid Podman machine inventory,
requires the target name to be absent, and stops fail-closed on any
unavailable/malformed/ambiguous inventory or pre-existing/active VM collision
without executing destructive pre-clean commands. `machine init` is attempted
only after verified absence; ownership is confirmed by machine inspect identity
before start. Stop/remove teardown is allowed only for a VM created and
identity-verified by the current lease; pre-existing, collision-during-init,
partial/unverified identity and otherwise uncertain VMs are preserved and
reported as incidents. Teardown records stop/remove exits and requires a valid
final inventory confirming absence. Podman 6.2.0 returns exit 125 for `machine
rm` on an absent VM; that condition is never used to remove or ignore a
pre-existing VM.

## External commands and arm C deadline

All T20 external commands use the shared subprocess parameter builder in
`scripts/m5/t20_subprocess.py`: binary inputs are passed byte-identically in
binary mode, text inputs in text mode, no input defaults to text output, and
explicit caller mode/timeout choices are preserved. Infrastructure commands
keep bounded timeouts; `vibe m5 run --arm C` uses a timeout derived from the
absolute campaign coordinator deadline (never the infrastructure 300-second
default and never a reset per slot). Deadline expiry/timeout fails closed,
preserves DB/reservation evidence, verifies owned VM teardown, does not
promote unknown/in-flight to completed and never replays automatically.

## ADR 0050 replica policy

Max one replica per logical slot and two per campaign; eligible only for a
demonstrated infrastructure-invalid original (no send/no uncertain effect/no
productive work/no unknown cost/reservation released) with new execution ID,
root, fixture, VM, journal/domain and immutable original link; same candidate/
config/project/repetition; no deadline reset; all physical costs in global
budget; fresh quota before replica; no functional/quality/REWORK replica.
Runner automatic replicas: **off**; a replica requires separate owner action
and ledger admission evidence.

## Evidence collection and observability

Campaign root contains `state.db`, order copy, configs/manifest, logs, per-slot
fixtures/workspaces, delivery manifests, verification/review evidence, sealed
evaluator outputs and progress log. `scripts/m5/t20_status.py --db ...` reads
existing SQLite/logs to report current slot/project/task/attempt/phase, gate
evidence available in DB, observed/expected/unknown calls, observed cost,
reservation, remaining budget, last quota decision, incidents, pending intents,
disk free, elapsed/deadline and stop reason. No new monitoring infrastructure.

## Diagnostic success criteria (frozen before run)

All must hold: all five targeted slots (P1-R1..P5-R1) completed; public gates green; verification and review
concluded; valid delivery manifests tied to candidate/output/result binding;
zero unresolved unknown; zero unresolved incidents; zero pending intents;
accounting verified; budgets respected; VM teardown correct; independent
diagnostic artifact evaluation completed; zero critical regressions. T20
results are diagnostic only. Passing R43 is diagnostic evidence for P1-P5 and permits requesting a separate
owner decision/protocol; it does not start T21, qualify T21, or transfer any
score.

## Session-independent launcher (R43)

The authorized live start is the short command `scripts/m5/t20_launcher.py start`
with explicit absolute paths for package, owner GO and a fresh root. It validates
GO/package/offline integrity and fresh root before any live effect, atomically
acquires the single-use `O_CREAT|O_EXCL` 0600 lock, writes a one-shot launchd plist
in the per-attempt state directory (never `~/Library/LaunchAgents`), bootstraps
`gui/<uid>` with `RunAtLoad=true`/`KeepAlive=false` and returns. The launchd
wrapper owns `caffeinate`, redirects unbuffered output to a persistent file,
records atomic heartbeat/status/exit code, forwards termination signals to the
child process group, preserves the lock on every outcome and does not restart or
delete it. Read-only monitoring uses `t20_launcher.py status --state-dir ... --db
... --campaign m5-t20-diagnostic-r43 --vm-prefix vibe-m5t20-r43-`; closing it has no
effect on the runner and completion requires final runner-result + evidence
manifest.

## Operational runner and owner GO (A11 completion)

The live path `scripts/m5/run_t20_diagnostic.py --execute --owner-go-record <json> --root <new persistent root> --package <package>`
uses `LiveDependencies` and the same `execute_campaign` control flow exercised
hermetically by fake dependencies. The live CLI has no synthetic/test switch.

Package preparation resolves the candidate with
`git rev-parse --verify <ref>^{commit}` and a commit-type check, and writes only
the full verified 40/64-hex commit into the package manifest and freeze. The
offline preflight and `--validate-only` reject abbreviated, missing, ambiguous
or non-commit candidate references; owner GO keeps strict full-hash validation
and exact manifest binding, so an abbreviated manifest can never pass preflight
or match a future GO.

Owner GO is structured JSON (no ambiguous text): required keys
`schema_version`(1), `status`("APPROVED"), `campaign_id`, complete
`candidate_commit`, `protocol_version`, `package_manifest_sha256`,
`protocol_sha256`, `runner_sha256`, `policy_sha256`, `run_order_sha256`,
`configs_manifest_sha256`, `slots` (exact 1 entry with slot/project/
repetition/arm), `global_cap_usd`(5.0), `per_run_cap_usd`(1.0),
`deadline_hours`(5), `quota_policy` (`require_provider_quota`:true,
`ttl_seconds`:900, `min_free_percent`:10), `owner`, `decision_date`
(YYYY-MM-DD). Duplicate keys, unknown/missing keys, wrong types, bool-as-int,
wrong digests (computed from actual files), altered configs/runner/policy,
wrong slots/budget/deadline/campaign are rejected before probe/init/VM.
`docs/en/M5-OWNER-DECISION-T20-GO.md` remains DRAFT; tests use synthetic GO
only in temporary fixtures.

Runner live flow: validate package/GO/digests/commit/binaries -> capacity
preflight -> PRE_INIT historical isolation ADR 0050/0051 (fresh/absent root,
no historical writers/VMs/authority reuse, R69 read-only preserved) -> pre-init
read-only quota probe via `m5-quota-probe` using the shared
`gateway.NewUsageClient` read-only client (GET /v1/usage only; same
endpoint/credential/transport/TLS/redirect/timeout/parsing/classification as
the production gateway, no inference/ledger authority) ->
fresh root/new DB/order -> campaign init with mandatory quota policy and
`--min-free-bytes` slot floor -> per slot: capacity floor, fresh quota probe,
PRE_SLOT isolation recheck (root permissions, order/protocol digests, state.db
identity, campaign order/caps/quota policy, target slot pending),
independent fixture/VM creation (`vibe-m5t20-sXX`), `vibe m5 run --arm C`,
teardown verified by a valid post-teardown Podman inventory without the VM,
accounting/incident/pending stop checks -> evidence manifest -> independent
diagnostic artifact evaluation -> strict criteria verdict. A failed delivery/
teardown/quota/unknown/incident/pending/capacity/isolation stops before the next
slot; no automatic replica, replay, budget increase or reservation release.

Quota probe output is schema-versioned sanitized JSON for both decisions and
pre-decision failures. Pre-init failures use `client_initialization_failed`,
`credential_unavailable`, `credential_invalid` or `internal_error` with
`decision.status=quota_unknown` and exit 1; provider decisions use exit 3 and
classes `quota_insufficient`, `provider_refusal`, `transport_failure`,
`quota_unknown` or `invalid_provider_response`; exit 0 is reserved for
`quota_available`. The runner rejects malformed/inconsistent schema, exit code
or policy bindings as `invalid_probe_output`, never exposes raw probe output,
and never treats an internal error as exhausted provider quota. Pre-init probes
must not create a campaign database; post-init Phase B probes persist the
decision in the campaign ledger before `AdmitRunWithRoot`, and a successful
first probe never permits skipping the fresh pre-slot probe.

Evidence verification uses real artifacts: review/verification evidence reads
the run's active SQLite plan/tasks/final attempts/reviews/reviewers/rationale/
verification/candidate bindings and ignores REWORK only on superseded attempts
whose final attempt is validly approved. Each approved task's task-scope
verification manifest and durable execution result must bind that task's own
candidate and baseline; consecutive approved tasks must form an integrated
baseline->candidate chain ending in the integrated head commit/base/task/
attempt/manifest matching the expected final candidate, with every candidate
present and ancestral in the workspace repository. Delivery manifests are
checked against the production schema/version/run/final candidate/config
fingerprint/criteria digest/integrated head/attempts/intents output+result
effects bound to the run with result candidates in the integrated ancestry/
verification manifest hashes/DB candidate artifact/result applicability; diagnostic evaluation calls
the external sealed evaluator bridge and verifies one signed diagnostic_only
results bound to campaign/run/slot/project/repetition/completed state/candidate/
artifact/output/result/raw hashes, complete rubric coverage and zero critical
regressions. Podman/process inventory commands fail closed and teardown requires
the valid post-teardown inventory. Evidence: `evidence-manifest.json(.sha256)`,
`runner-result.json`, per-slot logs, state DB.

Capacity policy (`scripts/m5/t20_capacity.py`, hardlink-aware): offline prep
floor 2 GiB; campaign preflight 24 GiB; per-slot floor 16 GiB; retained cap
10 GiB; transient VM growth headroom 12 GiB; SQLite/system margin 2 GiB.
Checks are applied before init and before every slot admission and passed to
`m5 init --min-free-bytes` (16 GiB); insufficient capacity stops fail-closed
and never deletes evidence.
