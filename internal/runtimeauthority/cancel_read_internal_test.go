package runtimeauthority

import (
	"context"
	"errors"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

// pipeTransport is a real OS pipe pair with deadline support: no net.Pipe and
// no artificial release of the peer after cancellation.
type pipeTransport struct {
	*os.File
	writer io.Writer
}

func (p pipeTransport) Write(b []byte) (int, error) { return p.writer.Write(b) }
func (p pipeTransport) Close() error                { return p.File.Close() }
func (p pipeTransport) SetWriteDeadline(time.Time) error {
	return nil // the writer is a discard sink in these tests
}

// I116: a peer that never answers cannot hold the guest controller past the
// cancellation deadline, and the reader goroutine exits through the deadline
// itself - the peer stays open.
func TestRoundTripCancelBoundsBlockedRead(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Close(); _ = r.Close() })
	client, err := NewGuestClient(pipeTransport{File: r, writer: io.Discard})
	if err != nil {
		t.Fatal(err)
	}
	baseline := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = client.ValidateSession(ctx, Guest{DomainRef: "d", JournalRef: "j", VMName: "vm", MachineID: "m", InstanceID: "i", Epoch: 1, Token: "t"})
	elapsed := time.Since(start)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context deadline", err)
	}
	if elapsed > time.Second {
		t.Fatalf("cancellation took %s", elapsed)
	}
	// The peer pipe is still open: no test-side release.
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > baseline && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > baseline {
		t.Fatalf("goroutines leaked: baseline=%d now=%d", baseline, n)
	}
	_ = w.Close()
}

// blockingWriter blocks until its deadline expires: the write path must be
// bounded by cancellation exactly like the read path.
type blockingWriter struct {
	block chan struct{}
}

func (b *blockingWriter) Write(p []byte) (int, error) {
	<-b.block
	return len(p), nil
}

func (b *blockingWriter) SetWriteDeadline(t time.Time) error {
	if !t.IsZero() && !t.After(time.Now()) {
		select {
		case <-b.block:
		default:
			close(b.block)
		}
	} else if t.After(time.Now()) {
		go func() {
			time.Sleep(time.Until(t))
			select {
			case <-b.block:
			default:
				close(b.block)
			}
		}()
	}
	return nil
}

func (b *blockingWriter) SetReadDeadline(time.Time) error { return nil }
func (b *blockingWriter) Read([]byte) (int, error)        { select {} }
func (b *blockingWriter) Close() error                    { return nil }

func TestRoundTripCancelBoundsBlockedWrite(t *testing.T) {
	w := &blockingWriter{block: make(chan struct{})}
	client, err := NewGuestClient(w)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = client.ValidateSession(ctx, Guest{DomainRef: "d", JournalRef: "j", VMName: "vm", MachineID: "m", InstanceID: "i", Epoch: 1, Token: "t"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context deadline", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("write cancellation took %s", elapsed)
	}
}
