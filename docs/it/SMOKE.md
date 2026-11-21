# Smoke test con agente reale (manuale, una run)

La suite ermetica usa una fake CLI OpenCode che ignora i prompt: prova la
logica di orchestrazione, non il contratto prompt → schema → agente →
output. Quel contratto si verifica solo con la CLI reale. Eseguilo prima
di una release e dopo ogni modifica a prompt, schemi, config degli agenti
o adapter OpenCode.

## Prerequisiti

- Toolchain Go allineata alla CI (`go version`).
- OpenCode installato e autenticato (`opencode --version` funziona).
- Un modello economico configurato per tutti e tre i ruoli in
  `vibe.yaml`: `agents.architect.model`, `agents.developer.model`,
  `agents.reviewer.model`.
- Un repository git usa-e-getta con `./scripts/check` verde (il gate
  obbligatorio deve passare sulla baseline intatta).

## Procedura

1. Entra nel repository usa-e-getta ed esegui `vibe init`, poi modifica
   `vibe.yaml` con eseguibile e modelli reali.
2. Scrivi un PRD con un solo requisito (`prd.md`):

   ```markdown
   | FR-01 | P0 | Aggiungi un file greeting.txt con una riga "hello" | greeting.txt esiste con una riga |
   ```

3. `vibe doctor` → ogni check deve essere OK.
4. `vibe plan --prd prd.md --run smoke-1 --json`
   - Atteso: `plan_version: 1`, un task, un approval id.
   - Se il piano è rifiutato, l'agente non ha rispettato lo schema:
     guarda `vibe logs --run smoke-1`.
5. `vibe approve --approval <id>` poi `vibe run --run smoke-1`.
   - Atteso: exit `0`, `completed: true`, `greeting.txt` nel repo.
6. `vibe report --run smoke-1` → il requisito deve essere coperto, il
   gate verde e il verdetto `approve`.
7. `git status` → l'unica modifica è `greeting.txt`; nessun artefatto
   `.vibe`, nessun database di stato dentro il worktree.
8. Controlla che l'agente abbia letto gli schemi: `vibe logs` deve
   mostrare un session id, e la run dir deve contenere i prompt sotto
   `.vibe/runs/smoke-1/prompts/`.

## Triage dei fallimenti

| Sintomo | Causa probabile |
|---|---|
| `result rejected` / `plan rejected` | L'output dell'agente non rispetta lo schema (prompt o modello). Controlla il prompt e il JSON del modello. |
| `agent run has no terminal step` | OpenCode è uscito senza `step_finish("stop")` terminale. |
| `diff rejected: unexpected=[...]` | L'agente ha toccato file fuori da `expected_files`. |
| `no worktree changes for expected files` | L'agente ha dichiarato successo senza modificare nulla. |
| `no session id captured` | Deriva di versione della CLI; confronta `opencode --version` con il parser dell'adapter. |

Registra l'esito (data, versione CLI, modello, risultato) accanto alle
note di release. È l'unico controllo che non è automatizzabile in modo
ermetico.

## Tier live automatizzato (mock provider, nessun modello richiesto)

Dimostrato contro opencode v1.18.34 (vedi ADR-0015): un mock locale
compatibile con OpenAI guida la CLI **reale** end to end, senza modello
né API key.

1. Avvia un mock server su `127.0.0.1:<port>` che implementi `POST
   /v1/chat/completions` in **streaming SSE** (`Content-Type:
   text/event-stream`, chunk `data: {...}\n\n`, terminatore `data:
   [DONE]`). Le risposte non streaming mandano l'agente in loop con
   `step_finish` reason `"unknown"`.
2. Punta opencode al mock con HOME e project dir isolati:
   `opencode.json` → `"provider": {"<nome>": {"npm":
   "@ai-sdk/openai-compatible", "options": {"baseURL":
   "http://127.0.0.1:<port>/v1"}, "models": {...}}}`, auth via
   `<NOME>_API_KEY` (qualsiasi valore fittizio è accettato).
3. Esegui `opencode run --model <nome>/<modello> "<prompt>" --format
   json` (aggiungi `--auto` dove una tool call chiederebbe conferma).
4. Asserisci sullo stream: un evento `text`, uno `step_finish` finale
   con `reason: "stop"`, un `sessionID` catturato, e gli effetti
   collaterali ordinati dal cervello scriptato (es. un file marker
   creato nel workdir dall'agente stesso).
5. Per gli script con tool call, rispondi al primo turno con un delta
   `tool_calls` (`choices[0].delta.tool_calls`) più un chunk finale con
   `finish_reason: "tool_calls"`; al turno successivo (che porta
   messaggi `role: "tool"`) rispondi col testo finale e
   `finish_reason: "stop"`.

Questo tier è deterministico (cervello scriptato, HOME + workdir
ermetici) e va in CI come job non bloccante più gate bloccante alla
release. È implementato una volta sola, in `tests/live`, e si esegue con
`make check-live` (serve il binario `opencode`; `VIBE_LIVE=1` è già
impostato).
