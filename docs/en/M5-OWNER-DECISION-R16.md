# M5 R16 owner decision — GO for C-only two-slot I169 validation

Status: final owner decision recorded on 2026-12-20 under the owner instruction
“Autorizzo la prova R16 C-only di due slot sul commit
a4c29af2495e750de6c7005f24caf59f8e146d9b e sui digest del protocollo/freeze
R16, con cap globale e per run di 1,00 USD. Dopo il GO richiedo probe USD non
conteggiato per entrambi i modelli e preflight live positivi; in caso contrario
nessuno slot parte. Si applica la policy di arresto congelata. Nessun A/B,
nessun auto-resume e nessuna autorizzazione alla release.” **GO** only for the
prospective R16 C-only two-slot validation campaign `m5-measured-r16` under
the frozen protocol, freeze, runner, policy, configs, run order, helper,
binaries, evaluator and capacity plan below. Release remains **NO-GO /
withheld**; R15 remains closed/evaluated and immutable; no A/B is authorized.

## Recorded owner decisions

1. **R16 GO:** authorize exactly two consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P1-R1-C` and slot 2 `P2-R1-C`,
   campaign `m5-measured-r16`, run IDs `r16-s01-p1-r1-c` and `r16-s02-p2-r1-c`
   on code candidate `a4c29af2495e750de6c7005f24caf59f8e146d9b` (`a4c29af`).
   No A/B slot, no R15/R12 fixture or result is reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the global cap; twelve-hour deadline;
   campaign guard enforces the effective `1.00 USD` global/per-run ceilings.
   Missing/unverifiable cost stays unknown and fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh non-counted provider USD probe
   for both `opencode-go/deepseek-v4.1-flash` and
   `opencode-go/claude-haiku-5-5` must show positive `usage.opencode.list_cost`
   with `billing_source=go` (and separately recorded allowance/cost); live
   capacity preflight >= 80 GiB, Podman policy allowing only stopped default
   + exact stopped historical R12 VM with no active R12 processes, config,
   run-order, cap and stop-policy verification, helper/evaluator/baseline
   verification. Any failure blocks both slots; no call or slot starts before
   these gates pass.
4. **Frozen stop/continue policy:** slot 1 product outcome with an observed
   slot-1 domain container may continue to fresh-domain slot 2; historical
   audit failure, unknown cost, incident/quarantine, pending intent,
   gateway/relay/attach/infrastructure/budget stop fails before slot 2 and
   leaves it pending. No automatic resume/replay; no new owner-authorized run
   after a stop. I169 live verification requires slot 2 to pass historical
   assignment and reach the execution-repository lifecycle; later defects are
   recorded separately without starting A/B.
5. **R12 VM / historical evidence:** historical R12 VM remains stopped and
   preserved; R15 and all historical DBs, logs, signed verdicts, fixtures and
   results remain untouched. Protected helper remains under
   `~/AIorchestrator/m5-freeze-inputs/`.
6. **Release separation:** this GO is for a targeted C-only I169 live check
   only; it is not release acceptance and does not authorize release.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `a4c29af2495e750de6c7005f24caf59f8e146d9b` |
| Freeze package docs commit | `f7298884c37355cb2a0685c544a57e48c02f5db3` |
| R16 protocol body SHA-256 | `6cc4612873886a93137eb8a1fc64371a92c0da54d2ef56496c451eb89ca98741` |
| R16 protocol file SHA-256 | `9bbf4cc0afb02a6ceb8458a2b10940ae0ca6beddd63fb0ac0da8dca24d612174` |
| R16 freeze record SHA-256 | `c1ec39d8708a4a5606c10755ebf40a6134e2408bfa9183a6070d48421d56542a` |
| R16 capacity plan SHA-256 | `0173236c6750e34e0296f8f56fad6914c20ba9ef6f4cf0a7baca8412ffa82cfb` |
| R16 runner SHA-256 | `1a91fd9a84f116a2c6d9afcf673f5e9da35a2477f100522efa68862fa7f7932c` |
| R16 policy SHA-256 | `86ba406ae26e8c1dd7ccad75af312c82b6a315bf1c5952da3585e54a7f9e6095` |
| R16 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| Arm C configs manifest | `6c2fc6bf759075a3a1f90bdfc32e3446f06959eed60d39c7d4b32ebd9bf35f5f` |
| Arm C `manifest.sha256` | `223c7fa2acea5cacfae855ec13563914a6efbf7f3fc2f46776391d10202f6bef` |
| Host / guest / relay binaries | `9bed073d…53ce` / `e85dd2d8…941a` / `be031bd7…5fb` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r16` / `r16-s01-p1-r1-c`, `r16-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; 12-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r16/20261220T000000Z` |

This decision authorizes only the two-slot C-only validation; release remains
NO-GO.
