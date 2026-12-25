package config

import (
	"sync"
	"time"
)

// diskWait is how long WriteQueue.Do waits for a write. A disk that works needs some milliseconds.
var diskWait = 250 * time.Millisecond

// diskWaitTest is diskWait under UseTestCosts. A test that opens a file again right after a change needs that write to
// be over. The disk of a busy machine can stop for more than diskWait.
const diskWaitTest = 3 * time.Second

// WriteQueue does file writes one at a time and in order, on its own goroutine. Thus a disk that does not answer holds
// that goroutine, not a take or the tick. Its zero value is ready.
type WriteQueue struct {
	mu   sync.Mutex
	q    []func()
	busy bool
	late bool // a caller's wait ran out, so no caller waits until the queue is empty
}

// Do queues write and waits for its end, diskWait at most. False: the write goes on without the caller. Never call it
// with App.mu held.
func (w *WriteQueue) Do(write func()) bool { return w.do(write, diskWait, false) }

// Wait is Do with a limit of its own. It also waits after a slow write.
func (w *WriteQueue) Wait(limit time.Duration, write func()) bool { return w.do(write, limit, true) }

// Late: a write took too long, and the queue is not empty yet.
func (w *WriteQueue) Late() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.late
}

func (w *WriteQueue) do(write func(), limit time.Duration, always bool) bool {
	done := make(chan struct{})
	w.mu.Lock()
	w.q = append(w.q, func() { defer close(done); write() })
	if !w.busy {
		w.busy = true
		go w.run()
	}
	late := w.late
	w.mu.Unlock()
	if late && !always {
		return false
	}
	t := time.NewTimer(limit)
	defer t.Stop()
	select {
	case <-done:
		return true
	case <-t.C:
	}
	w.mu.Lock()
	w.late = w.busy
	w.mu.Unlock()
	return false
}

func (w *WriteQueue) run() {
	for {
		w.mu.Lock()
		if len(w.q) == 0 {
			w.busy, w.late = false, false
			w.mu.Unlock()
			return
		}
		f := w.q[0]
		w.q = w.q[1:]
		w.mu.Unlock()
		f()
	}
}
