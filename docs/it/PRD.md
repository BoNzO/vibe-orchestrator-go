# PRD — Vibe Development Platform

**Versione:** 1.0 (specifica, non implementazione)  
**Data:** 2026-11-19  
**Stato:** Approved for implementation planning; acceptance ancora da eseguire  
**Base:** `vibe-boilerplate-go`, Go 1.23, OpenCode, `AGENTS.md`, `scripts/check`, documentazione EN/IT.

## 1. Visione e obiettivi

Trasformare il boilerplate in un prodotto **local-first**, distribuibile come un unico repository, che converta un PRD in un progetto implementato attraverso OpenCode CLI e agenti specializzati, con controllo umano sulle decisioni critiche. L'orchestratore è scritto in Go; la dashboard è servita localmente dallo stesso binario, senza servizi cloud obbligatori. OpenCode e i provider di modelli scelti possono richiedere rete e credenziali: *local-first non significa inferenza offline*.

**Decisioni vincolanti:** agenti `hybrid` (X architect/supervisor, Y developer, reviewer indipendente opzionale), autonomia `controlled`, interfacce CLI **e** dashboard web nella prima release. Nessun deploy, push o operazione distruttiva automatica.

### Metriche di successo

- 100% dei requisiti del PRD collegati a task e a evidenze di accettazione; requisiti senza copertura impediscono `completed`.
- 0 task `approved` senza quality gate obbligatorio superato e verdetto X registrato.
- Ripresa sicura dopo crash in test di fault injection, senza doppia esecuzione incontrollata di operazioni non idempotenti.
- 100% delle transizioni di stato tracciate con run ID, actor, timestamp e reason.
- Nessuna scrittura fuori dal workspace autorizzato nei test di policy; nessun segreto in log/esportazioni.
- Setup guidato verificabile su Linux/macOS/Windows, con errori espliciti quando mancano dipendenze.

## 2. Ambito

**In scope v1:** PRD Markdown, import e snapshot, planning strutturato, DAG task, esecuzione seriale Y, supervisione X, reviewer indipendente configurabile, test/gate, SQLite, resume, budget e timeout, CLI, dashboard read-mostly con pause/resume/approve, audit, report, documentazione bilingue e test ermetici.

**Fuori scope v1:** parallelismo multi-developer, deploy automatico, push automatico, hosting multi-tenant, collaborazione remota, marketplace di agenti, orchestrazione di più repository, garanzia di correttezza semantica al 100%. Git worktree paralleli e adapter OpenCode Server sono evoluzioni successive.

## 3. Personas e user journey

- **Owner:** configura modelli e budget, fornisce PRD, approva variazioni di scope o azioni ad alto rischio, monitora da dashboard.
- **Architect X:** esplora il codice in sola lettura, produce piano, rivede ogni task e l'intero PRD, emette decisioni motivate.
- **Developer Y:** implementa solo il task assegnato in workspace autorizzato, testa, consegna diff e report; non approva il proprio lavoro.
- **Reviewer R:** legge diff e test, segnala problemi con severità e prove; non modifica codice.

**Percorso:** `vibe init` → `vibe doctor` → `vibe plan PRD.md` → approvazione piano se richiesta → `vibe run <run-id>` → monitoraggio CLI/web → approvazioni eventuali → `vibe report <run-id>`.

## 4. Requisiti funzionali (FR)

