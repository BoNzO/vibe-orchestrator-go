# M5 R17 owner decision — GO for C-only two-slot I169 validation

Status: final owner decision recorded on 2026-12-20 under the owner decision
“GO esplicito R17” in response to the recommendation “Raccomando GO per la
sola prova C-only R17, se vuoi autorizzare il costo entro 1,00 USD globale e
1,00 USD per run. Il GO deve riferirsi al commit
4849345c24efd87acd8e59565997483fda05c869 e ai digest completi del pacchetto
R17. Dopo la tua decisione, servono un nuovo probe USD per entrambi i modelli
e il preflight live; se uno fallisce, nessuno slot parte. R16 resta un
preflight fallito, senza slot. R17 non include A/B e non costituisce una
decisione di release: release NO-GO.” **GO** only for the prospective R17
C-only two-slot validation campaign `m5-measured-r17` under the frozen
protocol, freeze, runner, policy, persistent baselines, configs, run order,
helper, binaries, evaluator and capacity plan below. Release remains
**NO-GO / withheld**; R16 remains a preflight failure with zero slots and no
`state.db`, and its IDs/root/fixtures/probe are never reused; no A/B is
authorized.

## Recorded owner decisions

1. **R17 GO:** authorize exactly two consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P1-R1-C` and slot 2 `P2-R1-C`,
   campaign `m5-measured-r17`, run IDs `r17-s01-p1-r1-c` and `r17-s02-p2-r1-c`
   on code candidate `4849345c24efd87acd8e59565997483fda05c869` (`4849345`).
   No A/B slot, no R16/R15/R12 fixture or result is reused.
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
   + exact stopped historical R12 VM with no active R12 processes, persistent
   baseline verification (commits/trees/locked files/clean status), config
   manifest/config/order/cap/policy verification, helper/evaluator/baseline
   verification. Any failure blocks both slots; no slot starts before these
   gates pass cumulatively. The R16 probe is not reused.
4. **Frozen stop/continue policy:** slot 1 product outcome with an observed
   slot-1 domain container may continue to fresh-domain slot 2; historical
   audit failure, unknown cost, incident/quarantine, pending intent,
   gateway/relay/attach/infrastructure/budget stop fails before slot 2 and
   leaves it pending. No automatic resume/replay; no new run after a stop
   without new owner authorization. I169 live verification requires slot 2 to
   pass historical admission and reach the execution-repository lifecycle;
   later defects are recorded separately without starting A/B.
5. **Persistent baselines / historical evidence:** pinned P1–P5 baselines
   live under persistent `~/AIorchestrator/m5-baselines-20261220` (not
   `/private/tmp`); historical R12 VM remains stopped and preserved; R15/R16
   and all historical DBs, logs, signed verdicts, fixtures and results remain
   untouched. Protected helper remains under
   `~/AIorchestrator/m5-freeze-inputs/`.
6. **Release separation:** this GO is for a targeted C-only I169 live check
   only; it is not release acceptance and does not authorize release.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `4849345c24efd87acd8e59565997483fda05c869` |
| Freeze package docs commit | `c078ef486f97fd5527f89c4a60bd4c1e0b891e6c` |
| R17 protocol body SHA-256 | `bfe85108dd4cb98c70fee6ad81417b189e721cd63ef12fa7443ec325d86cfef3` |
| R17 protocol file SHA-256 | `7d6fdd8767aa53b705a0d0b523e9c467bf2ecb1a705127ede35882c20715cace` |
| R17 freeze record SHA-256 | `700e76ac99c450161d6a62a964e366bd58a5d2004376d209d76e47ecfea9aaa3` |
| R17 capacity plan SHA-256 | `ca98249f22f9a3334e2deae4bda727adf43d6aa8623ac4aff7c42ff3367dad98` |
| R17 runner SHA-256 | `322885ba3ac5a3f2da277505ba6247677eb799a1b52f5698a3a16c15baff0fb5` |
| R17 policy SHA-256 | `86ba406ae26e8c1dd7ccad75af312c82b6a315bf1c5952da3585e54a7f9e6095` |
| Persistent baseline preflight SHA-256 | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Renderer SHA-256 | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| R17 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| Arm C configs manifest | `1e872fa8282fbe32cc117ffc6a894dfe9e7589c7ca3f32dc6abd60fce1abb1de` |
| Arm C `manifest.sha256` | `2241cee2788ff3c3cbbb02cdd0e29d7878073dc87a40025a0e0ee24ef70f44ac` |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220`; P1–P5 commits/trees/files pinned per [M5-BASELINE-LOCK](grill/M5-BASELINE-LOCK.md) and I170 |
| Host / guest / relay binaries | `9bed073d…53ce` / `e85dd2d8…941a` / `be031bd7…5fb` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r17` / `r17-s01-p1-r1-c`, `r17-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; 12-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r17/20261220T000000Z` |

This decision authorizes only the two-slot C-only validation; release remains
NO-GO.
