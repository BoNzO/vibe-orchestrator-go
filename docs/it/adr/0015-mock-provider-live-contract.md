# ADR 0015 — Contratto live senza modello: mock provider compatibile con OpenAI (fattibilità: DIMOSTRATA)

**Stato:** accettato · **Data:** 2026-11-21

## Contesto

La suite ermetica usa una CLI finta e ignora i prompt (I11 fissa i path,
ma non il protocollo). Il "contratto reale" — flag di `opencode run`,
eventi in streaming, round trip dei tool — non era testato, e un modello
live sembrava l'unico modo per testarlo.

## Decisione

Un mock provider compatibile con OpenAI basta per esercitare l'intero
stack: **il binario `opencode` reale, i prompt reali, il parser reale,
l'executor reale** — con un cervello scriptato. Verificato end-to-end
contro opencode v1.18.34:

- Cablaggio provider: `opencode.json` → `"provider": {"<nome>":
  {"npm": "@ai-sdk/openai-compatible", "options": {"baseURL":
  "http://127.0.0.1:<port>/v1"}, "models": {...}}}`; auth via env
  `<NOME>_API_KEY` (valore fittizio accettato).
- Protocollo: **lo streaming SSE è obbligatorio**. Una risposta Chat
  Completions non streaming fa andare l'agente in loop (`step_finish`
  con `reason: "unknown"`); con chunk `text/event-stream` più
  `finish_reason: "stop"`, la run completa in un turno.
- Round trip dei tool: un chunk con
  `choices[0].delta.tool_calls[{index, id, type: "function",
  function: {name, arguments}}]` più un chunk finale con
  `finish_reason: "tool_calls"` fa eseguire il tool all'agente in
  locale e proseguire con messaggi `role: "tool"`. Verificato: file
  marker creato nel workdir dall'agente stesso, poi `step_finish` con
  `reason: "stop"` e sessione chiusa.
- Anche l'ambiente deve essere ermetico: esecuzione da un workdir
  isolato con `HOME` isolato (una config opencode stantia
  inquinerebbe il test con provider/credenziali reali).
- `--auto` (o un agente con allowlist) serve dove la tool call
  chiederebbe altrimenti conferma.

## Conseguenze

- Il tier live L2 non richiede **né modello, né API key, né rete**
  (oltre il download npm una tantum del provider): `make check-live`
  può essere un harness ermetico ma reale — binario vero, prompt veri,
  parser vero, cervello scriptato.
- Ciò che resta solo del modello: la qualità dei verdetti
  (approve/rework/evidence), che resta un eval (I4 copre la redaction
  di qualsiasi cosa torni indietro, non la bontà del giudizio).
- Lo streaming è un requisito rigido del mock: qualsiasi shim futuro
  deve implementare chunk SSE `data:` più `[DONE]`.
