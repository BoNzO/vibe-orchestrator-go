package opencode

import (
	"reflect"
	"testing"
)

// The exact argv shape is the wire contract with the CLI: flags first,
// the prompt message always last. Any drift breaks every agent call.
func TestBuildArgsContract(t *testing.T) {
	t.Parallel()
	full := buildArgs(RunConfig{
		Executable: "opencode", Agent: "developer", Model: "m",
		WorkDir: "/w", SessionID: "ses_1", Message: "do it",
	})
	want := []string{"run", "--format", "json", "--agent", "developer",
		"--model", "m", "--dir", "/w", "--session", "ses_1", "do it"}
	if !reflect.DeepEqual(full, want) {
		t.Fatalf("argv mismatch:\n got: %q\nwant: %q", full, want)
	}
	minimal := buildArgs(RunConfig{Executable: "opencode", Agent: "a", Message: "hi"})
	wantMin := []string{"run", "--format", "json", "--agent", "a", "hi"}
	if !reflect.DeepEqual(minimal, wantMin) {
		t.Fatalf("minimal argv mismatch:\n got: %q\nwant: %q", minimal, wantMin)
	}
}
