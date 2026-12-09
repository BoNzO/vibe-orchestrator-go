# Metodologia Anthropic — Sintesi decisionale (PROPOSED)

**Stato: proposta per la revisione dell'owner. Non è un ADR, non autorizza
implementazioni.** Data: 2026-12-09. Documenti completi in
`docs/en/anthropic-methodology/`.

## Cosa è stato valutato

Il ciclo in 5 fasi / 13 step degli FDE Anthropic (7 dic 2026): checkpoint di
prioritizzazione, discovery con ARD, criteri di accettazione concordati prima
del build, golden dataset da snapshot di produzione, set dev + held-out,
grading pesato per costo dell'errore, hillclimbing con clustering dei failure,
shadow mode in produzione, release versionate, go/no-go meccanico, sustain con
owner nominato.

## Già implementato in Vibe (documentato, non riscritto)

- Accettazione prima dell'esecuzione: gate di approvazione + criteri congelati
  (I95, H04).
- Verifica trusted indipendente (ADR 0032) e delivery manifest con separazione
  accettazione/consegna (I100/ADR 0043).
- Gate deterministici vs lavoro agentico (I1–I102); gate unico `make check`.
- Classificazione failure (I98) e regole di costo (OB-10/OB-11).
- Pipeline PRD check/convert (`internal/web/prdconvert.go`, `contracts/prd.go`).

## Proposte additive ed ermetiche

- Gate di readiness all'ammissione, con rifiuti tipizzati (nessun nuovo formato).
- Sezioni ARD opzionali (mai obbligatorie; PRD esistenti invariati).
- Regola deterministico/agentico documentata nella spec PRD.
- Checksum dei criteri congelati + fingerprint della configurazione nel
  run/manifest.
- Corpus di valutazione versionato (dev + heldout, pesi per criticità),
  con checksum, aggiunto come step di `make check`; costo zero (provider
  sintetico).
- Report deterministico di clustering dei failure sugli eventi esistenti.

## Differiti / respinti

- Hillclimbing con run reali: DEFERRED (loop ermetico approvabile; ogni spesa
  live richiede autorizzazione e budget separati).
- Shadow mode: DEFERRED con cinque vincoli congelati (niente delivery, niente
  accettazione, promozione solo owner, stesso isolamento, costo visibile).
- Evaluation Center: DEFERRED (prima report CLI; al massimo proiezione
  read-only, se mai costruito).
- Nuovi scheduler/state machine, ARD obbligatorio, modifiche a M5: REJECTED.

## Verdetti

GO: readiness, criteri-first (evidenze), separazione deterministico, dataset,
dev/heldout, scoring per criticità, clustering, versioning config, regression.
DEFER: hillclimbing live, shadow, evaluation center. NO-GO: tutto ciò che
aggiunge scheduler paralleli, impone il formato ARD o altera M5 e il gate.

## Stato di implementazione (2026-12-09)

Implementati dopo approvazione owner: readiness gate (I103), fingerprint di
configurazione + digest dei criteri (I104), corpus ermetico con dev/heldout
(I105), report di clustering (I106), variante prompt "concise" opt-in (I107),
template ARD. Ancora differiti: hillclimbing live, shadow mode, Evaluation
Center.

## Decisioni richieste

1. Approvare l'insieme additivo ed ermetico (aree 1–7, 9, 11, 13) per M5/6.
2. Approvare la documentazione delle aree 4 e 12 invece di nuovi sistemi.
3. Mantenere 8, 10, 14 DEFERRED con i vincoli congelati.
4. Confermare che M5, gate unico e coverage floor restano invariati.
