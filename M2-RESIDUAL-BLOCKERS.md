# M2 — Residual Blockers Feasibility Review

**Data:** 2026-12-02  
**Tipo:** analisi read-only, nessuna modifica al prodotto, nessuna esecuzione live, nessuna chiamata provider, nessun commit.  
**Baseline effettiva:** `2efb6b56f3caed327b8cdf03d535d1a9cdd788ba` (`fix(m2): serialize continuity registry and preserve journal identity`).  
**Verdetto sintetico:** **nessun blocker è un’impossibilità tecnica dimostrata**. Il remote fencing è realizzabile con una correzione minimale compatibile con ADR 0026/0027, ma **non è ancora implementato né validato live**. La full hostile matrix è realizzabile entro backend e OpenCode autorizzati, ma **non è attualmente dimostrata**. La release M2 resta **NO-GO** finché entrambi i blocker non hanno evidenza positiva; non è necessario riaprire D50 se l’owner accetta il perimetro minimale sotto.

---

## 1. Baseline e riconciliazione documentale

| Elemento | Stato verificato |
|---|---|
| HEAD | `2efb6b56f3caed327b8cdf03d535d1a9cdd788ba` |
| Commit locale | `fix(m2): serialize continuity registry and preserve journal identity` |
| Baseline M2 precedente | `94712bebf40aae65597ae45050512d1a58265187`, antenato di HEAD; storia non riscritta |
| File effettivamente committati in 2efb6b56 | `M2-FINAL-REPORT.md`, `docs/en/M2-SECURITY-ISOLATION.md`, `docs/it/M2-SECURITY-ISOLATION.md`, `internal/cli/offline_continuity.go`, `internal/cli/offline_continuity_internal_test.go`, `internal/storage/readonly_internal_test.go`, `internal/storage/storage.go` |
| `internal/gateway/gateway_transitions_test.go` | già tracciato in `c156057`; non compare nel commit 2efb6b56 perché non aveva diff |
| Coverage corrente | **79.0%**, floor 79%, gate GREEN, zero funzioni produttive non eseguite |
| Validazione storica M2 | **14/14 live sintetici** eseguiti prima della correzione WAL; evidenza storica, non rieseguita in questa missione |
| Validazione correzione WAL | test mirati `internal/cli`/`internal/storage` + `make check` GREEN al 79.0%; **nessuna validazione live** della correzione WAL |

**Nota di coerenza:** il vecchio report M2 riporta 80.0% e 14/14 live. Il valore attuale del gate è 79.0%; la differenza è storica/di consolidamento e non autorizza a presentare la correzione WAL come live-tested. Le due evidenze vanno tenute separate.

Stato operativo invariato: tre journal storici `unresolved`, quattro journal reali non modificati, registro operativo non modificato, account reale ancora bloccato, nessuna riapertura admission, nessun remote fencing dimostrato, nessuna full hostile matrix dimostrata, release non accettata, M3 non avviata.

---

## 2. Remote runtime fencing (ADR 0026)

### 2.1 Architettura attuale e limite dimostrato

- Controller e authority sono ancora **host-local su macOS**; Podman Machine è un backend Linux ARM64 rootless remoto su libkrun.
- Un’operazione Podman può sopravvivere alla perdita del client/ack. Un inventario vuoto, un exit code, un socket chiuso o un’epoch non applicata dal backend **non** provano la quiescenza.
- ADR 0026 richiede: intento durevole prima della mutazione, quarantena persistente, blocco admission, nessun replay, procedura trusted che stabilisca la quiescenza, riconciliazione degli effetti, evidenza durevole. In assenza di prova, la quarantena resta indefinita.
- ADR 0027 è **ACCEPTED come architettura**: controller nella VM Linux, Podman rootless locale, relay provider invariato, fencing tramite terminazione confermata della VM; implementazione e validazione operativa pendenti.
- Evidenza F1–F4 già acquisita: F1 PASS (stop confermato, hypervisor assente, connessione morta, container non running dopo restart); F2 PASS per contenimento ma **ordering post-client-death INCONCLUSIVE**; F3 PASS per restart=no e restart service disabilitati, **VM auto-restart non osservato**; F4 PASS solo su artefatti sintetici.
- Implementazione hermeneuta esistente: authority host-local, epoch/token/journal/VM binding, fencing intent, `RecordTermination`, recovery/reconciliation/reopen owner-gated. **Non implementati/dimostrati:** controller realizzato nella VM, probe backend live wiring, grant revocation end-to-end, epoch enforcement dal backend reale, procedura storica, auto-start prevention, WAL preservation live.

