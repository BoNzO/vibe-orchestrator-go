# Retry and Timeout Policy — Vibe Hardened V1

**Stato:** proposta tecnica per revisione owner — 2026-12-06. Non costituisce un ADR accettato, un'autorizzazione operativa o un'attestazione di implementazione.

**Baseline:** archivio `vibe-orchestrator-go-master (1)(1).zip`, report M2-V1.4 del 2026-12-05; cinque tavole Distributed Job Scheduler (T1–T5, sezioni A–G). Nessun commit identificabile nello ZIP. I riferimenti a codice indicano punti di integrazione da verificare, non garanzie già dimostrate.

**Precedenza:** [HARDENING-SPEC](../../en/grill/HARDENING-SPEC.md), [CONTRACT-CONFLICTS](../../en/grill/CONTRACT-CONFLICTS.md), ADR accettati e [RELEASE-ACCEPTANCE](../../en/grill/RELEASE-ACCEPTANCE.md). Conservare i contratti attualmente applicati sino alla migrazione coordinata di ADR, test e codice. Le prescrizioni contrassegnate **[A]** derivano dal target accettato; **[P]** identifica una proposta da approvare; **[E]** indica evidenza documentale, non una nuova prova indipendente. Gli ID locali sono proposti, non sostituiscono H01–H07 o D1–D52.

## 1. Obiettivo

Applicare T3E e T4A–C senza trasformare Vibe in una coda distribuita. [A] H05 e ADR 0023: budget owner indipendenti dall'allocazione dinamica; invocazioni, durata, replans e retry limitati; recupero riservato. [P] I parametri numerici di seguito sono esempi da validare, non default approvati. Nessuna modifica alle transizioni o agli enum esistenti senza migrazione coordinata.

## 2. Classificazione e precedenza

La classe è una decisione del controller derivata da evidenza tipizzata, non un verdetto libero dell'agente. Valutare nell'ordine: integrità/esito ambiguo, autorità e limiti, configurazione, errore transitorio sicuramente ripetibile, esito implementativo. Un errore transitorio non è automaticamente retryable.

| ID | Evento | Decisione proposta | Accounting |
|---|---|---|---|
| RT-01 | Timeout o ack perso di mutazione runtime | Quarantena, reconcile/fence ADR 0026–27; mai replay automatico | Registra effetto, attempt e costo noto/ignoto |
| RT-02 | Violazione isolamento, manifest o autorità | Stop integrità e quarantena pertinente; owner escalation | Nessun retry ordinario |
| RT-03 | Limite owner raggiunto o non dimostrabile per cap dichiarato hard | Stop admission, shutdown sicuro, parking | Mantieni riserva recovery separata |
| RT-04 | 429 o 503 con esito sicuramente ripetibile | Retry infrastrutturale limitato, rispetto Retry-After | Invocazione e tempo a budget; consumo noto/ignoto |
| RT-05 | Timeout provider con richiesta forse accettata | Riconciliazione se supportata; non ripetere ciecamente; escalation se indeterminato | Unknown usage esplicito, non zero |
| RT-06 | 401/403, payload/config non valido | Stop e richiesta correzione; nessun retry identico | Conserva tentativo e motivo |
| RT-07 | Test o gate funzionale red | Rework entro piano autorizzato; non retry del gate per cercare un green | Correzione/attempt secondo contratto |
| RT-08 | Piano non sufficiente o dipendenza semantica | Replan entro envelope; owner se varia scope/criteri/permessi | Incremento contatore replan |
| RT-09 | Errore ignoto | Stop prudente e classificazione; se effetto ambiguo RT-01/05 | Non azzerare contatori |

Il retry di una transazione SQLite fallita è consentito solo quando rollback/esito sono noti o dopo rilettura che stabilisce lo stato; un commit ambiguo non va ripetuto assumendo assenza di effetti. I retry interni a SDK/gateway devono essere disattivati o inclusi nei limiti; evitare moltiplicazione dei tentativi a più livelli (T4B).

## 3. Contatori persistenti e admission budget

[P] Distinguere invocazioni totali, retry infrastrutturali, attempt di implementazione, cicli di correzione e replans. I contatori analitici possono sovrapporsi: una correzione può essere un attempt; una chiamata AI può includere un retry. Non sommare due volte la stessa spesa. Preservare la semantica attuale di attempt/replan finché non migrata. `internal/storage/budget.go`, `internal/orchestrator/{loop,developer,planner}.go`, `internal/gateway/` sono punti di verifica, non nuove API.

[A] Solo owner può alzare ceiling. Retry, replan e restart non rinnovano budget. Riservare recovery/bookkeeping bounded e non utilizzabili per nuovo sviluppo. Se un cap monetario non è preventivamente enforceable, esporlo come tale; `billing_source` post-hoc non è prova di limite hard (ADR 0027).

[P] Prima di dispatch atomico controllare tutte le dimensioni pertinenti, incluso tempo residuo e riserva, registrare reservation/intent se supportato, poi inviare. Riconciliare reservation con uso osservato; unknown resta unknown, non rilasciare una reservation incerta come se non consumata. Verificare che il provider esponga garanzie preventive prima di promettere hard cost cap. Se impossibile, chiedere decisione owner su policy esplicitamente non garantita o rifiutare esecuzione se hard cap è obbligatorio. Un retry deve rientrare nel budget anche nel caso peggiore previsto dalla policy.

## 4. Backoff, jitter e persistenza

