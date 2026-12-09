package runtimeauthority

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"
)

// silentPeer is a transport whose reader blocks until the test releases it:
// no net.Pipe, no sockets, the same shape as an unresponsive stdio peer.
type silentPeer struct {
	release chan struct{}
	once    sync.Once
	writes  chan []byte
}

func newSilentPeer() *silentPeer {
	return &silentPeer{release: make(chan struct{}), writes: make(chan []byte, 4)}
}

func (p *silentPeer) Read(b []byte) (int, error) {
	<-p.release
	return 0, errors.New("peer closed")
}

func (p *silentPeer) Write(b []byte) (int, error) {
	p.writes <- append([]byte(nil), b...)
	return len(b), nil
}

func (p *silentPeer) Close() error { return nil }

func (p *silentPeer) Release() { p.once.Do(func() { close(p.release) }) }

// I116: a peer that never answers cannot hold the guest controller past the
// caller's cancellation; once the peer is released no reader goroutine
// remains.
func TestRoundTripCancelBoundsBlockedRead(t *testing.T) {
	peer := newSilentPeer()
	client, err := NewGuestClient(peer)
	if err != nil {
		t.Fatal(err)
	}
	baseline := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = client.ValidateSession(ctx, Guest{DomainRef: "d", JournalRef: "j", VMName: "vm", MachineID: "m", InstanceID: "i", Epoch: 1, Token: "t"})
	elapsed := time.Since(start)
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context deadline", err)
	}
	if elapsed > time.Second {
		t.Fatalf("cancellation took %s", elapsed)
	}
	peer.Release()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > baseline && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > baseline {
		t.Fatalf("goroutines leaked: baseline=%d now=%d", baseline, n)
	}
}
