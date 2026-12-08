# Observability and Operational Controls — Vibe Hardened V1

**Stato:** proposta tecnica per revisione owner — 2026-12-06. Non costituisce un ADR accettato, un'autorizzazione operativa o un'attestazione di implementazione.

**Baseline:** archivio `vibe-orchestrator-go-master (1)(1).zip`, report M2-V1.4 del 2026-12-05; cinque tavole Distributed Job Scheduler (T1–T5, sezioni A–G). Nessun commit identificabile nello ZIP. I riferimenti a codice indicano punti di integrazione da verificare, non garanzie già dimostrate.

**Precedenza:** [HARDENING-SPEC](../../en/grill/HARDENING-SPEC.md), [CONTRACT-CONFLICTS](../../en/grill/CONTRACT-CONFLICTS.md), ADR accettati e [RELEASE-ACCEPTANCE](../../en/grill/RELEASE-ACCEPTANCE.md). Conservare i contratti attualmente applicati sino alla migrazione coordinata di ADR, test e codice. Le prescrizioni contrassegnate **[A]** derivano dal target accettato; **[P]** identifica una proposta da approvare; **[E]** indica evidenza documentale, non una nuova prova indipendente. Gli ID locali sono proposti, non sostituiscono H01–H07 o D1–D52.

## 1. Obiettivo e perimetro

T5B–C, T3D/F, T4C: rendere Vibe supervisionabile per eccezioni e misurabile per M5. [A] H01/H05/H06: decisioni owner, limiti indipendenti, shutdown sicuro, delivery riproducibile, integrazione e cancellazione protette. [P] Proiezioni Mission Control read-only da fonti trusted; nessun nuovo servizio, broker, parallelismo o stack obbligatorio Prometheus/Grafana. Niente nuove azioni mutanti nella dashboard V2; preservare canali autenticati esistenti e relative conferme.

## 2. Provenienza e proiezioni

| Dato | Fonte autorevole o limite | Presentazione proposta |
|---|---|---|
| Run/task state e decisioni | SQLite/controller | Stato e timestamp, decision ID |
| Candidate/checkpoint | Git controllato e ledger | SHA, scope, snapshot applicabile |
| Runtime health | Observer trusted | observed / unknown / stale; non dedurre morte da heartbeat |
| Agent output | Claim non trusted | Provenienza sempre visibile, non authority |
| Gate/evidence | Manifest e autorità verifica | Storico, applicabilità, freschezza e outcome separati |
| Consumo | Gateway/ledger e provider | Noto/ignoto/non-enforceable, reservation separata |
| Domain continuity | Registry/authority | Quarantine, fencing/reopen/activate e motivazione; accesso read-only autorizzato |

Riutilizzare `internal/storage/events.go`, `budget.go`, `domain_incidents.go`, `internal/runtimeauthority/continuity.go`, `internal/web/{projections,api}.go` e `internal/web/static/` previa review dei contratti. Event stream SSE è una proiezione, non il journal. Dopo perdita eventi risincronizzare da snapshot trusted, con versione/cursore se supportato; evidenziare stale fino a resync. Evitare di aggiungere uno store autorevole parallelo per metriche.

## 3. Dizionario delle metriche [P]

Unità esplicite; contatori cumulativi non reset al restart quando servono a M5. Le metriche derivate non sono evidenza di successo da sole. `unknown` distinto da 0; denominatore zero = N/A.

