# M5 T20 R3 evidenza preflight offline e GO sintetico

Data: 2026-12-27. Solo verifica offline; nessuna chiamata provider, probe
quota, spesa, init campagna, creazione VM o esecuzione arm C. Non serve nuovo
rehearsal Podman perché l'infrastruttura VM è invariata; rehearsal R2 PASS
resta l'evidenza infrastrutturale.

## Identità candidato/package

- Campaign ID: `m5-t20-diagnostic-r3`
- Candidato: `d953a792994a3dcd1a816f4cebcf2b3e8061e21d`
- Package: `~/AIorchestrator/m5-t20-package-r3`
- Package manifest SHA-256: `60f16dc4d0b016014ba163fad27c07ce90bb42975f144daae85899d23c2322cb`
- Protocollo SHA-256: `430a7c152960d47fe89449a54d7425a67c572075fe5754a63aa26ec715e9cda1`
- Runner SHA-256: `711ea08e80458de6e1ced0e64598c232b891b7fd1854f2a6da496f972d677800`
- Policy SHA-256: `c52424b1553a134c72bc702ce131622a48c175cddd62b3412096a981b6ccf860`
- Configs manifest SHA-256: `07dd356ab4878ffed1906e8990078377302f1582951a3b087824b61b8d10af39`
- Recipe manifest SHA-256: `83c4ba7bca1d034726a66e7b28c2a08c217c394a4bf7e282048363ba44533f1c`

## Verifiche

- Fallimento R2 registrato come `T20_R2_FAILED_MANDATORY_PROMPT_BUDGET`; root/
  DB/journal/log/evidenze/package/lock/GO R2 preservati invariati.
- Regressione prodotto: prompt developer P1 R2 sanificato entra nel budget;
  matrice P1–P5 e generico copre planner/staged/developer/offline/rework/repair/
  reviewer/supervisor con report deterministico versionato; errori strutturati
  su overflow mandatory; validazione fattibilità piani; fallimento pre-lancio
  senza task/attempt/intent/claim/result running né chiamate worker.
- `GOTOOLCHAIN=go1.27.5 make check`: GATE GREEN, 214 invarianti, coverage floor
  79% mantenuto, nessuna funzione produttiva non eseguita.
- Package R3 costruito offline dal candidato (`t20_prepare_package.py
  --candidate-commit d953a792... --package-dir ~/AIorchestrator/m5-t20-package-r3`).
- `t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r3`: **PASS**
  (worktree clean, pin candidato/prodotto, ricette/input/config/baseline/capacità/
  isolamento, nessun DB campagna nel package; free bytes 67416137728).
- `run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r3`:
  **PASS** (`offline_checks: PASS`, zero errori).
- Probe compatibilità GO sintetico solo in fixture temporanea (non registrato):
  **GO_SCHEMA_VALIDATION_PASS**; binding candidato e policy mutati rifiutati.
- Nessun GO live registrato; `M5-OWNER-DECISION-T20-R3-GO.md` resta DRAFT.
- Readiness prospettica finale: **READY_FOR_OWNER_GO_T20_R3**.
