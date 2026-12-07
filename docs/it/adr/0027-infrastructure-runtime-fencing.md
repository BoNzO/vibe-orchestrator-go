# ADR 0027 — Fencing runtime a livello infrastrutturale

**Stato:** ACCETTATA (architettura, 2026-12-01). Implementazione e validazione operativa pendenti. La riconciliazione storica non è autorizzata.
**Decisioni correlate:** D3, D8, D15–16, D36–37, D40, D45, D47, D50. L'ADR 0026 resta
integralmente applicabile.

## Contesto

Una mutazione Podman remota ambigua può completarsi dopo la terminazione del client o
del controller. Un receipt durevole identifica l'incertezza ma non prova che
l'operazione sia terminata. Inventario, tempo trascorso, polling ripetuto, quiet
window, operation ID o un'epoch non applicata dal backend non sono fencing.

L'account corrente ha tre journal unresolved e non può ammettere nuove esecuzioni
live. Con le primitive attuali di client remoto e Podman CLI non è disponibile una
prova completa di fencing.

## Decisione (proposta)

1. Spostare il controller Go trusted nella VM Linux con Podman rootless locale. Il
   provider relay mantiene solo responsabilità provider e non deve montare il socket
   Podman né ottenere autorità runtime generale.
2. Fence di un dominio ambiguo tramite terminazione confermata della vecchia VM, non
   tramite receipt, polling o epoch lato client:
   - stop della VM dal trusted host;
   - stato macchina `stopped` confermato;
   - processo hypervisor/backend assente;
   - vecchio socket Podman e connessioni precedenti inutilizzabili;
   - workload associati non più attivi dopo recovery controllata;
   - nessun restart automatico di VM, container o controller e nessun riuso della
     vecchia autorità;
   - conservazione di journal, candidati, stage, output, evidenze e costi.
3. Epoch di fencing e revoca dei grant sono metadati durevoli di autorità, mai
   sostituti della terminazione del backend. I journal storici non vengono importati
   in un nuovo ledger né dichiarati riconciliati automaticamente.
4. La riapertura delle ammissioni richiede l'evidenza di fencing e una decisione
   esplicita dell'owner. Fino ad allora il contenimento ADR 0026 persiste.

## Conseguenze

- Disponibilità ridotta durante il fencing; servono restart e ispezione della VM.
- Nessun nuovo servizio permanente, secondo scheduler, secondo ledger o seconda fonte
  di verità.
- Il provider relay mantiene il trust boundary attuale.
- La prova dipende dalle semantiche libkrun di terminazione e dal comportamento di
  workload/restart, da dimostrare prima dell'accettazione.
- I receipt restano utili per attribuzione e riconciliazione, non come prova di
  terminazione.
- Il billing provider resta separato: i cap locali sono preventivi solo nel loro
  perimetro; `billing_source` osservato in risposta è post-hoc e non è una garanzia di
  spesa.

## Stato feasibility

I test autorizzati F1–F4 sono stati eseguiti in una finestra di manutenzione su una
macchina libkrun isolata (solo mount dedicato `/fence`; nessun accesso a home, journal,
registry, workspace o provider). Risultati: F1 PASS (stato stopped, hypervisor assente,
connessione morta, nessun workload dopo restart); F2 PASS per il contenimento di una
mutazione accettata con acknowledgment del client perso (ordine post-morte client
INCONCLUSIVE); F3 PASS per la prevenzione dell'auto-restart dei container e la normalizzazione restart=no (auto-restart VM non osservato esplicitamente);
F4 PASS su artefatti sintetici (hash identici, integrità SQLite, Git fsck). I journal
storici restano intatti e unresolved; epoch/revoca grant e riconciliazione storica non
sono implementati. La VM operativa è stata ripristinata; un tentativo di start ha
richiesto un retry (registrato nel report). Vedi `M2-FENCING-FEASIBILITY-REPORT.md`.
Accettata come architettura; non è accettazione M2, non è validazione live e non autorizza la riapertura dei tre journal unresolved.

## Stato implementazione

Parziale ermetico: authority host canonica derivata dall'account OS, integrazione
read-only con il registry di continuità esistente, binding guest token/epoch/journal/
VM/machine, intento di fencing prima della mutazione, macchina a stati termination/
recovery/reconciliation, separazione macchina-vs-incarnazione, `Reopen` seguito da
`Activate` esplicito che richiede continuità pulita, e revoca grant sul gateway reale
alla richiesta di fence. Il trasporto cross-VM e l'osservatore backend di
produzione in sola lettura sono ora implementati per il percorso sperimentale
Phase B. Un test live con journal sintetico ha osservato terminazione della VM,
revoca del grant gateway e rifiuto della vecchia epoch guest attraverso una nuova
incarnazione. Questo non prova la prevenzione dell'avvio automatico host, non
riconcilia i container conservati o i journal storici e non dimostra l'enforcement
dell'epoch in tutti gli ingressi di prodotto. L'accettazione F.2 completa resta
pendente; vedi la sezione 20 di `M2-FINAL-REPORT.md`. Il precedente
`M2-FENCING-IMPLEMENTATION-REPORT.md` resta una fotografia datata.

## Supersessione

Nessun ADR accettato viene modificato. L'ADR 0026 resta in vigore; questo ADR propone
solo come una futura procedura trusted di fencing potrebbe soddisfarlo.
