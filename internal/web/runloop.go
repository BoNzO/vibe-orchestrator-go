package web

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	// errLoopAlreadyRunning rejects a second dashboard start for the same
	// run. The file lock is re-entrant inside one process, so without this
	// guard two clicks would run two engines on the same run.
	errLoopAlreadyRunning = errors.New("web: run already executing")
	// errServerStopping rejects starts once shutdown began.
	errServerStopping = errors.New("web: server is stopping")
)

// loopDrainTimeout bounds how long Serve waits for running loops before
// shutting the HTTP server down. Loops check their context between
// tasks, so a healthy one drains well within it.
const loopDrainTimeout = 30 * time.Second

// loopManager tracks engine loops started from the dashboard. Exactly
// one invocation per run id may be in flight; stopAll cancels every loop
// and blocks until all slots are released or the timeout fires.
type loopManager struct {
	mu      sync.Mutex
	base    context.Context
	running map[string]context.CancelFunc
	stop    bool
}

func newLoopManager() *loopManager {
	return &loopManager{base: context.Background(), running: map[string]context.CancelFunc{}}
}

// bind ties starts to the serving context. Must be called from Serve
// before the listener accepts requests.
func (m *loopManager) bind(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.base = ctx
}

// start reserves id and runs fn detached from any request. Only one
// invocation per id is ever concurrent.
func (m *loopManager) start(id string, fn func(context.Context) error) error {
	m.mu.Lock()
	if m.stop {
		m.mu.Unlock()
		return errServerStopping
	}
	if _, ok := m.running[id]; ok {
		m.mu.Unlock()
		return errLoopAlreadyRunning
	}
	ctx, cancel := context.WithCancel(m.base)
	m.running[id] = cancel
	m.mu.Unlock()
	go func() {
		defer cancel()
		defer func() {
			m.mu.Lock()
			delete(m.running, id)
			m.mu.Unlock()
		}()
		_ = fn(ctx)
	}()
	return nil
}

// active reports how many loops are currently reserved.
func (m *loopManager) active() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.running)
}

// isRunning reports whether a loop for id is currently reserved. Delete
// consults this before the service: the engine lock is re-entrant
// inside one process, so it would not stop a dashboard-started loop.
func (m *loopManager) isRunning(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.running[id]
	return ok
}

// stopAll cancels every loop and blocks until all slots are released or
// the timeout fires. Serve calls it before shutting the listener down,
// so callers never race a closed state database.
func (m *loopManager) stopAll(timeout time.Duration) {
	m.mu.Lock()
	m.stop = true
	cancels := make([]context.CancelFunc, 0, len(m.running))
	for _, cancel := range m.running {
		cancels = append(cancels, cancel)
	}
	m.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	deadline := time.Now().Add(timeout)
	for {
		m.mu.Lock()
		n := len(m.running)
		m.mu.Unlock()
		if n == 0 || time.Now().After(deadline) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
