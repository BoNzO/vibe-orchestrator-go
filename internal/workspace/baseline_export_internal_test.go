package workspace

import (
	"bytes"
	"testing"
)

func TestExportWriterLimit(t *testing.T) {
	var b bytes.Buffer
	w := exportWriter{w: &b, left: 3}
	if n, err := w.Write([]byte("abcd")); err == nil || n != 0 || b.Len() != 0 {
		t.Fatalf("oversized write: %d %v", n, err)
	}
	if n, err := w.Write([]byte("abc")); err != nil || n != 3 || w.left != 0 || b.String() != "abc" {
		t.Fatalf("exact write: %d %v", n, err)
	}
	if _, err := w.Write([]byte("d")); err == nil || b.String() != "abc" {
		t.Fatal("limit bypass")
	}
}
