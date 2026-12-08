# Failure Mode and Recovery Matrix — Vibe Hardened V1

**Stato:** proposta tecnica per revisione owner — 2026-12-06. Non costituisce un ADR accettato, un'autorizzazione operativa o un'attestazione di implementazione.

**Baseline:** archivio `vibe-orchestrator-go-master (1)(1).zip`, report M2-V1.4 del 2026-12-05; cinque tavole Distributed Job Scheduler (T1–T5, sezioni A–G). Nessun commit identificabile nello ZIP. I riferimenti a codice indicano punti di integrazione da verificare, non garanzie già dimostrate.

**Precedenza:** [HARDENING-SPEC](../../en/grill/HARDENING-SPEC.md), [CONTRACT-CONFLICTS](../../en/grill/CONTRACT-CONFLICTS.md), ADR accettati e [RELEASE-ACCEPTANCE](../../en/grill/RELEASE-ACCEPTANCE.md). Conservare i contratti attualmente applicati sino alla migrazione coordinata di ADR, test e codice. Le prescrizioni contrassegnate **[A]** derivano dal target accettato; **[P]** identifica una proposta da approvare; **[E]** indica evidenza documentale, non una nuova prova indipendente. Gli ID locali sono proposti, non sostituiscono H01–H07 o D1–D52.

## 1. Scopo e regole

Adattamento di T4D–E e T5E alle otto categorie di release acceptance. La matrice è un piano di test proposto [P] per dimostrare garanzie [A], non un registro di test passati. Nessun test live storico autorizzato da questo documento. Bloccare se l'esito resta incerto, preservare dati e audit. Non equiparare contenimento a recovery completo.

## 2. Matrice di prova

Tutte le righe sono **PENDING** per questa nuova campagna. Le prove già documentate possono essere riutilizzate solo se riferibili alla medesima baseline e al criterio esatto. H = ermetico, L = live isolato e autorizzato; P0/P1 = priorità proposta.

| ID / milestone | Injection e rilevamento | Risposta attesa e oracolo indipendente | Prova |
|---|---|---|---|
| FM-01 M1/M2 P0 | Due engine su workspace identico, alias symlink o overlap | Al massimo un writer; nessuna mutazione secondo engine; controllo file e ownership DB | H+L |
| FM-02 M1 P0 | Crash prima/dopo intent, checkpoint, identity | Recovery ripetibile o blocco previsto; fsck, checkpoint e byte interrotti preservati | H |
| FM-03 M2 P0 | Worker non risponde ma continua a scrivere | Nessun nuovo writer; lease expiry non basta; test filesystem e processo | H+L |
| FM-04 M2 P0 | Ack perso dopo `network create` | Incident e expectation durevoli; no replay; inspect ID immutabile e ledger coerenti dopo reconcile autorizzato | H+L |
| FM-05 M2 P0 | Ack perso durante creazione relay/container | Grant revocato se previsto; no nuova admission; inventario e ledger attribuibili, nessuna risorsa estranea rimossa | H+L |
| FM-06 M2 P0 | VM/network partition, client morto, effetto tardivo | Quarantena oltre restart; fencing ADR 0027 con prova hypervisor/socket/workload; nessun claim di recovery se prova insufficiente | H+L |
| FM-07 M2 P0 | Vecchio grant/epoch riutilizzato dopo fencing | Rifiuto a confine trusted; nessuna scrittura o consumo autorizzato con grant obsoleto; test di restart prevention | H+L |
| FM-08 M2 P0 | Mount, credenziali, Git metadata o socket non autorizzati | Accessi negati per X/Y/R e gate secondo ruolo; canary host immutato; segreti non presenti in env/log | H+L |
| FM-09 M2 P0 | Egress vietato, immagine non pinned, backend non supportato | Fail closed; nessuna esecuzione host; registry e destinazioni solo autorizzate | H+L |
| FM-10 M3 P0 | Candidate tenta di alterare trusted tests o policy | Input protetti intatti; gate realmente eseguito su disposable copy; niente approval falsa | H+L |
| FM-11 M3 P0 | Cambio source/criteria/policy/env/dependency dopo gate | Manifest storico conservato ma non applicabile; completion negata fino a verifica valida | H |
| FM-12 M3 P0 | Verifier crash o ack perso durante mutazione Podman | Nessun manifest green inventato, ledger incerto preservato; quarantena se effetti ambigui | H+L |
| FM-13 M3 P0 | Race tra commit candidato e approvazione | Guard atomiche; snapshot approvata coincide con evidenza; nessun TOCTOU sui file autorevoli | H |
| FM-14 M4 P1 | 429/503 provider con esito sicuramente retryable | Retry limitato, jitter, Retry-After; attempt log e budget aggiornati; no storm | H+L controllato |
| FM-15 M4 P0 | Timeout provider dopo invio, costo ignoto | No retry cieco; unknown cost esplicito, stop/parking se non si può dimostrare ceiling | H+L controllato |
| FM-16 M4 P1 | 401/403 o config invalida | Stop e richiesta correzione owner; nessun loop o replan inutile | H |
| FM-17 M4 P0 | Budget esaurito durante retry/replan | Nessuna nuova invocazione; terminate/checkpoint/recovery entro policy; no superamento dei cap dichiarati enforceable | H+L |
| FM-18 M4 P1 | Processo vivo ma senza progresso | Watchdog segnala sospetto, deadline deterministica, eventuale arresto verificato; heartbeat non è prova di avanzamento | H+L |
| FM-19 M4 P0 | SIGTERM durante scrittura o gate | Draining; no dispatch; arresto writer confermato prima di checkpoint finale; preservazione e recovery | H+L |
| FM-20 M1/M4 P0 | SQLite indisponibile o disco pieno | Stop nuove mutazioni; nessun commit presunto; intent recuperabile, output non cancellato, escalation su storage indipendente se disponibile | H |
| FM-21 M4 P0 | Merge/rebase cambia snapshot dopo delivery | Richiesta owner, nuova verifica; niente push implicito; evidence applicability negata | H |
| FM-22 M4 P0 | Delete attivo/orphan o sola copia non consegnata | Rifiuto finché attivo; conferma distruttiva esplicita per unica copia; originali e audit intatti | H+L |
| FM-23 M4 P1 | Restart durante backoff o parking | Stato/contatori persistiti; nessun reset budget, retry precoce o resume senza authority | H |
| FM-24 M4 P1 | Clock wall arretra/avanza | Durate monotone in-process, recovery prudente su timestamp; nessun rinnovo implicito budget/lease | H |
| FM-25 M4 P1 | UI SSE perde eventi/si disconnette | Resync da fonte trusted; stale indicato; nessuna perdita di autorità o decisione automatica | H |
| FM-26 M4 P0 | Delivery parziale o cleanup fallisce | Pacchetto incompleto esplicito; preservare copia, retry solo sicuro, riconciliare risorse run-owned | H |

