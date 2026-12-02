# M0 — Technical feasibility evidence, revision 1

Status: **BLOCKED / partial evidence** (2026-11-24). Baseline `14a1d64e2561810b6f74e220d32d3fd6ccd82030`. Governing contracts: HARDENING-SPEC H02–H04, H07; ROADMAP M0; D32–34, D40, D48–50. This is a disposable feasibility investigation, not production implementation or authorization for M1.

## Observed here
Linux x86_64; Git 2.47.3; Go 1.23.2. Effective UID 0. Podman, Docker, OpenCode and newuidmap were not found on PATH. A basic `unshare -Ur true` exited successfully, which is not evidence of rootless container isolation. No real provider gateway or model invocation was tested. Existing regression suite was not run.

A temporary Git repository was initialized with a tracked file, an isolated detached worktree was created, a modified tree was committed with `commit-tree`, and a private ref was written. After a simulated partial edit, `reset --hard` restored the candidate; the original file and branch remained unchanged. `git archive` listed only the tracked file. The worktree `.git` pointer and common directory confirmed shared administration metadata. All assertions passed. The probe used synthetic data, not the project repository. It did not preserve interrupted edits, test transaction durability or enforce isolation. See reproducible probe script.

## Design consequences
- Keep host Git administration outside container mounts. A detached worktree by itself is not an isolation boundary. Mask or omit `.git` and mediate required Git operations. A candidate materialization via archive is worth evaluating; it does not capture untracked files, submodule contents or all Git LFS/filter semantics by default. Reject unsupported cases explicitly during the spike.
- Rootless alone does not restrict network destinations or writable files; test both. A read-only mount protects contents from writes but not reads. Never mount host credentials or orchestrator database.
- Use separate execution profiles for architect/reviewer, developer, and trusted gates. Run trusted checks in a disposable source copy; test writes cannot propagate to authoritative source.
- Gateway needs a provider-compatible protocol and scoped access; never pass actual API secrets to agent subprocesses. Measure retry and cancellation behavior. Registry egress must be separately constrained; an unrestricted default network is not acceptable.

## M0 evidence matrix
| ID | Required observation | Status |
|---|---|---|
| F01 | Rootless Podman under ordinary user, pinned image identity | Blocked: runtime absent |
| F02 | Real OpenCode CLI invocation via selected provider gateway, usable output/exit semantics | Blocked: runtime, CLI, gateway and provider absent |
| F03 | Read/write profile separation and denied host/DB/Git metadata/credential access | Pending |
| F04 | Approved gateway/registry reachable; unauthorized destinations denied (including direct IP and alternate DNS) | Pending |
| F05 | Stop engine while descendants run; reconcile and verify no surviving writes before ownership transfer | Pending |
| F06 | Trusted test executes on disposable candidate and cannot change protected tests or authoritative source | Pending |
| F07 | Git private refs, detached worktree, restore, original unchanged | Partial pass, synthetic host-only |
| F08 | Record limitations, existing adapter compatibility and owner go/no-go | Pending |

## Host execution protocol
Use a disposable Linux machine or VM and an ordinary unprivileged user. Use synthetic secrets and files for denial tests. Never use production credentials for leakage probes. Obtain Podman and OpenCode through supported installation channels. Record `id -u`, `podman version`, `podman info`, `opencode --version`, `git --version`, image digest and gateway/provider configuration (redacted). Check that Podman reports rootless operation. Run the supplied host Git probe with `bash scripts/m0-git-probe.sh` from the package root.

1. Build a disposable pinned image with OpenCode and necessary project tools. Test an offline container first (`--network=none`, read-only root, dropped capabilities, no privileged socket). Use only disposable mounts. Verify the developer can write authorized files, cannot write unauthorized files, and X/R cannot write source. Test attempts to read synthetic credentials and external metadata, and compare host canary hashes before/after. Do not confuse missing files with a proven protection if a required mount is accidentally absent.
2. Configure a minimal trusted gateway outside the sandbox for one explicitly selected OpenCode-compatible provider. Only the gateway receives actual provider credentials. Use restricted routing or a policy-enforcing proxy; verify bypasses are denied. Permit approved registry destinations only. Use a benign real model prompt requesting a small file change, inspect actual output and exit status against the existing adapter contract. Record versions, redacted transcripts and resource usage. Do not assume a proxy is compatible merely because it exposes HTTP.
3. Start a disposable agent workload with a child process writing a heartbeat file. Simulate orchestrator death, then stop/reconcile the identified execution environment. Confirm all descendants terminate and the heartbeat stops before permitting a second writer. Repeat across normal exit, timeout and abrupt parent termination.
4. Materialize a candidate into a disposable copy; mount synthetic trusted tests read-only and allocate private scratch space. Run a test that creates files; verify no authoritative source change and no mutation of test inputs. Attempt a test-script bypass through a project-owned check and confirm a trusted failing check still fails.
5. Record exact commands, exit codes, expected versus actual results, redacted logs, environment and all unresolved limitations in M0-EVIDENCE-TEMPLATE.md. A result that cannot be observed is pending, not pass. Any mandatory failure reopens affected decisions. Only owner go/no-go after all mandatory observations allows M1.

## Decision
NO-GO for advancement to M1 on currently available evidence. This is an environment/evidence blocker, not a demonstrated failure of Podman or the architecture. No application code changed and no hardened guarantee is claimed.
