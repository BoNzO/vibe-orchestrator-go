package opencode

import (
	"os"
	"strings"
)

// BuildEnv composes the child environment from an allowlist plus extra
// KEY=value entries. Callers pass the result as RunConfig.Env; the runner
// rejects an empty environment so secrets are never inherited by accident.
func BuildEnv(allow []string, extra ...string) []string {
	out := FilterEnv(allow)
	seen := map[string]bool{}
	for _, kv := range out {
		if i := strings.IndexByte(kv, '='); i >= 0 {
			seen[kv[:i]] = true
		}
	}
	for _, kv := range extra {
		if i := strings.IndexByte(kv, '='); i >= 0 && !seen[kv[:i]] {
			out = append(out, kv)
			seen[kv[:i]] = true
		}
	}
	return out
}

// FilterEnv builds the child environment from allow rules. A rule is an
// exact variable name or a "PREFIX_*" wildcard. Anything not listed is
// dropped, so provider credentials only cross the boundary on purpose.
func FilterEnv(allow []string) []string {
	var out []string
	for _, kv := range os.Environ() {
		name := kv
		if i := strings.IndexByte(kv, '='); i >= 0 {
			name = kv[:i]
		}
		for _, rule := range allow {
			if rule == name {
				out = append(out, kv)
				break
			}
			if strings.HasSuffix(rule, "*") && strings.HasPrefix(name, strings.TrimSuffix(rule, "*")) {
				out = append(out, kv)
				break
			}
		}
	}
	return out
}
