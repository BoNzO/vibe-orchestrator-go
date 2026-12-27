# M5 T20 R6 owner GO — DRAFT — NOT APPROVED

Stato: **DRAFT — NOT APPROVED. Nessun GO live registrato da questo documento.**
Evidenze R2–R5 preservate; GO/lock precedenti consumati/mai riutilizzati.

Prima di un GO live servono decisioni owner esplicite su:
- gestione deterministica di flake baseline fuori scope confermato
  (`OUT_OF_SCOPE_BASELINE_FLAKE/BASELINE_DEFECT`; nessun auto-extend scope,
  modifica test protetti, gate ignorato, auto-promozione o retry-until-green);
- accettazione del rischio residuo di amplificazione verifier live R4/R5 non
  riprodotta da benchmark isolato/produttivo-like.

Se approvato, il nuovo GO owner deve vincolare almeno: campagna
`m5-t20-diagnostic-r6`, protocollo `M5-T20-DIAGNOSTIC`, candidato
`3bb826aabe7fc1d435116fcce1ed0ae340ee3892`, package manifest
`76802755f92c2d319a76189da9bd7d9867f02076462848b12d2642cd6bf03ce4`, protocollo
`f9e685e2fae43b72407aef736a6f127b304c68b7ea2340ec17b9577e7f0fe2a5`, runner
`d9d4a26ade250f41a07a2611e11b1e62de8c7970c209ce3265fa6b7d2740ca84`, launcher
`a1015d1fc46301a8bf07b0677c14d2642dfc887a9c4f68c6167539a7b138e3e3`, policy
`2b75444cb7e9bc9814409bc20ee1c610707eb5ab6231dabad8f7ea19a0eb38ae`, run order
`7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81`, configs
manifest `db517aebf902cc1cc268e615267de5e56c66447f0dc450dc4c1b6fc5d04fb285`;
nuovi nomi root/DB/journal/VM R6, lock
`~/AIorchestrator/m5-t20-diagnostic-r6-attempt.lock`, 5 slot C-only P1–P5,
cap 5.00/1.00 USD, deadline 5h, quota TTL 900s/margine 10%, ADR 0050/0051,
R69/R2–R5 preservati. Nessuna schedulazione automatica/campagna live creata.
