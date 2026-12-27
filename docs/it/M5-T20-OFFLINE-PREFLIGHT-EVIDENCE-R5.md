# M5 T20 R5 evidenza preflight offline e GO sintetico

Data: 2026-12-27. Solo verifica offline/ermetica; nessuna chiamata provider,
probe quota, spesa, init campagna, creazione VM o esecuzione arm C. Rehearsal
launchd R4 ancora applicabile (launcher invariato); rehearsal Podman R2 ancora
applicabile (vm_lifecycle/subprocess invariati). Evidenza benchmark verifier in
`M5-T20-VERIFIER-BENCHMARK-RESULTS.md`.

## Identità candidato/package

- Campaign ID: `m5-t20-diagnostic-r5`
- Candidato: `02b8edb382300a6b337239d52fd0621ff5e9f8b5`
- Package: `~/AIorchestrator/m5-t20-package-r5`
- Package manifest SHA-256: `a236f91a38b824b4df9730d2686291f0355f8fabab81fe044e8dded0d028f946`
- Protocollo SHA-256: `f63c6f938ae71812c5f127889d1410124e4148ad4b9d992319f4141cd30d0aaa`
- Runner SHA-256: `3853df8e433ec44aec11de280dd8ae9d04ddf00a685300fc948458c7f5c8b989`
- Launcher SHA-256: `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3`
- Policy SHA-256: `de9c1a36b567e38e614d2232f1b24e83481236b24ef2022f2a65ba39a750e358`
- Configs manifest SHA-256: `c41fa2e3aaebbc77ac715bd8d525acb218f6a7511651a2737361e4ec35ce6218`

## Verifiche

- R4 preservato e registrato come `T20_R4_FAILED_VERIFICATION_RUNTIME_TIMEOUT`;
  R2/R3/R69 preservati.
- Remediation verifier: 2 CPU/GOMAXPROCS=2/GOFLAGS=-p=2, tmpfs privato
  `/go-cache` 1536m, telemetria persistente sanificata per check; E finale
  candidato P1 156.9/152.8/166.1 s, baseline P1–P5 pass, P3 190.4 s.
- `GOTOOLCHAIN=go1.27.5 make check`: GATE GREEN, 218 invarianti, coverage floor
  79%, nessuna funzione produttiva non eseguita.
- `t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r5`: **PASS**
  (worktree pulito a `a7cae9643a4a88c47e73293dba57eb7f62539237`, pin candidato/prodotto,
  package/protocollo/launcher/runner/policy/config/ricette/input/baseline/capacità/isolamento,
  nessun DB campagna; free bytes `56803684352`).
- `run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r5`:
  **PASS** (`offline_checks: PASS`, zero errori).
- Probe GO sintetico solo in fixture temporanea (non registrato):
  **GO_SCHEMA_VALIDATION_PASS**; binding candidato mutato rifiutato.
- Nessun GO live registrato; `M5-OWNER-DECISION-T20-R5-GO.md` resta NOT APPROVED.
- Readiness prospettica finale: **READY_FOR_OWNER_GO_T20_R5**.
