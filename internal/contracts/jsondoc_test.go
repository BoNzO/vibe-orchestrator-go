package contracts_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

func TestExtractJSONDocument(t *testing.T) {
	t.Parallel()
	bare := `{"a":1}`
	cases := map[string]struct {
		in      string
		want    string
		wantErr string
	}{
		"bare object":             {in: bare, want: bare},
		"padded object":           {in: "  \n" + bare + "\n", want: bare},
		"fenced":                  {in: "```json\n" + bare + "\n```", want: bare},
		"fence no tag":            {in: "```\n" + bare + "\n```", want: bare},
		"prose prefix":            {in: "Here is the plan:\n" + bare, want: bare},
		"prose suffix":            {in: bare + "\nHope this helps!", want: bare},
		"prose both":              {in: "Sure:\n```json\n" + bare + "\n```\nDone.", want: bare},
		"unclosed fence":          {in: "```json\n" + bare + "\n", want: bare},
		"braces in prose strings": {in: `say {"hi"} then ` + bare, wantErr: "multiple"},
		"two documents":           {in: bare + "\n" + bare, wantErr: "multiple"},
		"unbalanced":              {in: `{"a":1`, wantErr: "malformed"},
		"no object":               {in: "just words, no braces at all", wantErr: "malformed"},
		"empty":                   {in: "   ", wantErr: "malformed"},
		"array wrapped":           {in: `[` + bare + `]`, wantErr: "malformed"},
	}
	for name, c := range cases {
		got, err := contracts.ExtractJSONDocument([]byte(c.in))
		if c.wantErr != "" {
			if err == nil {
				t.Errorf("%s: expected rejection", name)
			} else if !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%s: error %q must mention %q", name, err, c.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error: %v", name, err)
			continue
		}
		if string(got) != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestDecodePlanToleratesWrapping(t *testing.T) {
	t.Parallel()
	wrapped := "Here is the requested plan:\n```json\n" + validPlan + "\n```\nLet me know if you need changes."
	if _, err := contracts.DecodePlan([]byte(wrapped)); err != nil {
		t.Fatalf("fenced plan must decode: %v", err)
	}
	bare := "The plan:\n" + validPlan + "\nDone."
	if _, err := contracts.DecodePlan([]byte(bare)); err != nil {
		t.Fatalf("prose-wrapped plan must decode: %v", err)
	}
	// The trailing-data rule survives wrapping: two documents are
	// ambiguous and stay rejected.
	if _, err := contracts.DecodePlan([]byte(validPlan + "\n" + validPlan)); err == nil {
		t.Fatal("two plan documents must be rejected")
	}
}
