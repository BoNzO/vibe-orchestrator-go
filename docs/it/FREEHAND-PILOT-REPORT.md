# Pilota FreeHand — risultati (2026-12-09)

Pilota autorizzato dall'owner (prezzi glm-5.3 forniti: input 0.56, output 1.76,
cache read 0.104 USD/1M). Cap 50 USD; spesa effettiva ≈ **0,02 USD** (allowance
osservate; costo locale 0 perché coperto dall'allowance Go).

## Braccia

A OpenCode diretto (6 run), C Vibe+OpenCode via relay governato (6), D
Vibe+FreeHand via relay (6). B (FreeHand diretto) **non eseguibile**: il
provider richiede `X-Opencode-Session`, che FreeHand non sa impostare.

## Risultati

- A: 6/6 accettati, ~11 s mediani, costo locale sconosciuto.
- C: 6/6, ~24 s, 3 richieste, allowance 0,0011 USD per run.
- D: 4/6 su glm (P1 3/3, P2 1/3), ~12 s, 3 richieste, 0,0008 USD.

Fallimenti D (P2 con glm, 2 volte): stream provider cancellato a ~2 s
(`stream copy failed: context canceled`); il gateway ha marcato l'intent failed
e rifiutato i retry (fail-closed). Lo stesso prompt su D con deepseek passa:
l'attrito è glm-5.3 × FreeHand, non l'orchestrazione.

## Verdetto

**NO-GO** al passaggio di ruoli a FreeHand oggi; OpenCode resta default e
FreeHand resta opt-in (`--worker-harness freehand`). Prossimo passo, se si
prosegue: riprodurre la cancellazione glm-5.3 in fixture ermetica e ripetere
la cella P2 prima di ogni ulteriore confronto.
