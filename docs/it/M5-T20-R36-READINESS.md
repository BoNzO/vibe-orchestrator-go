# Readiness prospettica M5 T20 R36 — diagnostica completa development

Registrato il 2026-12-29. Solo preparazione offline: **non esiste alcun GO
owner R36, nessuna campagna è stata avviata e nessun probe/chiamata
provider/VM/lock/root di campagna è stato creato. Release resta NO-GO.**

## Identità congelata

- Campagna: `m5-t20-diagnostic-r36`
- Commit prodotto candidato: `beb9cf89e698aafb05f04b3003df025a9130e6df`
- Pacchetto: `~/AIorchestrator/m5-t20-package-r36`
- Manifest pacchetto SHA-256: `69ea430aaa96d5e5f6a9555c38042bd362c95956f61e63ebb67d8f47202b8a95`
- Ordine: `tests/benchmark/m5/run-order-t20-diagnostic-r36.csv`
  (5 slot: P1..P5, blocchi P1-R1..P5-R1, ripetizione 1, posizione 1..5, arm C)
- Ordine SHA-256: `d9dd97c23f01b707155e56b751bfd7872b174405f896e679425a2b0c9f3d9eee`
- Manifest configs SHA-256: `36c3c4d3781563aa768abe6478f33ba2a494279a777cfef91ad6cb0732a9b939`
- Manifest ricette SHA-256: `0243af8e0fbd884c1d13e69eae1f5488d57a533a709c28b75d5bd31235b37c80`
  (ricette congelate P1-P5 invariate; `git diff 368681c -- verification-recipes/` vuoto)
- La root sigillata dell'evaluator non è stata modificata; la preparazione non
  crea risultati di valutazione né credenziali.

## Parametri

P1-P5 una volta ciascuno, arm C con ricette congelate; 5.00 USD globali /
1.00 USD per slot; deadline assoluta 5 ore; quota provider obbligatoria TTL
900 s e margine minimo 10%; cap tentativi/replan invariati; repliche
automatiche disabilitate; launcher supervisionato Standard-QoS; timeout
verifier 600 s; quarantena/stop fail-closed e nessun riavvio automatico.

## Esiti readiness offline

- `python3 -B scripts/m5/t20_vm_lifecycle.py --preflight` → account e
  inventario Podman accessibili in sola lettura (2 macchine; nessun avvio/stop
  VM).
- `t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r36` →
  `PASS`, nessun errore; spazio libero `46,400,552,960` byte > soglia policy
  30 GiB.
- `run_t20_diagnostic.py --validate-only --package ...` → `PASS`, nessun errore.
- GO sintetico, negative per candidato/digest/ordine/identità alterati, slot
  mancante, root storica, lock, deadline, quota, evaluator errato e risultato
  superseded, e binding ermetico di cinque delivery/valutazioni sono coperti
  dalle suite esistenti (`TestM5T20PackageFrozenPolicyOrderAndDocs`,
  `TestM5T20RunnerHermeticExecutionPath`,
  `TestM5T20OperationalLiveDependenciesIntegration`).
- `GOTOOLCHAIN=go1.27.5 make check` VERDE (copertura 80.0% vs floor 79%,
  nessuna funzione produttiva a copertura zero, gitleaks e govulncheck verdi).

## Integrità storica

Tutti i manifest, pacchetti, root, verdetti, rivalutazioni supplementari,
record GO owner, lock, DB/WAL/SHM ed evaluator sigillato R8-R35 restano
intatti. R35 resta un `GO_DIAGNOSTIC` singolo P5; nessun trasferimento di
punteggio a T21/T22. F8/F9 erano fuori mandato e non sono state eseguite.

## Decisione

`READY_FOR_OWNER_GO_T20_R36` solo per il preflight offline. Il prossimo passo
richiede un GO owner esplicito separato per la campagna live R36; non avviare
senza di esso.
