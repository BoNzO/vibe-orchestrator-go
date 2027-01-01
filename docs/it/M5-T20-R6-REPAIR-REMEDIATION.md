# Remediation prompt repair e diagnostica M5 T20 R6

Data: 2026-12-27. Ambito: remediation strutturale offline di R5; nessuna
chiamata provider, nessuna campagna live. R5 preservato come
`T20_R5_FAILED_RUN_REPAIR_PROMPT_BUDGET`.

## Causa confermata e ipotesi smentite

Confermata: `buildDeveloperAssembler` aggiungeva la descrizione completa del
task repair (1719 byte in R5, incluso il finding del check fallito) una volta
come `task_description` e di nuovo come `repair_context`; il duplicato portava
il prompt P1 da 9579 a 11299 byte contro budget 10000. La fixture R5 ricostruita
da DB/config/ricette riproduce esattamente `actual_bytes=11299`,
`overflow_bytes=1299`, con sezioni `task_description=1733` e
`repair_context=1720` (quest'ultima esattamente descrizione + newline).

Smentite: non è un difetto specifico P1 né solo dimensione richiesta; rimuovere
il duplicato recupera esattamente 1720 byte (totale 9579, margine 421)
preservando requirement IDs, expected files, acceptance criteria, finding,
vincoli di sicurezza, ruolo, ricette, confini trusted/untrusted e feedback.

## Prompt prima/dopo (fixture reale R5)

| Sezione | Byte prima | Byte dopo | Nota |
|---|---:|---:|---|
| role_instructions | 103 | 103 | invariata |
| task_description | 1733 | 1733 | descrizione/finding repair una sola volta; provenienza `engine.repair-task` |
| security_constraints | 380 | 380 | invariata |
| acceptance_criteria | 123 | 123 | invariata |
| metadata | 187 | 187 | requirement IDs + expected files preservati |
| verification | 32 | 32 | invariata |
| prd_requirements | 0 | 0 | 805 byte originali deduplicati vs messaggio trusted |
| repair_context | 1720 | **0** | duplicato rimosso |
| global_instructions | 1672 | 1672 | invariata |
| offline role instructions | 509 | 509 | invariata |
| project_instructions | 2683 | 2683 | invariata |
| metadata_and_framing | 103 | 103 | invariata |
| recipe_go-general | 1413 | 1413 | invariata |
| recipe_p1 | 299 | 299 | invariata |
| recipe_checks | 179 | 179 | invariata |
| **Totale** | **11299** | **9579** | budget 10000, margine 421 |

## Diagnostica

`PromptBudgetError` distingue ora `largest_section`/`largest_section_bytes`,
`overflow_bytes`, `total_mandatory_bytes`, `budget_bytes`,
`determining_section` (prima sezione il cui cumulato IncludedBytes supera il
budget; `responsible_section` compatibile e uguale a determining_section, non
più attribuzione semantica basata solo sulla sezione più grande),
`duplicate_sections`, `duplicates` e `recoverable_bytes`, dimensioni
originali/incluse per sezione con provenienza/motivo riduzione, `actual_chars`
da rune Unicode distinto dai byte UTF-8 e `estimated_tokens =
ceil(actual_chars/4)`.

## Normalizzazione finding e feedback

`manifestFinding` filtra le righe `ok`/`?` dei package passed, limita ogni riga
e limita l'intero finding repair a 512 byte con marker esplicito
`[finding truncated: original_bytes=N sha256=...]`; l'hash/evidenza originale
resta nel manifest e il verdetto gate non viene reinterpretato.

Per i casi repair/rework con feedback che da solo causa overflow, il
compositore condiviso riduce esplicitamente e deterministicamente i blocchi
feedback review/gate (marker `[feedback reduced for context budget:
original_bytes=N sha256=...]`, motivo telemetria
`feedback_reduced_for_context_budget`), mai troncamento silenzioso né aumento
budget. Se il mandatory senza feedback supererebbe ancora il budget, la
composizione fallisce chiusa con errore strutturato.

## Matrice P1–P5/generico (byte; budget; margine)

Casi: initial/rework/gate-failure ordinari, repair con finding massimo,
repair con feedback review+gate, finding multibyte, finding ostile untrusted,
repair R5 reale per P1. Tutti compongono con ricette produttive. Margini peggiori:

| Progetto | Budget | Initial | Rework | Repair max finding | Repair + review+gate | Repair R5 reale |
|---|---:|---:|---:|---:|---:|---:|
| P1 | 10000 | 8613 (m 1387) | 9027 (m 973) | 8861 (m 1139) | 9684 (m 316) | 9579 (m 421) |
| P2 | 12000 | 10477 (m 1523) | 10891 (m 1109) | 10197 (m 1803) | 11020 (m 980) | — |
| P3 | 7600 | 6439 (m 1161) | 6853 (m 747) | 6958 (m 642) | 7536 (m 64, riduzione esplicita) | — |
| P4 | 7600 | 6430 (m 1170) | 6844 (m 756) | 6949 (m 651) | 7535 (m 65, riduzione esplicita) | — |
| P5 | 7700 | 6524 (m 1176) | 6938 (m 762) | 7043 (m 657) | 7635 (m 65, riduzione esplicita) | — |
| generic | 8000 | 5263 (m 2737) | 5677 (m 2323) | 6219 (m 1781) | 7042 (m 958) | — |

Le fixture sintetiche R3 usavano descrizioni repair corte (220–366 byte) e non
coprivano il caso reale R5 da 1719 byte; la nuova matrice include fixture reale
e finding lunghi/multibyte/ostili.

## Indagine fallimento heartbeat (baseline vs candidato R5)

Diff candidato `cfdb83c6...` vs baseline P1 pinned: solo
`internal/cli/reconcile.go`, `internal/cli/reconcile_strict_duplicates.go`,
`internal/cli/reconcile_strict_duplicates_test.go`; engine/reconcile e
`telemetry_test.go` sono identici/non modificati.

VM Podman reale isolata configurazione E (2 CPU, 3072m, tmpfs 1536m, variante
GOMAXPROCS, cache fredda, nessuna cache test, nessun provider):
- `go test ./engine/reconcile -run ^TestTelemetryHeartbeatUsesWallClockCadence$ -count=500`:
  - baseline GOMAXPROCS=1: exit 0 (500/500 osservati);
  - baseline GOMAXPROCS=2: exit 1, fallimenti multipli (evidenza: scheduling
    ticker/goroutine; conteggio esatto non catturato perché output limitato in coda);
  - candidato GOMAXPROCS=1: exit 0;
  - candidato GOMAXPROCS=2: exit 1, fallimenti identici alla baseline.
- Suite completa `go test ./...` singola run: baseline exit 0; candidato exit 0.
- Modalità: il test avvia goroutine ticker con `HeartbeatEvery:
  time.Millisecond`, dorme 5 ms, chiude e attende heartbeat; con
  GOMAXPROCS=2/schedulazione VM la goroutine può non essere schedulata prima di
  Close. Flake temporale preesistente della baseline esposto dall'ambiente,
  NON regressione del candidato.
- Classificazione: **BASELINE_FLAKY_CONFIRMED** + **ENVIRONMENT_SENSITIVE**
  (sovrapposte); regressione candidato non confermata.

## Scope repair incompatibile

Il task repair R5 poteva modificare solo `internal/cli/reconcile.go`,
`internal/cli/reconcile_strict_duplicates.go`,
`internal/cli/reconcile_strict_duplicates_test.go`. Il test fallito è
`engine/reconcile/telemetry_test.go:184`, fuori scope; il diff candidato non
tocca engine/reconcile. Il fallimento è quindi baseline preesistente/sensibile
all'ambiente fuori dallo scope repair; nessun auto-extend expected_files, modifica
test protetti, gate ignorato, promozione automatica o retry-until-green è
introdotto. La policy per flaky baseline fuori scope è presentata separatamente
all'owner; l'evidenza R5 resta invariata.

## Evidenza end-to-end repair ermetico

L'harness E2E produttivo esistente (`TestHardenedRunRepairShowsFindingAndCompletesAfterGreen`,
`TestHardenedRunRepairExhaustedNeverCompletes`) esercita task approvato ->
fallimento run-scope -> finding -> task repair -> composizione prompt con
messaggio progetto P1 -> BeginTaskAttempt -> developer simulato -> verifica
task -> review -> run-scope verde -> completato, e repair esaurito/nessun falso
completamento. Aggiunte asserzioni: descrizione/finding repair appare esattamente
una volta, nessun `repair_context`, messaggio progetto preservato; la
duplicazione R5 avrebbe fatto fallire queste asserzioni.


