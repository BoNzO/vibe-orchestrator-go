# M5 R66 targeted C-only P2-P5 protocol after service serialization prompt fix

Status: prospective R66 targeted C-only P2-P5 protocol prepared 2026-12-24
(UTC) under `docs/en/M5-OWNER-DECISION-R49-P5ONLY.md` (standing authorization
through GO LIVE, subject to probe/preflight/accounting/cap gates). R64
completed P2/P3/P4 with public checks green, but P5 failed product review at
`tVDAz` because the service read-check-write capacity/idempotency critical
section was unsynchronized and both reviewers requested REWORK; R64 is
preserved untouched and never reused/resumed. R66 repeats the four targeted
C-only slots P2-P5 on corrected candidate `532e647`, adding explicit
serialization and concurrent mock-only test requirements to planner and
developer prompts (I195 extended).

## Scope

Four arm C slots P2-R1-C `r66-s01-p2-r1-c`, P3-R1-C `r66-s02-p3-r1-c`,
P4-R1-C `r66-s03-p4-r1-c`, P5-R1-C `r66-s04-p5-r1-c` on fresh fixtures/VMs.
P1 returns only in the final 15-slot C-only qualification on the definitive
commit.

## Corrected candidate

`532e6473dfe7e7d9f427b2dba66701ef735ed8ff` (`532e647`) extends I195: every
developer prompt requires that a service method performing a multi-call
read-check-write critical section (lookup, capacity/ownership/state check,
then repository mutation) serialize the whole critical section with a mutex
or a single atomic repository operation and add a mock-only concurrent
goroutine test, never leaving an unsynchronized read-then-write; planner
prompts require the same acceptance criterion for atomic capacity/ownership/
uniqueness/idempotency tasks. Inherits I198 visible public-check context in
offline developer prompts and b733400 service-invariant rules. Gate GREEN on
`532e647`, coverage 80.0% (floor 79%), 192 invariants.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign | `m5-measured-r66-p2p5`; root `~/AIorchestrator/m5-measured-r66-p2p5/20261224T082000Z`; runs `r66-s01-p2-r1-c`..`r66-s04-p5-r1-c`; R64 and prior roots never reused. |
| Scope/order | 4 targeted C-only P2/P3/P4/P5; order `tests/benchmark/m5/run-order-r66-p2p5-c.csv` SHA-256 `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb`. |
| Code candidate | `532e6473dfe7e7d9f427b2dba66701ef735ed8ff` (`532e647`; I195 service read-check-write serialization + concurrent mock-only test prompt rules; inherited I198/I195/I194 etc; gate GREEN 80.0%, 192 invariants). |
| Public controls/evaluator | public controls unchanged; protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy/probe | policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs/relay | new `measured-configs-r66-p2p5`, campaign `m5-measured-r66-p2p5`, protocol `M5-R66`, relay `987734fb36916ab1fd0a9205607b712f4b6d476f17bb6cc1f2415d7dafe786fa`; manifest `d85204216e32e121c9854e68d185d0d842f66fae44b31a365da7771032c4dc02`, manifest.sha256 `8fb36f28f9c3f3c49030036cb33a45631c32775116fac9e543be5fc3a14108d1`. |
| Binaries | host `da15cb7d0e12ae8d07e4eb2b5ce0da5c25abaffcfdf059ad681096bc536cb6d4`, guest `1acd6fdf29cce53b14603f1741ea778f37a18b4ba09a3f99188760313ff2d007`. |
| Caps/deadline | Campaign ceiling **4.00 USD** (one 1.00 USD worst-case slot reserve per each of four slots), per-run **1.00 USD**; static arm C 100 req/intent / 3.21 USD; tokens 16000000/393216; max_attempts=2 productive; deadline **4 hours**; unknown fails closed. |
| Models/CLI | OpenCode 1.18.34, Podman 6.2.0, Go 1.27.5; Y deepseek-v4.1-flash low, X/R claude-haiku-5-5; worst cases 0.1081344 / 0.557056 USD. |
| Capacity | preflight >=80 GiB, floor >=48 GiB, retained <=31 GiB, VM 20 GiB/4 GiB, verifier 3072m + 256m `/tmp` + 768m cache, VM `vibe-m5r66-s<NN>`. |

## Pass criteria

All four slots completed, run-scope pN-go-test passed, verification/review
successful, zero unknown calls, zero open incidents, zero pending intents,
observed cost within caps, clean teardown, P2-P5 public contracts satisfied.
Any product failure leaves R66 preserved; infrastructure/unknown/incident/
pending stops campaign closed. R58-R64 diagnostics never final score. After
positive R66 only, freeze/run a separate final 15-slot C-only qualification on
the same commit `532e647` with independent signed evaluation >=135/150 and all
release gates for GO LIVE; otherwise NO-GO. Historical A/B not rerun.

## Post-GO gates

Under R49 standing authorization: fresh R66 probe v3 both models (no retry),
live capacity >=80 GiB + Podman policy + config/baseline/order/cap/policy/
binary/helper/evaluator verification before slot 1. Preparation local
no-provider: clean clone/build `532e647` hashed, configs/preflight PASS,
public controls PASS, gate GREEN; no R66 root/DB exists. Prior roots preserved.

Protocol digest (SHA-256, digest line omitted): 77a5295b97530cb33859a66fdc0ae0941eedc3e73576612b6ddadf9a38aba821
