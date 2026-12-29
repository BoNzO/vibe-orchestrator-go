package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestM5T20EvidenceMatrixConsolidatesR8ToR35WithoutScoreTransfer(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "tests/benchmark/m5/development-evidence-matrix.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		SchemaVersion              int  `json:"schema_version"`
		CampaignCount              int  `json:"campaign_count"`
		PackageManifestVerified    int  `json:"package_manifest_verified"`
		DiagnosticScoreTransferred bool `json:"diagnostic_score_transferred_to_t21"`
		Campaigns                  []struct {
			Campaign         string   `json:"campaign"`
			ManifestSHA      string   `json:"package_manifest_sha256"`
			Candidate        string   `json:"candidate_commit"`
			Projects         []string `json:"projects"`
			OriginalStatus   string   `json:"original_status"`
			OriginalVerdict  string   `json:"original_verdict"`
			EvidenceClass    string   `json:"evidence_class"`
			ScoreTransferred bool     `json:"diagnostic_score_transferred_to_t21"`
		} `json:"campaigns"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.SchemaVersion != 1 || doc.CampaignCount != 28 || len(doc.Campaigns) != 28 || doc.PackageManifestVerified != 28 || doc.DiagnosticScoreTransferred {
		t.Fatalf("matrix header invalid: %+v", doc)
	}
	for i, c := range doc.Campaigns {
		want := "m5-t20-diagnostic-r" + itoa(i+8)
		if c.Campaign != want || len(c.ManifestSHA) != 64 || len(c.Candidate) != 40 || len(c.Projects) == 0 || c.OriginalStatus == "" || c.OriginalVerdict == "" || c.ScoreTransferred {
			t.Fatalf("matrix row %d invalid: %+v", i, c)
		}
		if c.Campaign == "m5-t20-diagnostic-r35" && (c.OriginalVerdict != "GO_DIAGNOSTIC" || c.Candidate != "368681c05ac25b279d8874ec7d021ea3ba176d1c" || c.EvidenceClass != "diagnostic_go") {
			t.Fatalf("R35 row invalid: %+v", c)
		}
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}
