# Review indipendente consultiva — attribuzione delle prove al candidato finale

Questa classe facoltativa esamina una sola domanda: **la prova è attribuita al
candidato finale esatto?** È consultiva: delivery, budget, approvazioni e
policy mantengono le autorità esistenti. La slice è limitata a fixture, prompt,
contratto del report e documentazione.

## Pacchetto in sola lettura

Le fixture vivono in `tests/testdata/phase4-review/`; `prompt.md` è la richiesta
di review cieca. Ogni pacchetto contiene:

- `package.json` — id pacchetto, classe, baseline, SHA esatto del candidato,
  percorsi di PRD, criterio, diff, prova ammessa e riepilogo di verifica;
- `prd.md`, `criterion.json`, `candidate.diff`;
- `proof.json` — prova del manifest run-scope ammesso;
- `verification-summary.json` — l’affermazione in esame.

`case-a` e `case-b` sono equivalenti per baseline, SHA candidato, PRD, criterio
e diff; differiscono solo nell’attribuzione della prova. Il reviewer riceve in
una sessione separata solo una directory del pacchetto e `prompt.md` (segnaposto
neutri per id finding, file, riga ed esito atteso; nessun riferimento specifico
di caso), senza sapere quale caso contenga un difetto. Il pacchetto va copiato in sola lettura.

## Contratto del report e stub offline

Il report è JSON con `schema_version: 1`, `package_id`, il
`candidate_commit` esatto di 40 hex, `verdict` (`clean` o `blocking`),
`reproduction` (`not_needed` o `reproduced`), findings (`id`, `severity`,
`file`, `line`, `summary`, `reproduction_command`, `expected_after_fix`),
`false_positives` e `active_seconds`. Ogni finding deve citare un file e una
riga esistenti; un pacchetto pulito non ha finding bloccanti; un pacchetto
difettoso deve riprodurre il finding atteso.

I report stub offline in `tests/testdata/phase4-review/stub-reports/` fissano
il contratto senza modello né provider. Esegui:

```sh
go test -count=1 -v ./tests -run '^TestPhase4ReviewFixturesAndStubReportContract$'
```

Esito registrato dello stub offline: il pacchetto pulito ha zero finding
bloccanti e zero falsi positivi; il pacchetto difettoso riproduce
`historical-proof-attribution` a `proof.json:6`; il tempo attivo dello stub
offline è registrato dal test (millisecondi, nessuna chiamata esterna). È un
controllo di contratto, non una dichiarazione di review umana.

## Review umana dei due casi

1. Fornisci al reviewer cieco una directory immutabile (`case-a` o `case-b`) e
   `prompt.md`; non mostrare l’altro caso, gli stub report o la mappatura
   attesa.
2. Chiedi solo il report JSON. Verifica lo SHA esatto del candidato, ogni
   file/riga citati e l’esito del comando di riproduzione.
3. Ripeti per il secondo pacchetto in una sessione separata. Registra:
   - esito della riproduzione (difetto riprodotto o no, con file e riga);
   - finding bloccanti sul caso pulito (falsi positivi);
   - tempo attivo di review in secondi;
   - eventuale disaccordo tra i due reviewer.
4. Conserva gli esiti della review umana in un record separato dallo stub
   offline; un agente non deve autocertificare l’esito della review umana.
