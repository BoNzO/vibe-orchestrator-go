# Real-agent smoke test (manual, one run)

The hermetic suite uses a fake CLI and ignores prompts: it proves the
orchestration, not the prompt → schema → agent → output contract. Only a real
agent verifies that contract. The product dispatcher refuses the general
entries (`vibe plan`, `vibe run`, …) by design; the **supported** real-agent
path is the offline lifecycle:

```
vibe offline run-plan   # one owner-approved deterministic plan, isolated
vibe offline resume / recover-result
```

Run this before a release and after any change to prompts, schemas, agent
configs or the adapter.

## Prerequisites

- Go toolchain matching CI (`go version`).
- A pinned Linux arm64 OpenCode image and the relay built from this tree
  (`GOOS=linux GOARCH=arm64 go build -o dist/vibe-m2-relay ./cmd/vibe-m2-relay`),
  with its SHA-256.
- Rootless Podman reachable through a dedicated connection.
- **Real provider**: owner-only key file (absolute, canonical, 0600, no
  symlink, 1..4096 printable bytes) and the caps you authorize; see
  `docs/en/M3-5-REAL-PROVIDER-RUNBOOK.md`. Zero-cost rehearsal: point
  `--m2-provider-upstream` at a loopback synthetic server (non-loopback is
  refused).

## Procedure (real provider)

1. Create a throwaway git repo with a green `./scripts/check` and one
   requirement table:

   ```markdown
   | ID | priority | requirement | acceptance |
   |----|----------|-------------|------------|
   | FR-01 | P0 | Add greeting.txt with one line "hello" | greeting.txt exists with one line |
   ```

2. Write the deterministic plan JSON (one task, `expected_files:
   ["greeting.txt"]`, verification `./scripts/check`) and a private run dir.
3. Run the isolated pipeline with explicit approval and caps:

   ```bash
   vibe offline run-plan \
     --db <state.db> --control <control> --stages <stages> \
     --records <records> --proofs <proofs> \
     --connection <dedicated> --podman "$(command -v podman)" \
     --image-id sha256:<pinned-opencode-image> \
     --m2-real-provider --m2-provider-key-file <owner-key> \
     --m2-real-ack owner-authorized-real-provider \
     --m2-max-requests 4 --m2-max-cost-usd 0.50 \
     --m2-relay-binary <relay> --m2-relay-sha256 <sha256> \
     --run smoke-1 --run-dir <run-dir> --plan plan.json --prd prd.md \
     --approve-plan --workspace <repo> --baseline <commit> \
     --agent build --model vibe-gateway/glm-5.3 --message "<bounded task>"
   ```

4. Expect exit 0, a settled intent, a verified result and the expected file in
   the stage; the command stops at `verifying` (review and gates are separate
   lifecycle steps). Inspect `state.db` for the gateway ledger and grant
   revocation.
5. `git status` in the repo must show no runtime artifacts; the state DB lives
   outside the worktree.

## Failure triage

| Symptom | Likely cause |
|---|---|
| `isolation unavailable` | you used a refused entry (`vibe plan`/`run`); use `offline run-plan` |
| `provider usage preflight refused the run` | meter not ready/rate-limited; do not retry blindly |
| `invalid request` in the gateway log | request shape outside the engine allowlist |
| `launch_uncertain` incident | any launcher failure: quarantine is by design; reconcile before retry |
| `invalid event stream` | malformed JSON events (CLI noise is ignored; JSON defects are fatal) |

## Synthetic Mission Control Evidence fixture

Use this fixture to exercise the real `/v2` server without a provider, Podman,
or an operator journal. The test applies the candidate's embedded migrations
and exports fresh SQLite journals only when an output path is supplied.

```sh
proof_root=$(mktemp -d)
VIBE_BROWSER_FIXTURE_OUT="$proof_root/fixtures" \
  GOTOOLCHAIN=local GOPROXY=off \
  go test ./internal/web -run '^TestBrowserEvidenceFixtures$' -count=1 -v
GOTOOLCHAIN=local GOPROXY=off go build -o "$proof_root/vibe" ./cmd/vibe
```

