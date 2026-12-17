# Manifest ambiente misurato M5

Stato: input e strumenti raccolti e baseline puliti ri-verificati, 2026-12-17.
**Approvazione owner e ratifica finale pendenti; nessun run misurato è
autorizzato.** Questo manifest copre l'ambiente necessario dopo un GO; nessun
R10, nessun dry run live e nessuna chiamata provider sono stati fatti durante
questa verifica.

## Sorgente e identità congelate

| Input | Valore congelato |
|---|---|
| Candidato codice (delta runtime + fix FR-01) | commit `2d41585a25d2990597c281efc0c00d1548dec243`; il commit finale documenti/protocollo candidato è gated separatamente da checkout pulito |
| Protocollo (nuova versione) | SHA-256 file `63f5172a1d8a96048ade760a2ecd33a46b4c1e89332130ce87804190288be7d0`; corpo `9de713cc68cb5952223f1b73aee9c39edbf51d18e81e08d2dc7e0f6eab0c2993` |
| Record freeze | SHA-256 `5b4ed2013d100adcf5bfa529a14ea824c27def285b19c83b96e7d65e266f25ed` |
| Corpus PRD | `docs/en/grill/M5-PRD-CORPUS.md`, SHA-256 `134b47fe9c470e35f5462b1a9d9788747925741b681607145b363d091513213a` |
| Baseline lock | `docs/en/grill/M5-BASELINE-LOCK.md`, SHA-256 `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| Rubrica evaluator JSON | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| Manifest evaluator protetto | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (firma verificata, vedi [M5-EVALUATOR-FREEZE](../en/M5-EVALUATOR-FREEZE.md)) |
| Ordine run | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` (45 slot immutabili) |
| Script visible-check arm B | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |

## Strumenti e runtime

| Voce | Valore congelato |
|---|---|
| OpenCode CLI | `1.18.34`; wrapper `~/AIorchestrator/m5-runtime/opencode-1.18.34/node_modules/.bin/opencode` e resolved `.../opencode-ai/bin/opencode.exe`, entrambi SHA-256 `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| Podman | `6.2.0` |
| Toolchain Go gate/build | `go1.27.5` con `GOTOOLCHAIN=go1.27.5` (default host `go1.27.4`; le suite baseline usano `go1.27.5` pinned offline) |
| Host | `darwin/arm64` |
| Immagine developer | `ghcr.io/anomalyco/opencode@sha256:7e731e85d229259ed4000dd5f62eb9d6c7d9769bb00c74bed52316904698dd50`; image ID locale `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8`; `--pull=never` |
| Immagine verifier | `docker.io/library/golang:1.27.5-bookworm@sha256:577fa27958e99c751f628805f89d2b2082411d9a451ee3a4624dfa0972bcd1b8`; image ID locale `sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258`; `--pull=never` |
| Archivi immagine congelati | `golang.tar` SHA-256 `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56`; `opencode.tar` SHA-256 `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |

## Modelli, cap e configurazione arm

| Voce | Valore |
|---|---|
| Developer Y | `opencode-go/deepseek-v4.1-flash`, cap output `8192` |
| Planner X (C) | `opencode-go/claude-haiku-5-5`, cap output `8192` |
| Reviewer R (C) | `opencode-go/claude-haiku-5-5`, cap output `8192` |
| Impostazioni modelli | Nessun override non approvato; valgono i default provider. Le config dry-run impostano solo agent/model/timeout/budget. I default concreti di temperature, reasoning effort, context limit, seed e tool permissions non sono stati esposti da provider/CLI nei dry-run; resta voce esplicita owner/ratifica finale se serve registrarli rigorosamente. |
| Cap campagna / per-run | `10,70 USD` / `3,21 USD` |
| Budget provider esplicito (arm C) | `100` richieste / `3,21 USD` per run |
| Deadline campagna | **12 ore** (nuova versione protocollo, emendamento owner 2026-12-17) |
| `max_attempts` | `2` (congelato per arm C misurato) |
| Wall semantics | `active-v2`; `max_wall_seconds` Phase B C è input per-config da congelare per ogni progetto misurato prima del GO (R9 dry-run usò `1800` secondi) |
| Configurazione gateway arm A/B | gateway campaign-only con run guard durevole; ceiling request/response A/B `1 MiB`; `RequireIncludedAllowance`/`RequireSession`; OpenCode `--pure --format json --dir <workspace> --title <run>` con `deepseek-v4.1-flash` |
| Configurazione arm C | Phase B `provider_mode=real`, `campaign_id` legato alla campagna misurata, model/planner/reviewer sopra, budget provider esplicito, `max_attempts: 2`, `wall_semantics=active-v2`; ogni progetto misurato richiede repo/PRD/plan-schema path e input criteria/policy congelati prima del GO |
| Runtime evaluator | pacchetto Go privato sigillato host-side (`~/AIorchestrator/m5-protected`) eseguito con `go1.27.5` pinned; non è stata costruita un'immagine OCI evaluator separata, quindi l'owner deve confermare il runner sigillato o richiedere un'immagine prima del GO |

