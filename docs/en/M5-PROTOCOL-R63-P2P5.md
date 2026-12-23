# M5 R63 targeted C-only P2-P5 quality and reliable completion protocol

Status: prospective R63 targeted C-only P2-P5 protocol prepared 2026-12-23
(UTC) under R49 standing owner authorization through GO LIVE, after R62 P5
reached task 2 review on `bf6bf14` and was blocked by two productive REWORK
verdicts (service Release ownership and Reserve capacity invariant missing).
R61 had already completed P2/P3/P4 on `bf6bf14`; R63 repeats all four targeted
P2-P5 slots on corrected candidate `b733400` with campaign global cap 4.00 USD
(1.00 per-run) and 4-hour deadline so four-slot worst-case reservations cannot
exhaust the campaign ledger.

## Scope

Four arm C slots P2-R1-C `r63-s01-p2-r1-c`, P3-R1-C `r63-s02-p3-r1-c`,
P4-R1-C `r63-s03-p4-r1-c`, P5-R1-C `r63-s04-p5-r1-c` on fresh fixtures/VMs.
P1 returns only in final 15-slot qualification on definitive commit.

## Corrected candidate

`b733400a93a545f4fad9b446de6b8a425d7fb8d1` (`b733400`) adds prompt/contract
rules: planner details must make every balance/ownership/uniqueness criterion
enforceable at the state-owning layer before delegation with mock-only tests;
developer must enforce capacity, resource ownership, parent-stock ownership and
state transitions in service methods before repository delegation (I195).
Inherited: I197 contained requeue productive budget, I196 bounded complete-plan
fallback to staged, I194 gateway wall deadline + production HTTP/1.1, I193/I171
worker shell/doom-loop, I191 low DeepSeek variant/ADR0049, I190/I182 staged
planner, reviewer/recovery fixes. Gate GREEN on `b733400`, coverage 80.0%
(floor 79%), 191 invariants.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign | `m5-measured-r63-p2p5`; root `~/AIorchestrator/m5-measured-r63-p2p5/20261223T210000Z`; runs `r63-s01-p2-r1-c`..`r63-s04-p5-r1-c`; prior roots never reused. |
| Scope/order | 4 targeted C-only P2/P3/P4/P5; order `tests/benchmark/m5/run-order-r63-p2p5-c.csv` SHA-256 `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb`. |
| Code candidate | `b733400a93a545f4fad9b446de6b8a425d7fb8d1` (`b733400`; service-invariant prompt rules + inherited fixes; gate GREEN 80.0%, 191 invariants). |
| Public controls/evaluator | public controls unchanged; protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy/probe | policy v3 `98f42d97…ad93`; probe v3 `ce692b6f…de28`. |
| Baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs/relay | new `measured-configs-r63-p2p5`, campaign `m5-measured-r63-p2p5`, protocol `M5-R63`, relay `fb7601a835c2abd4126f9ff9ca637988022b7dc4c5daf3700d56b1b946e537d0`; manifest `8aa41996786d26781ca4450149ac0bcb8b4d399197ce397e55b761364bbeb5b9`, manifest.sha256 `f2238d09cd079f00dd91756109efd5084dc1d3c236fe4068b9217f5cb7f80ac5`. |
| Caps/deadline | Campaign ceiling **4.00 USD** (one 1.00 USD worst-case slot reserve per each of four slots), per-run **1.00 USD**; static arm C 100 req/intent / 3.21 USD; tokens 16000000/393216; max_attempts=2 productive; deadline **4 hours**; unknown fails closed. |
| Models/CLI | OpenCode 1.18.34, Podman 6.2.0, Go 1.27.5; Y deepseek-v4.1-flash low, X/R claude-haiku-5-5; worst cases 0.1081344 / 0.557056 USD. |
| Capacity | [M5-CAPACITY-PLAN-R63-P2P5](M5-CAPACITY-PLAN-R63-P2P5.md): preflight >=80 GiB, floor >=48 GiB, retained <=31 GiB, VM 20 GiB/4 GiB, verifier 3072m + 256m `/tmp` + 768m cache, VM `vibe-m5r63-s<NN>`. |

## Pass criteria

All four slots completed, run-scope pN-go-test passed, verification/review
successful, zero unknown calls, zero open incidents, zero pending intents,
observed cost within caps, clean teardown, P2-P5 public contracts satisfied.
Any product failure leaves R63 preserved; infrastructure/unknown/incident/
pending stops campaign closed. R58-R62 diagnostics never final score. After
positive R63 only, freeze/run separate final 15-slot C-only qualification on
same commit `b733400` with independent signed evaluation >=135/150 and all
release gates for GO LIVE; otherwise NO-GO. Historical A/B not rerun.

## Post-GO gates

Under R49 standing authorization: fresh R63 probe v3 both models (no retry),
live capacity >=80 GiB + Podman policy + config/baseline/order/cap/policy/
binary/helper/evaluator verification before slot 1. Preparation local
no-provider: clean clone/build `b733400` hashed, configs/preflight PASS,
public controls PASS, gate GREEN; no R63 root/DB exists. Prior roots preserved.

Protocol digest (SHA-256, digest line omitted): 5f9f1772aa27fe4b5ee5128cce96eb125bb6048238c9f0176c0eaf87465c2eb5