| ID | Priorità | Requisito | Accettazione misurabile |
|---|---|---|---|
| FR-01 | P0 | Setup guidato e config versionata senza segreti | `vibe init`, `vibe doctor`, schema validato e messaggi di errore chiari |
| FR-02 | P0 | PRD snapshot e requisiti con ID stabili | Hash SHA-256, immutabilità dello snapshot, tracciabilità requirement→task |
| FR-03 | P0 | Discovery e piano di X con DAG | JSON Schema valido, dipendenze senza cicli, task con acceptance criteria |
| FR-04 | P0 | Scheduler deterministico | Esegue solo task con dipendenze approvate, ordine stabile, una sola lease |
| FR-05 | P0 | Esecuzione Y tramite OpenCode CLI | Timeout, cancellazione, exit code, session ID, eventi persistiti |
| FR-06 | P0 | Supervisione X e reviewer R | Verdetti tipizzati, problemi concreti, rework fino a limite configurato |
| FR-07 | P0 | Quality gate non aggirabile | `scripts/check` + test specifici; evidenza di exit code e output redatto |
| FR-08 | P0 | Persistenza e resume | SQLite transazionale, recovery dopo crash, run terminali non ripartono |
| FR-09 | P0 | Autonomia controllata | Approval queue per scope, cancellazioni, comandi rischiosi, budget escalation |
| FR-10 | P0 | CLI completa | init, doctor, plan, run, status, tasks, logs, pause, resume, approve, reject, report, serve |
| FR-11 | P0 | Dashboard locale | Stato, DAG, task, log, review, budget, approvazioni; controlli autenticati |
| FR-12 | P0 | Audit e report finale | Eventi append-only, evidenze per requirement, report Markdown+JSON |
| FR-13 | P1 | Budget e circuit breaker | Limiti tentativi, replans, wall time, token/costi quando disponibili |
| FR-14 | P1 | Esportazione diagnostica redatta | Support bundle senza chiavi, prompt sensibili o dati runtime non richiesti |
| FR-15 | P1 | Configurazione multi-provider | Modello X/Y/R selezionabile indipendentemente; validazione capability |

## 5. Requisiti non funzionali (NFR)

| ID | Vincolo | Criterio |
|---|---|---|
| NFR-01 | Sicurezza | dashboard bind su `127.0.0.1` per default; token locale per API mutanti; CSRF/origin check; no CORS wildcard |
| NFR-02 | Resilienza | SQLite WAL, transazioni, lease con fencing token, timeout e ripartenza riconciliata |
| NFR-03 | Portabilità | Go 1.23+; Windows/macOS/Linux; esecuzione CLI senza shell interpolata |
| NFR-04 | Osservabilità | log strutturati con correlation ID e redazione; errori non silenziati |
| NFR-05 | Testabilità | fake OpenCode, clock finto, repo temporanei; test senza rete o provider reali |
| NFR-06 | Manutenibilità | separazione domain/application/adapters; interfacce piccole, nessuna dipendenza UI nel core |
| NFR-07 | Integrità | PRD e piano versionati; migrazioni DB versionate e backup prima di upgrade incompatibili |
| NFR-08 | Esperienza | dashboard accessibile da tastiera, polling/event stream riconnettibile, nessuna dipendenza CDN |

## 6. Architettura

```text
PRD.md → CLI/API → Go Orchestrator (state machine + policy + scheduler)
                      ├─ Planner X (OpenCode CLI adapter)
                      ├─ Developer Y (OpenCode CLI adapter)
                      ├─ Reviewer R (OpenCode CLI adapter)
                      ├─ Gate runner (scripts/check, tests)
                      ├─ SQLite (runs, tasks, approvals, events, leases)
                      └─ Local HTTP server → embedded web dashboard
```

**Regola di autorità:** l'LLM propone e valuta; il processo Go decide le transizioni valide e controlla gli effetti. Un output del modello non può mutare direttamente il DB, approvare sé stesso, elevare permessi o disabilitare gate. Ogni comando di esecuzione deve passare da policy e allowlist; i permessi OpenCode da soli non costituiscono una sandbox OS.

### Moduli previsti

```text
cmd/vibe/                 CLI e bootstrap HTTP (evoluzione dell'entrypoint attuale)
internal/orchestrator/    engine, scheduler, policy, approvals, recovery
internal/opencode/        CLI adapter, JSON event parser, session handling
internal/contracts/       schema, parser unico, validazione strutturale
internal/storage/         SQLite, migrazioni, transazioni e lease
internal/gates/           test runner e verifica exit code
internal/web/             API locale, autenticazione, assets embedded
web/                      sorgenti dashboard, build embedded in binario
docs/it|en/               PRD, ADR, guide operative
.opencode/agents/         architect, developer, reviewer (reviewer esistente)
.vibe/                    runtime locale ignorato da Git
```

