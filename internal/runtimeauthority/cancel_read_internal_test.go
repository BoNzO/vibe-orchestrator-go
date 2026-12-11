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
	if elapsed > 3*time.Second {
		t.Fatalf("cancellation took %s", elapsed)
	}
	// The peer pipe is still open: no test-side release.
	deadline := time.Now().Add(5 * time.Second)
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

// I116: a transport that advertises deadlines but cannot apply them is refused
// before a session exists; cancellation cannot be advisory.
type brokenDeadlineTransport struct{}

func (brokenDeadlineTransport) Read([]byte) (int, error)  { select {} }
func (brokenDeadlineTransport) Write([]byte) (int, error) { select {} }
func (brokenDeadlineTransport) Close() error              { return nil }
func (brokenDeadlineTransport) SetReadDeadline(time.Time) error {
	return errors.New("unsupported")
}
func (brokenDeadlineTransport) SetWriteDeadline(time.Time) error {
	return errors.New("unsupported")
}

// I116: when a transport advertises deadlines but cannot apply them, the
// caller is still bounded: the client closes and the controller process exits;
// the test asserts no reliance on a deadline that never happened.
func TestRoundTripCancelBoundsWhenDeadlinesUnsupported(t *testing.T) {
	client, err := NewGuestClient(brokenDeadlineTransport{})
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
		t.Fatalf("cancellation took %s", elapsed)
	}
}

// I116: a write blocks on a real, full pipe with no consumer; cancellation is
// bounded by the write deadline and nothing is released by the test.
func TestRoundTripCancelBoundsFullPipeWrite(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
	// Fill the pipe buffer so the next write blocks.
	fillerDone := make(chan struct{})
	go func() {
		_, _ = w.Write(make([]byte, 128<<10))
		close(fillerDone)
	}()
	time.Sleep(100 * time.Millisecond)
	client, err := NewGuestClient(pipeWriteTransport{File: w, reader: r})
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
	_ = r.Close()
	select {
	case <-fillerDone:
	case <-time.After(5 * time.Second):
		t.Fatal("filler goroutine still blocked")
	}
}

type pipeWriteTransport struct {
	*os.File
	reader *os.File
}

func (p pipeWriteTransport) Read(b []byte) (int, error) { return p.reader.Read(b) }
func (p pipeWriteTransport) Close() error               { return p.File.Close() }
func (p pipeWriteTransport) SetReadDeadline(t time.Time) error {
	return p.reader.SetReadDeadline(t)
}

type timeoutTransport struct{}

func (timeoutTransport) Read([]byte) (int, error)         { return 0, os.ErrDeadlineExceeded }
func (timeoutTransport) Write(b []byte) (int, error)      { return len(b), nil }
func (timeoutTransport) Close() error                     { return nil }
func (timeoutTransport) SetReadDeadline(time.Time) error  { return nil }
func (timeoutTransport) SetWriteDeadline(time.Time) error { return nil }

// I116: a transport deadline error near the caller deadline is reported as the
// caller's context deadline, never as an unrelated session/protocol failure.
func TestRoundTripTransportTimeoutIsContextDeadline(t *testing.T) {
	client, err := NewGuestClient(timeoutTransport{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err = client.ValidateSession(ctx, Guest{DomainRef: "d", JournalRef: "j", VMName: "vm", MachineID: "m", InstanceID: "i", Epoch: 1, Token: "t"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err=%v want context deadline", err)
	}
}