## Indagine amplificazione prestazioni

VM Podman reale isolata E (2 CPU, memoria 3072m, tmpfs /go-cache 1536m,
GOMAXPROCS=2, GOFLAGS=-p=2, cache fredda, /work e module cache read-only) sullo
stesso input candidato P1 isolato:
- comando Podman diretto (shell SSH, `/fence/input`, cidfile `/var/tmp`): `go build ./...` **32.1 s**, exit 0;
- comando produttivo-like (shell guest con `env -i PATH=/usr/local/bin:/usr/bin:/bin`, snapshot in `/fence/verification-scratch/investigation-input`, cidfile su `/fence/verification-scratch/cid/cid`): `go build ./...` **30.4 s**, exit 0.

Quindi path virtiofs annidato, ambiente minimale solo PATH e cidfile su virtiofs
non riproducono l'amplificazione live R4/R5 ~7–9×. La telemetria R5 mostra
durate container verifier (build 295.99 s, vet 266.42 s, task test 394.48 s,
run test 458.08 s) ~5–9× i benchmark E diretti, mentre il percorso
produttivo-like isolato è 30.4 s. La causa esatta dell'amplificazione live
resta **non attribuibile** dalle evidenze disponibili a comando Go, snapshot,
cidfile, env o transport; è plausibilmente un effetto esterno di scheduling/
contesa VM/host o runtime Phase B/guest fuori dal comando container misurato,
ma non è dimostrato. Nessun timeout, limite o deadline è stato modificato per
mascherare il fenomeno. Il rischio residuo resta per R6 e va considerato
dall'owner.

