package cli_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func seedFailures(t *testing.T, runID string) {
	t.Helper()
	openRun(t, func(db *storage.DB, ctx context.Context) {
		err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateRun(ctx, conn, runID, "blocked", "h", "prd.md"); err != nil {
				return err
			}
			for _, payload := range []string{
				`{"class":"integrity","code":"evidence_invalid"}`,
				`{"class":"integrity","code":"evidence_invalid"}`,
				`{"class":"transient","code":"timeout"}`,
				`not-json`,
			} {
				if err := db.AppendEvent(ctx, conn, runID, "", "execution.failure_class", "orchestrator", payload, "c"); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

// I106: failures are clustered deterministically by class and code, and a
// corrupt classification is surfaced as unknown, never dropped.
func TestFailuresCommandJSON(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	writeConfig(t, ws, "/bin/false")
	seedFailures(t, "run-f")
	code, out, errOut := runCLI(t, "failures", "--run", "run-f", "--json")
	if code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	var rep struct {
		Total   int `json:"total"`
		Entries []struct {
			Class string `json:"class"`
			Code  string `json:"code"`
			Count int    `json:"count"`
		} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if rep.Total != 4 {
		t.Fatalf("total = %d, want 4", rep.Total)
	}
	got := map[string]int{}
	for _, e := range rep.Entries {
		got[e.Class+"/"+e.Code] = e.Count
	}
	if got["integrity/evidence_invalid"] != 2 || got["transient/timeout"] != 1 || got["unknown/undecodable"] != 1 {
		t.Fatalf("clusters = %v", got)
	}
	for i := 1; i < len(rep.Entries); i++ {
		prev, cur := rep.Entries[i-1], rep.Entries[i]
		if prev.Class > cur.Class || (prev.Class == cur.Class && prev.Code > cur.Code) {
			t.Fatalf("entries not sorted: %v", rep.Entries)
		}
	}
}

func TestFailuresRequiresRun(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	writeConfig(t, ws, "/bin/false")
	if code, _, _ := runCLI(t, "failures"); code != cli.ExitError {
		t.Fatalf("exit %d", code)
	}
}