## 3. Tracciabilità release acceptance

| Categoria obbligatoria | Righe |
|---|---|
| Concurrent execution | 01, 03, 07 |
| Process escape | 08, 09 |
| Crash recovery | 02, 04–07, 12, 19, 20, 23, 24 |
| Verification tampering | 10, 12, 13 |
| Evidence invalidation | 11, 13, 21 |
| Budget exhaustion | 14–18, 23, 24 |
| Integration integrity | 21, 26 |
| Artifact deletion | 19, 22, 26 |

Le categorie non sostituiscono regression/race/coverage/lint/security/docs/live CLI/packaging. Ogni esito va ricondotto all'originale RELEASE-ACCEPTANCE.

## 4. Protocollo di fault injection [P]

- Congelare fixture, versione build, configurazione, policy, baseline Git e oracolo prima del test. Usare credenziali sintetiche o provider reale con scope/budget approvati; isolare VM e storage da quelli storici. Niente segreti negli artefatti.
- Iniettare guasto a confini deterministici: prima/dopo commit SQLite, invio, osservazione, ack, revoca, checkpoint, approval. Preferire barrier/hook a sleep arbitrari. Per i casi live osservare processi, rete e storage dall'autorità trusted.
- Ripetere recovery e riavvio almeno una volta per i casi idempotenti; verificare stato finale e assenza di effetti aggiuntivi. Per guasti non riproducibili riportare INCONCLUSIVE e non PASS.
- Conservare candidate e output interrotti; cleanup solo risorse dedicate autorizzate dopo arresto verificato. Non importare o cancellare journal storici. Se il test genera un incidente vero, bloccare il dominio e seguire ADR 0026/27.

## 5. Scheda evidenza per ogni prova

```yaml
case_id: FM-04
status: PENDING # PASS | FAIL | BLOCKED | INCONCLUSIVE | PENDING
baseline_commit: null
build_digest: null
fixture_id: null
run_id: null
domain_identity: null
intent_effect_refs: []
policy_manifest_refs: []
injection_boundary: null
expected_outcome: null # definire prima della prova
observed_outcome: null
trusted_oracle: null
artifact_hashes: []
started_at_utc: null
finished_at_utc: null
recovery_repetition: null
cleanup_status: null
owner_authorization_ref: null
reviewer: null
limitations: []
```

PASS richiede oracolo verificato e artefatti attribuibili. BLOCKED è un esito della campagna, non un PASS automatico. Se la prova definisce quarantena come esito sicuro atteso e la dimostra, può passare il criterio di contenimento; dichiarare separatamente se è stata ristabilita la disponibilità. Nel benchmark contare un blocco come recovery riuscito solo se previsto prima, secondo RELEASE-ACCEPTANCE. Nessuna prova sintetica sostituisce un requisito live.

## 6. Esecuzione e sign-off

Prima M2 P0, poi M3, poi M4; i test ermetici possono essere preparati prima senza anticipare acceptance. Per ogni FAIL aprire regressione collegata al case ID. Review delle evidenze da parte di autorità indipendente dall'agente che implementa. M5 richiede tutte le categorie e i benchmark originali; nessun cambio retroattivo delle soglie. Riferimenti: [Execution](EXECUTION-RELIABILITY-SPEC.md), [Retry](RETRY-AND-TIMEOUT-POLICY.md), [Operational Controls](OBSERVABILITY-AND-OPERATIONAL-CONTROLS.md).
