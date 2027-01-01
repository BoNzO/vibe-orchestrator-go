# Vibe

[Italiano](README.it.md) · Last updated: 2027-01-01

Vibe is an experimental local platform for orchestrating coding agents. An
architect turns a product requirements document (PRD) into a plan, a developer
works through the tasks, and a reviewer checks the changes and verification
evidence. The owner approves the plan before implementation.

Use the optional [pre-plan intent template](docs/en/INTENT-PRE-PLAN.md) for a task with open scope questions.

## What works today

- **Local tools.** Check a Markdown PRD, inspect recorded runs and evidence,
  or open the dashboard with `vibe serve`. The dashboard accepts only
  `localhost`, `127.0.0.1` or `[::1]` on its listening port. Reads are
  available to local clients. Mutations require the `VIBE_AUTH_TOKEN` bearer
  token and a matching origin for browser requests.
- **Hardened lifecycle.** `vibe offline run-plan` executes a deterministic,
  owner-approved plan in isolation. The experimental agentic entry point is
  `vibe lifecycle --config FILE`. Use `--check` to validate the prepared
  environment, `--plan` to stop at owner approval, and `--run` to execute
  the approved plan. The agentic path requires a configured runtime,
  authority, provider and verification policy.
- **Disabled legacy commands.** `plan`, `run`, `resume`, `recover` and
  `prd convert` return `isolation unavailable` in the product dispatcher.
  The dashboard also refuses the legacy agentic operations.

## Build and try it locally

From the repository root, use **Go 1.25.0 or later**. Development and CI
use **Go 1.27.5**. For offline use, install the SDK and populate the Go module
cache beforehand. `go mod download` is the explicit provisioning step when
network access is available. The example uses a POSIX shell and a temporary PRD.

```sh
export GOTOOLCHAIN=local GOPROXY=off
go run ./cmd/vibe version
(
  prd=$(mktemp) || exit 1
  trap 'rm -f "$prd"' EXIT
  cat > "$prd" <<'PRD'
# Greeting

| ID | Priority | Requirement | Acceptance |
| --- | --- | --- | --- |
| FR-01 | P0 | Add greeting.txt | The file contains one line with hello. |
PRD
  go run ./cmd/vibe prd check --strict --prd "$prd"
)
```

The check reports one requirement, `FR-01`, without a provider account.
A full PRD-to-delivery run still needs environment provisioning and owner
approval. See the [getting-started guide](docs/en/GETTING-STARTED.md) for
workspace setup and dashboard use.

For contributions, the full `make check` gate requires Git, Make, Node 22,
Python 3 and the pinned tools installed by `make tools` on your `PATH`
(golangci-lint, staticcheck, deadcode, gitleaks and govulncheck). Provision
those tools before working offline. The vulnerability scan may require access
to its database.

## Limits and project status

Isolation constrains execution and access according to the admitted runtime
configuration. It cannot guarantee correct agent output or protect data you
deliberately mount into a runtime or send to a provider. Keep the dashboard
local and review mounts, credentials and provider access before a live run.
The repository has no project license yet.

See the [security model](docs/en/SECURITY.md) and
[project contract](docs/en/PROJECT-CONTRACT.md) for the controls and their
tests. Milestone and campaign history lives in Git and the
[historical archive](docs/en/HISTORY.md).

See the [private pilot runbook](docs/en/PILOT-RUNBOOK.md) for the pilot setup and release gates.
