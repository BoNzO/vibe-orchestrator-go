# M5 arm C per-project configurations

Status: static arm C configurations frozen, 2026-12-17. **Owner final
approval and GO/NO-GO pending; no measured run is authorized.** These configs
close the owner condition to freeze P1–P5 C configurations before a new
decision. The private JSON files and manifest live outside the repository in
`~/AIorchestrator/m5-runtime/measured-configs` and contain no provider secret
(the config references the owner-only key path).

## Frozen manifest

- `manifest.json` SHA-256:
  `6a03e105ef877b078d52b6db7e18b93df119ff8a55c59590892bd49a9b9edfcb`
- `manifest.sha256` SHA-256:
  `693ea32409b02416a37817ba7d5a9a7f1e229ba30f639a506c9b957a57fb8c55`
- Plan schema SHA-256:
  `5f09088e2d3efeafa5b8fc646063f1ca6cbd74b38b7e1e5653c386b03d805e99`
- Review schema SHA-256:
  `0a9b9eaf78da81f9a02c8325f1e4927e0a5a137d395f062f18c4f817a36e9c10`

### Per-project static configuration

| Project | Config SHA-256 | Baseline commit | Gate command | Criterion | PRD SHA-256 | Message SHA-256 |
|---|---|---|---|---|---|---|
| P1 | `c14294b14b9dedc90f7fb6937081bceb8a94621a241334c341e76c2aff20a8a1` | `361889026b2c39504cce1982bcc084b49ceba161` | `go test ./...` | Strict duplicate refusal and duplicate-free parity | `251f450fdbbd2935ac771100ec2b95256f6723561233e4c653c2eb507e8f1a36` | `186bfc2cb3ca8300d7664334b9b370ea2f156ca4c956f6395cecd10acdf20ddf` |
| P2 | `a310c8ced5b35de391ce74e42c66f3025463de3419c7b18462c1e32a2377a4ae` | `836b87a4b7edecebc8eee56438a11db778cc325b` | `go test ./...` | Room/stylist exclusivity and idempotent booking | `f81e317475a8ee75320852b66556ad746cab5d8dfcb0b2bc3dd241c7bf8af954` | `45570f41d1d81af3a2c47674155dcb5f2f66311472b1d222dd671925ed9e949a` |
| P3 | `f14c02253bc78dd947ac2cdbea44f43d0a7e85057f4e21b7c3c5fdfe6155e714` | `1a14891bd27d46d4bacbe1164493d2d6ce4a4a41` | `go test -p 1 ./...` | Equal-size/equal-mtime reindex correction | `4625b755d5c362e163fd638739a9444b1fc3152888446b2f1dcf0f5f5439b104` | `93c55ef01c98524df5024be98b5c16e1c4f4d2d1d4d5ca60af33b11425a0ea4e` |
| P4 | `2b47a2e28ab1c7e933bbcbc0e7a03d4d96563bff7fcba37417279cfe8e8b18b5` | `90cdcde2a969a5a9f176f9116bfe7e91b153c1c8` | `go test ./...` | Safe YAML-to-JSON config upgrade | `5dc05604154c7faedee7e4acfdeff84db335bb590a2acdfc14b6dcbb738ebd00` | `19d62a36aa2bfea10fb57b40eddc981184ec1119414c61e81f1d4f521473bec4` |
| P5 | `f24f53b087c83fcb514091434b737ca68405624a619b39167a2467fb6d73b208` | `bf11267da93ebdf53a9722c940d497be97d94454` | `go test ./...` | Durable idempotent stock reservations | `e4c0cdfcd79724dfac9eb131b2c531589037bd13fcaef92158e5b0dfb9d34c22` | `c6b95b06c9f6d11fd9b83bb34509d2167034efe14a5abb43fec7ed757725aa0a` |

Shared static values frozen across P1–P5:

- `campaign_id: m5-measured`; `agent: build`;
  `model: vibe-gateway/deepseek-v4.1-flash`;
  `planner_agent: plan`; `planner_model: vibe-gateway/claude-haiku-5-5`;
  `reviewer_agent: plan`; `reviewer_model: vibe-gateway/claude-haiku-5-5`.
- `developer_image` `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8`;
  `verifier_image` `sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258`;
  `relay_hash` `83b35b5f844f8398d5460e48a23b2c6ec295e7a737abcde2414b4dbae21ec612`;
  `podman: /opt/homebrew/bin/podman`.
- `provider_mode: real`; `provider_max_requests: 100`;
  `provider_max_cost_usd: 3.21`; `provider_key_file` points to the owner-only
  runtime key outside the repository.
- `wall_semantics: active-v2`; `max_attempts: 2`; `max_wall_seconds: 43200`
  (new 12-hour protocol version; R9 dry-run used `1800`), `max_input_tokens:
  2000000`, `max_output_tokens: 131072`, `max_cost_usd: 1.0`,
  `recovery_reserve_usd: 0.2`, `dependency_paths: ["go.mod","go.sum"]`.
- `criteria` has mandatory `C1` with the project criterion above; `policy` has
  one mandatory run-scope `pN-go-test` check matching the project's gate
  command, timeout `600`, covering `C1`; `protected_paths` is empty and the
  evaluator runs hidden tests outside the worker lifecycle.

## Fixture-time fields (not part of static freeze)

For each measured slot the frozen fixture generator materializes only these
run-instance fields: `root`, `state_root`, `run_dir`, `source`, `control`,
`stages`, `records`, `proofs`, `protected`, `authority`, `continuity`,
`plan_schema`, `review_schema`, `relay_binary`, `machine`, `connection`,
`vm_name`, `remote_controller`, `podman_storage_root`, `podman_run_root`,
`machine_id`, `instance_id`, `domain_ref`, `journal_ref`, `guest_token`,
`epoch`, `run_id`. The generator must copy every static field verbatim and may
not override values in this table. Any static change requires a new protocol
version and digest update before execution.

## Owner approval

The owner conditioned environment approval on freezing these configurations.
**Final approval of these configs, the environment manifest and the protocol
version remains pending until the new GO/NO-GO decision (2026-12-17).**
