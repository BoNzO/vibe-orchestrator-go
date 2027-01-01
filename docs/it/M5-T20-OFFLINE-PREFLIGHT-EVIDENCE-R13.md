# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R13

`python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r13`

`python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r13`

R13 usa una campagna indipendente e preserva R8, R9, R10, R11 e R12. Il launcher launchd usa QoS Standard affinché i check verifier e la VM Podman non siano rallentati dal throttling background; timeout 600 s, quarantena e profilo sicurezza container restano invariati. Misure offline p1-go-test sul candidato R12: 94-129 s con margine 4,65x e check baseline P1-P5 23-114 s. Nessun riavvio automatico della campagna.

- campaign `m5-t20-diagnostic-r13`
- candidate `f1318cca214564b1840a44b31ea44222980b59cd`
- package `~/AIorchestrator/m5-t20-package-r13`
- manifest `6271be5f3fe580b886fd72bc58f8766fa5cf014dc36db1951381396c1f9ebd02`
- configs `f50826ec926ef4c429dc0d3487987e03000074d38325ea713fa41ccd42bb7c96`
- order `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81`
- capacity `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2`
- evaluator `af075ca845e56ef0d89644c35b42774d6acc168cfcc7e06b9d07529e11a57a56`
- isolation `f21d6aa5c9d3ebd5a40c8cb91c24c929c9c6b242f9f15e1c336ecf0b9a4b2dc2`
- launcher `378326e8abdb015095e80937a1db37bf2480c4b9c9f7948b395cf26bb81d4ef1`
- policy `a26f51cff38a26dce25c57df0fc78a02cc37567e4aefc51d8f2abbeec4f55253`
- preflight `3d3d281566032e3e92b272c5527691b78c9b385b47e66f1d1962cae3482e9adc`
- protocol `d10914032d7a73528f17be32da8b30f7f22e71d5517afce2d4ceb2b95506a874`
- renderer `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef`
- runner `061491650229832b7fc9258dd803ab4622a2911dcd60058a5ec9ddcc6afeb773`
- subprocess `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- vm_lifecycle `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
