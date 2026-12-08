# Execution Reliability Specification — Vibe Hardened V1

**Stato:** proposta tecnica per revisione owner — 2026-12-06. Non costituisce un ADR accettato, un'autorizzazione operativa o un'attestazione di implementazione.

**Baseline:** archivio `vibe-orchestrator-go-master (1)(1).zip`, report M2-V1.4 del 2026-12-05; cinque tavole Distributed Job Scheduler (T1–T5, sezioni A–G). Nessun commit identificabile nello ZIP. I riferimenti a codice indicano punti di integrazione da verificare, non garanzie già dimostrate.

**Precedenza:** [HARDENING-SPEC](../../en/grill/HARDENING-SPEC.md), [CONTRACT-CONFLICTS](../../en/grill/CONTRACT-CONFLICTS.md), ADR accettati e [RELEASE-ACCEPTANCE](../../en/grill/RELEASE-ACCEPTANCE.md). Conservare i contratti attualmente applicati sino alla migrazione coordinata di ADR, test e codice. Le prescrizioni contrassegnate **[A]** derivano dal target accettato; **[P]** identifica una proposta da approvare; **[E]** indica evidenza documentale, non una nuova prova indipendente. Gli ID locali sono proposti, non sostituiscono H01–H07 o D1–D52.

## 1. Obiettivo e perimetro

Completare M2/M3 e preparare M4 senza riaprire M1 salvo regressioni. Tradurre T1D, T3C–F, T4D–E, T5A/D in invarianti di ownership, recovery ed evidenza. Non introdurre scheduler distribuito, code esterne, parallelismo, fallback host o nuovi servizi permanenti. Resistenza universale a un agente ostile e correttezza semantica non sono garanzie dichiarabili (HARDENING-SPEC).

## 2. Baseline e autorità

[E] Il report `M2-V1.4-CLOSURE-REPORT.md` documenta una fixture sintetica ARM64 completata, due manifest, due effetti osservati e quality gate 79,0%; non dimostra l'accettazione M2 o la riconciliazione storica. I tre journal storici di ADR 0027 restano distinti dal blocker della run `run-phaseb-positive2` descritto nel report. Non dedurre che siano gli stessi incidenti. `internal/phaseb/network_recovery.go` e `relay_recovery.go` sono presenti: verificare i contratti prima di estenderli. Non eseguire operazioni live sui domini storici.

| Dominio logico | Autorità | Limiti [A] |
|---|---|---|
| Control plane | Go, SQLite | Transizioni, intent, policy, budget e audit; nessuna decisione delegata al testo dell'agente |
| Execution plane | OpenCode X/Y/R e Podman | X/R read-only, Y scritture circoscritte; niente DB, Git amministrativo, segreti reali o socket privilegiati |
| Verification plane | Autorità trusted e policy owner | Gate su copia disposable; il candidate e i suoi processi restano non trusted |
| Provider relay | Gateway scoped | Credenziali reali fuori sandbox; nessun accesso generale al runtime |
| Owner | Canali autenticati | Scope, plan, eccezioni, limiti, integrazione e accettazione; non può trasformare un red in green |

[P] Usare questi nomi come viste logiche, non come nuovi microservizi. Il target ADR 0027 colloca il controller Go nella VM Linux con Podman locale rootless; il trusted host conserva l'autorità di fencing. Rispettare la separazione host/guest effettiva del protocollo, senza creare un secondo ledger autorevole.

## 3. Invarianti e contratti

| ID | Tipo | Contratto | Criterio di verifica |
|---|---|---|---|
| ER-01 | A/H02 | Un solo writer per risorse scrivibili sovrapposte, inclusi alias e orphan | Due admission concorrenti: al massimo una ammessa; seconda negata anche dopo restart |
| ER-02 | A/H02, ADR 0026 | Intent durevole prima di mutazione; checkpoint recuperabile prima di autorizzare lavoro | Crash prima/dopo ciascun confine; nessuna mutazione non attribuibile |
| ER-03 | A/ADR 0026–27 | Esito ambiguo = incidente persistente e quarantena | Timeout/disconnessione non permettono replay o nuova admission |
| ER-04 | A/ADR 0027 | Epoch e revoca grant sono metadata, non prova di cessazione | Stale authority respinta; backend precedente effettivamente terminato |
| ER-05 | A/H03 | Isolamento fail-closed per agenti e gate | Runtime non supportato e accessi vietati negati senza fallback |
| ER-06 | A/H04 | Evidenza versionata e applicabile alla snapshot esatta | Mutazione materiale invalida; verifica finale fresca; nessun bypass |
| ER-07 | A/H02/H06 | Preservare lavoro interrotto, audit e unica copia non consegnata | Recovery ripetuto e cleanup non eliminano dati estranei o non autorizzati |
| ER-08 | P | Identità stabile dell'effetto logico, distinta da attempt e transport request | Stessa operazione riconosciuta in recovery senza duplicare effetti |
| ER-09 | P | Proiezioni UI derivano dalle fonti autorevoli e dichiarano dati mancanti | Nessuna proiezione o claim agente può autorizzare una transizione |

## 4. Protocollo di admission e mutation

[A] Riutilizzare canonical ownership, lease, intent ed effect ledger esistenti (`internal/storage/{lease,intents,effects}.go`, `internal/orchestrator/{attempt_start,loop_journal,hardened_execution}.go`, `internal/runtimeauthority/`). Non creare una tabella alternativa se i contratti attuali soddisfano la necessità.

[P] Sequenza concettuale (non nomi API o enum esistenti):

