# FreeHand pilot runbook (A–D, authorized ≤ 50 USD)

Status: harness contract and adapter implemented behind the contract; the
pilot **execution** awaits the provider path (owner key or the Vibe relay with
the owner's ephemeral grant). No paid call has been made.

## What is already in place

- `internal/harness`: engine-neutral contract — one vocabulary
  (`session/model_call/text/tool_start/tool_end/retry/usage/result`), one
  session per attempt, exit taxonomy (0/1/2/130), usage as a claim (I110).
- `internal/harness/freehand`: argv builder (`-p TASK --json --provider
  openai-chat --api-base <relay> --api-key-env <VAR>`) and stream/exit
  normalisation; **not wired** into the orchestrator.
- Contract tests run on both fake engines (`make check`).

## Pilot design (unchanged)

Arms: A OpenCode direct, B FreeHand direct, C Vibe+OpenCode, D Vibe+FreeHand.
2 PRDs × 3 repetitions × 4 arms = 24 runs, one frontier model, budget cap
**≤ 50 USD total**, hard stop at the cap. Fairness: same model/endpoint,
same initial repo and frozen acceptance criteria, independent verifier,
costs from the provider/relay, versions pinned.

## Execution prerequisites

1. Provider path: either the owner key file (M3.5 runbook) or the Vibe relay
   with an ephemeral grant for the pilot; FreeHand points at the relay via
   `--api-base` and reads the token from an env var.
2. A pinned FreeHand build (commit recorded) inside the same isolation class
   as the direct arms; direct arms run in a dedicated container/VM.
3. Evidence per run: acceptance results, cost, tokens, retries, time,
   config fingerprint (I104) and corpus version.

## Stop conditions

Any allowlist refusal, budget breach, invariant violation or false approval
stops the pilot; INCONCLUSIVE is a valid result and never becomes PASS.

## Preflight result (2026-12-09)

- Arm A (OpenCode direct, `glm-5.3`) **works**: 17 s, one file changed, exit 0;
  local cost unknown (reported as unknown, never zero).
- Arm B (FreeHand direct, `openai-chat`) is **blocked at the provider**:
  `opencode.ai` answers HTTP 400 "missing x-opencode-session". FreeHand has no
  custom-header support, so the only route that can add that header is the
  governed Vibe relay.
- Arms C/D require wiring the adapter into the orchestrated relay path, which
  the PoC deliberately did not do.

Card: `docs/en/evidence/FREEHAND-PREFLIGHT-L.yaml`. The pilot stays **BLOCKED**
pending an owner decision: wire the adapter behind a flag (new mission, new
invariant), provide a provider endpoint that does not require the header, or
accept arm A only.

## Wiring status (2026-12-09)

The opt-in wiring is implemented: `--worker-harness freehand` selects the
pinned FreeHand image, the worker tail speaks only to the governed relay, the
token travels by env name, streams are normalised per engine, and a wrong
engine/image pair is refused before any container work (I111,
`docs/en/FREEHAND-WORKER-IMAGE.md`). OpenCode remains the default and its argv
is byte-identical.

Blocking the D arm on `glm-5.3`: the real allowlist needs documented list
prices to compute a conservative worst-case bound. Until the owner supplies
them, D can run only with `deepseek-v4.1-flash` inside the 0.50 USD cap.

## D-arm live result (2026-12-09)

`--worker-harness freehand` ran end-to-end through the governed relay with the
real provider: 2 requests, 2203/278 tokens, allowance 0.000219 USD, grants
revoked, intent settled, result verified, `app.txt = "candidate newline"`
(card `docs/en/evidence/FREEHAND-D-L.yaml`). The relay pins the intent
(`X-Vibe-Intent`) and the gateway validates the FreeHand body shape per engine
(I113); model used: `deepseek-v4.1-flash`.

Remaining: `glm-5.3` needs documented list prices before it enters the
real-model allowlist, otherwise the A–B comparison on the pilot's frontier
model cannot run.
