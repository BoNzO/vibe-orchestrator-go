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

## Changing the corpus

1. add or edit a case under `dev/` or `heldout/`;
2. regenerate `manifest.json` checksums (any drift is rejected);
3. keep `baseline.json` honest: it records the last accepted verdict;
4. run `go test ./tests/evals/` (also part of `make check`).

Live or paid evaluation is **never** run from this corpus: it is a separate,
explicitly authorized experiment with its own budget.