## Proposta policy per flake baseline fuori scope (decisione owner richiesta)

Evidenza: il test `TestTelemetryHeartbeatUsesWallClockCadence` è identico in
baseline pinned e candidato R5; il diff candidato tocca solo file `internal/cli`;
con GOMAXPROCS=2 fallisce ripetutamente sia baseline sia candidato;
GOMAXPROCS=1 e singole run suite completa passano. Policy deterministica proposta
(non implementata, nessuna modifica a acceptance/rubrica/baseline):
1. classificare un fallimento run-scope il cui test/file fallito è fuori dagli
   `expected_files` del task repair e confermato presente invariato nella
   baseline pinned (con evidenza mirata riproducibile) come
   `OUT_OF_SCOPE_BASELINE_FLAKE/BASELINE_DEFECT`;
2. non estendere mai automaticamente `expected_files`, non modificare test
   protetti, non ignorare gate rossi o promuovere automaticamente la
   completion; mantenere la run bloccata e registrare classificazione/digest
   dell'evidenza;
3. per un flake temporale baseline confermato, richiedere decisione owner
   esplicita per nuovo set baseline/candidato pinned o waiver esplicito di
   protocollo (nessun retry-until-green); fino ad allora la run resta bloccata
   dalla stop policy.
Tale policy è presentata separatamente all'owner e non è applicata all'evidenza
R5 né ai criteri di acceptance correnti.