**Nota sul repository:** `cmd/vibe/main.go` oggi stampa un health check e non contiene una CLI orchestrator. Il Makefile usa toolchain Go. Il README attuale contiene alcune descrizioni JS/TS errate, da correggere in implementazione. `.opencode/opencode.json` fa riferimento a `.opencode/rules/*.md` non presenti nell'archivio esaminato: occorre chiarire e sistemare i riferimenti prima di considerare completata l'integrazione OpenCode. `docs/en|it/CORE.md` stabilisce un core condiviso con boilerplate fratelli: le modifiche condivise richiedono strategia di versioning e porting, non devono essere introdotte accidentalmente.

## 7. Macchina a stati e invarianti

**Run:** `created → planning → awaiting_plan_approval → ready → running → verifying → completed`; da stati non terminali: `paused`, `awaiting_human`, `blocked`, `failed`, `cancelled`. Resume consentito solo da `paused`/`blocked` con precondizioni soddisfatte. `completed`, `failed`, `cancelled` terminali; retry richiede una nuova run o esplicita operazione versionata.

**Task:** `pending → ready → running → verifying → approved`; rami `rework`, `blocked`, `failed`, `skipped` (solo con motivazione e approval per requisito in scope). Non è permesso passare a `approved` se mancano gate green, verdict X, evidenze e mapping requirement.

**Invarianti:** un task non parte se un predecessore non è `approved`; una lease attiva per task; un singolo writer SQLite; l'esecuzione di subprocess è cancellabile; ogni transizione produce evento persistente nella stessa transazione; nessun task può eliminare un requisito dal PRD; ogni replan crea una versione e preserva la storia.

## 8. Contratti degli agenti

Ogni risposta è JSON valido secondo schema versionato; nessun parsing basato su testo libero. Il testo naturale può accompagnare il JSON come evidenza, ma non governa transizioni.

**Plan:** `{schema_version, requirements:[{id,text,acceptance_criteria}], tasks:[{id,title,description,depends_on,requirement_ids,acceptance_criteria,expected_files,verification}], risks, open_questions}`.

**Developer result:** `{schema_version, task_id, summary, changed_files, tests_claimed, open_issues, session_id}`. Il gate verifica indipendentemente `changed_files` e `tests_claimed`.

**Review:** `{schema_version, task_id, verdict: APPROVE|REWORK|SPLIT|REPLAN|BLOCKED|REJECT, findings:[{severity,file,line,scenario,remediation}], requirement_evidence, rationale}`. `APPROVE` di X è necessario ma non sufficiente.

**Recovery:** errori di schema portano a retry bounded; dopo esaurimento tentativi la run passa a `blocked` e richiede intervento. Non accettare mai JSON parziali come successi.

## 9. Adapter OpenCode CLI

Usare subprocess con argv separati, working directory esplicita e ambiente filtrato. Supportare configurazione `executable`, `agent`, `model`, `timeout`, `max_output_bytes`, `session_policy`. Usare `opencode run` in modalità non interattiva e output eventi JSON **solo dopo test di compatibilità con la versione installata**. Parser streaming che conserva eventi e ricostruisce risultato tipizzato, senza assumere che ogni riga sia un oggetto finale. Registrare versione CLI, PID, session ID se disponibile, exit code, timeout, cancel e hash prompt. Compatibilità versione→capability verificata da test reali, non supposta. L'agente X deve operare read-only; Y può modificare solo il workspace autorizzato; R read-only.

## 10. Persistenza e recovery

