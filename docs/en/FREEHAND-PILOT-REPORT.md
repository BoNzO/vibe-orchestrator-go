# FreeHand pilot — results (2026-12-09)

Owner-authorized pilot (glm-5.3 prices supplied: input 0.56, output 1.76,
cache read 0.104 USD/1M). Budget cap 50 USD; actual spend ≈ **0.02 USD**
(allowances observed; local cost 0.0000 because Go allowance covered it).

## Arms and scope

| Arm | Definition | Runs |
|---|---|---|
| A | OpenCode direct (`opencode run`, glm-5.3) | 2 PRDs × 3 |
| C | Vibe + OpenCode through the governed relay | 2 PRDs × 3 |
| D | Vibe + FreeHand through the governed relay (image `sha256:ccb8fe…`) | 2 PRDs × 3 |
| B | FreeHand direct | **not runnable**: provider requires `X-Opencode-Session`; FreeHand cannot set headers |

PRDs: P1 "app.txt = one line `hello world`"; P2 "app.txt = two lines, second `beta`".
Acceptance: file content (A) / pipeline verification + content (C, D).

## Results

| Arm | Accepted | Median time | Requests | Allowance/sample |
|---|---|---|---|---|
| A | 6/6 | ~11 s | n/a | unknown (local) |
| C | 6/6 | ~24 s | 3 | 0.0011 USD |
| D | 8/8 post-fix (P1 3/3; P2 5/5 after the fix) | ~12 s | 3 | 0.0008 USD |

D failures (P2 on glm twice, pre-fix): **root-caused** — the provider stream was
complete (tool call + usage + `[DONE]`) and FreeHand closed the connection
early; the gateway counted the hang-up as an upstream failure and lost the
accounting write with the canceled context. Transport fix (I114): terminal
stream + client close is accepted and accounted with a detached context; short
streams still fail closed. P2 on glm then passed 5/5. Card:
`docs/en/evidence/GLM-FREEHAND-ROOTCAUSE-L.yaml`.

## Reading

- Orchestration (C, D) added verification guarantees and bounded telemetry at
  roughly 1.5–2× the wall time of the direct arm; both stayed far below the cap.
- FreeHand is viable through the relay (P1 stable, cost below OpenCode on the
  same prompt), but its glm-5.3 instability on a two-line instruction makes it
  **unfit to replace OpenCode by default today**.
- The A/C/D comparison confounds harness and orchestration exactly as the
  design predicted; the interaction term is now measured, not assumed.

## Verdict

**NO-GO** for switching any role to FreeHand now; keep OpenCode default and the
FreeHand path opt-in behind `--worker-harness freehand`. Next step if pursued:
reproduce the glm-5.3 cancellation with a hermetic fixture, then re-run the
P2 cell before any further comparison.
