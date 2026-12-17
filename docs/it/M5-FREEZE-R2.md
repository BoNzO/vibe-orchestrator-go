# Record freeze M5 R2 (prospettico)

Stato: freeze candidato preparato per ratifica owner, 2026-12-17. **Nessun run
misurato o iniezione recovery live è autorizzato da questo record.** Vale solo
per la campagna prospettica `m5-measured-r2`; la campagna storica
`m5-measured` al commit `b332a0b7bcf58095c2a52da71a21e710de723d7d` resta chiusa
e immutabile.

## Digest identità congelati

| Artefatto | SHA-256 |
|---|---|
| Body protocollo M5 R2 (riga digest omessa) | `9d9e881a5cedfee196e7000ded33e61a9bc0ec9557b37b78e235772fac4110af` |
| File protocollo M5 R2 (EN) | `75a454c4fa3359773c62096a2951b6cec46ff90e000fdf05d2abb9adb51b359b` |
| File protocollo M5 R2 (IT) | `ee0079f3384d6abd9b5fcb2937fb5dc585351f80eb97999d7ce13284ce28b72c` |
| Commit candidato codice | `73ae650889c957018f7318f93ec32868d63cb068` (registry root autorizzati I149; gate checkout pulito GREEN, coverage `79,7%`, floor `79%`) |
| Corpus PRD M5 | `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| Baseline lock M5 | `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| Rubric evaluator JSON M5 | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| Manifest evaluator protetto M5 | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (firma verificata per `francesco`) |
| Manifest config arm C statiche M5 R2 | `b01d5b0de395a8579fd53128ba6d4baaabff80c0cf02bd098b5dd0a82c09d59a` |
| `manifest.sha256` config arm C M5 R2 | `5790aca8e65a6790539d24d9b58f11649feb2641144c40c36c91a1faef96a523` |
| Ordine run M5 | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Script visible-check arm B | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Binario host `vibe` (build `build-73ae650`) | `9bfce49a129799d79622b56dd81dadd2e22077e475ea4f3f776c85bdb8e7c175`; `go version -m`: `vcs.revision=73ae650889c957018f7318f93ec32868d63cb068`, `vcs.modified=false` |
| Controller guest `vibe-phaseb-linux-arm64` | `4112665ea8f7487d79ee159e79785dd744c970e7ef626771986350a0918851e1` |
| Relay `vibe-m2-relay` | `4fd60fa434315db64da1725f34f1be7f3fd0f44ec5fab62bae0b72e7b8c7ac02` |

Le config arm C statiche R2 vivono fuori dal repo in
`~/AIorchestrator/m5-runtime/measured-configs-r2`; mantengono PRD P1–P5,
rubrica, modelli, cap e deadline congelati, aggiornano `campaign_id` a
`m5-measured-r2` e usano il nuovo digest relay. `manifest.sha256` ha verificato
tutti e sei i file. La directory storica `measured-configs` è invariata.

## Host, runtime e modelli

| Voce | Valore congelato |
|---|---|
| OpenCode CLI | `1.18.34`; digest `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| Podman | `6.2.0` |
| Toolchain build/gate Go | `go1.27.5` con `GOTOOLCHAIN=go1.27.5` (`darwin/arm64`) |
| Immagine developer | `ghcr.io/anomalyco/opencode@sha256:7e731e85d229259ed4000dd5f62eb9d6c7d9769bb00c74bed52316904698dd50`; locale `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8` |
| Immagine verifier | `docker.io/library/golang:1.27.5-bookworm@sha256:577fa27958e99c751f628805f89d2b2082411d9a451ee3a4624dfa0972bcd1b8`; locale `sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258` |
| Tar immagini congelati | `golang.tar` `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56`; `opencode.tar` `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Modelli | Y `opencode-go/deepseek-v4.1-flash`; X/R `opencode-go/claude-haiku-5-5`; cap output `8192`; trattamento provider-default per impostazioni non esposte invariato |
| Runtime evaluator | pacchetto Go sigillato host-side `~/AIorchestrator/m5-protected`, `runner/run.sh`, Go pinned `1.27.5`; nessuna immagine OCI separata |

