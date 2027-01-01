# Pilot privato mono-host

Il target è un host macOS ARM64, un guest Podman Linux ARM64 dedicato, un
operatore che approva i piani e la dashboard locale. I flussi del pilot sono
il sintetico `trial-v1` per la qualifica e `personal-v1` per il lavoro reale.
Il verdetto di rilascio M5 e il guard delle campagne restano applicati al loro ambito.

Prima della qualifica reale l’operatore sceglie repository autorizzati, provider,
budget per intent e run, spazio disco minimo, retention e obiettivi di
ripristino. Il lavoro reale richiede consenso al piano entro i limiti, preflight
quota, approvazione persistita e prove integrate. Credenziale e journal restano sull’host.

- Il bundle indica il commit pulito e i digest di eseguibili, schemi e
  runbook. Fissa separatamente il digest della registry e l’ID dell’immagine
  nel runtime. La verifica usa una chiave pubblica fornita fuori dal bundle.
- Preparazione e finalizzazione sono separate. Dopo un mount fallito si può
  ritentare sulla stessa fixture preparata. La finalizzazione controlla VM
  e share effettive prima dell’autorità. Il preflight locale verifica VM
  finalizzata, autorità, immagini e filesystem indipendentemente dalla quota.
- Il backup è serializzato con il lifecycle tramite il lock dello stato host.
  Il checkpoint verificato conserva journal, configurazione, autorità, prove
  di consegna disponibili e oggetti Git del candidato. Restore produce un
  archivio da ispezionare. La riattivazione di un ledger precedente o
  dell’identità runtime originale richiede un’altra procedura. Il rollback
  binario con schema uguale usa lo stato corrente preservato.
- Il rilascio richiede `make check` completo, compatibilità con OpenCode
  fissato, bundle firmato e prove sintetica, reale e di rollback sul target.
  Prima della promozione l’operatore verifica il candidato e conserva le
  evidenze di ripristino.

Vedi il [Runbook del pilot](PILOT-RUNBOOK.md).
