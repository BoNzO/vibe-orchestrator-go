# Record freeze M5 R3 (prospettico)

Stato: freeze candidato preparato per ratifica owner, 2026-12-17. **Nessun run
misurato o iniezione recovery live è autorizzato da questo record.** Vale solo
per la campagna prospettica `m5-measured-r3`; le campagne storiche
`m5-measured` e la parziale `m5-measured-r2` restano chiuse e immutabili.

## Digest identità congelati

| Artefatto | SHA-256 |
|---|---|
| Body protocollo M5 R3 (riga digest omessa) | `e49d0577978f2459ca7e768bf463ac9273d81b62eb52d0e79c8ecfc28dc62a6f` |
| File protocollo M5 R3 (EN) | `e6547695e7e327f73a39816766df70b839a51847a93963d5efe5743df8717075` |
| File protocollo M5 R3 (IT) | `28ab4960a86946e191647e48b0f416d628d694bf1180dea7ec5be6d09e5559f8` |
| Commit candidato codice | `fc43c3cc529c8ccd1363cdad02c75ae5065cad19` (fix I150/I151/I152; gate checkout pulito GREEN, coverage `79,7%`, floor `79%`) |
| Corpus PRD M5 | `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| Baseline lock M5 | `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| Rubric evaluator JSON M5 | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| Manifest evaluator protetto M5 | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (firma verificata per `francesco`) |
| Manifest config arm C statiche M5 R3 | `da66235f014ae2c7aa11fb3f949c1403acb19c92e3cc6b0f225be8a1d55a255a` |
| `manifest.sha256` config arm C M5 R3 | `1920528500cd16b7722cba904c81d8ab3ef1b40ec440b4d90cc8119caa7256bc` |
| Ordine run M5 | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| Script visible-check arm B | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Binario host `vibe` (build `build-fc43c3c`) | `e2c03e51d4ae01daf056df697d384ee79736b2b2301096a1f743c618fab43a9b`; `go version -m`: `vcs.revision=fc43c3cc529c8ccd1363cdad02c75ae5065cad19`, `vcs.modified=false` |
| Controller guest `vibe-phaseb-linux-arm64` | `cbf3d39d0d2fdd6c72e7d6e5193de258dc5678004b0f7d1219c17a77f8e7f77c` |
| Relay `vibe-m2-relay` | `4fd60fa434315db64da1725f34f1be7f3fd0f44ec5fab62bae0b72e7b8c7ac02` |

Le config arm C statiche R3 vivono fuori repo in
`~/AIorchestrator/m5-runtime/measured-configs-r3`; mantengono PRD P1–P5,
rubrica, modelli, cap e deadline congelati, aggiornano `campaign_id` a
`m5-measured-r3`, usano il nuovo digest relay e hanno verificato tutti e sei i
file con `manifest.sha256`. Le directory storiche `measured-configs` e
`measured-configs-r2` sono invariate.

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
| Cambio ceiling stream/provider | ceiling chat normalizzato misurato arm A/B **2 MiB** (da 1 MiB) dopo lo stream legittimo R2 slot 11 di 1.048.643 byte (67 byte oltre il vecchio cap); cap raw gateway 64 MiB, reservation preventiva 0,25 USD per chiamata ed esito unknown fail-closed restano invariati; ceiling esplicito provider arm C resta 512 KiB |

## Controlli campagna

| Voce | Valore congelato |
|---|---|
| Campaign ID | `m5-measured-r3` (nuovo state DB, fixture e nomi VM/connessione; nessun riuso da `m5-measured` o `m5-measured-r2`) |
| Run ID | `r3-s<slot>-<project>-<repetition>-<arm>` (tutti i 45 nuovi ID) |
| Cap | campagna `10,70 USD`; per-run `3,21 USD` |
| Deadline | dodici ore dall'inizializzazione campagna |
| Slot | 45 slot immutabili da `tests/benchmark/m5/run-order.csv`, stesso ordine P1–P5 / A-B-C |
| Limiti arm C | budget provider esplicito `100` richieste / `3,21 USD`; `max_attempts: 2`; `wall_semantics: active-v2`; `max_wall_seconds: 43200` |
| Autorità root | l'ammissione slot arm C registra root fixture canonico esatto e fixture identity in `campaign_authorized_roots` prima degli effetti (I149); gli audit storici mappano solo root registrati per la stessa campagna/run |
| Baseline reviewer / contratto planner | gli intenti reviewer di retry usano il baseline parent registrato del candidato più recente (I150); i passi di verifica planner restano comandi singoli allowlisted senza shell con `=`, flag contenenti `=` e operatori shell rifiutati prima dell'esecuzione (I151) |

## Verifiche eseguite sul candidato freeze

- Checkout pulito `fc43c3cc529c8ccd1363cdad02c75ae5065cad19`: `GOTOOLCHAIN=go1.27.5 make check` -> GATE GREEN, coverage `79,7%`, nessuna funzione di produzione non eseguita.
- Suite baseline P1–P5 rieseguite offline con Go `1.27.5`, `GOPROXY=off`, `GOCACHE` fresco, checkout puliti invariati: tutte e cinque PASS (`baseline-r3-P1.log`…`P5.log`).
- Manifest evaluator protetto verificato e `ssh-keygen -Y verify` ha riportato `Good "m5-protected" signature for francesco`; digest rubric JSON invariato.
- Manifest config arm C statiche R3 e file verificati con `sha256sum -c manifest.sha256`.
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
[M5-LIVE-RECOVERY-INJECTION-PLAN](M5-LIVE-RECOVERY-INJECTION-PLAN.md); R2 ha
eseguito zero iniezioni recovery live.

## Stato approvazione

Il 2026-12-17 l'owner ha registrato una decisione di pianificazione per
mantenere identici i parametri benchmark e limitare il recovery alla sola
preparazione; vedi [M5-OWNER-DECISION-R3](M5-OWNER-DECISION-R3.md). **La
ratifica finale owner degli esatti digest protocollo/freeze R3 e il GO/NO-GO
finale restano pendenti.** Il GO R2 non si trasferisce a R3; nessuno slot
misurato, chiamata provider o iniezione live è autorizzato finché una decisione
finale R3 esplicita non viene registrata.