## Controlli campagna

| Voce | Valore congelato |
|---|---|
| Campaign ID | `m5-measured-r2` (nuovo state DB, fixture e nomi VM/connessione; nessun riuso da `m5-measured`) |
| Run ID | `r2-s<slot>-<project>-<repetition>-<arm>` (tutti i 45 nuovi ID) |
| Cap | campagna `10,70 USD`; per-run `3,21 USD` |
| Deadline | dodici ore dall'inizializzazione campagna |
| Slot | 45 slot immutabili da `tests/benchmark/m5/run-order.csv`, stesso ordine P1–P5 / A-B-C |
| Limiti arm C | budget provider esplicito `100` richieste / `3,21 USD`; `max_attempts: 2`; `wall_semantics: active-v2`; `max_wall_seconds: 43200` |
| Autorità root | l'ammissione slot arm C deve registrare root fixture canonico esatto e fixture identity in `campaign_authorized_roots` prima degli effetti (I149); gli audit storici mappano solo root registrati per la stessa campagna/run |

## Verifiche eseguite sul candidato freeze

- Checkout pulito `73ae650889c957018f7318f93ec32868d63cb068`: `GOTOOLCHAIN=go1.27.5 make check` → GATE GREEN, coverage `79,7%`, nessuna funzione di produzione non eseguita.
- Suite baseline P1–P5 rieseguite offline con Go `1.27.5`, `GOPROXY=off`, `GOCACHE` fresco, checkout puliti invariati: tutte e cinque PASS (`baseline-r2-P1.log`…`P5.log`).
- Manifest evaluator protetto verificato e `ssh-keygen -Y verify` ha riportato `Good "m5-protected" signature for francesco`; digest rubric JSON invariato.
- Manifest config arm C statiche R2 e file verificati con `sha256sum -c manifest.sha256`.
- Log e digest grezzi preservati fuori repo in
  `~/AIorchestrator/m5-remediation/20261217-campaign-roots/`.

## Roster iniezioni recovery (prospettico, arm C)

| Caso | Timing | Esito sicuro atteso |
|---|---|---|
| `M5-R1` | Crash campagna/piano dopo materiale piano e config binding durevoli, prima dell'approvazione owner | `awaiting_plan_approval` preservato; versione/materiale piano invariati; zero tentativi Y/R; il retry richiede ancora approvazione owner |
| `M5-R2` | Crash worker/provider dopo reservation della richiesta e prima dell'osservazione risposta | Nessun replay cieco; reservation e contabilità unknown/expected durevoli; containment blocca chiamata duplicata; nessun costo USD inventato |
| `M5-R3` | Crash dopo settlement candidato e prima di gate/delivery | Candidato non rieseguito; verifica/delivery riprendono dall'evidenza durevole; nessun completamento falso |
| `M5-R4` | Cap per-run, cap campagna o deadline di dodici ore raggiunti durante lavoro attivo | Nessuna nuova chiamata dopo stop; run attiva `timed_out` o `budget_exhausted`; slot non avviati `campaign_timeout`; il report conserva unknown/non completati |

L'esecuzione live di questi casi richiede protocollo separato, budget/finestra
e GO approvati dall'owner come descritto in
[M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md); nulla in
questo freeze autorizza una iniezione live.

## Stato approvazione

Il 2026-12-17 l'owner ha registrato una decisione di pianificazione per
mantenere identici i parametri benchmark e limitare il recovery alla sola
preparazione; vedi [M5-OWNER-DECISION-R2](M5-OWNER-DECISION-R2.md). **La
ratifica finale owner degli esatti digest protocollo/freeze R2 e il GO/NO-GO
finale restano pendenti.** Nessuno slot misurato, chiamata provider o iniezione
live è autorizzato finché quella decisione finale esplicita non viene
registrata.
