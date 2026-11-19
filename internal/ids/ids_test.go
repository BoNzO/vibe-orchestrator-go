package ids_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
)

func TestNewShapeAndUniqueness(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for range 100 {
		id, err := ids.New("run")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(id, "run_") {
			t.Fatalf("missing prefix: %q", id)
		}
		if len(id) != len("run_")+20 {
			t.Fatalf("unexpected length: %q", id)
		}
		if seen[id] {
			t.Fatalf("duplicate id: %q", id)
		}
		seen[id] = true
	}
}
