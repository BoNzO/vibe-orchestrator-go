# Risultato diagnostico M5 T20 R35 — P5 GO_DIAGNOSTIC

Registrato il 2026-12-29 dalla root di evidenza R35 preservata e dal manifest
del pacchetto. R35 è solo evidenza diagnostica: non trasferisce punteggi a
T21/T22 e non cambia il NO-GO di rilascio.

## Binding delle evidenze

- Campagna: `m5-t20-diagnostic-r35`
- Pacchetto: `~/AIorchestrator/m5-t20-package-r35`
- Manifest pacchetto SHA-256: `3f24127e3ec5b3b439d1fbfd8bba37fdfa0b54b94b221a92d53f163254c175f3`
- Root: `~/AIorchestrator/m5-t20-diagnostic-r35-20261229T200630Z`
- Manifest evidenze SHA-256: `d87aa73740aca6fd268df6552e99bfcc3a989982a0fe2d08d781ecfedf767bd5`
- Runner result verificato: `COMPLETED` / `GO_DIAGNOSTIC`
- Slot 1 P5: completato; gate pubblico verde; verifica/review complete;
  delivery manifest valido; valutazione diagnostica indipendente completa;
  regressioni critiche 0; unknown 0; incidenti 0; pending intent 0;
  repliche 0; teardown verificato; accounting/budget verificati.
- Artefatto candidato delivery valutato: `7fdd480e6545a17090b047f95dae4b33888df31f`.
- Costo osservato: `0.34718606 USD`; durata slot registrata: `3078.193 s`.
- Record GO owner: `~/AIorchestrator/m5-t20-diagnostic-r35-owner-go-20261229.json`
  (SHA-256 `2570809318d0a778d89f830c2ee8114a515f01f42f1551b760540a412d6427e2`).

## Relazione tra commit

- Candidato prodotto congelato: `368681c05ac25b279d8874ec7d021ea3ba176d1c`.
- Commit packaging: `90de925` (`feat(t20): prepare R35 P5 diagnostic verification`).
- Registrazione GO owner: `edd829c` (`docs(t20): register R35 owner GO`).
- `git merge-base --is-ancestor 368681c edd829c` ha esito positivo.
- `git diff --name-status 368681c..edd829c` tocca solo `docs/`,
  `scripts/m5/`, `tests/benchmark/m5/` e `tests/m5_t20*`; nessun codice di
  prodotto sotto `internal/`, `cmd/` o `verification-recipes/` è cambiato.

## Limiti

È un solo slot diagnostico P5 sulla popolazione di sviluppo nota. Non
dimostra ripetibilità P1–P5 sullo stesso candidato (R36), qualificazione
firmata T21 (≥135/150) né generalizzazione T22 su repository sconosciuti.
