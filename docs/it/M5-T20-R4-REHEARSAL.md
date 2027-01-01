# M5 T20 R4 rehearsal supervisione launcher (launchd reale locale, PASS)

Data: 2026-12-27. Stato: **PASS** — rehearsal canary reale launchd
user-domain tramite lo stesso `scripts/m5/t20_launcher.py` usato per la futura
campagna R4. Nessuna chiamata provider, credenziale, VM Podman, root/DB
campagna reale o lock R4 usato.

- Directory rehearsal: `~/AIorchestrator/m5-t20-r4-rehearsal-20261227T084158Z`
- Evidence manifest: `rehearsal-evidence.json` (SHA-256
  `cb4fbd62d0ab9f5506348dd3dd8062da1ac5ed4830b179bb40edec5a73219dc9`)
- Lock temporaneo: `rehearsal.lock` (`0600`, campagna `m5-t20-r4-rehearsal`,
  preservato; lock R4 intatto/assente).
- Label: `com.vibe.t20.r4.rehearsal.20261227T084158Z`.
- Dominio: `launchd` user GUI; plist nella directory stato rehearsal, non
  `~/Library/LaunchAgents`; `RunAtLoad=true`, `KeepAlive=false`, nessun
  intervallo/calendario/riavvio.
- Canary: 720 s, heartbeat ogni 10 s, 72 heartbeat (0..71), completato
  `elapsed_seconds=720.196`, exit code `0` alle `2026-12-27T08:54:04.948Z`.
- Sopravvivenza chiamante: processo chiamante PID `59112` terminato con SIGTERM
  alle `2026-12-27T08:42:13Z`; heartbeat e stato launcher hanno continuato ad
  aggiornarsi e il canary ha completato oltre 600 s e oltre 720 s.
- Avvio duplicato: secondo `start` sullo stesso lock rifiutato con exit 1
  (`lock already exists`), nessuna directory stato/processo/job duplicato.
- Monitor indipendente: `t20_launcher.py status` invocato da processi separati
  prima/dopo terminazione chiamante e dopo completamento; ha riportato stato
  autorevole launcher/processo read-only e `effective_state=completed`,
  `completion_verified=true` per il risultato canary.
- Cleanup completamento: nessun processo residuo `t20_launcher.py`/canary/
  caffeinate, job launchd non più caricato, nessun restart automatico, lock
  preservato.
- Output rediretto progressivamente su `state/runner.log` persistente (nessun
  deadlock pipe).
- Plist con percorsi assoluti/working directory e ambiente minimale; nessuna
  credenziale/percorso chiave provider in plist/argv/log.
