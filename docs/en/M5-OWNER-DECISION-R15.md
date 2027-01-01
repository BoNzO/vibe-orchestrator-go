# M5 R15 owner decision — GO for complete D65 A/B/C measurement

Status: final owner decision recorded on 2026-12-19 under the owner instruction
“Dopo test e gate verde: nuovo manifest, freeze e GO per R15.” **GO** for the
complete 45-slot A/B/C measured campaign `m5-measured-r15` on measured code
commit `47b17db7a4785d16b68720d09f1944be47de5312` (`47b17db`) under the frozen
R15 protocol, freeze, rendered configs, protected helper, binaries, preflight
validators, evaluator, baselines and runner below. R14 remains closed partial
(4 executed slots, 41 pending, observed `0.15322419 USD`), never resumed or
used; R13 remains failed preflight. Release remains **NO-GO / withheld**.

## Recorded owner decisions

1. **R15 GO:** authorize all 45 measured slots (P1–P5 × three repetitions ×
   arms A/B/C), campaign `m5-measured-r15`, run IDs
   `r15-s<slot>-<project>-r<repetition>-<arm>`, on candidate `47b17db` and the
   exact R15 artifacts below. R14/R13/historical GOs do not authorize R15.
2. **Provider spend authorized:** campaign ceiling **10.70 USD**, per-run
   ceiling **3.21 USD**, provider budget `100` requests / `3.21 USD` per arm C
   run, twelve-hour deadline, plus the non-counted USD probe after this GO.
   Missing/unverifiable cost stays unknown and fails closed.
3. **Mandatory pre-slot gates:** fresh non-counted provider USD probe for both
   models; live capacity preflight >= 80 GiB; Podman policy allowing only
   stopped default + exact stopped historical R12 VM with no active R12
   processes; arm C config preflight validating all P1–P5 relay_hash/campaign_id
   against frozen binaries. Any failure blocks all slots.
4. **R12 VM and retention:** historical R12 VM remains stopped/preserved, never
   modified/removed by R15; protected helper remains under
   `~/AIorchestrator/m5-freeze-inputs/`. No cleanup or VM action is part of this
   GO.
5. **Release separation:** measurement only; release acceptance requires
   complete independent D65 evaluation and separate owner sign-off.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code commit | `47b17db7a4785d16b68720d09f1944be47de5312` |
| Freeze package docs commit | `e17475b` |
| R15 freeze record EN SHA-256 | `db3d8c5746fb36c8fb5ed6dc9de11059b3f8ffd6f37dca34cc74d6e32e4e3168` |
| Protocol body SHA-256 | `3612f21d8bcd622c1b72a4ac682c9da28834ea753e44482b2da8948552297e7c` |
| Protocol file EN SHA-256 | `4b49e34f28b3369ba034a92f908c20fa3b7f78e874d377d966c9a77a20e3258e` |
| Arm C configs manifest | `a9e47bd6ef13fb237ec1eb44a83f458497e613d01e4564cc4421914a2a44d01d` |
| Arm C `manifest.sha256` | `0ac40f86f687c63888887268151889189a4e749a3e7122a65ad83de400de5be0` |
| Run order `run-order.csv` | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Runner `scripts/m5/run-measured-r15.py` | `ea5827d64af8fb17cbb423f353bafd3db6b2d0b9602e0fd036a44404ae4dd8cb` |
| Arm C preflight validator | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Config renderer | `2fe67c74ea837b960fdf383d41d37f0ea273a0fda2595790007a180a8175cb50` |
| Podman preflight policy | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity plan R15 | `3b92dd2368591e028244b3f83df5fc488eddf8ac03f7d94aff51b7e53edeb631` |
| Capacity guard | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Host / guest / relay binaries | `92bec7f9…bc6f` / `5225deb1…1435` / `be031bd7…5fb` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, verified) |
| Campaign / run IDs | `m5-measured-r15` / `r15-s<slot>-<project>-r<repetition>-<arm>` |
| Budgets / deadline | `10.70 USD` campaign; `3.21 USD` per-run; 12-hour deadline |

This decision authorizes measurement only; release remains NO-GO.
