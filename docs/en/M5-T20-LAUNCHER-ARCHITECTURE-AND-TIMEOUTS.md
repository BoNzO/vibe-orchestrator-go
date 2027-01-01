# T20 execution chain, timeouts and R4 session-independent launcher

Date: 2026-12-27. Scope: structural launch infrastructure for R4; product
candidate `d953a792994a3dcd1a816f4cebcf2b3e8061e21d` remains unchanged.

## Process hierarchy

`OpenCode session -> shell/background tool harness -> Python launcher/frozen runner (run_t20_diagnostic.py) -> vibe m5 run (Go coordinator) -> vibe-phaseb-linux-arm64 host controller over podman machine ssh -> guest vibe-phaseb --guest controller -> OpenCode CLI worker / verification container / sealed evaluator`.

R3 actually ran `caffeinate -> python run_t20_diagnostic.py -> vibe m5 run
-> podman machine ssh vibe-phaseb --guest -> OpenCode CLI worker` and was
terminated in the host Python runner by the outer shell/background harness
SIGTERM after 600 s; the guest verification container was still in `go test`.

## Timeouts before R4 (observed or code-defined)

| Layer / timeout | Effective value | R3 status / effect |
|---|---|---|
| OpenCode tool/agent session / background command | 600 s in the R3 launch harness (`background` command timeout) | **Actual R3 primary cause**: SIGTERM to runner process group; campaign left `open`/slot1 `running`/task `verifying`; no resume |
| OpenCode model/agent attempt timeout | Planner 10 min default (`DefaultPlannerTimeout`); developer 45 min default (`DefaultAttemptTimeout`); gate 10 min default; Phase B passes campaign coordinator deadline into offline invocation | Not reached in R3 verification stop |
| Python external command default | `t20_subprocess.run_external` default 120 s; runner `_ext` default 300 s | Infrastructure commands bounded; arm C explicitly overrides |
| `go mod download` | 600 s per slot | Not triggered as failure in R3 |
| Quota probe | 60 s | Completed before R3 init |
| VM image load / lifecycle | Podman ssh image load 300 s; VM default commands 120 s | Completed for R3 slot 1 |
| Coordinator deadline | Campaign absolute 5 h fixed at init; `arm_c_timeout_seconds(deadline_at)` = remaining + 30 s grace, refuses if already expired; guest receives `--deadline` RFC3339Nano | Not reached; R3 deadline was 13:19:19Z |
| Guest / Phase B deadline | Inherits absolute coordinator deadline; standalone default 15 min (`defaultCommandTimeout`); shorter parent wins, never extended | Not reached |
| Gateway/provider request timeout | Gateway request deadline/route limits (`Limits.Timeout`), provider streaming rules; 300 s M2 real-provider request cap for slow streams | Not reached in R3 verification |
| Review/attempt/verification timeouts | Derived from config/campaign deadline; contained failures preserve unknown reservations | Not reached |
| Signal propagation | Python runner has no signal handler: SIGTERM/SIGHUP/SIGINT default terminates runner; Go guest handles `os.Interrupt` only; contained CLI termination escalates to SIGKILL process group | R3 outer SIGTERM killed runner; no graceful teardown; VM `vibe-m5t20-r3-s01` remained stopped and was removed manually |

Supervision timeouts are **not** the authorized campaign deadline. R4 keeps the
5-hour absolute coordinator deadline unchanged and removes the caller/session
lifetime from the execution path: the launchd-supervised wrapper has no
external 600 s limit, no TTY dependency and no caller process in its parent
chain.

## R4 launcher architecture (`scripts/m5/t20_launcher.py`)

- `start` is a short command: validates production GO/package/offline
  integrity and fresh root before any live effect, atomically acquires the
  single-use lock with `O_CREAT|O_EXCL` mode `0600`, writes a one-shot launchd
  plist into the per-attempt state directory (never `~/Library/LaunchAgents`),
  calls `launchctl bootstrap gui/<uid> <plist>` and returns.
- launchd (user GUI domain, `RunAtLoad=true`, `KeepAlive=false`, no intervals,
  no calendar, no login/reboot persistence) runs `run-supervised` in its own
  session with explicit absolute paths, explicit working directory and minimal
  environment (`HOME`, sanitized `PATH`, `PYTHONUNBUFFERED`, `GOTOOLCHAIN`,
  locale, optional `TMPDIR`; no credentials).
- `run-supervised` writes atomic 0600 heartbeat/status files, runs
  `caffeinate -dimsu` around the frozen runner, redirects stdout/stderr to a
  persistent file (no pipes, no pipe deadlock, unbuffered Python), records
  wrapper/child PIDs, last update, exit code, signal and reason, forwards
  SIGTERM/SIGINT/SIGHUP to the child process group, preserves the lock and
  unloads the one-shot launchd job after final status. It never deletes locks
  and never restarts the runner.
- `status` is a read-only monitor: reads launcher status, lock metadata and the
  authoritative SQLite DB in `mode=ro`, reports campaign/slots/tasks/attempts/
  phase/review/verification counts, observed/expected/unknown calls, observed
  cost, open reservations, remaining budget, deadline remaining, quota, open
  incidents, pending intents, disk, VM state and process liveness. Closing the
  monitor has no effect on launchd/runner. A completed process without final
  runner-result and evidence-manifest is explicitly `completed_unverified`,
  never `completed`.
- Rehearsal uses only a temporary canary identity, lock, state directory and
  heartbeat; it does not touch the R4 lock or any real campaign/VM/provider.

## Non-demonstrable items

- The R3 outside harness exact signal delivery mechanism cannot be proven from
  inside the campaign DB; the incident file and harness timeout error are the
  available evidence.
- OpenCode/CLI internal timeouts not reached in R3 cannot be characterized by
  live R3 evidence; values above come from code/configuration.
