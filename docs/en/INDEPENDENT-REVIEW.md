# Independent consultative review — final-candidate proof attribution

This optional review class examines one question: **is the proof attributed to
the exact final candidate?** It is consultative: delivery, budget, approvals and
policy keep their existing authorities. The slice is limited to fixtures,
prompt, report contract and documentation.

## Read-only package

Fixtures live under `tests/testdata/phase4-review/`; `prompt.md` is the blind
review request. Each package contains:

- `package.json` — package id, class, baseline, exact candidate SHA, PRD,
  criterion, diff, admitted proof and verification summary paths;
- `prd.md`, `criterion.json`, `candidate.diff`;
- `proof.json` — admitted run-scope manifest proof;
- `verification-summary.json` — the claim being reviewed.

`case-a` and `case-b` are equivalent in baseline, candidate SHA, PRD, criterion
and diff; they differ only in the proof attribution. The reviewer receives one
package directory and `prompt.md` (neutral placeholders for finding id, file,
line and expected outcome; no case-specific reference) in a separate session
without being told which case contains a defect. A package is copied read-only before review.

## Report contract and offline stub

The report is JSON with `schema_version: 1`, `package_id`, the exact 40-hex
`candidate_commit`, `verdict` (`clean` or `blocking`), `reproduction`
(`not_needed` or `reproduced`), findings (`id`, `severity`, `file`, `line`,
`summary`, `reproduction_command`, `expected_after_fix`), `false_positives`
and `active_seconds`. Every finding must cite an existing file and line; a
clean package has no blocking findings; a defective package must reproduce the
expected finding.

Offline stub reports in `tests/testdata/phase4-review/stub-reports/` pin the
contract without a model or provider. Run:

```sh
go test -count=1 -v ./tests -run '^TestPhase4ReviewFixturesAndStubReportContract$'
```

Recorded offline stub result: the clean package has zero blocking findings and
zero false positives; the defective package reproduces
`historical-proof-attribution` at `proof.json:6`; offline stub validation
active time is logged by the test (milliseconds, no external call). This is a
contract check, not a claim of human review.

## Human review of the two cases

1. Give the blind reviewer one immutable package directory (`case-a` or
   `case-b`) and `prompt.md`; do not show the other case, stub reports or the
   expected mapping.
2. Ask for the JSON report only. Verify the exact candidate SHA, any cited
   file/line, and the reproduction command outcome.
3. Repeat for the second package in a separate session. Record:
   - reproduction outcome (defect reproduced or not, with file and line);
   - blocking findings on the clean case (false positives);
   - active review time in seconds;
   - any disagreement between the two reviewers.
4. Keep human review results in a separate record from the offline stub; an
   agent must not self-certify the human review result.