SQLite nella directory di stato dell'OS fuori dal worktree (default `<XDG_STATE_HOME>/vibe/<workspace>-<hash>/state.db`; `storage.path` relativo esplicito ancora supportato come legacy), con `PRAGMA foreign_keys=ON`, WAL ove supportato, busy timeout, migrazioni. Tabelle minime: `runs`, `requirements`, `plan_versions`, `tasks`, `dependencies`, `attempts`, `sessions`, `reviews`, `gate_results`, `approvals`, `events`, `leases`, `budgets`. Ogni record include chiave primaria, run ID, timestamps e version/etag ove necessario. `events` append-only e redatti. Snapshot PRD in `.vibe/runs/<id>/prd.md`, diff/report in artifacts con permessi restrittivi.

**Crash protocol:** registrare intent+lease prima del processo; al restart verificare PID/sessione, riconciliare side effects e Git diff, marcare tentativo `unknown` se non dimostrabile; mai rilanciare ciecamente task con effetti esterni. Lease con fencing token impedisce a worker vecchi di completare nuovi tentativi. La run sospesa non è una garanzia di ripresa dello stesso contesto LLM: lo stato canonico è nel DB e negli snapshot.

## 11. Sicurezza e human-in-the-loop

Policy deny-by-default per shell, file fuori root, network, credenziali, Git push, deploy, installazioni, migrazioni distruttive. Preflight Git (repo, branch, working tree, baseline), niente staging ampio, niente auto-commit in v1. Approvals con tipo, descrizione, rischio, diff/comando esatto, scadenza, attore e audit; una conferma non autorizza operazioni diverse. Per operazioni distruttive rispettare `AGENTS.md`: conferma esplicita in un messaggio successivo alla proposta. Dashboard non deve permettere di aggirare tale requisito. Secret redaction in stdout/stderr, report e support bundle. Limiti per task/run: wall time, tentativi, replan, byte output, costo/token se provider li espone; altrimenti mostrare `unknown`, non inventare costi.

## 12. CLI e API

CLI target: `vibe init`, `doctor`, `plan <prd>`, `run <run-id>`, `status [run-id]`, `tasks <run-id>`, `logs <run-id>`, `pause <run-id>`, `resume <run-id>`, `approve <approval-id>`, `reject <approval-id>`, `report <run-id>`, `serve`. `--json` per output machine-readable, exit code distinti (successo, input non valido, blocked, internal error). I comandi sono **specifiche future**, non già presenti.

HTTP target: `GET /api/v1/runs`, `POST /api/v1/runs`, `GET /api/v1/runs/{id}`, `GET /api/v1/runs/{id}/tasks`, `GET /api/v1/runs/{id}/events`, `POST /api/v1/runs/{id}/pause`, `POST /api/v1/runs/{id}/resume`, `POST /api/v1/approvals/{id}/decision`, `GET /api/v1/runs/{id}/report`, `GET /healthz`. Richieste mutanti con token locale e CSRF/origin protection; idempotency key; no exposure pubblica per default. Dashboard con overview, DAG, task detail, console eventi, approvazioni, budget, settings read-only. Eventi via SSE opzionale con reconnect, fallback polling.

## 13. Configurazione proposta

Il file `config/orchestrator.example.yaml` è un **esempio di schema di prodotto**: la CLI attuale non lo interpreta. I nomi modello sono placeholder e devono essere sostituiti con identificativi realmente disponibili. Le credenziali sono gestite da OpenCode/ambiente, mai nel file.

## 14. Strategia test e quality gates

Unit test: parser, DAG cicli, scheduler, policy, state transitions, budget, lease, migrazioni. Integration test: fake CLI che emette JSON, crash/timeout, retry, SQLite, HTTP auth e CSRF, file fuori workspace. Contract test: docs EN/IT, schema agenti, exit code, README, config. E2E locale con fake provider e PRD minimo, senza rete. Test manuale opt-in con OpenCode reale e provider configurato, non incluso nei gate ermetici. `scripts/check` deve diventare il gate obbligatorio reale e includere esplicitamente contratti documentali; i check opzionali devono essere riportati come skipped, non green fittizio.

