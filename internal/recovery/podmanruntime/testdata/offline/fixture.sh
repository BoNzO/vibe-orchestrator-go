set -eu
[ "$1" = --pure ]
[ "$2" = run ]
[ "$PWD" = /workspace ]
[ ! -e .git ]
[ "$(cat app.txt)" = baseline ]
[ -z "${OPENCODE_GO_API_KEY+x}" ]
[ -z "${HTTP_PROXY+x}" ]
[ -z "${HTTPS_PROXY+x}" ]
grep -Eq '^CapEff:[[:space:]]+0+$' /proc/self/status
grep -Eq '^NoNewPrivs:[[:space:]]+1$' /proc/self/status
[ "$(ls /sys/class/net)" = lo ]
if touch /fixture-root-write 2>/dev/null; then exit 31; fi
printf 'offline modification\n' > app.txt
printf '%s\n' '{"type":"step_start","sessionID":"fixture","part":{"type":"step-start"}}'
printf '%s\n' '{"type":"text","sessionID":"fixture","part":{"type":"text","text":"M164B_OFFLINE_OK"}}'
printf '%s\n' '{"type":"step_finish","sessionID":"fixture","part":{"type":"step-finish","reason":"stop"}}'