### 2.2 Alternative valutate

| Alternativa | Garanzie ottenibili | Garanzie non ottenibili | Prerequisiti | Test necessari | Complessità | Compatibilità |
|---|---|---|---|---|---|---|
| **A. Host controller + stop VM + kill/verify controller host** | Nessun writer remoto dopo stop confermato; controllo del processo controller host; conservazione evidence | Non prova l’assenza di azioni ritardate del controller host se esistono supervisor/retry; non prova l’ordine di un’operazione accettata; non separa contabilmente il provider | Kill/verify di ogni processo controller/supervisor host, stop VM confermato, socket/backend assenti, revoca grant, nessun auto-start | F1 stop, F2 con operation log, kill controller host, restart host, revoca grant, WAL preservation | Media | ADR 0026 sì; **debole rispetto ad ADR 0027** (controller fuori VM) |
| **B. Controller nella VM + stop confermato + retirement del vecchio runtime e nuova VM** | **Raccomandata.** Il vecchio controller, Podman backend e socket muoiono con la VM; nessun writer sopravvive; nessun host process del vecchio controller; nuova VM con nuova identità/epoch; nessun restart del vecchio disco; evidence preservata | Non prova l’esito contabile di una richiesta provider precedente; non prova l’ordine esatto di un’operazione senza operation log; non riconcilia automaticamente i journal storici | Controller Linux ARM64 nella VM; authority host-local + sessione guest; probe reale stato/processo/socket/instance; revoca grant; auto-start/restart disabilitati; owner gate; procedura di retirement vecchia VM | F1/F2 con API proxy/operation log di test; F3 auto-start con finestra esplicita; nuova VM identity; grant revocation; WAL preservation; historical copy-only dry run | Media-alta, ma **nessun nuovo servizio distribuito** | ADR 0026 e ADR 0027; D37/D45/D47/D50; D1–D52 invariati |
| **C. Restart della stessa VM + verifiche restart=no** | Recupero più rapido; F1/F3 già parzialmente osservati | Restart policy/unità possono riattivare writer; auto-start host e restart surfaces non sono completamente dimostrati; il disco vecchio conserva stato/container | Blocco esplicito auto-start host, audit unità/restart policy, tombstone di generation, nuova authority prima di admission | Stop/start ripetuti, auto-start observation, container restart inventory, old controller rejection, WAL test | Media | ADR 0026 sì; ADR 0027 solo se la terminazione è confermata; rischio residuo maggiore di B |
| **D. Nessun fencing; quarantena indefinita** | Rispetta ADR 0026 fail-closed; non introduce rischio | Non sblocca M2; non soddisfa la release quando recovery è obbligatoria; non riconcilia gli effetti storici | Nessuna nuova implementazione | Solo regressioni di contenimento | Bassa | Compatibile ma **non completa M2** |

### 2.3 Raccomandazione unica

**Raccomando B: controller nella VM Linux, stop confermato del vecchio runtime, retirement del vecchio disco/identità e nuova VM solo dopo evidenza completa.** Non raccomando C come prova suficiente: un riavvio della stessa VM non è fencing e le superfici di restart/auto-start restano un rischio non chiuso. Non raccomando A come target: è tecnicamente possibile ma lascia il controller fuori dalla VM e aumenta la superficie host, in contrasto con l’architettura ADR 0027 accettata.

La prova B deve essere formulata come **quiescenza del backend**, non come “operazione completata”: ADR 0026 non richiede un receipt per ogni RPC, richiede che nessun writer aggiuntivo possa essere prodotto e che gli effetti siano riconciliati. Per rafforzare F2 serve un **operation log o proxy API solo nel fixture sperimentale** (non un servizio permanente), così l’ordine “ack perduto / mutazione accettata” diventa osservabile. Senza questo, il limite F2 resta documentato e non va dichiarato risolto.

### 2.4 Limiti espliciti della raccomandazione

