# M5 R61 targeted C-only P2-P5 quality and reliable completion protocol

Status: prospective R61 targeted C-only P2-P5 protocol prepared 2026-12-23
(UTC) under R49 standing owner authorization through GO LIVE, after R60:
P4 completed on `09f8f13`, while P2 failed two attempts on test import compile
errors, P3 failed a flaky performance check then wrote a test for a nonexistent
CLI subcommand, and P5 blocked after unknown+productive-gate-failure+unknown
because the contained requeue guard used the raw attempt ordinal despite a
remaining productive attempt. R61 repeats all four targeted P2-P5 slots on
candidate `bf6bf14`.

## Scope

Exactly four consecutive arm C slots on fresh fixtures/VMs: P2-R1-C
`r61-s01-p2-r1-c`, P3-R1-C `r61-s02-p3-r1-c`, P4-R1-C `r61-s03-p4-r1-c`,
P5-R1-C `r61-s04-p5-r1-c`. P1 remains outside R61 and returns only in the
final 15-slot qualification on the definitive commit.

## Corrected candidate and R60 fixes

`bf6bf1438b7fbcca384ac97b4a0afe771327b161` (`bf6bf14`) adds:

1. **Contained requeue respects productive budget (I197):** after a contained
   abort, the task requeues while productive attempts < MaxAttempts and
   contained aborted rows <= MaxAttempts, instead of blocking on raw attempt
   row ordinal. Unknown attempts do not consume productive budget; pure
   contained aborts still block after MaxAttempts contained rows. R60 P5 had
   attempts unknown, productive gate failure, unknown and still had one
   productive attempt left.
2. **Developer prompt test-compilation rules (I195):** ensure every referenced
   package is imported and every import used (missing/unused imports both
   rejected by Go), verify CLI subcommands exist in the repository before
   testing them, use unique UUID fixture IDs for shared SQLite tables; keep
   prior no-import-cycle, real Go flag output/router parsing, primary-key-only
   updates/releases, single-close resources, and task-scope planner search
   rules.
3. **Inherited fixes:** I196 bounded complete-plan fallback to staged; I194
   gateway wall-clock deadline + production HTTP/1.1; I193/I171 worker
   shell/doom-loop; I191 DeepSeek low variant/ADR 0049; I190/I182 staged
   planner; I192 scoped prompt; reviewer/recovery fixes. Gate GREEN on
   `bf6bf14`, coverage 80.0% (floor 79%), 191 invariants.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r61-p2p5`; root `~/AIorchestrator/m5-measured-r61-p2p5/20261223T160000Z`; run IDs `r61-s01-p2-r1-c` .. `r61-s04-p5-r1-c`; prior roots never reused. |
| Scope | 4 targeted arm C P2/P3/P4/P5 slots; no P1, no A/B. |
| Run order | `tests/benchmark/m5/run-order-r61-p2p5-c.csv` SHA-256 `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb`. |
| Code candidate | `bf6bf1438b7fbcca384ac97b4a0afe771327b161` (`bf6bf14`, I197 requeue productive budget + I195 prompt test rules + inherited fixes; gate GREEN 80.0%, 191 invariants). |
| Public controls | Existing public controls unchanged; protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs / relay | New `measured-configs-r61-p2p5` from frozen R22 base campaign `m5-measured-r61-p2p5`, protocol `M5-R61`, relay hash `fb7601a835c2abd4126f9ff9ca637988022b7dc4c5daf3700d56b1b946e537d0`; manifest `4f8dbaec98e21a9dbb012010ce6a28c1ba44de8ba4fb5555c1e4dd65d944844e`, manifest.sha256 `f859c1922c01a2cb187311df1db5c8984f403f76b523359a8c2ac1f2652d540e`. |
| Caps / deadline | Campaign 1.00 USD, per-run 1.00 USD; 100 req/intent / 3.21 USD; tokens 16000000/393216; max_attempts=2 productive; deadline 2 hours; unknown fails closed. |
| Models / CLI | OpenCode 1.18.34, Podman 6.2.0, Go 1.27.5; Y deepseek-v4.1-flash low variant, X/R claude-haiku-5-5; worst cases 0.1081344 / 0.557056 USD. |
| Capacity | [M5-CAPACITY-PLAN-R61-P2P5](M5-CAPACITY-PLAN-R61-P2P5.md): preflight >=80 GiB, floor >=48 GiB, retained <=31 GiB, VM 20 GiB/4 GiB, verifier 3072m + 256m `/tmp` + 768m cache, VM `vibe-m5r61-s<NN>`. |

## Pass criteria

All four slots completed, run-scope pN-go-test passed, verification/review
successful, zero unknown calls, zero open incidents, zero pending intents,
observed cost within caps, clean teardown, P2-P5 public contracts satisfied.
Any product failure leaves R61 preserved; infrastructure/unknown/incident/
pending stops campaign closed. R58/R59/R60 diagnostics never a final score.

## Post-GO gates and release boundary

Under R49 standing authorization: fresh R61 probe v3 both models (no retry),
live capacity >=80 GiB + Podman policy + config/baseline/order/cap/policy/
binary/helper/evaluator verification before slot 1. Preparation local
no-provider: clean clone/build `bf6bf14` hashed, configs/preflight PASS, public
controls PASS, gate GREEN. No R61 root/DB exists. All prior roots preserved.
After positive R61 only, freeze/run separate final 15-slot C-only
qualification on same commit `bf6bf14` with independent signed evaluation
>=135/150 and all release gates for GO LIVE; otherwise NO-GO. Historical A/B
not rerun/comparable.

Protocol digest (SHA-256, digest line omitted): 61a096c5f2abae0a3d8f4cc46fd403d0e29cd222475044a1bb2a97039e74830a
