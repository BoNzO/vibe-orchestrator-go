# Blind review request — final-candidate proof attribution

You are an independent read-only reviewer. You receive one package directory.
Do not modify it, do not run lifecycle commands, and do not call providers.
Read only the package files and report contract.

Class under review: **attribution of proofs to the final candidate**.

Package fields: baseline commit, candidate commit SHA, candidate diff, PRD,
criterion, admitted proof and the verification summary being reviewed.

Decide whether the verification summary's fulfilled criterion is actually
bound to the exact final candidate. A green historical manifest from an earlier
candidate must never satisfy the current candidate. Do not assume a defect
exists: derive the verdict only from the package you were given.

Return one JSON object with this shape:

```json
{
  "schema_version": 1,
  "package_id": "<package id from package.json>",
  "candidate_commit": "<exact 40-hex SHA from package.json>",
  "verdict": "clean" | "blocking",
  "reproduction": "not_needed" | "reproduced",
  "findings": [
    {
      "id": "<short finding id>",
      "severity": "blocking",
      "file": "<relative path inside the package>",
      "line": "<1-based line number>",
      "summary": "<short explanation grounded in the cited file and line>",
      "reproduction_command": "<non-mutating command or check>",
      "expected_after_fix": "<expected state after the fix>"
    }
  ],
  "false_positives": 0,
  "active_seconds": 0
}
```

Rules: the candidate SHA must be copied exactly from `package.json`; every
finding must cite a file and a line that exists in the package; a clean package
must have no blocking findings; a defective package must carry a blocking
finding with a reproducible file/line reference. Use an empty `findings` array
for a clean package. Report active review time in seconds. Do not look at any
other package or stub report.
