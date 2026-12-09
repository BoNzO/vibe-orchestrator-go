# M3 verification integrity — chiarimenti implementativi

**Stato:** chiusura ermetica implementata e testata ermeticamente. **M2 accettazione:
NON CONCESSA. Esecuzione live dei gate: NON DIMOSTRATA. M3 accettazione completa: IN
ATTESA DI VALIDAZIONE LIVE.** Nessuna chiamata provider, gate live, reset, nuovo
account/home o modifica a database operativi. I tre journal storici restano
`unresolved`.

## Decisioni owner registrate 2026-12-01

1. **`vibe verify` è l'unico namespace CLI owner-side di verifica.** È un ingresso
   al servizio esistente, non una seconda autorità. Sottocomandi: `init` (crea una
   run hardened immutabile), `criteria`, `policy`, `task`, `final`, `status`. Non
   esiste un flag actor: l'ownership deriva dal trust boundary locale della CLI. Gli
   agenti non hanno accesso a DB/repo né ai comandi owner-side.
2. **`runs.hardened` (migrazione 0014)** è la classificazione esplicita e durevole.
   È impostata solo alla creazione, è immutabile (trigger SQLite), senza downgrade né
   conversione in-place. Le run storiche restano legacy; una run che ha già una
   policy trusted mantiene l'enforcement (nessuna perdita di autorità).
3. Il runtime sintetico è iniettato solo da fixture/test tramite una factory non
   esportata. Non è selezionabile da flag, ambiente o configurazione. In produzione,
   senza runtime reale autorizzato, si fallisce chiusi.

## Semantica hardened

- Una run hardened fallisce chiusa se mancano criteri, policy, manifest, admission o
  un'identità materiale attestata.
- `SaveManifest` accetta solo una verifica **ammessa** con identità coerenti
  (run/scope/task/attempt/candidate/baseline/runtime/dependency/protected); valida il
  set di risultati contro la policy (niente check mancanti, duplicati, estranei o con
  command hash errato), rifiuta passed con mandatory rossi, forza il timestamp e
  consuma l'admission atomicamente.
- La policy trusted vincola hash dei test protetti, identità runtime e identità
  dipendenze. `vibe verify attest` ricalcola l'identità protetta corrente e deve
  corrispondere alla policy; approvazione e completamento richiedono questa
  attestazione corrente, non la sola admission di verifica. Identità vuote o cambiate
  falliscono chiuse.
- L'approvazione del task usa l'**applicabilità completa** da admission e attestazione
  corrente; i campi vuoti non sono wildcard.
- Il completamento richiede un manifest run-scope fresco per il candidato integrato
  corrente, creato dopo l'ultima approvazione; i manifest task-scope restano per ogni
  task approvato. Candidati sequenziali diversi non ereditano l'evidenza finale.
- Il completamento hardened non esegue mai il gate host legacy: verifica le
  precondizioni trusted prima di ogni effetto e completa dal manifest run-scope
  fresco.
- `vibe verify init` valida il run id prima di ogni effetto filesystem, rifiuta
  directory esistenti o symlink, scrive il PRD con `O_EXCL` e preserva gli artefatti
  incerti se la scrittura DB fallisce.
- I controlli e approvazione/completamento usano la stessa connessione
  transazionale. Un SIGKILL reale al seam pre-commit non lascia stato approvato/
  completato né manifest pubblicato; il seam post-commit lascia esattamente un esito
  durevole.

## Limiti espliciti

- Esecuzione live dei gate e runtime Podman reale sono bloccati da M2.
- Nessun percorso CLI/engine crea criteri o invoca la verifica automaticamente in una
  run agentica normale; `vibe verify` è guidata dall'owner.
- La continuità account-level non è leggibile tramite un percorso trusted della
  dashboard ed è mostrata come non verificabile.
- L'accettazione di prodotto dell'owner resta una decisione separata.

## Copertura invalidazione e race di approvazione (2026-12-08)

ADR 0040 mappa qui FM-11 e FM-13. Entrambe sono già applicate dalla transazione
di approvazione esistente; i seguenti test ermetici le pinnano:

- `TestApprovalRaceRejectsSupersededManifest` — una nuova admission di verifica
  supersede il manifest; l'approvazione fallisce con `ErrNotApplicable`, e nuova
  evidenza per lo stesso candidato approva comunque (nessun rifiuto codificato).
- `TestApprovalRaceRejectsCandidateChangedAfterGate` — il candidato che avanza
  dopo il gate produce `candidate_changed`.
- `TestApprovalRejectsEvidenceInvalidatedByPolicyChange` e
  `TestApprovalRejectsEvidenceInvalidatedByCriteriaChange` — cambi di policy e
  criteri trusted invalidano l'evidenza, mentre solo un cambio criteri
  autorizzato dall'owner può spostarli.

FM-10 e FM-12 restano prove live (campagna M3, VM dedicata).

## Copertura ermetica FM-10 e FM-12 (2026-12-09)

La mappatura di ADR 0040 è ora pinnata da test esistenti, non solo dal design:

- **FM-10** (il candidato tenta di alterare test trusted o policy): il runner
  ripristina i test protetti dalla radice protetta, esegue il gate sulla copia
  disposable e lascia intatta la source autorevole;
  `TestRunnerRestoresProtectedTestsAndLeavesSourceUntouched` usa un candidato che
  ha indebolito `scripts/check` e passa comunque solo con il check trusted, e
  `TestRunnerDetectsAuthoritativeMutation` rifiuta ogni effetto collaterale
  sull'albero autorevole. Un candidato indebolito non può quindi produrre
  un'approvazione falsa.
- **FM-12** (crash del verifier durante una mutazione): `TestRuntimeCrashConsistency`
  uccide il runtime a metà mutazione e prova che nessun manifest sopravvive,
  l'ammissione resta incerta e il ledger è preservato per la riconciliazione.

Le varianti live (L) restano PENDING e usano la campagna su VM dedicata descritta
in `M4-OPERATIONAL-MATURITY.md`.