| ID / metrica | Definizione e unità | Fonte / aggregazione |
|---|---|---|
| OB-01 Task approvati | Conteggio task attivi approvati, separato da skipped | Stato durevole / run e plan version |
| OB-02 Fulfillment | Criteri indipendenti fulfilled / tutti richiesti, inclusi falliti; waiver separati | Owner assessment + evidence / run e corpus |
| OB-03 Progress age | Secondi dall'ultimo progresso trusted significativo; se mai osservato, dichiararlo | Checkpoint/transition/evidence timestamps / run |
| OB-04 Task wait | Secondi da eleggibilità effettiva a start; esclude dipendenze non soddisfatte | Scheduler / p50,p95 se campione sufficiente |
| OB-05 Execution duration | Wall elapsed, active time e recovery time separati | Controller/clock / attempt,task,run |
| OB-06 Retry/rework/replan | Conteggi distinti e cause, come Retry Policy | Intent/event ledger / run |
| OB-07 Recovery | Casi con outcome sicuro previsto / casi iniettati; disponibilità ripristinata separata | Failure Matrix / campagna |
| OB-08 Incidents | Incidenti aperti, età, quarantene e fencing provati | Authority / dominio |
| OB-09 Verification | Gate per outcome; evidenza inapplicabile; false approval solo da assessment indipendente | Manifest e owner / run |
| OB-10 Budget | Limiti, riserve, uso noto e sconosciuto per unità (invocazioni, secondi, token, valuta) | Budget/gateway / run |
| OB-11 Cost efficiency | Costo provider totale misurato incl. fallimenti / requisiti accepted | Ledger e assessment / corpus; unknown non passa soglia |
| OB-12 Human interventions | Decisioni non pianificate per run, deduplicate per decision ID | Owner audit / mediana corpus |
| OB-13 Runtime health | Heartbeat age, processo osservato, CPU/RAM ove disponibili | Trusted observer / dominio e runtime |
| OB-14 Delivery integrity | Pacchetto presente/verificabile, snapshot e integration status | Delivery refs + manifest / run |

Cardinalità: run/attempt ID nei log strutturati e nelle viste per run; eventuali metriche aggregate con label a cardinalità limitata (tipo errore, ruolo, outcome). Non esportare prompt, token di accesso, path sensibili, payload provider o diff integrali in telemetria di default. Accesso evidence store scoped e autorizzato; non renderizzare contenuto non trusted come HTML eseguibile.

## 4. Attention Required ed escalation

[P] Pannello read-only che ordina per gravità: quarantena/violazione integrità, budget bloccato, errore permanente, stallo sospetto, retry programmato informativo. Mostrare ambito (run/task/domain), origine trusted/claim, reason, checkpoint, ultimo progresso, budget, next eligible se presente, decisione richiesta e riferimento audit. Nessun timer o pulsante può sbloccare quarantena. Le decisioni passano per canale owner autenticato; mostrare risultato osservato solo dopo conferma.

| Condizione | Azione automatica ammessa | Decisione owner |
|---|---|---|
| Runtime incerto | Blocca admission e preserva | Fencing/recovery autorizzati; riapertura solo con prova |
| Ceiling esaurito | Stop e finalizzazione bounded | Nuovo budget o consegna parziale |
| Credenziali/config non valide | Stop richieste | Correzione autorizzata |
| Gate red | Rework entro envelope | Cambio scope/criteri solo owner; no falso green |
| Nessun progresso trusted | Segnale diagnostico, watchdog secondo policy | Intervento se timeout/escalation lo richiede |
| Provider transitorio sicuro | Retry bounded | Nessuna finché policy valida |

[P] Soglie per progress age, alert e rate limit da calibrare su PRD reali; evitare soglie illustrative delle tavole come requisiti. Alert su sintomi (task fermo, budget, quarantena) prima di CPU/RAM. Deduplicare notifiche per incidente e fase; nessun auto-resume su risoluzione grafica di un alert.

## 5. Draining e backpressure

[A] H05: stop nuovo lavoro su esaurimento, shutdown limitato, preservazione. [P] Procedura: (1) registrare richiesta e ragione quando DB disponibile; (2) impedire dispatch e nuovi grant; (3) chiedere arresto cooperativo, grace limitata, terminate/kill se necessario; (4) verificare cessazione del writer e delle mutazioni; in caso ambiguo quarantena, non rilascio riutilizzabile; (5) checkpoint dopo arresto verificato, consolidare evidenze, usage e output; (6) finalizzare o dichiarare incompletezza; (7) al restart recovery prima di admission. Se DB indisponibile, stop in-process e preservare intent preesistenti; non dichiarare persistenza avvenuta. Test SIGTERM/SIGKILL distinti: SIGKILL non consente handler o cleanup garantito.

[P] Backpressure sul dispatch unico in base a limiti, provider Retry-After, disponibilità runtime e salute storage. Non aumentare concurrency per smaltire backlog. Retry scheduling persistente nella state machine, nessun broker. Circuit breaker facoltativo come da [Retry Policy](RETRY-AND-TIMEOUT-POLICY.md).

## 6. Delivery e integrazione

