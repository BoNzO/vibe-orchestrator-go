# M2 controller nella VM — procedura di deployment (non eseguita)

Stato: sola preparazione. Nessuna migrazione operativa eseguita. M2 NON concessa.
Esecuzione live dei gate NON DIMOSTRATA.

## Modello di autorità

- L'**host trusted** possiede il file `runtimeauthority` e il lifecycle della VM. Il
  guest non modifica l'autorità host e non può riaprire un dominio.
- Il controller gira solo nella VM. Non esiste un controller host concorrente né una
  seconda admission/scheduler. SQLite, intent ledger, lock di continuità e autorità di
  verifica restano le uniche autorità.
- Il guest riceve `{domain, journal, vm, instance, epoch, token}`; l'host lo valida
  contro il file authority prima di ogni check. Stato host mancante, epoch/token stale
  o identità VM/journal diversa falliscono chiuse.
- Il file authority e il lock vivono su un filesystem **host-local**. Non metterli su
  mount condivisi macOS/Linux. La VM non deve montare il file authority né il registry
  di continuità operativo.
- Il provider relay resta solo provider e non riceve il socket Podman.

## Layout nella VM (trusted, VM-local)

| Path | Scopo |
|---|---|
| `/var/lib/vibe/state/state.db` | Stato SQLite (filesystem Linux trusted) |
| `/var/lib/vibe/checkpoints/` | Ref Git / metadata checkpoint |
| `/var/lib/vibe/workspaces/` | Workspace autorevoli per run |
| `/var/lib/vibe/evidence/` | Evidenze e manifest |
| `/var/lib/vibe/stage/` | Copie disposable (rimosse per run) |
| `/etc/vibe/vibe.yaml` | Config owner-controlled (0600 se segreti, nessuno di default) |

I worker ricevono solo mount disposable; mai stato, metadata Git, file authority,
registry di continuità o credenziali provider.

## Build e install (proposta)

1. Build sull'host trusted:
   `GOOS=linux GOARCH=arm64 go build -trimpath -o /tmp/vibe-linux ./cmd/vibe`.
2. Verifica checksum e copia nella VM via connessione trusted in una directory
   versionata, es. `/usr/local/libexec/vibe/versions/<version>/vibe`.
3. Verifica `vibe version` e la config nella VM. Non copiare stato host nella VM.
4. Crea directory VM-local owner-only. Non migrare dati operativi; un nuovo stato
   VM-local è un nuovo dominio solo con autorizzazione owner esplicita.
5. Avvia il controller con l'utente della VM (systemd user unit o processo invocato
   dall'owner). Ottieni il token authority host solo dalla connessione trusted, non da
   un file condiviso. Valida il binding guest prima del lavoro.
6. Servi Mission Control su loopback VM, o via canale locale trusted. Nessun bind
   pubblico, nessun nuovo write path web.

## Upgrade / rollback

- Ferma il controller tramite il percorso owner; non fare fencing per un upgrade.
- Installa la nuova versione accanto alla vecchia; cambia il symlink atomicamente.
- Mantieni la versione precedente finché la nuova non passa i controlli nella VM.
- Rollback cambiando il symlink. Gli upgrade di schema devono restare additivi; un
  rollback attraverso un cambio schema non è implicito.
- Non copiare o modificare il file authority host per un upgrade.

## Vincoli

- Nessun socket Podman nel provider relay.
- Nessun secondo scheduler, autorità di admission, ledger o copia di continuità.
- Nessun fallback host se VM, file authority o identità non sono disponibili.
- Nessuna migrazione di journal/registry operativi in questa missione.

### Ingresso guest su authority stdio

`vibe offline run-plan --authority-stdio --authority-config /private/guest.json`
usa la stessa composizione di `vibe-phaseb --guest --config /private/guest.json`.
La configurazione privata richiede `journal_ref` emesso dall'host; il guest non
invia il percorso SQLite. Un riferimento assente viene rifiutato prima del
trasporto. Non sono ammessi flag offline locali in questa modalità.
Stdout è riservato al protocollo; il risultato viene scritto su stderr.
L'host deve servire `ServeHostAuthorityWithJournal` sull'altra estremità.
Lo script storico che copia la fixture richiede ancora un adeguamento separato
prima di poter dimostrare la separazione host/VM.

### Esecuzione M2 sintetica remota

- Il launcher M2 consuma le interfacce `M2Gateway` (authorize/summary/revoke) e
  `M2Journal` (effetti, stato grant, revoca, incidente). I costruttori locali
  mantengono i controlli `BoundToJournal`; il guest usa i costruttori remoti con
  adapter tipizzati sulla sessione authority.
- I metodi tipizzati sono `m2_authorize`, `m2_summary`, `m2_revoke`,
  `m2_gateway_state`, `m2_revoke_gateway`, `m2_revoke_gateway_active` e
  `m2_open_incident`. L'adapter host riceve DB e gateway dai servizi del
  controller; nessun handle attraversa la sessione.
- Il listener del gateway resta loopback host-only. Il relay pinnato è montato
  da `/fence/vibe-m2-relay` e raggiunge il listener host tramite l'alias libkrun
  `host.containers.internal`. Nessun bind pubblico o porta pubblicata.
- La composizione host fornisce un `http.RoundTripper` sintetico deterministico
  e senza rete per richiesta titolo, turno tool-call e risposta finale, con usage
  SSE, `billing_source` e `[DONE]`.
- La verifica host di completamento controlla: run completed, un solo
  `run.completed`, usage M2 osservato, grant revocati, nessuna richiesta
  pending/uncertain, candidate/output osservati e nessun incidente o effetto
  expected aperto.

### Riuso di una VM sperimentale esistente

`VIBE_PHASEB_REUSE_VM=1` usa la VM esistente `vibe-m2-exp-20261202` senza
`podman machine init` o `rm`. Lo script verifica il singolo mount `/fence`,
Podman rootless ARM64, le immagini pinnate e i binari controller/relay dentro la
VM. Le immagini vengono trasferite solo se assenti. La VM default operativa
viene fermata solo se necessario e ripristinata all'uscita. Database, authority
e registro continuità restano fuori dal mount `/fence`. È preparazione live; la
run live nella VM non fa parte della V1.4.
