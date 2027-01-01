# ADR 0046 — Parentesi e quadre nei percorsi portabili della baseline

Stato: accettato (2026-12-15) — implementazione con I138

## Contesto

La baseline M5 P1 contiene percorsi reali della documentazione come `docs/app/(home)/page.tsx` e `docs/app/docs/[[...slug]]/page.tsx`. Il sottoinsieme ASCII portabile del workspace rifiutava `(` `)` `[` `]`, bloccando export baseline e import candidato di un repository per il resto sicuro.

## Decisione

- Aggiungere `(`, `)`, `[` e `]` al sottoinsieme portabile dei componenti. I controlli esistenti su traversal, `.git`/alias di metadati, nomi dispositivo riservati, punto o spazio finali, spazio iniziale, non ASCII, backslash, due punti e collisioni di maiuscole restano invariati.
- I caratteri sono ordinari sui filesystem POSIX e Windows supportati e sono passati come argomenti esatti, mai espansi da shell.

## Test e invariante

- `TestCandidateAllowsParenthesizedAndBracketedPaths` (I138).

## Conseguenze

- Export baseline, import candidato e validazione target symlink accettano questi percorsi in modo coerente.
- La gestione dei metacaratteri shell resta invariata: i percorsi candidato non passano mai da una shell.