## 15. Roadmap implementativa e dipendenze

| Epic | Task | Dipendenze | Done quando |
|---|---|---|---|
| E0 | Baseline repo: fix README, rules OpenCode mancanti, test contratti, policy core | — | `make check` green e baseline documentata |
| E1 | Contratti JSON e schema config, validator | E0 | input malformati rifiutati con test |
| E2 | SQLite, migrazioni, event store, transazioni | E1 | persistenza e atomicità testate |
| E3 | State machine, DAG, scheduler e lease | E2 | invarianti e fault injection verdi |
| E4 | Adapter OpenCode CLI e fake CLI | E1,E3 | timeout/cancel/session/events testati |
| E5 | Planner X, mapping requisiti, approvazione piano | E4 | piano versionato e copertura completa |
| E6 | Developer Y, gate runner e diff validation | E5 | task completato solo con gate green |
| E7 | Reviewer R, X supervisor, rework/replan | E6 | verdetti e retry bounded testati |
| E8 | Approval policy, budget, pause/resume e recovery | E7 | no unsafe auto-resume, approvals auditati |
| E9 | CLI completa e report finale | E8 | help, exit code e JSON contract testati |
| E10 | Dashboard web embedded + HTTP auth | E8,E9 | flussi read/write protetti e accessibili |
| E11 | Hardening, docs EN/IT, packaging, E2E | E10 | acceptance matrix completa e `make check` green |

**Milestone:** M1 planning verificabile (E0–E5); M2 loop autonomo controllato (E6–E8); M3 prodotto CLI+Web (E9–E11). Nessuna dichiarazione di completamento prima di E11 e accettazione integrale.

## 16. Criteri di accettazione release

1. Su repo pulito, `vibe init` configura senza sovrascrivere file non autorizzati.
2. PRD di prova produce piano DAG valido e copertura requisiti al 100%.
3. Fake Y con test falliti non può ottenere task `approved`.
4. Fake X con `APPROVE` ma gate rosso non può completare il task.
5. Reviewer con finding critico impedisce l'approvazione secondo policy.
6. Crash durante coding non produce doppio side effect dopo resume.
7. Scope change, delete e deploy richiedono approvazione esplicita.
8. Dashboard localhost mostra stato e approvazioni; API mutanti rifiutano accessi non autorizzati.
9. Run conclusa produce report con evidence e requisiti mancanti espliciti.
10. Test unitari, integrazione, contratti, race e security gate superati.

## 17. Rischi e mitigazioni

- **Hallucination/false success:** JSON tipizzato + gate indipendente + evidenze di requisito.
- **Loop infinito:** limiti espliciti di retry e replan, con budget della run.
- **Prompt injection da PRD/repo:** trattare contenuto come dati non fidati; policy non delegabile al modello.
- **OpenCode API/CLI drift:** adapter versionato e test di compatibilità; fallback blocked.
- **Crash e side effects:** journal, lease, reconciliation, no blind retry.
- **Costi non prevedibili:** budget soft/hard; stima solo se usage affidabile.
- **Dashboard locale esposta:** localhost default, auth, CSRF, no CDN.
- **Divergenza core tra boilerplate fratelli:** ADR e version bump condivisi, implementazione isolata nel profilo Go dove possibile.

## 18. Questioni aperte non bloccanti

- Scelta driver SQLite (CGO vs pure Go) in base a cross-compilation e performance.
- Stack UI (preferenza HTML/TS leggero con assets embedded, niente server Node a runtime).
- Versioni OpenCode supportate e schema eventi: definire tramite test su binario reale.
- Policy Git per workspace già sporco: default block o worktree dedicato.
- Modalità distribuzione: release binaria per OS/arch, checksum e SBOM.

**Definizione di pronto:** questo PRD è pronto per essere suddiviso in issue e implementato; non certifica che le funzionalità descritte siano già disponibili.
