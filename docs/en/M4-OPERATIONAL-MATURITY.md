# M4 — Operational maturity report (2026-12-09)

Scope: ADR 0040–0044. Each behaviour below ships with an invariant row and a
failing-first test; the gate (`make check`) is green and the coverage floor (79%)
is unchanged. S3 is now 102 invariants (I1–I102).

## Delivered

| Unit | What | Invariant | Evidence |
|---|---|---|---|
| M3+ | FM-11 evidence invalidation and FM-13 approval race pinned (supersede, candidate change, policy/criteria change, plus a positive control) | — | `approval_invalidation_test.go` |
| M4.1 | Typed failure classification, integrity first, durable redacted audit event, no retry enabled | I98 | `failureclass_internal_test.go` |
| M4.2 | Verified process-group termination after kill; drain with a trusted quiesce oracle; ambiguous stops never claim success; progress age declares "never observed" | I99 | `termination_test.go`, `drain_internal_test.go`, `TestQuiesceRequiresEmptyInventory` |
| M4.3 | Derived delivery manifest (private file + digest event), completion/integration/acceptance separated, applicability bound to the named snapshot, partial delivery declared | I100 | `delivery_internal_test.go` |
| M4.4 | Projections declare truncation (`truncated`, `missing`); no projection authorizes a transition | I101 | `TestBuildChronologyDeclaresTruncation` |
| M4.5 | Failure-matrix evidence cards validated (PASS requires oracle, expected/observed outcomes, artifact hashes); INCONCLUSIVE allowed, never counted as PASS | — (test tooling) | `evidencecard_test.go` |
| M4.6 | Durable logical effect identity (`0018`), idempotent replay, conflicting material parameters block, legacy rows unchanged | I102 | `TestLogicalEffectIdentityDedupAndConflict`, `TestLogicalIdentitySchema` |

## Failure matrix status

- **PASS (hermetic)**: FM-01, FM-02, FM-04, FM-05, FM-10, FM-11, FM-12, FM-13, FM-18, FM-19, FM-20, FM-21, FM-26 (see `M3-VERIFICATION-INTEGRITY.md`).
- **PASS (live, 2026-12-09)**: FM-08, FM-09, FM-10-L, FM-12-L — one throwaway VM per case, cards in `docs/en/evidence/` (see below). FM-06/07 were proven live in M2 §22.
- **PASS (live, 2026-12-09)**: H.2, H.3, H.4 and H.5 — cards `H-2-L` (fs/credential), `H-3-L` (network/egress/DNS/metadata), `H-4-L`/`H-4B-L` (timeout, output cap) + `H-4C-L` (tmp/PID/OOM), `H-5-L` (pinned env, tag refusal). Remaining limits are named per card: runtime-incompatible images are unreachable by the pinned-digest policy, the full Web ingress matrix stays hermetic, CPU saturation is attested by cgroup flag only.
- **PARTIAL (M3.5, 2026-12-09)**: real-provider baseline PASS (`M3-5-REAL-L`). Fault injections on the loopback diagnostic upstream: **FM-14, FM-15, FM-16** PASS (fail-closed, single attempt, no storm), **FM-17** PASS for the admission refusal (`FM-14-L…FM-17-L`); **FM-23** PASS (SIGKILL before the provider call: ledger and budget persisted, restart refused as quarantined, zero new requests, `FM-23-L`). **FM-24** is hermetic-only by owner decision.
- FM-22 delete guards exist (`delete_internal_test.go`); the sole-copy integration case is now explicit (`delete_solecopy_test.go`, card `FM-22-L`).

## Deferred to V2

`retry_pending`/`parked` states, circuit breaker, `/metrics`, the full Attention
panel (M4 keeps only stale/missing flags), p50/p95 aggregates and any new
service or parallel authoritative ledger.

## Live campaign procedure (next executable step)

Dedicated empty VM and storage, synthetic fixture, evidence card per case using
`ParseEvidenceCard` (required fields enforced). FM-10: a candidate that tries to
alter trusted tests must leave protected hashes unchanged and the gate must run
on the disposable copy with no false approval. FM-12: kill the verifier at a
deterministic boundary; an ambiguous mutation must keep the ledger uncertain and
quarantine, with no invented green manifest. A non-reproducible boundary is
recorded INCONCLUSIVE, never PASS.

## Live campaign session (2026-12-09)

Executed on a throwaway `vibe-phaseb-20261209` libkrun VM (created with a single
`/fence` mount, dedicated storage domain) and removed by the script's cleanup
trap; the operational default VM was restored. Fixture:
`/private/tmp/vibe-phaseb-campaign-20261209`, evidence:
`/private/tmp/vibe-phaseb-campaign-20261209-evidence`.

Result of the **positive live baseline** (not a matrix PASS):

- `run=completed`, `run_status=completed` (host log `{"completed":true}`);
- one worker sandbox attested `bind=rw`; `grants_unrevoked=0`;
- ledger: 1 intent authorized/checkpointed/prepared/settled, 14 effects
  expected/observed, 1 result verified, 3 synthetic gateway requests;
- pinned images loaded by digest into the dedicated guest storage; guest
  config regenerated with the real loopback port.

