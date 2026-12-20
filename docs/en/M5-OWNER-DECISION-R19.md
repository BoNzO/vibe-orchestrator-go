# M5 R19 owner decision — GO for targeted C-only two-domain settlement verification

Status: final owner decision recorded on 2026-12-20 under the owner message
“Ora procedi”, following presentation of the prospective R19 package and the
explicit statement that R19 had no owner GO yet. **GO** only for the targeted
R19 C-only two-slot settlement verification `m5-measured-r19` under the frozen
R19 protocol, freeze, runner, policy v3, persistent baselines, configs, run
order, helper, binaries, evaluator and capacity plan below. Release remains
**NO-GO / withheld**; R18 signed verdicts/DB/evidence and R17/R16/R15/R12
remain preserved; no historical result or probe is reused and no A/B is
authorized.

## Recorded owner decisions

1. **R19 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r19-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r19-s02-p2-r1-c`), campaign `m5-measured-r19`, on code candidate
   `2b3a2fc53e6f148ab3ccfec87bec1b72721401a4` (`2b3a2fc`). No A/B slot; no
   R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; short campaign deadline
   **2 hours**; campaign guard enforces effective `1.00 USD` global/per-run
   ceilings. Missing/unverifiable cost stays unknown and fails closed.
3. **Mandatory post-GO pre-slot gates:** a fresh R19 non-counted provider USD
   probe for both `opencode-go/deepseek-v4.1-flash` and
   `opencode-go/claude-haiku-5-5` must show positive `usage.opencode.list_cost`
   with `billing_source=go`; live capacity preflight >= 80 GiB (after cleanup
   live free space was about 83.55 GiB; the post-GO live check remains
   mandatory), Podman policy only stopped default + exact stopped historical
   R12 VM with no active R12 processes, persistent baseline verification
   (commits/trees/locked files/clean status), config manifest/config/order/cap/
   policy verification, helper/evaluator/binary verification. Any failure
   blocks both slots. The R18 probe is not reused.
4. **Policy v3:** I169 verdict depends on the recorded lifecycle admission
   passage (`admission_passed`) rather than a generic later `discovery:`
   recovery word; specific historical-audit failures still stop before slot 2;
   no automatic resume/replay.
5. **Success boundary:** R19 verifies the cross-domain settlement fix (I172)
   and recorded I169 verdict (I173) only. Slot-2 product-level failures after
   a durable settled lifecycle result are recorded separately without A/B.
   Even a pass does not demonstrate the functional release threshold; release
   remains NO-GO pending full independent C evaluation and separate owner
   sign-off.
6. **Historical preservation:** R18 signed verdicts/DB/evidence and
   R17/R16/R15/R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `2b3a2fc53e6f148ab3ccfec87bec1b72721401a4` |
| R19 protocol body SHA-256 | `5a7851c5e8d0bbb6d8e138af140bda2250f6c9c474ff1cede80ed378f5ff5d9d` |
| R19 protocol file SHA-256 | `9d5b3194db3ae5babe016e50fcb6328e4219b4e91d6fcc8bef10cdacfd48731e` |
| R19 freeze record SHA-256 | `3b670618727425247f354af66326ed2f47b48d538b95fe17be36e8b46c1b5694` |
| R19 capacity plan SHA-256 | `7e49e664e9c75642c4695d836448c839af2d4107fd0a9afe27fd49655d31545c` |
| R19 runner SHA-256 | `a0fbaf2398744bd87f689c59bf998ff329400ab123fd8707c3c4c1a07ced5804` |
| R19 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R19 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R19 arm C configs manifest | `41c6c56df888eb8d42726aca1de61ac336a6e27ef1c6f11957642167027d24c8` |
| R19 arm C configs `manifest.sha256` | `eca99f7760253272fc1b6dee5d59774dd19c8762632fa0b2a1644cc0d0b4a346` |
| Host / guest / relay binaries | `ef079efb…0038b` / `34cbd634…2fb5b` / `be031bd7…5fb` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r19` / `r19-s01-p1-r1-c`, `r19-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r19/20261220T160000Z` |
| R19 preparation evidence | `~/AIorchestrator/m5-freeze-r19/20261220T160000Z/` |

This decision authorizes only the targeted two-slot C-only settlement
verification; release remains NO-GO and the functional threshold still
requires a later full demonstration.
