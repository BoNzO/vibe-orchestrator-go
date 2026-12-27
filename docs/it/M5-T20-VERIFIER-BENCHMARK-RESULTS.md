# Risultati benchmark verifier M5 T20 (Podman locale isolato, nessun provider)

Data: 2026-12-27. Tutte le run hanno usato `scripts/m5/t20_verifier_benchmark.py`,
VM Podman dedicata via `VMLease`, immagine verifier e module cache congelati,
nessuna credenziale/chiamata provider, nessun DB campagna. Check: `go build
./...`, `go vet ./...`, `go test ./...` con timeout 600 s; container
`--pull=never --network=none --read-only --cap-drop=ALL
--security-opt=no-new-privileges --pids-limit=256 --memory=3072m`, `/work` e
module cache read-only, rimozione usa-e-getta.

## Percorsi evidenza (fuori root repo, preservati)

- A/B/C/D candidato P1 esplorativo: `~/AIorchestrator/m5-t20-verifier-benchmark-20261227T102307Z/results.json`
- E finale candidato P1 ×3: `~/AIorchestrator/m5-t20-verifier-benchmark-20261227T112343Z/results.json`
- E finale baseline pinned P1–P5: `~/AIorchestrator/m5-t20-verifier-benchmark-20261227T111015Z/results.json`
- Diagnostica P3 con cache 768m fallita: `~/AIorchestrator/m5-t20-verifier-benchmark-20261227T110534Z/results.json`
- Module cache baseline E finale: `~/AIorchestrator/m5-t20-bench-modcache`

## Configurazione E finale

`--cpus=2 --memory=3072m --tmpfs=/go-cache:rw,size=1536m,exec,nosuid,nodev
--env=GOMAXPROCS=2 --env=GOFLAGS=-p=2` (B parallelo + tmpfs 1536m).
Flag di sicurezza e cache Go fredda per check invariati: ogni check gira in un
container nuovo usa-e-getta; nessuna cache test condivisa.

## Misure (secondi, wall-clock; run singole/ripetute, non percentili statistici)

| Progetto/sorgente/config | build | vet | test | totale | esito |
|---|---:|---:|---:|---:|---|
| P1 candidato A originale | 54.2 | 62.7 | 122.3 | 239.2 | pass |
| P1 candidato B 2CPU freddo | 31.4 | 35.1 | 67.8 | 134.3 | pass |
| P1 candidato B rip. 1 | 38.8 | 43.5 | 89.3 | 171.6 | pass |
| P1 candidato B rip. 2 | 50.9 | 59.5 | 100.8 | 211.2 | pass |
| P1 candidato C FS nativo | 35.1 | 43.3 | 85.3 | 163.7 | pass |
| P1 candidato D cache calda privata | 31.1 | 9.2 | 41.1 | 81.4 | pass (non scelta) |
| P1 candidato E finale #1 | 38.0 | 43.0 | 75.9 | 156.9 | pass |
| P1 candidato E finale #2 | 33.1 | 37.3 | 82.4 | 152.8 | pass |
| P1 candidato E finale #3 | 34.2 | 41.8 | 90.1 | 166.1 | pass |
| P1 baseline pinned E | 42.7 | 47.6 | 79.4 | 169.7 | pass |
| P2 baseline pinned E | 24.5 | 25.5 | 28.4 | 78.4 | pass |
| P3 baseline pinned B (cache 768m) | 41.0 | 50.4 | 101.1 | 192.5 | fail: link `no space left on device` |
| P3 baseline pinned E | 34.1 | 46.3 | 110.0 | 190.4 | pass |
| P4 baseline pinned E | 21.6 | 27.9 | 29.9 | 79.4 | pass |
| P5 baseline pinned E | 46.7 | 57.1 | 56.2 | 160.0 | pass |

Nessuna run finale E ha avuto timeout, OOM, errore cleanup o effetto runtime
irrisolto. Campionamento peak RSS non abilitato in queste run (dichiarato non
disponibile); stato container ispezionato (`OOMKilled=false`, `exited`, exit 0).
La latenza piena R4 (421/483/>600 s tra effetti) non è stata riprodotta dal
benchmark comando-container (A totale 239 s); l'amplificazione esatta R4 fuori
dal comando container misurato non è dimostrata e resta rischio residuo.
