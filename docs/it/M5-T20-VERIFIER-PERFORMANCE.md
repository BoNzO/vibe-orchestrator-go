# Diagnosi e remediation prestazioni verifier M5 T20

Data: 2026-12-27. Ambito: solo runtime verifier; nessuna chiamata provider,
nessuna campagna live, nessuna evidenza di qualificazione. Il candidato R5
include la configurazione verifier parallela limitata e telemetria persistente
per check.

## Evidenza primaria fallimento R4

R4 slot 1 P1 admission verifica `vadm_jdmxn5tpr7456ywg2qv0` usava check policy
`timeout_seconds=600` ciascuno (`p1-task-build`, `p1-task-vet`,
`p1-task-test`). Timestamp effetti R4 (UTC):
- admission `09:45:30`;
- effetto build `09:45:38` (intervallo al successivo ~421 s);
- effetto vet `09:52:39` (intervallo ~483 s);
- effetto test `10:00:42`; alle `10:10:36` `p1-task-test` ha raggiunto il
  deadline 600 s (`verification: Podman runtime: context deadline exceeded`),
  `QuarantineEffect` ha aperto `verification_runtime_uncertain` e la stop policy
  congelata ha fermato la campagna.

La causa diretta è quindi il **timeout del check verifier** su `p1-task-test`;
il DB R4 non dimostra la ripartizione esatta nel check tra avvio container,
compilazione Go, esecuzione test, copia/hash snapshot o contesa host. Il
launcher R4 non è la causa: ha operato ~51m47s e fermato pulito dopo il
fallimento runner.

## Evidenza benchmark isolato

Harness: `scripts/m5/t20_verifier_benchmark.py`, VM Podman locale dedicata via
`VMLease`, immagine verifier congelata `sha256:85748d...` e module cache
congelata, copia isolata candidato R4 `b8ad6c60...` (o baseline pinned), nessuna
credenziale provider, nessun DB campagna, reali `go build ./...`,
`go vet ./...`, `go test ./...` in container usa-e-getta read-only rootless con
`--network=none`, `--cap-drop=ALL`, `--security-opt=no-new-privileges`, immagine
pinned e `/work` + module cache read-only. Ogni check timeout 600 s e tutti i
check sotto sono usciti 0 (nessun OOM, nessun timeout).

| Config | Checkout | build | vet | test | totale | Note |
|---|---|---:|---:|---:|---:|---|
| A originale R4 | candidate b8ad | 54.2 | 62.7 | 122.3 | 239.2 | 1 CPU, GOMAXPROCS=1, -p=1, cache tmpfs |
| B parallelo limitato | candidate b8ad | 31.4 | 35.1 | 67.8 | 134.3 | 2 CPU, GOMAXPROCS=2, -p=2 |
| B ripetizione 1 | candidate b8ad | 38.8 | 43.5 | 89.3 | 171.6 | variabilità osservata |
| B ripetizione 2 | candidate b8ad | 50.9 | 59.5 | 100.8 | 211.2 | misura finale peggiore; max check 100.8 s (<600) |
| C workspace nativo guest | candidate b8ad | 35.1 | 43.3 | 85.3 | 163.7 | come B + copia guest-native, identità verificata; nessun guadagno |
| D cache calda volume privato | candidate b8ad | 31.1 | 9.2 | 41.1 | 81.4 | condivisa solo tra check della stessa admission benchmark; non selezionata |
| E finale (B + /go-cache 1536m) P1 run 1 | candidate b8ad | 38.0 | 43.0 | 75.9 | 156.9 | config finale, pass |
| E finale P1 run 2 | candidate b8ad | 33.1 | 37.3 | 82.4 | 152.8 | config finale, pass |
| E finale P1 run 3 | candidate b8ad | 34.2 | 41.8 | 90.1 | 166.1 | config finale, pass; max check 90.1 s (<600) |
| E finale baseline P1 | pinned p1 | 42.7 | 47.6 | 79.4 | 169.7 | pass |
| E finale baseline P2 | pinned p2 | 24.5 | 25.5 | 28.4 | 78.4 | pass |
| E finale baseline P3 | pinned p3b | 34.1 | 46.3 | 110.0 | 190.4 | pass; con B cache 768m P3 test falliva a 101.1 s con `link: mapping output file failed: no space left on device` (esaurimento tmpfs, negativo reale rilevato) |
| E finale baseline P4 | pinned p4 | 21.6 | 27.9 | 29.9 | 79.4 | pass |
| E finale baseline P5 | pinned p5 | 46.7 | 57.1 | 56.2 | 160.0 | pass |

