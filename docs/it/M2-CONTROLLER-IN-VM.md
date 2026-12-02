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
