package cli

import "io"

// RunLegacyForTest keeps prior CLI behavior under test without exposing it in
// the product binary. It must never move to a non-test source file.
func RunLegacyForTest(args []string, stdout, stderr io.Writer) int {
	return runLegacy(args, stdout, stderr, true)
}
