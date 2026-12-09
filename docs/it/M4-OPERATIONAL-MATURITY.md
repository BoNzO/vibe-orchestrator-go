# M4 — Report maturità operativa (2026-12-09)

Perimetro: ADR 0040–0044. Ogni comportamento sotto ha una riga di invariante e
un test che fallisce prima; il gate (`make check`) è verde e il floor di
copertura (79%) è invariato. S3 è ora 102 invarianti (I1–I102).

## Consegnato

| Unità | Cosa | Invariante | Evidenza |
|---|---|---|---|
| M3+ | FM-11 invalidazione evidenza e FM-13 race di approvazione (supersede, cambio candidato, cambio policy/criteri, più controllo positivo) | — | `approval_invalidation_test.go` |
| M4.1 | Classificazione tipizzata dei fallimenti, integrità prima, evento di audit redatto, nessun retry abilitato | I98 | `failureclass_internal_test.go` |
| M4.2 | Terminazione verificata del gruppo di processi dopo kill; drain con oracolo di quiescenza trusted; stop ambiguo mai dichiarato riuscito; progress age dichiara "mai osservato" | I99 | `termination_test.go`, `drain_internal_test.go`, `TestQuiesceRequiresEmptyInventory` |
| M4.3 | Manifest di delivery derivato (file privato + evento digest), completion/integration/acceptance separati, applicabilità legata allo snapshot, parziale dichiarato | I100 | `delivery_internal_test.go` |
| M4.4 | Le proiezioni dichiarano il troncamento (`truncated`, `missing`); nessuna proiezione autorizza transizioni | I101 | `TestBuildChronologyDeclaresTruncation` |
| M4.5 | Schede evidenza della matrice guasti validate (PASS richiede oracolo, esiti, hashes); INCONCLUSIVE ammesso, mai contato come PASS | — (tooling di test) | `evidencecard_test.go` |
| M4.6 | Identità logica durevole degli effetti (`0018`), replay idempotente, parametri materiali in conflitto bloccano, righe legacy invariate | I102 | `TestLogicalEffectIdentityDedupAndConflict`, `TestLogicalIdentitySchema` |

## Stato matrice guasti

- **PASS (ermetico)**: FM-01, FM-02, FM-04, FM-05, FM-10, FM-11, FM-12, FM-13, FM-18, FM-19, FM-20, FM-21, FM-26 (vedi `M3-VERIFICATION-INTEGRITY.md`).
- **PENDING (live, campagna M3 su VM dedicata)**: FM-06/07 (già provati live in M2 §22), FM-08, FM-09, e le metà live (L) di FM-10 e FM-12.
- **PENDING (M3.5 provider reale)**: FM-14–17, FM-23, FM-24.
- FM-22: le guardie di delete esistono (`delete_internal_test.go`); il caso sola-copia resta PENDING come scenario live/integration.

## Differito a V2

Stati `retry_pending`/`parked`, circuit breaker, `/metrics`, pannello Attention
completo (M4 mantiene solo i flag stale/missing), aggregati p50/p95 e qualunque
nuovo servizio o ledger autorevole parallelo.

## Procedura campagna live (prossimo passo eseguibile)

VM dedicata vuota e storage vuoto, fixture sintetica, una scheda evidenza per
caso tramite `ParseEvidenceCard` (campi obbligatori). FM-10: un candidato che
tenta di alterare i test trusted deve lasciare invariati gli hash protetti e il
gate deve girare sulla copia disposable senza approvazioni false. FM-12: kill
del verifier a un confine deterministico; una mutazione ambigua deve mantenere
il ledger incerto e la quarantena, senza manifest green inventati. Un confine non
riproducibile si registra INCONCLUSIVE, mai PASS.

## Consolidamento RC1 (2026-12-09)

Finding dell'audit chiusi in questo snapshot; nessuna funzionalità aggiunta e
gli ingressi hardened restano fail-closed.

| Finding | Esito | Evidenza |
|---|---|---|
| AUD-01 owner authority | Corretto: un piano agentico è approvato solo da una pre-autorizzazione esplicita di fixture; i piani deterministici owner-supplied mantengono un motivo proprio; i piani X di prodotto attendono l'owner | I115, `seed_approval_internal_test.go` |
| AUD-02 ingresso supportato | Consolidato: help, SMOKE e onboarding indicano `vibe offline run-plan|resume|recover-result|contain` (+ composizione `vibe-phaseb`); gli ingressi rifiutati restano fail-closed | usage di `internal/cli/cli.go`, `docs/en|it/SMOKE.md`, GETTING-STARTED, README |
| AUD-03 cancellazione guest | Corretto: un peer silenzioso non trattiene il client guest oltre la cancellazione; il controller esce su interrupt | I116, `cancel_read_internal_test.go` |
| AUD-10 incarnazione recovery | Nessuna divergenza normativa: stessa macchina + boot fresco, non una VM nuova; memo con mappatura clausole e proposta non applicata per il same-boot recovery | `docs/en|it/adr/notes/AUD-10-RECOVERY-INCARNATION.md` |
| AUD-11 osservazione runtime | Contratto pinnato: il launcher trusted attesta esistenza/ownership/stato/identità immutabile prima dell'osservazione; il verifier impone binding del ledger e forma dell'identità | I117, `TestProductVerifierRuntimeObservationContract` |
