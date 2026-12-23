# M5 R64 targeted C-only P2-P5 protocol after public-check visibility fix

Status: prospective R64 targeted C-only P2-P5 protocol prepared 2026-12-23
(UTC) under `docs/en/M5-OWNER-DECISION-R49-P5ONLY.md` (standing authorization
through GO LIVE, subject to probe/preflight/accounting/cap gates). R63 stopped
on slot 1 P2 public-check failure (rooms seeded `room-a`/`room-b` while the
public check requires `room-1`; the appended check was present in the config
message but dropped from hardened task prompts) and slot 3 P4 unknown
upstream stream timeout; R63 is preserved untouched and never reused/resumed.
R64 repeats the four targeted C-only slots P2-P5 on corrected candidate
`f3c3794`, with the executable public-check context restored to developer
prompts (I198).

## Scope

Four arm C slots P2-R1-C `r64-s01-p2-r1-c`, P3-R1-C `r64-s02-p3-r1-c`,
P4-R1-C `r64-s03-p4-r1-c`, P5-R1-C `r64-s04-p5-r1-c` on fresh fixtures/VMs.
P1 returns only in the final 15-slot C-only qualification on the definitive
commit.

## Corrected candidate

`f3c3794d104a7c483ac7c211cdd0f7b71427cb2c` (`f3c3794`) fixes the hardened
offline developer prompt so the trusted original project message (including
the appended visible public PRD check source) is retained alongside the
task-scoped instructions and mapped PRD constraints (I198); empty base
messages add nothing. Inherits `b733400` service-invariant prompt rules (I195)
and I197/I196/I194/I193/I191/I192 etc. Gate GREEN on `f3c3794`, coverage
80.0% (floor 79%), 192 invariants.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign | `m5-measured-r64-p2p5`; root `~/AIorchestrator/m5-measured-r64-p2p5/20261223T220000Z`; runs `r64-s01-p2-r1-c`..`r64-s04-p5-r1-c`; R63 and prior roots never reused. |
| Scope/order | 4 targeted C-only P2/P3/P4/P5; order `tests/benchmark/m5/run-order-r64-p2p5-c.csv` SHA-256 `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb`. |
| Code candidate | `f3c3794d104a7c483ac7c211cdd0f7b71427cb2c` (`f3c3794`; I198 visible public check retained in offline developer prompt; inherited fixes; gate GREEN 80.0%, 192 invariants). |
| Public controls/evaluator | public controls unchanged; protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy/probe | policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs/relay | new `measured-configs-r64-p2p5`, campaign `m5-measured-r64-p2p5`, protocol `M5-R64`, relay `6d786ad8d9dac8f3509a01b99e080b2396e532412ad4721979e72139548ce717`; manifest `59c6a1f6c99f72873f24af33661e7e9325282e695b91d053cb92ea964001e60c`, manifest.sha256 `0aa180b1906acebb27c317dbed3fdf60b07e1ef9a422a9125c4fbcee813e91bd`. |
| Binaries | host `25b45d55fb59220bdb8e898ea504d6a7eedf5e9cd723acb04d384f2160dfd0e7`, guest `0449f4c5dc81198438dbe0bacc405c9a7b969747e1528efa31fb1dd7688b668f`. |
| Caps/deadline | Campaign ceiling **4.00 USD** (one 1.00 USD worst-case slot reserve per each of four slots), per-run **1.00 USD**; static arm C 100 req/intent / 3.21 USD; tokens 16000000/393216; max_attempts=2 productive; deadline **4 hours**; unknown fails closed. |
| Models/CLI | OpenCode 1.18.34, Podman 6.2.0, Go 1.27.5; Y deepseek-v4.1-flash low, X/R claude-haiku-5-5; worst cases 0.1081344 / 0.557056 USD. |
| Capacity | preflight >=80 GiB, floor >=48 GiB, retained <=31 GiB, VM 20 GiB/4 GiB, verifier 3072m + 256m `/tmp` + 768m cache, VM `vibe-m5r64-s<NN>`. |

## Pass criteria

All four slots completed, run-scope pN-go-test passed, verification/review
successful, zero unknown calls, zero open incidents, zero pending intents,
observed cost within caps, clean teardown, P2-P5 public contracts satisfied.
Any product failure leaves R64 preserved; infrastructure/unknown/incident/
pending stops campaign closed. R58-R63 diagnostics never final score. After
positive R64 only, freeze/run a separate final 15-slot C-only qualification on
the same commit `f3c3794` with independent signed evaluation >=135/150 and all
release gates for GO LIVE; otherwise NO-GO. Historical A/B not rerun.

## Post-GO gates

Under R49 standing authorization: fresh R64 probe v3 both models (no retry),
live capacity >=80 GiB + Podman policy + config/baseline/order/cap/policy/
binary/helper/evaluator verification before slot 1. Preparation local
no-provider: clean clone/build `f3c3794` hashed, configs/preflight PASS,
public controls PASS, gate GREEN; no R64 root/DB exists. Prior roots preserved.

Protocol digest (SHA-256, digest line omitted): 72096942f731f41c51a7232d33707b926c39882f0170f0d9aceed50cf59f844d
