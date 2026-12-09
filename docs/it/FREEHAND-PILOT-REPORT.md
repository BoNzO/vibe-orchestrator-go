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
- D: **8/8 post-fix** (P1 3/3; P2 5/5 dopo il fix), ~12 s, 3 richieste, 0,0008 USD.

Fallimenti D (P2 con glm, pre-fix): **root cause trovata** — lo stream provider
era completo (tool call + usage + `[DONE]`) e FreeHand chiudeva la connessione
in anticipo; il gateway contava la chiusura come errore upstream e perdeva la
scrittura contabile con il contesto cancellato. Fix di trasporto (I114):
stream terminale + chiusura client accettato e contabilizzato con contesto
staccato; stream non terminali restano fail-closed. P2 su glm poi 5/5. Card:
`docs/en/evidence/GLM-FREEHAND-ROOTCAUSE-L.yaml`.

## Verdetto

**NO-GO** al passaggio di ruoli a FreeHand oggi; OpenCode resta default e
FreeHand resta opt-in (`--worker-harness freehand`). Prossimo passo, se si
prosegue: riprodurre la cancellazione glm-5.3 in fixture ermetica e ripetere
la cella P2 prima di ogni ulteriore confronto.
