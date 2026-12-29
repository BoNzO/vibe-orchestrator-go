# M5-OWNER-DECISION-T20-R25-GO

**APPROVED — owner GO registered 2026-12-29**

Owner GO record: `~/AIorchestrator/m5-t20-diagnostic-r25-owner-go-20261229.json`
(SHA-256 `39275411996f08b483df7455823bef2ced14084450b2245a060fdde4083074e5`, sidecar `.sha256` 0600).
Owner: Francesco Marconi. Data decisione: 2026-12-29.
Campagna autorizzata: C-only singolo slot mirato P5 (slot 1, blocco P5-R1), cap globale 5,00 USD, cap per slot 1,00 USD,
deadline 5 ore, quota provider obbligatoria TTL 900 s / minimo libero 10%, lock monouso,
launcher launchd Standard QoS, timeout verifier 600 s invariato, quarantena fail-closed
invariata, nessun riavvio automatico. Manifest package `2eccd09ae812208262e24ba6160693fe5a88a4c8bd5eb3ea477a6dd665f5ee08` invariato.
R8–R24 e verdetti originali preservati e read-only; nessun trasferimento diagnostica→T21.


C-only targeted single slot P5 · USD 5.00 global / 1.00 per slot · 5 h · TTL 900 s · 10% · ADR 0050/0051/0052

R25 è una diagnostica mirata C-only su un singolo slot P5 (slot 1, blocco P5-R1) che preserva R8-R24, le evidenze storiche e i verdetti originali. Il candidato 2448ccd implementa I266 e I267: il preflight T20 riserva il floor di ammissione di 16 GiB più 12 GiB di crescita VM transitoria e 2 GiB di margine di sistema (30 GiB), mantenendo indipendente il cap di 10 GiB conservati; il gate ruota solo le directory private di log concluse conservando le cinque più recenti. Il bridge evaluator corretto materializza il commit candidato del delivery con git archive isolato e lega il risultato firmato al suo digest. Restano invariati cap 5,00/1,00 USD, deadline 5 h, quota obbligatoria TTL 900 s/margine 10%, lock monouso, launcher Standard QoS, timeout verifier 600 s, quarantena fail-closed e nessun riavvio automatico.

- campaign `m5-t20-diagnostic-r25`
- candidate `2448ccd448f2018ce0f1043c753bed5888d22842`
- package `~/AIorchestrator/m5-t20-package-r25`
- manifest `2eccd09ae812208262e24ba6160693fe5a88a4c8bd5eb3ea477a6dd665f5ee08`
- configs `268efb4615293570b3d2670d1903f12abc7816957dbc7aca44c3ce5dcc662c33`
- order `7f491f1f9ec5206c0f2456b8093477b68779edba493480a2ea605c56f96e23e0`
- capacity `2e3877ed1cd1a885e6b3ab6fce25977f1064ceadc35755bbce8ae677ad36bd73`
- evaluator `00f66ed4c10d1a7ec73cfbdf80ad835e5adc53fbe225c41e14ac30c1794f2405`
- isolation `62eb7ddafed4d700776bb897e624fbed33354b1dc8ee04f46a70f7a5c70d96ca`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `7154aa86c0b948e0113fcb0a81daa8f16a07d8c7b2041b8fc54b03f4eb8a33b7`
- preflight `d39a57b4b009d4f06522e7fcc1086ef56c26bd362e78190774de107b5a0441b1`
- protocol `a6318dcc74f8e9200eacb749c14afdd8caf2bb5e12fdc8508b3f78d3d6587801`
- renderer `8bc2c132ae97e343c780bb54f29aad862c21a6905966102b0b96dd06fdc14266`
- runner `ba75eec5da90ce1b825cbf3d2d51c01c69a5a32284a0155550ec314cd243e197`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
