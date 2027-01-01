# M5-T20-OFFLINE-PREFLIGHT-EVIDENCE-R44

`python3 -B scripts/m5/t20_vm_lifecycle.py --preflight`

`python3 -B scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package-r44`

`python3 -B scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package-r44`

Full development C-only diagnostic on P1-P5 (slots 1-5, blocks P1-R1..P5-R1) of frozen candidate 885e807 (I321 requirement-level functional verification on the integrated candidate; I318-I320 retained; P1-P5 frozen recipes; packaging fix 0bee080 strips inherited legacy Go public-test source blocks from rendered configs and enforces the 10000-byte prompt budget), preserving R8-R43 including failed R42/R43 evidence. R44 introduces new package/config identity and digests with requirement-level task-/run-scope bindings, protected `*_functional_v2_test.go` files, and compact binding summaries without embedded test source. R8-R43 historical evidence remains preserved and read-only. Standard caps 5.00 USD global / 1.00 USD per slot, 5 h deadline, mandatory quota TTL 900 s/margin 10%, single-use lock, Standard-QoS launcher, 600 s verifier timeout, fail-closed quarantine and no automatic restart.
