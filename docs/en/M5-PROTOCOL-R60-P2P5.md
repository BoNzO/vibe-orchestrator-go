# M5 R60 targeted C-only P2-P5 quality and reliable completion protocol

Status: prospective R60 targeted C-only P2-P5 protocol prepared on 2026-12-23
(UTC) under R49 standing owner authorization through GO LIVE, after R59
targeted P2 passed on candidate `a0a5449` while P3/P4 failed on full-plan
task-scope/CLI test defects and P5 was interrupted by a provider HTTP/2
PROTOCOL_ERROR reset during a read-only review. R60 repeats all four targeted
P2-P5 slots on corrected candidate `09f8f13`.

## Purpose and scope

R60 runs **exactly four consecutive arm C slots** on fresh fixtures and VMs:
P2-R1-C `r60-s01-p2-r1-c`, P3-R1-C `r60-s02-p3-r1-c`, P4-R1-C
`r60-s03-p4-r1-c`, P5-R1-C `r60-s04-p5-r1-c`. P1 remains outside R59/R60 and
returns only in the final 15-slot qualification on the definitive commit.

## Corrected candidate and R59 fixes

Candidate `09f8f13fbae5793b2de97923d2a9b0875dfa2d2f` (`09f8f13`) adds:

1. **Bounded complete-plan fallback (I196):** a syntactically valid complete
   plan whose tasks exceed the bounded task detail contract (description >400,
   >4 criteria, criterion >160, total >900) is not accepted directly; the
   unfinished run resets and rebuilds via bounded tasks-only outline plus
   detail stages, applying the focused task rules and owner approval. R59 P3
   and P4 complete plans had 5 and 9 criteria and bypassed those bounds.
2. **Production gateway HTTP/1.1 (I194):** production transport disables
   HTTP/2 so long-lived provider traffic cannot fail with peer HTTP/2
   PROTOCOL_ERROR resets (R59 P5 reviewer); wall-clock watchdog deadline from
   R58 remains in force across stream reads with unknown/reservation/no-replay
   fail-closed semantics when terminal/usage are missing.
3. **Planner/developer prompt refinements (I195):** planner searches the
   repository and includes every stale caller/test (including
   internal/cli/*_test.go, cmd/*/main_test.go, e2e) for changed shared
   contracts/output/counters, inspects the real CLI router/global flags and
   tests through it; developer prompts keep primary-key-only updates/releases
   without OR with other columns, single-close resources, forbid import cycles
   in added tests, and require Go flag-compatible help assertions and real
   router parsing. Inherited worker shell/doom-loop fix I171/I193, DeepSeek
   low variant/ADR 0049 I191, staged planner I182/I190, scoped prompt I192,
   reviewer/recovery fixes remain; gate GREEN on `09f8f13`, coverage 80.0%
   (floor 79%), 190 invariants.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r60-p2p5`; root `~/AIorchestrator/m5-measured-r60-p2p5/20261223T150000Z`; run IDs `r60-s01-p2-r1-c` .. `r60-s04-p5-r1-c`; prior roots/fixtures/probes/results never reused. |
| Scope | 4 targeted arm C slots P2-R1-C, P3-R1-C, P4-R1-C, P5-R1-C; no P1, no A/B. |
| Run order | `tests/benchmark/m5/run-order-r60-p2p5-c.csv` SHA-256 `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb`. |
| Code candidate | `09f8f13fbae5793b2de97923d2a9b0875dfa2d2f` (`09f8f13`): I194 production HTTP/1.1 + wall deadline; I195 refined search/import/help prompt rules; I196 bounded complete-plan fallback; inherited fixes; gate GREEN 80.0%, 190 invariants. |
| Public controls | Existing public controls unchanged; independent protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs / relay | New `measured-configs-r60-p2p5` from frozen R22 base with campaign `m5-measured-r60-p2p5`, protocol `M5-R60`, relay hash `fb7601a835c2abd4126f9ff9ca637988022b7dc4c5daf3700d56b1b946e537d0`; manifest `65f3db0cf2c7e0aefd996dc773676f76328b677bbd2853b5be93466357386081`, manifest.sha256 `490a52af8aabf497c148f0749923fbdd303397e971f22128eb9b804c3fb986a9`. |
| Caps / deadline | Campaign **1.00 USD**, per-run **1.00 USD**; static arm C 100 req/intent / 3.21 USD; tokens 16000000/393216; max_attempts=2 productive; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode 1.18.34, Podman 6.2.0, Go 1.27.5; Y deepseek-v4.1-flash low variant, X/R claude-haiku-5-5; per-request worst cases DeepSeek 0.1081344 USD, Claude 0.557056 USD. |
| Capacity | [M5-CAPACITY-PLAN-R60-P2P5](M5-CAPACITY-PLAN-R60-P2P5.md): preflight >=80 GiB, slot floor >=48 GiB, retained <=31 GiB, VM 20 GiB disk/4 GiB memory, verifier 3072m + 256m `/tmp` + 768m cache, VM `vibe-m5r60-s<NN>`. |

## Pass criteria (all mandatory)

All four slots completed, run-scope pN-go-test passed (`public_checks_passed:
true`), verification/review successful, zero unknown calls, zero open
incidents, zero pending intents, observed cost within caps, teardown clean,
public P2-P5 contracts satisfied. Any product failure leaves R60 preserved;
infrastructure/unknown/incident/pending stops campaign closed and leaves
remaining slots pending. No R58/R59 diagnostic count is a final score.

## Post-GO gates

Under R49 standing owner authorization: fresh R60 probe v3 both models (no
retry), live capacity >=80 GiB + Podman policy (stopped default/R12) +
config/baseline/order/cap/policy/binary/helper/evaluator verification before
slot 1. Preparation local no-provider: clean clone/build of `09f8f13` hashed,
configs/preflight PASS, public controls PASS, gate GREEN. No R60 root/DB exists.
All prior roots never retried/reused. After positive R60 only, freeze/run a
separate final 15-slot C-only qualification on the same commit with signed
independent evaluation >=135/150 for GO LIVE; otherwise NO-GO.

## Historical A/B declaration

Historical A/B arms are older measurements; not rerun/comparable. No new A/B.

Protocol digest (SHA-256, digest line omitted): 56b6371da7945a7b9d61904d061e7587e8ded9b27fc8c9f50ac2daeb12fa97e1