- La terminazione del runtime **non dimostra** l’esito contabile di una richiesta provider precedente; le richieste incerte restano incerte e la contabilità provider resta separata.
- Il fencing della VM **non riconcilia automaticamente** i tre journal storici. La procedura storica richiede autorizzazione separata, copia/read-only e decisione owner.
- Un nuovo account o una nuova VM non sono un bypass: l’authority e il registro continuità devono restare host-local e la vecchia identità non va riusata.
- Restano fuori threat model: amministratore ostile, rollback simultaneo di tutte le risorse trusted, garanzia semantica del prodotto.
- La raccomandazione non modifica D1–D52, ADR 0020–0026, ADR 0027, S3/S5, floor o criteri di release.

---

## 3. Full hostile worker/product ingress matrix

### 3.1 Cosa è già dimostrato

Evidenza M2 esistente, limitata a OpenCode **1.18.34** e al backend rootless autorizzato:

- 14/14 live sintetici: mock product (2 run), 4 rifiuti statici config/plugin (root/nested), 7 finestre SIGKILL, real-profile-shape con upstream sintetico, plugin dinamico non caricato.
- Worker: mount isolato, assenza di `.git`, source, control, proofs, DB, socket Podman/Docker; workspace presente; relay trusted presente; canary host raggiungibile solo dal relay; container foreign non raggiunge il gateway; egress arbitrario (canary, metadata, 1.1.1.1, opencode.ai) escluso.
- Config/plugin preesistenti e dinamici: root/nested/symlink rifiutati o non caricati; candidato esclude i file dinamici; export dal checkpoint.
- Gateway: sessione derivata dall’intent, allowlist campi/costi, quota/usage, revoca/quarantena; provider key assente dal worker nel run reale.
- Crash: 3 finestre deterministiche recuperate, 4 ambigue in quarantena.
- Continuità: reset dominio, nuovo journal, sostituzione journal, lock concorrente, SIGKILL al rename, read-only contain, WAL pendente conservativo (correzione 2efb6b56, validazione non live).

### 3.2 Requisiti obbligatori ancora non dimostrati

Sono **solo** i requisiti M2/H03/D46 applicabili al backend e alla versione OpenCode autorizzati; non includo backend, versioni future, M3 verification completa, M4 budget/deletion o benchmark M5.

| Requisito obbligatorio | Evidenza esistente | Mancanza effettiva | Perché è bloccante |
|---|---|---|---|
| Worker **e gate** non possono leggere/scrivere host home, segreti, credenziali, altri repo, DB orchestratore, Git metadata, protected inputs | Worker: test di esistenza path sensibili e network probe; stage policy unit | Nessun test live che tenti lettura/scrittura/exec su ogni superficie per **gate** e per worker con alias/symlink/mount tricks; gate live non eseguito | H03 “No host home, secrets, privileged sockets, other repos, orchestrator DB, Git metadata or protected verification writes”; D46 process escape |
| Separazione permessi X/R read-only, Y write, gate execution | Config/policy e worker mount | Nessuna prova live che X/R non scrivano e che Y/gate non abbiano permessi del writer; nessun fail-closed live per runner non isolato | H03 “separate permissions for X/R, Y, and gate executions”; ROADMAP M2 exit “agents and gates” |
| Rete solo gateway/registry approvati; nessun DNS/egress/proxy arbitrario | Worker egress e foreign-container test; relay canary | Nessuna prova di registry approvato vs negato, DNS/proxy alternativo, endpoint gateway/metadata aggiuntivi, abuso relay oltre route fisse | H03 “Approved package registries only, other network destinations explicitly authorized”; M2 lifecycle |
| Nessuna credenziale provider in worker, relay, gate, argv/env/file/tmp | Run reale: key assente dal worker; gateway separation | Nessuna ricerca live ostile di credenziali (env, file, `/proc`, config, relay filesystem), nessuna prova di exfiltrazione negata | H03 “No untrusted subprocess inherits actual provider credentials”; D19 |
| Mount/alias/symlink escape e accesso a Git/DB/protected | Stage symlink/persistenza e static config | Matrice incompleta su bind alias, hardlink, parent traversal, workspace parent, special files/devices, protected path variants | H03 mount/network/lifecycle enforcement; D46 process escape |
| Isolamento storage temporaneo e limiti runtime (CPU/RAM/PID/tempo/output/disk), cancellazione | Launcher policy e crash tests | Nessun test live di exhaustion/OOM/PID/disk/output, cancellazione e residui per worker/gate | H03 isolated temporary storage; H05 bounded shutdown |
| Lifecycle: nessun writer orfano su restart backend/VM prima di nuovo writer | Crash deterministico/ambiguo; F1/F3 parziali | Nessuna prova live di restart VM/backend, restart policy residue, auto-start, orphan cleanup prima di nuova admission | H03/M2 exit; ADR 0026; D37/D45 |
| Product ingress completo per 1.18.34: config root/global/env/argv/plugin/extension/symlink/dynamic | Config/plugin root/nested/symlink/dynamic già coperti | Matrice non enumerata per tutte le sorgenti attestate e per combinazioni/ordine di caricamento; nessun test di fallback o superficie non attesa | M2 “Full hostile worker/product ingress matrix”; il report M2 stesso dichiara “not exhaustive” |
| Pinned image/registry immutabile e fail-closed su sostituzione | Immagine locale pinned, `--pull=never`, inspect | Nessun test live di tag/image substitution, registry mancante, cache alterata o rollback immagine | H03 pinned environment; M2 backend isolation |

