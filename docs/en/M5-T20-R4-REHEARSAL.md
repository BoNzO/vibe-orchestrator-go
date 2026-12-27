# M5 T20 R4 launcher supervision rehearsal (real local launchd, PASS)

Date: 2026-12-27. Status: **PASS** — real local launchd user-domain canary
rehearsal through the same `scripts/m5/t20_launcher.py` used for a future R4
campaign. No provider call, credential, Podman VM, real campaign root/DB or R4
lock was used.

- Rehearsal dir: `~/AIorchestrator/m5-t20-r4-rehearsal-20261227T084158Z`
- Evidence manifest: `rehearsal-evidence.json` (SHA-256
  `cb4fbd62d0ab9f5506348dd3dd8062da1ac5ed4830b179bb40edec5a73219dc9`)
- Temporary lock: `rehearsal.lock` (`0600`, campaign `m5-t20-r4-rehearsal`,
  preserved; R4 lock untouched/absent).
- Label: `com.vibe.t20.r4.rehearsal.20261227T084158Z`.
- Suite: `launchd` user GUI domain; plist in rehearsal state dir, not
  `~/Library/LaunchAgents`; `RunAtLoad=true`, `KeepAlive=false`, no interval,
  calendar or restart.
- Canary: 720 s, heartbeat every 10 s, 72 heartbeats (0..71), completed
  `elapsed_seconds=720.196`, exit code `0` at `2026-12-27T08:54:04.948Z`.
- Caller survival: calling process PID `59112` was terminated with SIGTERM at
  `2026-12-27T08:42:13Z`; heartbeat and launcher status continued to update and
  the canary completed past 600 s and past 720 s.
- Duplicate start: second `start` with the same lock was rejected with
  exit 1 (`lock already exists`), no duplicate state dir/process/launchd job.
- Independent monitor: `t20_launcher.py status` was invoked from separate
  processes before/after caller termination and after completion; it reported
  authoritative launcher/process state read-only and `effective_state=completed`,
  `completion_verified=true` for the canary result.
- Completion cleanup: no residual `t20_launcher.py`/canary/caffeinate process,
  launchd job no longer loaded, no automatic restart, lock preserved.
- Output was streamed to persistent `state/runner.log` (no pipe deadlock).
- Plist contains absolute paths/working directory and minimal environment; no
  provider credential/key path is embedded in plist/argv/logs.
