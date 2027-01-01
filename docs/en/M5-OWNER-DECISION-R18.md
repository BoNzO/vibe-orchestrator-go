# M5 R18 owner decision — GO for short C-only two-slot validation

Status: final owner decision recorded on 2026-12-20 under the owner decision
“Sì, GO esplicito R18”, following the owner note that R18 is a targeted
verification (not a release GO), that the R17 GO does not extend to R18, that
probe USD and live preflight must be repeated before slot 1, that no A/B is
relaunched, and that release remains NO-GO. **GO** only for the prospective
R18 short C-only two-slot validation campaign `m5-measured-r18` under the
frozen R18 protocol, freeze, runner, explicit-cause policy v2, persistent
baselines, configs, run order, helper, binaries, evaluator and capacity plan
below. Release remains **NO-GO / withheld**; R17 remains preserved as stopped
at slot 1 with slot 2 pending; R16 remains closed preflight failure; no
historical result is reused and no A/B is authorized.

## Recorded owner decisions

1. **R18 GO:** authorize exactly two consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P1-R1-C` and slot 2 `P2-R1-C`,
   campaign `m5-measured-r18`, run IDs `r18-s01-p1-r1-c` and `r18-s02-p2-r1-c`
   on code candidate `9bf06567be10b4081f0ede33f1e3d174162a5271` (`9bf0656`).
   No A/B slot; no R17/R16/R15/R12 fixture, probe or result reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the global cap; short campaign deadline
   **2 hours**; campaign guard enforces effective `1.00 USD` global/per-run
   ceilings. Missing/unverifiable cost stays unknown and fails closed.
3. **Mandatory post-GO pre-slot gates:** a fresh R18 non-counted provider USD
   probe for both `opencode-go/deepseek-v4.1-flash` and
   `opencode-go/claude-haiku-5-5` must show positive `usage.opencode.list_cost`
   with `billing_source=go`; live capacity preflight >= 80 GiB, Podman policy
   only stopped default + exact stopped historical R12 VM with no active R12
   processes, persistent baseline verification (commits/trees/locked files/
   clean status), config manifest/config/order/cap/policy verification,
   helper/evaluator/baseline verification. Any failure blocks both slots. The
   R17 probe is not reused.
4. **Frozen policy v2:** `guest authority session` is a wrapper, not a
   diagnosis; policy classifies the inner cause. Slot 1 product outcome or
   contained stream failure with observed slot-1 domain container may continue
   to fresh-domain slot 2; historical audit failure, unknown cost,
   incident/quarantine, pending intent, gateway/relay/attach/infrastructure/
   budget stop fails before slot 2 and leaves it pending. No automatic
   resume/replay. I169 is live-verified only if slot 2 passes historical
   admission and reaches the execution-repository lifecycle; later defects are
   recorded separately without A/B.
5. **Historical preservation:** R17 remains preserved with pending slot 2;
   R16 remains failed preflight; R12 VM remains stopped and preserved; all
   historical DBs, logs, signed verdicts, fixtures and results remain
   untouched. Protected helper remains under
   `~/AIorchestrator/m5-freeze-inputs/`.
6. **Release separation:** R18 is a targeted C-only fix/I169 verification, not
   release acceptance; a sufficient independent C evaluation is still
   required and release remains NO-GO.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `9bf06567be10b4081f0ede33f1e3d174162a5271` |
| Freeze package docs commit | `7387e520d0f04f40d3c0e8ac63cb61882f80c471` |
| R18 protocol body SHA-256 | `775b2b0dc65a2d53e9f814ea1c4a71ee631553f22c5899a74811c6b1886810e8` |
| R18 protocol file SHA-256 | `d152753b1e08085ca3b652e5d7951620ffd681420a919c60dee513e39ca0dd3f` |
| R18 freeze record SHA-256 | `3169d5b265a86c0c5562a1be3bc4ef4537852bc93da80b4f4fd4bcd29830af20` |
| R18 capacity plan SHA-256 | `f7adf1548ab888ede0afa1072b4a1ad00e4ea99587a66f36080a574a32a2c756` |
| R18 runner SHA-256 | `ac915e71cad95361877ad1d01cf9bd275cc49f7a4dd59d6cb479bd1af13af849` |
| R18 policy v2 SHA-256 | `9ea08d0928626b09658d53aaf5311991bde89a17dc0a841b0749ca768a6122bc` |
| Baseline preflight SHA-256 | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Renderer SHA-256 | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| R18 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| Arm C configs manifest | `be2a97000c75b1d91659e14fa949083c38d6438f3b5a0941ae29fee131a792fb` |
| Arm C `manifest.sha256` | `71328eeef8bbd51c8a9d704d6b72c1622b039963d52250241787efaff7c91083` |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220`; P1–P5 pinned per [M5-BASELINE-LOCK](grill/M5-BASELINE-LOCK.md) and I170 |
| Host / guest / relay binaries | `d4fd711a…2892` / `c74ae7d9…236c` / `be031bd7…5fb` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r18` / `r18-s01-p1-r1-c`, `r18-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r18/20261220T120000Z` |

This decision authorizes only the short two-slot C-only validation; release
remains NO-GO.