### 3.3 Limiti già accettati, da non presentare come test mancanti

- Resistenza a un agente **arbitrariamente ostile** non è una garanzia dichiarata: HARDENING-SPEC assume agenti inaffidabili, non un adversario con controllo totale del runtime o dell’admin.
- OpenCode versioni/backend futuri e superfici non attestate non sono in perimetro; richiedono rivalidazione quando cambiano.
- Semantic correctness, benchmark, accettazione funzionale e 15+15 run sono M5, non M2.
- M3 verification, evidence invalidation, protected gate e M4 budget/delivery/deletion non sono carenze M2 da colmare ora.
- Provider billing/Extra Usage post-hoc non è dimostrabile via API pubblica; resta limite esplicito.
- Il container/gate ostile completo (full hostile) non è sostituibile da “14/14 pass”; i 14 test sono copertura positiva, non matrice.
- La quarantena indefinita dei tre journal è un comportamento accettato finché manca fencing, non un test mancante da “aggiustare” con reset.

### 3.4 Valutazione

La hostile matrix è **completamente realizzabile** senza nuovi backend, senza M3 e senza cambiare OpenCode: richiede l’estensione della suite live sul modello autorizzato 1.18.34, con test negativi espliciti per filesystem/credentials/network/permissions/lifecycle/limits e l’esecuzione del gate isolato. La mancanza è di **evidenza**, non di architettura. Non va dichiarata “accettata per limite” perché H03 e ROADMAP M2 la richiedono come exit evidence; va però distinta dalla release acceptance M5.

---

## 4. Decisione consigliata

### Opzione 1 — completare M2 con correzione minimale (raccomandata)

1. Implementare B (controller-in-VM + stop confermato + retirement vecchia runtime/nuova VM) e wiring reale di authority/probe/epoch/grant revocation.
2. Eseguire F1–F3 con operation log/proxy solo fixture, WAL preservation live, auto-start observation, nuova VM identity e historical copy-only dry run.
3. Completare la matrice hostile 1.18.34 per filesystem/credentials/network/permissions/gate/lifecycle/limits.
4. Mantenere i tre journal storici unresolved; nessuna riapertura admission; release NO-GO fino a owner decision.

**Esito:** M2 può chiudersi senza riaprire D50, con una correzione media ma confinata e senza nuovi servizi distribuiti.

### Opzione 2 — riaprire formalmente D50

Solo se l’owner non accetta il perimetro B (controller-in-VM, retirement vecchia VM, operation log di fixture, gate live) o se l’implementazione non riesce a dimostrare la quiescenza. In quel caso va riaperta D50 e la decisione di release; **non** si può sostituire con un riavvio VM, un nuovo account, un reset o una riduzione delle garanzie.

---

## 5. Conclusione

- **Remote fencing:** non impossibile; B è l’unica alternativa minimale raccomandata. Le prove attuali (F1–F4) supportano la direzione ma non chiudono F2 ordering, auto-restart, grant revocation, epoch enforcement live, historical reconciliation o WAL live.
- **Hostile matrix:** non dimostrata; mancano test obbligatori, non nuovi componenti. Resta un blocker M2 reale e distinto dai limiti accettati.
- **M2:** consolidato e GREEN, ma **NO-GO** per release. Nessuna modifica a codice, journal, authority, VM, firewall, servizi o configurazioni è stata effettuata da questa review.

## Closure (2026-12-08)

H.1 and F.2 are PASS with live evidence (final report §21, §22). Remaining items are the M3 debts declared in ADR 0038 (real-provider) and ADR 0039 (H.2–H.5 live matrices). **M2 GO under the declared re-scope.**
