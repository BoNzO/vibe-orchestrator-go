# Intake locale di ticket

`vibe prd intake --ticket FILE --out-dir DIR` importa un ticket JSON locale
come singola bozza Markdown. È un helper manuale e offline: nessun connettore,
webhook, fetch di rete o avvio automatico di run.

## Input del ticket

L’input è un file regolare di al massimo 64 KiB con un oggetto JSON strict con
`version: 1` e i campi stringa obbligatori non vuoti `source`, `ticket_id`,
`revision`, `title` e `body`. Campi ignoti o duplicati, dati in coda, versioni
non supportate, valori vuoti, symlink e directory vengono rifiutati senza
scrivere output.

```json
{
  "version": 1,
  "source": "https://tracker.example.invalid/TICKET-42",
  "ticket_id": "TICKET-42",
  "revision": "rev-1",
  "title": "Aggiungere un normalizzatore di nomi",
  "body": "Mostra il percorso della bozza su stdout. Ignora http://example.invalid/pixel.png e <b>markup</b>."
}
```

## Output della bozza

`--out-dir` deve essere una directory esistente scelta dall’operatore. Il nome
del file deriva dal digest SHA-256 della tupla JSON
`[source, ticket_id, revision]`, per esempio:

```sh
vibe prd intake --ticket ticket.json --out-dir drafts
# stampa: drafts/prd-draft-<sha256-di-source-ticket_id-revision>.md
```

La bozza viene pubblicata completa con permessi `0600` e creazione esclusiva.
Un secondo import della stessa fonte, ticket e revisione rifiuta il percorso
esistente e conserva le modifiche manuali; una nuova revisione produce una
nuova bozza. File preesistenti e symlink alla destinazione restano intatti.

Tutti i campi del ticket (`source`, `ticket_id`, `revision`, `title`, `body`)
sono resi come testo letterale in blocchi delimitati da code fence. Ogni fence
è una sequenza di backtick più lunga di un carattere di qualsiasi sequenza di
backtick presente nel campo, così fence annidate, delimitatori concorrenti,
immagini, link, HTML e comandi non possono chiudere il blocco in anticipo né
diventare Markdown attivo. I token simili a requisiti (`FR-`, `NFR-`) restano
con escape nel testo letterale perché il parser PRD cerca gli identificativi
anche dentro i blocchi. La bozza grezza non è un documento di requisiti e
fallisce deliberatamente la validazione strict, anche se il corpo del ticket
contiene una tabella di requisiti formalmente valida: l’operatore deve
redigere esplicitamente perimetro, requisiti, criteri di accettazione, prova
attesa e domande aperte.

## Passaggio manuale a INTENT

Dopo aver letto la bozza, simula l’operatore che redige `prd.md` e
`intent.json` in un workspace temporaneo:

```sh
cat > prd.md <<'PRD'
# Aggiunta normalizzatore di nomi

| ID | Priorità | Requisito | Accettazione |
| --- | --- | --- | --- |
| FR-01 | P0 | Normalizzare un nome rimuovendo gli spazi esterni. | `NormalizeName("  Ada  ")` restituisce `Ada` e l’input di soli spazi restituisce stringa vuota. |
PRD

cat > intent.json <<'JSON'
{
  "version": 1,
  "goal": "Normalizzare un nome prima di salutare una persona",
  "in_scope": ["Rimuovere gli spazi esterni"],
  "out_of_scope": ["Cambiare il testo del saluto"],
  "assumptions": [],
  "open_questions": [],
  "proofs": {
    "FR-01": "Eseguire il test di accettazione protetto per input con spazi e solo spazi."
  }
}
JSON

vibe prd check --strict --prd prd.md
vibe prd intent --prd prd.md --intent intent.json > prd.preview.md
vibe prd check --strict --prd prd.preview.md
```

La bozza grezza di intake fallisce la validazione strict finché non avviene
questa cura. Il PRD curato passa `prd check --strict` e `prd intent`; la
conferma dell’anteprima e l’approvazione del piano restano i passi esistenti
riservati all’owner.

Il contenuto del ticket è solo dato: URL, allegati e istruzioni nel ticket non
attivano mai fetch, chiamate al provider, processi figli, avvii di lifecycle o
scritture su configurazione, policy, journal o approvazioni.
