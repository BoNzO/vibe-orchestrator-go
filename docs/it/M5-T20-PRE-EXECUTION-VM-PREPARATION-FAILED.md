# M5 T20 preparazione VM pre-esecuzione fallita — 2026-12-27

Stato: **T20 PRE_EXECUTION_VM_PREPARATION_FAILED** (campagna inizializzata;
arresto prima dell'esecuzione arm C durante la preparazione VM dello slot 1).

Root preservata invariata:
`~/AIorchestrator/m5-t20-diagnostic-20261227T051852Z`

## Identità congelata

- Campaign ID: `m5-t20-diagnostic`
- Candidato: `eca7fbbec72b638974c0f60c4083697702679e21`
- Package manifest SHA-256: `5d2ed80d6d7bc7442cae4ba1be7e3dc5e3d9f7a64216549fdba56674fe68c1ba`
- GO owner usato: `~/AIorchestrator/m5-t20-owner-go-20261227-immediate.json`
  SHA-256 `aacbb7c6425e2011dabff74d34c4dac3e114115f05ffd64dcd15ad82bd35d48d`
- Lock monouso consumato e preservato:
  `~/AIorchestrator/m5-t20-quota-reset-attempt.lock`
  SHA-256 `a5a8912893fb0330e66e285695c33e1c04630f26dd9ef42f25859e213c82e096`
- Automazione precedente disattivata (`paused`), evidenza
  `~/AIorchestrator/m5-t20-automation-disabled-20261227T051812Z.json`.

## Stato preservato

- Database campagna presente, status `open`, deadline `2026-12-27T10:18:55.504321Z`
- Cinque slot nel ledger tutti `pending`, nessun `run_id`
- Fixture/modcache/log slot 1 creati; `logs/slot-01.log` contiene
  `PREP/RUN ERROR: command failed (125): ['podman', 'machine', 'rm']`
- Task 0, inferenze 0, spesa 0.00 USD, reservation 0.00 USD, expected/unknown 0
- Nessuna VM creata, nessuna esecuzione arm C
- Log runner SHA-256 `c25532b0a76891394045271e6226b978db2beb9d0892d34ead2affc87a20ef34`
- Runner result stesso digest; evidence manifest SHA-256
  `c53d9250c0752bd433d7453ecb55bb9c6db68f4cd5320fd219f24dde047f5252`
- Quota prima/dopo identica: rolling 0%, weekly 5%, monthly 2%

## Causa primaria

Podman 6.2.0 restituisce exit 125 (`Error: <name>: VM does not exist`) per
`podman machine rm -f <name>` quando la VM è assente. Il runner congelato
eseguiva un pre-clean distruttivo incondizionato prima di `machine init`;
l'exit non-zero ha fermato lo slot 1 prima di creare la VM o eseguire arm C.
È un difetto di lifecycle del runner/orchestrazione, non di arm C, provider,
infrastruttura o evaluator. Campagna non ripresa; GO e lock precedenti non
riutilizzati; storico preservato. Serve nuova identità di campagna prospettica
e nuovo GO owner per un futuro tentativo.
