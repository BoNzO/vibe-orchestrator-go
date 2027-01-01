# ADR 0045 — Symlink sicuri nella baseline di export e import workspace

Stato: accettato (2026-12-15) — implementazione con I137

## Contesto

M1.4 e M1.6C4 escludevano tutti i symlink Git da export baseline e import candidato. Baseline reali contengono link relativi sicuri a directory, per esempio `.agents/skills -> ../skills/.agents`. Rifiutare ogni link blocca repository legittimi senza proteggere un confine di fiducia: il caso non sicuro è un link assoluto, in fuga, pendente o verso metadati.

## Decisione

- La baseline può contenere entry Git `120000`. Il target deve essere un percorso relativo non vuoto di al massimo 4096 byte nel sottoinsieme portabile, senza NUL, newline o backslash; deve risolvere lessicalmente dentro il repository, non contenere `.git` o componenti riservati, risolvere a un file o directory esistente della baseline (non un altro symlink) e non essere pendente.
- L’export materializza il symlink esatto e conta i byte del target nei limiti esistenti. L’import preserva i symlink della baseline; cancellazione esplicita o sostituzione con un file regolare dell’agente restano autorizzate dalla change list. Symlink creati dall’agente, hardlink, file speciali e attraversamenti di device restano rifiutati.
- Gli snapshot di verifica preservano e hashanano i symlink senza seguirli né cambiarne i permessi. Gitlink/submodule restano rifiutati.

## Test e invariante

- `TestCandidateBaselineSymlinkPolicy`, `TestExportBaselineSafeSymlink`, `TestTransportVerifierUsesMappedSnapshot` (I137).

## Conseguenze

- I test che rifiutavano ogni symlink sono ristretti ai target non sicuri e ai link creati dall’agente.
- Le catene di symlink non sono supportate; un link verso un altro symlink viene rifiutato.
