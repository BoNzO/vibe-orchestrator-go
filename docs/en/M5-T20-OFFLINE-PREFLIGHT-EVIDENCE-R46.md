# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R46

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r46`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r46`

Full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of frozen candidate e1b1556 (I323 run-scope reviewer description reconciliation without weakening proof bindings; I322 run-only isolation of protected v2 functional tests from task gates; I321 integrated requirement verification; I318-I320 retained; P1-P5 frozen recipes), preserving R8-R45 including failed R42/R43/R44/R45 evidence. R46 introduces new package/config identity and digests with v2 target tests in both `protected_paths` and `run_only_protected_paths`, task gates excluding protected v2 source, integrated run checks restoring it, run-scope reviewer interface descriptions reconciled while structured fields stay exact, compact binding summaries without embedded test source, and fail-closed red task gates. R8-R45 historical evidence remains preserved and read-only. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart.