Each scenario directory contains `vibe.yaml`, `state.db`, and `scenario.json`.
The journals contain only synthetic data. To inspect either scenario, run the
following from the repository root with an unused local port.

```sh
(
  cd "$proof_root/fixtures/current" || exit
  export VIBE_AUTH_TOKEN="$(python3 -c 'import secrets; print(secrets.token_hex(32))')"
  "$proof_root/vibe" serve --config vibe.yaml --bind 127.0.0.1 --port 8789
)
```

Open `http://127.0.0.1:8789/v2`, select `run-e2e`, and use the Evidence panel.
Compare candidate, verification digest, and applicability to `scenario.json`.
The `current` fixture is completed and has a fully applicable run-scope
manifest from the protected Go acceptance test. Compare the SHA-256 and
functional coverage of its `delivery-manifest.json` in the fixture directory.
The dashboard shows the verification summary. Stop the local server with
Ctrl-C before switching fixtures.

Serve `historical` the same way. The run is verifying a newer candidate.
The earlier green manifest is still visible as historical and inapplicable,
with reason `candidate_changed`. There is no delivery manifest for this
fixture. The browser test must treat a historical fulfillment badge as
historical evidence. Fixture IDs and digests for a given export come from
the generated files. Regeneration produces fresh journals and verification manifest IDs.
The run ID stays `run-e2e` in each journal.

This fixture test does not need a browser installation. Provision Playwright,
Chromium and video/trace support for the separate browser harness when its
versions are pinned.

## Optional Mission Control browser proof (`make check-browser`)

`make check-browser` is a reproducible browser proof over the real `vibe serve`
Mission Control (`/v2`) and the Phase 2A synthetic fixtures. It is deliberately
outside `make check` and CI; a missing prerequisite fails with a diagnosis and a
nonzero exit, never a skip.

Provision once on the host (Node 22 and Go 1.27.5 pinned by this repository;
Playwright 1.66.1 is fixed by `tests/browser/package-lock.json`):

```sh
cd tests/browser
npm ci
npx playwright install chromium   # matching Chromium, headless shell, ffmpeg
cd ../..
export PATH="$HOME/sdk/go1.27.5/bin:$HOME/go/bin:$PATH"
```

Run explicitly (single worker, zero retries, declared timeouts; loopback only;
no provider, credentials, VM or promoted pilot bundle):

```sh
make check-browser
# optional elsewhere, must be an absolute new directory outside the checkout:
VIBE_BROWSER_PROOF_OUT="$TMPDIR/vibe-browser-proof/manual-1" make check-browser
```

What it does: builds `./cmd/vibe` from the checkout under test, regenerates
fresh journals with `TestBrowserEvidenceFixtures`, starts `vibe serve` on
`127.0.0.1` with a free port and synthetic token only in the server process,
opens a new Chromium context per scenario (no personal profile), restricts page
requests to the fixture origin, and stops browser and server even on failure.
It reads `/v2` -> `run-e2e` -> Evidence and checks:

- `current` three times with fresh journal/profile: `completed`, exact
  candidate commit, verification manifest digest, full applicability and
  `FR-01` fulfilled; runner-side `delivery-manifest.json` SHA-256, candidate and
  proof link match `scenario.json`.
- `historical`: `verifying`, new candidate, explicit historical-evidence notice
  and `no (candidate_changed)`; no delivery manifest exists. A historical green
  badge is observed, not treated as current proof.
- intentional negative: the harness re-runs `current` with a wrong expected
  digest; the child exits nonzero on the expected `verification manifest
  digest` assertion and preserves its local trace.

The private output directory contains `result.json` (Vibe revision, binary
SHA-256, scenarios, verdict), `positive video` (`video.webm` from a closed
browser context) and the negative `trace.zip`; both are validated offline
(WebM/EBML signature and ZIP integrity). No browser artifacts are written into
the checkout and no dashboard download API is added.
