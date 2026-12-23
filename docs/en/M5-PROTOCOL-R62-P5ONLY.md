# M5 R62 targeted C-only P5-only quality and reliable completion protocol

Status: prospective R62 targeted C-only P5-only protocol prepared 2026-12-23
(UTC) under R49 standing owner authorization through GO LIVE, after R61 on
candidate `bf6bf14`: P2, P3 and P4 all completed with public checks green and
zero unknown/incidents/pending; P5 reached task 2 review then was denied only
by the 1.00 USD *campaign* reservation cap (campaign spent 0.459377 plus
0.557056 Claude reservation exceeded 1.00). R62 runs only P5-R1-C on the same
candidate with campaign cap 1.00 (single slot) to complete the targeted P2-P5
proof.

## Scope

Exactly one arm C slot P5-R1-C `r62-s01-p5-r1-c` on fresh fixture/VM. P2/P3/P4
completed on `bf6bf14` in R61; P1 remains outside targeted proof and returns in
the final 15-slot qualification on the definitive commit.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | `m5-measured-r62-p5only`; root `~/AIorchestrator/m5-measured-r62-p5only/20261223T180000Z`; run ID `r62-s01-p5-r1-c`; prior roots never reused. |
| Scope | Exactly 1 arm C slot P5-R1-C; no P1-P4, no A/B. |
| Run order | `tests/benchmark/m5/run-order-r62-p5only-c.csv` SHA-256 `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85`. |
| Code candidate | Unchanged `bf6bf1438b7fbcca384ac97b4a0afe771327b161` (`bf6bf14`): I197 productive-budget requeue, I195 test prompt rules, I196 bounded plan fallback, I194 gateway wall deadline + HTTP/1.1, inherited fixes; gate GREEN 80.0%, 191 invariants. |
| Public controls / evaluator | Public controls unchanged; protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy / probe | Policy v3 `98f42d97…ad93`; probe v3 `ce692b6f…de28`. |
| Baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs / relay | New `measured-configs-r62-p5only` campaign `m5-measured-r62-p5only`, protocol `M5-R62`, relay `fb7601a835c2abd4126f9ff9ca637988022b7dc4c5daf3700d56b1b946e537d0`; manifest `4c0e715fb21df6019fcae4239c869cab97a8af3719ca434afaee5fee10437558`, manifest.sha256 `df2f38b12ba71f8f8cbec37fa794737f6153fa21d38c5dddb3fec8f113fabe71`. |
| Caps / deadline | Campaign 1.00 USD, per-run 1.00 USD; 100 req/intent / 3.21 USD; tokens 16000000/393216; max_attempts=2 productive; deadline 2 hours; unknown fails closed. |
| Models / CLI | OpenCode 1.18.34, Podman 6.2.0, Go 1.27.5; Y deepseek-v4.1-flash low variant, X/R claude-haiku-5-5; worst cases 0.1081344 / 0.557056 USD. |
| Capacity | [M5-CAPACITY-PLAN-R62-P5ONLY](M5-CAPACITY-PLAN-R62-P5ONLY.md): preflight >=80 GiB, floor >=48 GiB, retained <=31 GiB, VM 20 GiB/4 GiB, verifier 3072m + 256m `/tmp` + 768m cache, VM `vibe-m5r62-s01`. |

## Pass criteria

P5 run completed, run-scope p5-go-test passed, verification/review successful,
zero unknown calls, zero open incidents, zero pending intents, observed cost
within caps, clean teardown, P5 public contract satisfied. Positive R61
P2-P4 plus R62 P5 on same commit `bf6bf14` establish targeted P2-P5 proof;
then freeze/run a separate final 15-slot C-only qualification on this same
commit with independent signed evaluation >=135/150 plus all release gates for
GO LIVE; otherwise NO-GO. R59/R60/R61/R58/R57 and earlier roots preserved.

## Post-GO gates

Under R49 standing authorization: fresh R62 probe v3 both models (no retry),
live capacity >=80 GiB + Podman policy + config/baseline/order/cap/policy/
binary/helper/evaluator verification before slot 1. Any failure blocks without
retry. Preparation local no-provider: clean clone/build `bf6bf14` hashed,
configs/preflight PASS, public controls PASS, gate GREEN. No R62 root/DB exists.

Protocol digest (SHA-256, digest line omitted): 4c1e99ad03e5ba7758ae9bc34a4aadadf3ddfd52e134384366fce514b366197c
