# M5 R24 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-20 after the owner confirmed
explicit GO for the frozen R24 package (`4ea3628` code candidate, `e309a13`
prospective freeze package) for only the two C-only P1/P2 slots, after the R23
structural deadlock was fixed and proven hermetically. **GO** only for the
targeted R24 C-only two-slot trial `m5-measured-r24` under the frozen R24
protocol, freeze, runner, renderer, policy v3, probe v3, persistent baselines,
configs, run order, helper, binaries, evaluator and capacity plan. Release
remains **NO-GO / withheld**; R23 remains closed FAIL and preserved (DB
`open`, not resumed); R22 remains closed and preserved; R21/R20/R19 remain
stopped/failed untouched (zero slots, zero campaign spend, no state.db);
R18/R17/R16/R15/R12 and all historical evidence remain preserved; no
historical probe/result is reused and no A/B is authorized.

## Recorded owner decisions

1. **R24 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r24-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r24-s02-p2-r1-c`), campaign `m5-measured-r24`, on code candidate
   `4ea3628d0fa4cec00f2fee1ca10f92951cc83471` (`4ea3628`). No A/B slot; no
   R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root
   reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; deadline **2 hours**;
   unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R24 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r24:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (preparation observed `95000870912` bytes free, `88.48 GiB`), Podman
   policy only stopped default + exact stopped R12 with no active R12
   processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks both
   slots and is recorded; R23/R22/R21/R20/R19 are not retried.
4. **Gate split and repair:** task-scope verification is task-local
   (`go build ./...`, `go vet ./...`); mandatory public PRD tests run on the
   integrated candidate at run scope. Failed run-scope manifests create at most
   `MaxAttempts` durable repair tasks over the union of plan-authorized
   expected files with the finding in the developer prompt; completion remains
   blocked until a fresh run manifest is green or repair budget is exhausted
   (I177). Failure-focused excerpts are bounded and redacted (I175).
5. **Success boundary:** R24 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R24 preserved
   and does not start A/B or resume R23/R22 as debugger.
6. **Historical preservation:** R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 remain
   untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `4ea3628d0fa4cec00f2fee1ca10f92951cc83471` |
| Freeze package docs commit | `e309a13` |
| R24 protocol body SHA-256 | `42ecccc4063903398257169b11c0a0bce6b32b9ac5325920e0c65ba526a942ad` |
| R24 protocol file SHA-256 | `2070e978fcec6f379833a2169b1e6aa3e572dab8494c4c2284d8eff51688ef83` |
| R24 freeze record SHA-256 | `1bcee93798b38e41222e2a6e4b8f07217bd84a8180bee38f16ccba69ba33d205` |
| R24 capacity plan SHA-256 | `7f0a761417eccc5d4d9679638c69a3f7e2be5d6e58994979a6c4a326b0de8349` |
| R24 runner SHA-256 | `617c3ffc3289c6a12e7359332377efc71b3b0d734c64e06460e0d12a457b34b1` |
| R24 config renderer SHA-256 | `85dd76e12330c7cb314896c4479cbae3a5f8a105a2bb65d1fa85d87c0e0938be` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R24 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R24 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R24 arm C configs manifest | `f0696cda95e71894bb73fe8fc0df046762143e59352c3ddd4f96640676f6f9ee` |
| R24 arm C configs `manifest.sha256` | `6b50aae47b4bf17a46bccf7af9e0ba22f8fdac214cc3432010eb1c2ee410e99a` |
| Host / guest / relay binaries | `c5e842ef…296c6b` / `4e4e1647…1f766` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r24` / `r24-s01-p1-r1-c`, `r24-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r24/20261220T210000Z` |
| R24 preparation evidence | `~/AIorchestrator/m5-freeze-r24/20261220T210000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
