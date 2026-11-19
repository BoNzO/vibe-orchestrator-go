# Security

- **No secrets in the repo.** Not in code, not in tests, not in docs, not
  in commit messages. `.env` and value files are git-ignored; only
  `.env.example` with placeholders is committed.
- **Least privilege.** Tokens and keys get the minimum scope that works;
  prefer short-lived credentials.
- **Secrets in logs.** `scripts/logs` and `scripts/support-bundle` redact
  `token|secret|password|api[_-]key` patterns before printing or saving.
- **Dependencies.** Audit on every gate where tooling exists
  (`pip-audit`, `npm audit`, `govulncheck`, `cargo audit`). Pin versions
  in lockfiles; review updates, never blind-upgrade.
- **Supply chain.** Pin GitHub Actions to SHAs where feasible; enable
  Dependabot; review `update` PRs like code.
- **Destructive operations.** Anything irreversible needs explicit user
  confirmation in a later message. Agents run read-only by default
  (`permission: "*": deny` unless a task needs more).
- **Incident.** On suspected leak: revoke the credential first, purge it
  from history if it reached a remote, then rotate dependents.
