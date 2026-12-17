package podmanruntime

import (
	"testing"
)

func TestOneSessionIgnoresCLIDiagnosticNoise(t *testing.T) {
	stream := []byte("\x1b[93m\x1b[1m! \x1b[0mpermission requested: external_directory (/tmp/*); auto-rejecting\n" +
		`{"type":"step_start","sessionID":"ses_x","part":{"type":"step-start"}}` + "\n" +
		`{"type":"step_finish","sessionID":"ses_x","part":{"type":"step-finish","reason":"stop"}}` + "\n")
	if !oneSession(stream, "ses_x") {
		t.Fatal("diagnostic noise rejected a single valid session")
	}
	if oneSession([]byte(`{"type":"step_start","sessionID":"ses_y"}`+"\n"), "ses_x") {
		t.Fatal("mismatched session accepted")
	}
	if oneSession([]byte("{bad json}\n"), "ses_x") {
		t.Fatal("malformed JSON record accepted")
	}
	if oneSession([]byte("plain diagnostic noise\n"), "ses_x") {
		t.Fatal("uncolored non-JSON record accepted")
	}
}