## Verifica baseline puliti (2026-12-17)

Cinque baseline pinned sono state verificate agli esatti commit/tree del
baseline lock e le suite originali sono state eseguite offline con `GOCACHE`
fresca, `GOTOOLCHAIN=go1.27.5` e `GOPROXY=off` (moduli dalla cache locale
pinned). Tutte e cinque hanno exit `0` e sono rimaste pulite prima/dopo:

| Progetto | Commit baseline | Esito | Log |
|---|---|---|---|
| P1 | `361889026b2c39504cce1982bcc084b49ceba161` | PASS (`go test ./...`) | `~/AIorchestrator/m5-runtime/phase5-clean-baselines/P1.log` |
| P2 | `836b87a4b7edecebc8eee56438a11db778cc325b` | PASS (`go test ./...`) | `.../P2.log` |
| P3 | `1a14891bd27d46d4bacbe1164493d2d6ce4a4a41` | PASS (`env -u NO_COLOR go test -p 1 ./...`, socket locali) | `.../P3.log` |
| P4 | `90cdcde2a969a5a9f176f9116bfe7e91b153c1c8` | PASS (`go test ./...`) | `.../P4.log` |
| P5 | `bf11267da93ebdf53a9722c940d497be97d94454` | PASS (`go test ./...`) | `.../P5.log` |

L'hash `LICENSE` P5 nel baseline lock è stato corretto al valore reale
`8cfb4812559cdf847077e805f8c94f4a044f0bd07cc1e027ccbb5a40f46a8cb6` durante
questa verifica; commit/tree sorgente, `go.mod`, `go.sum` e suite originali
non sono cambiati.

## Evidenza isolamento e confine

- Il sandbox worker espone solo workspace/temp propri, nega i file credenziali
  host e instrada il traffico solo attraverso il gateway locale pinned;
  `scripts/m5/host-sandbox.sb` fa parte del candidato codice congelato.
- Check ermetici fissano confine isolamento/credenziali:
  `TestRealProviderConfigValidationAndSecretBoundary`,
  `TestM5CLIArmABExecutionAndRefusals`, `TestPhaseBExplicitProviderBudgetValidation`,
  `TestRemoteConstructorsRefuseWrongImage`, `TestGatewayRejectsUnscopedTraffic`,
  `TestGatewayRejectsProviderKeyUnusableInHTTPHeader`,
  `TestGatewayStreamsGoUsageWithoutLeakingProviderKey` e
  `TestRemoteM2GatewayRevokeAndActiveRevoke`.
- L'evaluator protetto vive fuori repo a mode `0700`, non è mai montato/copiato
  nei workspace worker, e `runner/run.sh` copia solo un candidato in una
  directory temp usa-e-getta. `results/` contiene solo il README.
- L'evidenza dry-run R9 registra nessuna root protetta o provider key nelle
  impostazioni/workspace guest; R9 resta evidenza storica non modificata.

## Stato approvazione

**Approvazione owner per questo manifest e ratifica finale: PENDING
(2026-12-17).** L'owner deve confermare il record effettivo modelli/impostazioni,
le config arm per-progetto e la scelta runtime evaluator, approvare
corpus/evaluator e registrare GO o NO-GO contro l'esatto commit finale e i
digest protocollo/freeze prima di pianificare o eseguire qualsiasi slot
misurato.