1. Verificare autorità, plan approvato, scope, budget, workspace canonico e continuità del dominio; acquisire ownership mediante condizione atomica nello store esistente.
2. Registrare intent, creare checkpoint e registrarne identità; autorizzare l'attempt soltanto quando le precondizioni durevoli sono complete.
3. Per ogni mutazione esterna registrare l'effetto atteso prima dell'invio. Identificare run, intent, dominio/VM/incarnazione, grant ed effetto. Stabilire identità della risorsa mediante osservazione trusted, non dichiarazione del worker.
4. Inviare una sola volta per effetto non risolto. Validare osservazione e correlazione con l'expectation. Persistenza e transizione mediante guardie sullo stato corrente; effetti esterni e SQLite non condividono una transazione atomica.
5. Se l'ack è perduto o l'esito non è attribuibile con certezza, registrare incidente e bloccare l'admission. Se la persistenza fallisce, bloccare nuove mutazioni e usare l'intent durevole al riavvio; non dichiarare l'incidente registrato se il DB non lo conferma.
6. Dopo arresto verificato del writer, acquisire candidate/checkpoint secondo il protocollo esistente; avviare verifica trusted; nessuna completion anticipata.

[P] Identità di deduplicazione: chiave derivata da dominio e intent durevole + tipo/identità logica dell'effetto. La stessa chiave con parametri materiali diversi è un conflitto da bloccare. Conservare request digest, correlazioni e risultato osservato se disponibili. Non presumere che un provider o Podman supporti idempotency key. Un nuovo attempt è distinto da un replay dello stesso effetto. Evitare nuovi campi o migrazioni prima di mappare schema e vincoli esistenti.

## 5. Fencing e riconciliazione

[A] ADR 0026 e 0027 prevalgono su T3C/T5A: lease, heartbeat, token client-side, receipt, inventario vuoto, polling o owner confirmation da soli NON provano quiescenza. Un token può proteggere scritture accettate da un'autorità che lo controlla, ma non scritture filesystem dirette. Non riutilizzare il workspace finché il writer precedente può produrre effetti.

[A] Procedura di fencing del dominio ambiguo (solo finestra e perimetro autorizzati):

1. Bloccare admission e preservare intent, stage, candidate, costi e output; registrare fencing intent e revocare grant secondo il protocollo.
2. Arrestare la vecchia VM tramite trusted host. Confermare `stopped`, assenza processo hypervisor/backend, inutilizzabilità socket e connessioni precedenti.
3. Impedire auto-restart VM/container/controller e riuso autorità precedente; verificare workload dopo recovery controllato. Identificare macchina e incarnazione separatamente.
4. Riconciliare gli effetti conservati con evidenze host attribuibili; per network/relay usare operazioni tipizzate, verificare identità immutabile e ownership, rispettare i guard esistenti. Non ripetere una creazione incerta né risolvere genericamente l'incidente.
5. Preservare storia, verificare integrità SQLite/Git e registrare prova durevole. Riapertura solo con prova sufficiente e decisione owner; rispettare distinzione `Reopen`/`Activate` e continuità pulita. In assenza di prova: quarantena indefinita.

[E] ADR 0027 riporta F1–F4 con limiti (ordine post-client-death inconclusivo in F2; auto-restart VM non osservato esplicitamente in F3). Non promuovere quelle prove a chiusura M2. Verificare stato attuale del trasporto cross-VM, observer ed enforcement epoch prima di dichiarare completamento.

## 6. Verification integrity

[A] H04/ADR 0022: criteri e test trusted owner-controlled; copia disposable, scratch separata, nessuna scrittura alla source autorevole. Manifest lega candidate, criteri, policy, ambiente e ogni input materiale. Conservare storici, invalidare applicabilità conservativamente; manifest uguale non garantisce freschezza. Verifica finale obbligatoria fresca; skip non equivale a fulfillment, waiver non rende verde un gate red. Task approval, run completion, integration e owner acceptance sono distinte.

[P] Prima dell'approvazione rileggere in transazione stato/identità correnti e riferimenti a evidenze applicabili; negare se mutati. Se il verifier perde ack o crasha durante un effetto esterno, applicare ER-03 anche alle risorse di verifica. Usare `internal/verification/{authority,store,runtime_ledger,podman_runtime}.go` e `internal/orchestrator/approval.go` come punti di review; non aggirare il ledger di admission host.

## 7. Implementazione incrementale ed exit gate

| Pacchetto | Dipendenze | Prova richiesta |
|---|---|---|
| ER-W1 M2 | ER-01–04, recovery esistente | Reconcile network/relay su fixture autorizzata; crash e ack perso; no replay, no duplicati, continuità persistente |
| ER-W2 M2 | W1, autorizzazione ambiente | Fencing VM con prove backend e restart; stale grant, test accessi negati e provider reale scoped |
| ER-W3 M3 | W2 per live, test ermetici indipendenti | Gate isolati, crash e invalidazione, final checks freschi; nessuna false approval nella matrice |
| ER-W4 M4 | M2/M3 accettate | Policy retry/timeout, draining e proiezioni secondo i documenti collegati |

Per ogni pacchetto: baseline, test RED mirato, implementazione minima, regressione/race/make check, prove live pertinenti, evidenze e stato EN/IT aggiornati. Non dichiarare chiusura se test live non eseguito o inconcludente. Vedi [Failure Matrix](FAILURE-MODE-AND-RECOVERY-MATRIX.md), [Retry Policy](RETRY-AND-TIMEOUT-POLICY.md) e [Operational Controls](OBSERVABILITY-AND-OPERATIONAL-CONTROLS.md).
