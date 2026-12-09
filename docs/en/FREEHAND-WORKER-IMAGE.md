# FreeHand worker image (PoC)

Pinned image for the opt-in FreeHand worker (`--worker-harness freehand`).

## Build

```
podman build -t localhost/vibe-freehand-worker:0.1.5 images/freehand
podman image inspect localhost/vibe-freehand-worker:0.1.5 --format '{{.Id}}'
```

Containerfile: `images/freehand/Containerfile` (python:3.12-slim, `freehand-ai==0.1.5`,
non-root user 1000, `bash`/`git`/CA certificates installed (the agent tool needs bash), `ENTRYPOINT ["freehand"]`).

## Pinned identity

Local image ID (the launcher refuses anything else for FreeHand):

```
sha256:ccb8fe0cc607dbc707843723f84499da665184d6b51f607b481adb0da0d73aaf
```

Verified with the exact hardened run shape: `--read-only`, `--network=none`,
`--tmpfs=/tmp`, `--workdir=/workspace`, `HOME=/tmp` → `freehand 0.1.5`.

## How it runs

- The worker command is `freehand -p <message> --json --provider openai-chat
  --api-base http://<relay>:8080/openai/v1 --api-key-env VIBE_RELAY_TOKEN
  --model <allowlisted id>`; the token arrives through the env-file, never argv.
- The relay injects `X-Opencode-Session` for the real profile, which the direct
  provider endpoint requires (that is why direct FreeHand cannot work).
- The stream is normalised by `internal/harness` (I110); the launcher still
  owns termination and accounting.

## Remaining pilot blocker

The real-profile model allowlist (I85) contains `deepseek-v4.1-flash` only.
`glm-5.3` needs documented Console list prices before it can be added with a
conservative worst-case bound; without them the D arm cannot legally run on
glm-5.3. D with `deepseek-v4.1-flash` works today within the 0.50 USD cap.
