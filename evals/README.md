# Evaluation corpus (hermetic)

Versioned regression dataset for agentic behaviour. It grades **recorded,
normalized transcripts**; it never calls a model and never touches the
network, so it costs nothing and runs in `make check`.

## Layout

```
evals/
  manifest.json     # version + per-case checksums (case + transcript)
  baseline.json     # last recorded verdict per case
  dev/<id>/         # tuning split (may change during hillclimbing)
  heldout/<id>/     # release split: never used for tuning
```

Case rules (from the Anthropic FDE lifecycle, adopted literally):

- inputs are frozen as the agent sees them; no pre-cleaning;
- every case declares a `weight`: `critical` failures block sign-off even
  with a high average, `medium`/`low` failures are reported;
- the rationale lives with the case, not just the label;
- the set is versioned and checksummed: editing a case without updating
  `manifest.json` fails the gate (never a silent pass);
- held-out cases are checked before a release: a held-out regression is a
  blocker, while a dev-only failure is tuning input.

## Failure catalog

`failures/catalog.json` is the sanitized F0 inventory of documented R56–R69
failures (taxonomy, evidence digests, fixes/gaps); it is validated by
`tests/evals/failures_catalog_test.go` and documented in
`docs/en/M5-FAILURE-CATALOG.md`. It is a development artifact, not a
qualification score, and contains no protected rubric, private verdict or
credential.

## Sanitized importer and report (M5 F1)

`cmd/m5-eval` imports sanitized synthetic failure cases derived from
`failures/catalog.json`, without raw provider payloads, credentials,
protected material or absolute paths:

```
go run ./cmd/m5-eval import --source evals/failures/import-source.json \
  --catalog evals/failures/catalog.json --out evals --manifest evals/manifest.json
go run ./cmd/m5-eval import --source evals/failures/import-source.json \
  --catalog evals/failures/catalog.json --preview
go run ./cmd/m5-eval report --corpus evals --baseline evals/baseline.json \
  --json evals/report.json --markdown evals/report.md
```

Artifact cases carry an explicit `artifact` payload graded against independent
oracles/productive components; case id and variant never determine the verdict
(see `docs/en/M5-GRADER-EFFECTIVENESS.md`). The deterministic mutation report
is `evals/grader-mutation-report.json`/`.md` (regenerate with
`go run ./cmd/m5-eval mutations --corpus evals ...`).

Cases carry `kind` (`transcript`, `decision`, `artifact`, `lifecycle`),
`family`, `scenario`/`variant` where relevant and the expected `verdict`.
Every case directory is pinned per file by `files_sha256` in the manifest;
missing, extra, altered or symlinked files are rejected. The importer is
deterministic, refuses existing destinations, secrets, protected-rubric
references and absolute paths. The report compares against `baseline.json`
(never auto-updated), flags held-out/dev regressions, critical failures,
false approvals and `provider_calls=0`; `make check` runs the suite and
rejects drift between `report.json`/`report.md` and the corpus.

## Changing the corpus

1. add or edit a case under `dev/` or `heldout/`;
2. regenerate `manifest.json` checksums (any drift is rejected);
3. keep `baseline.json` honest: it records the last accepted verdict;
4. run `go test ./tests/evals/` (also part of `make check`).

Live or paid evaluation is **never** run from this corpus: it is a separate,
explicitly authorized experiment with its own budget.