[P] Per retry sicuri, indice `i=0` al primo retry: `window_i = min(cap, base * 2^i)` con calcolo saturante; full jitter uniforme tra 0 e window. `delay = max(jitter, Retry-After valido)` se presente. Non abbreviare Retry-After per rispettare cap o deadline: rinunciare al retry/park se incompatibile con limite totale. Considerare header in secondi o data HTTP; non fidarsi di valori malformati. Persistire decisione, next eligible timestamp, classificazione, counter e correlazione prima di attendere; al restart non ricampionare jitter per anticipare l'esecuzione. Non occupare il writer con sleep quando è sicuro rilasciarlo; non rilasciare ownership di un writer ancora attivo.

| Parametro | Esempio sperimentale [P] |
|---|---|
| base | 2 s |
| cap | 60 s |
| max retry infrastrutturali per operazione sicuramente retryable | 3 |
| finestra massima senza Retry-After | 2, 4, 8 s; somma 14 s |
| criterio di stop | minimo tra limite per operazione, cap globali e deadline |

Il tempo di chiamata non è incluso nella somma. Owner deve validare valori dopo misure live; nessun valore del materiale illustrativo è un benchmark.

## 5. Timeout distinti

| ID | Timer | Enforcement proposto | Scadenza |
|---|---|---|---|
| TM-01 | Provider request | Gateway/transport | Classifica esito; costo ignoto se non attestato |
| TM-02 | Invocation/attempt | Controller + runtime watchdog | Stop cooperativo/forzato verificato, recovery |
| TM-03 | Task | Controller, cumulativo | Stop dispatch del task, parking secondo policy |
| TM-04 | Heartbeat | Observer trusted | Segnala perdita contatto, non prova morte |
| TM-05 | Lease | Store autorevole | Revoca diritto logico; non autorizza nuovo writer da sola |
| TM-06 | Verification gate | Autorità verification | Evidenza incompleta non green; reconcile runtime se ambiguo |
| TM-07 | Run deadline | Controller, owner cap | Stop nuovo lavoro; shutdown entro policy |
| TM-08 | Shutdown grace | Runtime/host | Escalation a terminate/kill; verificare cessazione |
| TM-09 | Progress watchdog | Controller | Segnala stallo sospetto; non genera retry senza esito certo |

[P] Parametri separati, validazione coerenza prima di admission: invocazione e gate limitati dal residuo run/task applicabile; lease e heartbeat coordinati senza confonderne significato; riserva di shutdown disponibile prima di iniziare. Durate monotone quando il processo vive, timestamp durevoli e accounting al restart; clock discontinuity porta a decisione prudente, mai a estensione implicita. Non inventare una durata esatta se indeterminata. Timeout di rete non equivale a stop del container. Non usare solo token generati o log come prova di avanzamento; checkpoint o evento trusted significativo sono segnali distinti da heartbeat. Scadenza assoluta non dipende da progresso dichiarato.

## 6. Parking, escalation e circuito provider

[P] `retry_pending`, `parked` e `quarantined` in questo documento sono concetti, non nuovi enum prescritti. Mappare stati esistenti, reason code e guard prima di migrare. Retry pending ha un prossimo istante eleggibile e policy automatica limitata; parked richiede risoluzione di vincolo o decisione owner secondo contratto; quarantena richiede prova indipendente + autorizzazione, non un semplice resume. Persistire causa, checkpoint, tentativi, budget, evidenze, decisione richiesta, ambito di blocco. Nessun replay automatico generalizzato in stile DLQ.

[P] Circuit breaker opzionale M4 solo se misure lo giustificano: contare errori transitori per endpoint/provider scope, aprire dopo soglia approvata, cooldown, singola probe sicura e bounded, chiusura solo con evidenza positiva. Non sostituisce quarantena, budget o classificazione; conservare stato necessario per non resettare un outage al restart. Backpressure: rinviare nuove invocazioni quando rate/budget/risorse non lo consentono; non accodare richieste illimitate. Nessun broker.

## 7. Test di accettazione

| ID | Test | Condizione di successo |
|---|---|---|
| RT-T1 | Table-driven classifier con casi ambigui e errori sovrapposti | Integrità precede retry; nessun replay di effetto incerto |
| RT-T2 | Clock e RNG iniettati, limite retry, Retry-After, overflow | Delay nei limiti; nessuna attesa oltre deadline; jitter testabile |
| RT-T3 | Crash dopo scheduling retry e prima invio | Stato e contatori preservati; admission rifà check senza duplicare effetti |
| RT-T4 | Retry + replan + SDK retries al cap | Nessun superamento dei limiti enforceable; nessun double accounting |
| RT-T5 | Provider usage assente/late | Unknown esplicito, stop conforme a policy, nessun falso hard cap |
| RT-T6 | Heartbeat perso con processo vivo; watchdog e kill | Nessun doppio writer; fencing prima di subentro |
| RT-T7 | Clock jump, restart e shutdown con budget finito | Nessun rinnovo implicito; recovery riservato e bounded |
| RT-T8 | Gate red e retry esaurito | Niente verde per retry opportunistico; decisione owner tracciata |

Collegare FM-14–19 e FM-23–24 della [Failure Matrix](FAILURE-MODE-AND-RECOVERY-MATRIX.md); integrare dopo M2/M3, con regressioni e `make check`. Parametri, semantica dei contatori, garanzie provider e stati persistenti restano da approvare.
