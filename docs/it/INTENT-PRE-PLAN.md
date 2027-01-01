# Confermare l’intento prima del piano

Usa questo modello quando un ticket lascia impliciti perimetro, assunzioni o
prova attesa. Prepara PRD e scheda localmente. L’owner esamina l’anteprima
prima che diventi il PRD usato per il piano.

## Modelli

```markdown
# Mostrare le evidenze di una run completata

| ID | Priorità | Requisito | Accettazione |
| --- | --- | --- | --- |
| FR-01 | P0 | Mostrare il candidato di una run completata | La vista delle evidenze mostra il commit candidato atteso. |
```

Salva la scheda seguente come `intent.json` e adatta i valori.

```json
{
  "version": 1,
  "goal": "Mostrare all’operatore quale candidato è stato verificato",
  "in_scope": ["Leggere le evidenze di una run completata"],
  "out_of_scope": ["Avviare, approvare o modificare una run da questa vista"],
  "assumptions": ["Il journal locale contiene una run sintetica completata"],
  "open_questions": [],
  "proofs": {
    "FR-01": "Aprire la run completata e confrontare il commit mostrato con la fixture."
  }
}
```

Per ogni ID del PRD servono una riga nella tabella con criteri di accettazione
e una sola prova attesa nella scheda. Includi gli array `out_of_scope`,
`assumptions` e `open_questions`. Un array vuoto indica che non ci sono voci.
Risolvi con l’owner le domande aperte prima di preparare l’anteprima finale.
La prova attesa descrive cosa verificare. La policy di verifica e le prove
osservate determinano la consegna.

## Anteprima e conferma

Usa un nuovo file come destinazione per l’anteprima.

```sh
vibe prd intent --prd prd.md --intent intent.json > prd.preview.md
vibe prd check --strict --prd prd.preview.md
```

L’helper stampa il PRD originale, l’intento e una vista Mermaid dei requisiti.
Legge due file locali e scrive l’anteprima solo su stdout in caso di successo.
Visualizzare il diagramma è facoltativo.

Dopo la conferma dell’owner usa esattamente il Markdown dell’anteprima nel
campo `prd` del JSON lifecycle, oppure passa il file confermato come `prd_file`
al setup del pilot durante la preparazione di una nuova fixture. Poi usa il
normale piano lifecycle e l’approvazione esplicita prima di eseguirlo. I PRD
esistenti restano utilizzabili direttamente nel flusso consueto.