Tutte le run finali E sono uscite 0 su ogni check build/vet/test; nessun timeout,
nessun OOM, nessun errore cleanup, nessun effetto runtime irrisolto nei
container positivi del benchmark. Evidenza dettagliata in
`M5-T20-VERIFIER-BENCHMARK-RESULTS.md`.

## Diagnosi

- La sequenza container R4 è fattibile: anche A originale completa i tre check
  in ~4 minuti nel benchmark isolato, mentre R4 osservava ~7–8 minuti tra effetti
  e timeout 600 s sul test. L'amplificazione esatta R4 (contesa host/monitor,
  copia/hash snapshot su filesystem condiviso o attesa runtime fuori dal comando
  container misurato) non è dimostrabile dall'evidenza R4; non viene assunto che
  sia semplicemente un timeout troppo piccolo.
- Cache Go fredda e compilazione serializzata sono reali e misurabili: A → B
  riduce la sequenza container ~44% (239.2 → 134.3 s); le ripetizioni B mostrano
  variabilità host/VM (134–211 s) ma ogni check resta ben sotto 600 s.
- Workspace nativo guest C non migliora B (163.7 vs 134.3 s): la lettura sorgente
  virtiofs condivisa non è il costo dominante del container.
- Cache calda privata D riduce drasticamente vet (35.1 → 9.2 s) e totale a
  81.4 s, ma lifecycle/sicurezza cross-container (volume scrivibile privato per
  admission, prova anti-poisoning/cleanup, isolamento tra candidati/task/domini)
  non viene adottata; B/E offre già ≥3.6× margine al check finale misurato
  peggiore (110 s vs 600 s). La cache resta fredda per check, nessun risultato
  test precedente riusabile come prova corrente.
- Il tmpfs `/go-cache` da 768 MiB è dimostrato insufficiente per baseline P3:
  `go test ./...` falliva il link `cmd/gote` con `mapping output file failed: no
  space left on device`; aumentare il tmpfs privato a 1536 MiB fa passare P3
  (110.0 s) mantenendo rootfs read-only, tmpfs exec, network none e limite
  memoria 3072m. Questa è la configurazione **E finale** selezionata per R5.

## Correzione implementata

`internal/verification/podman_runtime.go`:
- default verifier paralleli limitati: `--cpus=2`, `--memory=3072m`,
  `GOMAXPROCS=2`, `GOFLAGS=-p=2`, tmpfs privato `/go-cache` 1536m (flag di
  sicurezza invariati, immagine pinned, network none, rootfs read-only, cap
  drop, no-new-privileges, `/work` e module cache read-only, rimozione container
  usa-e-getta, ledger expect/observe/quarantine);
- telemetria sanificata persistente per check (`verification-telemetry.jsonl`
  nella root scratch privata verifica): admission ID, check ID, fase, inizio
  UTC, deadline effettiva, timeout, durata, exit code, classificazione
  (`started`, `passed`, `check_failed`, `runtime_timeout`, `runtime_error`,
  `quarantine_failed`, `cleanup_failed`), stato container, esito cleanup e
  configurazione risorse. Scritta a inizio e completamento/errore, inclusi i
  timeout senza manifest finale. Nessun sorgente, rubrica o payload provider.

`internal/verification/runner.go`: propaga il check ID nella richiesta runtime
telemetria. Il timeout resta fail-closed e il comportamento aggregato
`QuarantineEffect` è invariato.


## Stima di capacità (non misura live)

Sequenza verifier finale E osservata: 152.8–166.1 s candidato P1; baseline P1
169.7 s, P2 78.4 s, P3 190.4 s, P4 79.4 s, P5 160.0 s (i check run-scope
aggiungono un altro `go test ./...`, ~75–110 s ciascuno). T20 5 slot nominale:
assumendo ~2–3 task/progetto × ~2,5 min sequenza verifier + ~110 s test
run-scope per slot, più planner/developer/reviewer ~10–25 min/slot e
provisioning/teardown VM ~5 min/slot → nominale ~2–3 h, conservativo ~4–5 h con
rework/repair e variabilità host. T21 15 slot nominale ~6–9 h, conservativo
~12–15 h (oltre la deadline attuale stile T20 di 5h); è una stima, non
disponibilità certificata, e richiede decisione owner su deadline/budget T21 se
perseguito.
