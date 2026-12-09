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
