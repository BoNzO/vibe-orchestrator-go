# Runbook pilota FreeHand (A–D, autorizzato ≤ 50 USD)

Stato: contratto harness e adapter implementati dietro il contratto;
l'**esecuzione** del pilota attende il percorso provider (key owner o relay
Vibe con grant effimero dell'owner). Nessuna chiamata pagata è stata fatta.

## Cosa è già pronto

- `internal/harness`: contratto engine-neutral — un vocabolario
  (`session/model_call/text/tool_start/tool_end/retry/usage/result`), una
  sessione per tentativo, tassonomia exit (0/1/2/130), usage come claim (I110).
- `internal/harness/freehand`: builder argv (`-p TASK --json --provider
  openai-chat --api-base <relay> --api-key-env <VAR>`) e normalizzazione
  stream/exit; **non collegato** all'orchestratore.
- Contract test su entrambi gli engine finti (`make check`).

## Disegno del pilota (invariato)

Braccia: A OpenCode diretto, B FreeHand diretto, C Vibe+OpenCode,
D Vibe+FreeHand. 2 PRD × 3 ripetizioni × 4 braccia = 24 run, un modello
frontier, cap di budget **≤ 50 USD totali**, stop duro al cap. Equità: stesso
modello/endpoint, stesso repo iniziale e criteri congelati, verificatore
indipendente, costi da provider/relay, versioni pinnate.

## Prerequisiti di esecuzione

1. Percorso provider: key file owner (runbook M3.5) oppure relay Vibe con grant
   effimero per il pilota; FreeHand punta al relay con `--api-base` e legge il
   token da una variabile d'ambiente.
2. Build FreeHand pinnata (commit registrato) nella stessa classe di
   isolamento delle braccia dirette; le braccia dirette girano in
   container/VM dedicati.
3. Evidenza per run: esiti di accettazione, costo, token, retry, tempo,
   fingerprint di configurazione (I104) e versione del corpus.

## Condizioni di stop

Qualsiasi rifiuto allowlist, sforamento di budget, violazione di invariante o
falsa approvazione ferma il pilota; INCONCLUSIVE è un esito valido e non
diventa mai PASS.
