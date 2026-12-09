# FreeHand — Sintesi decisionale (PROPOSED)

**Stato: PROPOSTA per la revisione dell'owner. Non è un ADR, non autorizza
implementazioni.** Data: 2026-12-09. Documenti completi in `docs/en/freehand/`.

## Cosa è stato analizzato

Repo `microsoft/FreeHand` @ `main`, commit `5b1136d` (2026-12-09), clonato
read-only senza aggiungere dipendenze; paper arXiv:2612.02442v1. MIT, Python,
~16k righe, **alpha**, 160 commit.

## Esito dell'ipotesi architetturale

Confermata: FreeHand è un **agent harness** (un tool bash, prompt di 202 parole,
contesto gestito dal modello, JSONL versionato, exit status tipizzati, provider
OpenAI-compatibile). Non ha pianificazione da PRD, scheduler, ledger degli
effetti, fencing, verifica trusted, budget esterni, delivery. Quei livelli sono
di Vibe: nulla di FreeHand li sostituisce e nulla giustifica indebolirli.

## Punti rilevanti per Vibe

- **Compatibilità tecnica buona**: `--provider openai-chat --api-base <relay>` punta
  al relay di Vibe; eventi JSONL normalizzabili; exit 0/1/2/130; `retry`
  osservabili; nessun ruolo X/Y/R nativo (va portato da policy Vibe).
- **Telemetria non autorevole**: il meter è una dichiarazione locale; il ledger
  del gateway resta l'unica fonte (OB-10/OB-11, RT-T4).
- **Sicurezza**: FreeHand non ha sandbox e la ricetta container lascia la rete
  raggiungibile; in Vibe però l'isolamento è del piano di esecuzione (bind ro,
  rete interna+relay, ledger, fencing I97/I99), non dell'harness. La ricetta di
  FreeHand non è mai prova di compatibilità.
- **Paper**: benchmark a task singoli, non requisiti accettati da PRD; il valore
  harness-vs-orchestrazione va separato con un esperimento a 4 braccia.

## Raccomandazione

**DEFER dell'integrazione dopo Hardened V1; GO immediato solo sulle idee**:

1. **Prompt meno prescrittivi** come varianti di policy (P0/P1/P2), a parità di
   controlli infrastrutturali.
2. **Meter risorse** mappato negli eventi esistenti (senza nuovo store).
3. **Dizionario telemetria** aggiornato per essere harness-agnostico.

PoC separato **post-V1**: adapter dietro flag, contract test comuni (OpenCode +
FreeHand), pilota **2 PRD × 3 ripetizioni × 4 braccia = 24 run**, **budget
≤ 50 USD da autorizzare esplicitamente** (dry-run gratuito sul provider
sintetico possibile subito). Sostituzione di OpenCode e riduzione del perimetro
di Vibe: **respinte** allo stato delle evidenze. M5 resta invariato.

## Decisioni richieste all'owner

1. Approvare l'adozione delle sole idee (nessun codice FreeHand, nessuna
   dipendenza).
2. Approvare la missione PoC post-V1 (adapter dietro flag + contract test).
3. Autorizzare il budget pilota (≤ 50 USD) come atto separato prima di ogni run
   pagata.
4. Mantenere la specifica di astrazione harness in stato PROPOSED fino al PoC.
5. Confermare che sostituzione (D) e riduzione perimetro (E) restano respinte e
   che M5 non cambia.
