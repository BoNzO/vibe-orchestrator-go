package contract_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
)

func TestPrePlanIntentTemplates(t *testing.T) {
	root := repoRoot(t)
	for _, lang := range []string{"en", "it"} {
		t.Run(lang, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(root, "docs", lang, "INTENT-PRE-PLAN.md"))
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			writeExample := func(language, basename string) string {
				t.Helper()
				_, after, ok := strings.Cut(string(raw), "```"+language+"\n")
				example, _, closed := strings.Cut(after, "\n```")
				if !ok || !closed || example == "" {
					t.Fatalf("missing %s example", language)
				}
				path := filepath.Join(dir, basename)
				if err := os.WriteFile(path, []byte(example+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				return path
			}
			prd := writeExample("markdown", "prd.md")
			intent := writeExample("json", "intent.json")
			var out, diag bytes.Buffer
			if code := cli.Run([]string{"prd", "intent", "--prd", prd, "--intent", intent}, &out, &diag); code != cli.ExitOK {
				t.Fatalf("documented intent example failed: %s", diag.String())
			}
			preview := filepath.Join(dir, "prd.preview.md")
			if err := os.WriteFile(preview, out.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
			out.Reset()
			diag.Reset()
			if code := cli.Run([]string{"prd", "check", "--strict", "--prd", preview}, &out, &diag); code != cli.ExitOK {
				t.Fatalf("documented strict check failed: %s", diag.String())
			}
		})
	}
}
