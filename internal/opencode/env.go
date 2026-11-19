package opencode

import (
	"os"
	"strings"
)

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
