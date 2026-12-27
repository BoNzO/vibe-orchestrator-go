# M5 T20 diagnostico R5 (sintesi IT)

Stato: package prospettico **verificato offline; non autorizzato live**.
R2/R3/R4 restano preservati, chiusi e mai ripresi. R4 è
`T20_R4_FAILED_VERIFICATION_RUNTIME_TIMEOUT`; il candidato R5
`02b8edb382300a6b337239d52fd0621ff5e9f8b5` modifica solo il runtime verifier
(2 CPU limitate, GOMAXPROCS=2, GOFLAGS=-p=2, tmpfs privato `/go-cache` 1536m,
telemetria persistente sanificata per check); prompt, planner, developer,
reviewer, ricette, modelli, budget ed evaluator restano invariati.

- Campaign ID: `m5-t20-diagnostic-r5`
- Package: `~/AIorchestrator/m5-t20-package-r5`
- Package manifest SHA-256: `a236f91a38b824b4df9730d2686291f0355f8fabab81fe044e8dded0d028f946`
- Launcher SHA-256: `a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3` (rehearsal launchd R4 applicabile)
- Protocollo R5 SHA-256: `f63c6f938ae71812c5f127889d1410124e4148ad4b9d992319f4141cd30d0aaa`
- Runner SHA-256: `3853df8e433ec44aec11de280dd8ae9d04ddf00a685300fc948458c7f5c8b989`
- Policy SHA-256: `de9c1a36b567e38e614d2232f1b24e83481236b24ef2022f2a65ba39a750e358`
- Configs manifest SHA-256: `c41fa2e3aaebbc77ac715bd8d525acb218f6a7511651a2737361e4ec35ce6218`
- Benchmark: E finale candidato P1 156.9/152.8/166.1 s (check peggiore 90.1 s vs 600 s); baseline P1–P5 tutte pass; P3 190.4 s. Vedi `M5-T20-VERIFIER-BENCHMARK-RESULTS.md`.
- GO R5 draft resta **NOT APPROVED**; nessuna chiamata/probe/VM/spesa live.
