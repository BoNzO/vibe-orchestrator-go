package pilot

import (
	"crypto/rand"
	"io"
)

func randomFill(b []byte) error {
	_, err := io.ReadFull(rand.Reader, b)
	return err
}