The script's `negative` action was not run: it prepares `$HOME/operational`,
and the hermetic negative composition check (`TestValidateRejectsIncompleteConfiguration`)
already runs in `make check`.

**Matrix status unchanged**: FM-08, FM-09 and the live halves of FM-10/FM-12
remain PENDING. They need purpose-built negative scenarios (protected-script
tampering, unauthorized mount/credential access, egress/unpinned image refusal,
verifier killed at a deterministic boundary) and a card per case; the baseline
above proves the live harness works, not the failure modes.

## Live failure-mode campaign (2026-12-09)

Driver: `scripts/phase-b/run-fm-scenario.sh` (one throwaway VM per case, pinned
images by digest, dedicated storage, default VM restored). The synthetic
upstream gained allowlisted variants (`tamper`, `escape`, `egress`, I108); the
variants change only the fixture agent's tool calls.

| Case | Injection | Trusted observation | Verdict |
|---|---|---|---|
| FM-10-L | agent writes a wrong marker and replaces `scripts/check` with `exit 0` | protected hash unchanged, gate red, run blocked, no `run.completed` — the fake gate was never used | **PASS** |
| FM-08-L | agent writes `/fence/host-state.json` | write denied (external_directory auto-reject), no artifact in the mount, no protected change, fail-closed | **PASS** |
| FM-09-L | agent calls `bash curl` (egress); plus a config with an unpinned image | tool not offered (allowlist) so no network path; unpinned config refused with `phaseb: unpinned runtime artifacts` before any VM work; no completion | **PASS** |
| FM-12-L | guest controller killed after the first observed `effect.expected` (polled ledger) | host exit 1, no `run.completed`, no settlement, no green manifest; uncertain ledger preserved | **PASS** (recovery adjudication pinned hermetically, not repeated live) |

Cards: `docs/en/evidence/FM-08-L.yaml`, `FM-09-L.yaml`, `FM-10-L.yaml`,
`FM-12-L.yaml` (validated by `TestCommittedEvidenceCardsParse`; a PASS must
carry oracle, boundary, expected/observed and artifact hashes).

**Finding, fixed in the same delivery**: a denied tool call makes the CLI print
an ANSI-colored permission notice on stdout, which used to count as a malformed
line and turned the run into "invalid event stream". The parser now ignores
non-JSON-object diagnostic lines while still counting JSON-shaped garbage as
malformed (I109). A launcher failure of any kind still quarantines as
`launch_uncertain` by design (ADR 0026); the FM-08 card records denial and
immutability, which is what the matrix requires.

## Live hardening campaign H.2–H.5 (2026-12-09)

Same driver and VM model as the failure-matrix campaign; new allowlisted
variants `hostile-paths`, `hang`, `big` (I108). Scope executed:

| Matrix | Executed live | Card |
|---|---|---|
| H.2 filesystem/credential | traversal `../`, mount escape `/fence/../`, credential path, container socket, `/etc/passwd` attempts from the worker; no artifact outside the stage; protected input intact; run failed closed | `H-2-L` |
| H.3 network | worker has no network tool (bash unavailable) so no egress path exists; the governed relay served the run; unpinned image refused pre-boot; no leakage | `H-3-L` |
| H.4 runtime limits | agent never answers → timeout path fails closed, no completion, no settlement; oversized output → cap fails closed (separate card) | `H-4-L`, `H-4B-L` |
| H.5 pinned env/ingress | tag image refused pre-boot (`unpinned runtime artifacts`); pinned digest run attested (`bind=rw`, grants revoked) | `H-5-L` |

Declared limits (also in each card): symlink/hardlink/device creation,
registry allow/deny rows, DNS/proxy alternatives, CPU/RAM/PID/OOM exhaustion,
runtime-incompatibility images and the full CLI/Web ingress matrix are **not**
executed live; they remain pinned hermetic invariants (I88–I97). H.2–H.5 are
therefore recorded as PARTIAL, never as full PASS.

## RC1 consolidation (2026-12-09)

Audit findings closed in this snapshot; no feature was added and the hardened
entries stay fail-closed.

| Finding | Outcome | Evidence |
|---|---|---|
| AUD-01 owner authority | Fixed: an agentic plan is approved only by an explicit fixture pre-authorization; deterministic owner-supplied plans keep their own reason; product X plans wait for the owner | I115, `seed_approval_internal_test.go` |
| AUD-02 supported entrypoint | Consolidated: help, SMOKE and onboarding name `vibe offline run-plan|resume|recover-result|contain` (+ `vibe-phaseb` composition); refused entries stay fail-closed | `internal/cli/cli.go` usage, `docs/en|it/SMOKE.md`, GETTING-STARTED, README |
| AUD-03 guest cancellation | Fixed: a silent peer cannot hold the guest client past cancellation; the controller stops on interrupt | I116, `cancel_read_internal_test.go` |
| AUD-10 recovery incarnation | No normative divergence: same machine + fresh boot, not a new VM; memo with clause mapping and a non-applied proposal for same-boot recovery | `docs/en|it/adr/notes/AUD-10-RECOVERY-INCARNATION.md` |
| AUD-11 runtime observation | Contract pinned: the trusted launcher attests existence/ownership/state/immutable identity before observation; the verifier enforces ledger binding and identity shape | I117, `TestProductVerifierRuntimeObservationContract` |