[A] ADR 0024/H06: package riproducibile completo o parziale, niente merge/rebase/push implicito, nuova verifica di snapshot integrata cambiata, protezione unica copia e audit. [P] Manifest di delivery (schema concettuale, non schema DB imposto): versione, run/plan, baseline/candidate SHA, riferimenti patch/artefatti con digest, outcome per requisito, evidenze e applicabilità, tentativi/tempi/costi noti e ignoti, decisioni owner, completion/integration/acceptance distinti, motivi di incompletezza. Non includere segreti; distinguere pacchetto prodotto da pacchetto effettivamente consegnato. Controllare integrità prima di segnare consegna.

La decisione di integrazione deve identificare target e snapshot; se target cambia, rivalutare autorizzazione e verifica prima di dichiarare integrazione valida. Push richiede autorizzazione esplicita. Delete: rifiuto per run attiva/orphan, conferma distruttiva per sola copia non consegnata, pulizia solo risorse run-owned e preservazione originali/audit; cleanup parziale da riconciliare. Punti di review: `internal/storage/integrated_head.go`, `internal/orchestrator/rundelete.go`, `internal/web/delete_internal_test.go`.

## 7. Protocollo M5 e qualità dei dati

[A] RELEASE-ACCEPTANCE: 5 PRD distinti × 3 ripetizioni = 15 Vibe + 15 OpenCode diretto, stessi baseline, requisiti, modelli e criteri per coppia; registrare differenze e tutti i fallimenti. Owner congela criteri indipendenti e valuta prima dell'accettazione. [P] Definire e approvare prima della campagna denominatori, ordine, finestre, severità, fault matrix e trattamento dei dati mancanti, secondo operationalization proposta nel documento originale.

| Metrica obbligatoria | Soglia concordata | Raccolta |
|---|---|---|
| Functional acceptance | ≥90% | OB-02; owner independent assessment |
| Recovery | 100% casi testati | OB-07; blocked solo se outcome previsto |
| Critical false approvals | 0 osservate | OB-09; non prova assenza futura |
| Unplanned interventions | Mediana ≤2/run | OB-12; initial plan/final acceptance riportati separatamente |
| Time saved | ≥30% | 1 − elapsed aggregato Vibe / baseline; includere fallimenti |
| Cost/accepted requirement | ≤ baseline | OB-11; costi ignoti o zero denominator non dimostrano pass |

Congelare raw observations, pair ID, build/environment, policy, evidence hashes e verdict. Nessun cambio soglia retroattivo. Conservare limiti della comparabilità; non imputare costi unknown a zero. Release designazione solo dopo quality gates e sign-off owner.

## 8. Acceptance test proposti

| ID | Prova | Oracolo |
|---|---|---|
| OB-T1 | Claim agente contraddice stato controller | UI mostra provenienza e stato trusted; nessuna mutazione |
| OB-T2 | SSE gap/restart e snapshot stantia | Resync e stale esplicito; contatori non inventati |
| OB-T3 | Accesso evidence fuori scope | Negato; niente segreti o script eseguibili in UI |
| OB-T4 | Budget ignoto e quarantine | Attention Required distinta; nessun resume UI |
| OB-T5 | Draining e crash durante gate/writer | No dispatch, writer esclusivo, checkpoint o blocco previsto |
| OB-T6 | Delivery parziale, changed integration, delete | Outcome separati, verify obbligatoria, sole-copy guard |
| OB-T7 | Dataset benchmark con fallimenti/unknown | Metriche riproducibili; soglie non dichiarate superate con dati insufficienti |

## 9. Sequenza di lavoro e decisioni aperte

M2: vista read-only continuità con evidence trusted dopo validazione confine. M3: manifest, applicabilità e freshness, protezione rendering. M4: classifier, budget, attention, draining, delivery; definire semantica parking e soglie solo dopo review owner. M5: raccolta comparabile e sign-off. Endpoint `/metrics` e integrazioni esterne sono opzioni future, non blocchi nuovi di release. Nessuna modifica di prodotto non essenziale durante feature freeze.

Riferimenti: [Execution](EXECUTION-RELIABILITY-SPEC.md), [Failure Matrix](FAILURE-MODE-AND-RECOVERY-MATRIX.md), [Retry Policy](RETRY-AND-TIMEOUT-POLICY.md).
