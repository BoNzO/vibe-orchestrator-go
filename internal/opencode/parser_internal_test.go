package opencode

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"
)

type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

// A child that emits one huge line without a newline must not make the
// parent buffer it whole before the output cap applies: the cap is a
// memory bound, not a post-hoc check.
func TestReadLineBoundedStopsAtTheLimit(t *testing.T) {
	t.Parallel()
	cr := &countingReader{r: strings.NewReader(strings.Repeat("x", 1<<20))}
	_, err := readLineBounded(bufio.NewReader(cr), 1024)
	if !errors.Is(err, errLineTooLong) {
		t.Fatalf("expected errLineTooLong, got %v", err)
	}
	if cr.n > 8*1024 {
		t.Fatalf("read %d bytes for a 1 KiB limit: the line was buffered whole", cr.n)
	}
}
