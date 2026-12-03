package app

import (
	"testing"
	"time"
)

// History pages are open on a locked page and hold the History lock. So one connection gets one page at a time, at a
// limited rate.
func TestHistoryPagesArePacedPerConnection(t *testing.T) {
	slowTest(t)
	a := newTestApp(t, withAdministrator)
	a.histBurst, a.histRate = 500, 500
	p := dialPeer(t, a)

	p.send(map[string]any{"t": "history", "before": 1, "n": 500})
	if m := p.within("history", 2*time.Second); m == nil {
		t.Fatal("first page did not come")
	}
	start := time.Now()
	p.send(map[string]any{"t": "history", "before": 2, "n": 500})
	p.send(map[string]any{"t": "history", "before": 3, "n": 500})
	m := p.within("history", 3*time.Second)
	if m == nil {
		t.Fatal("second page did not come")
	}
	if took := time.Since(start); took < 700*time.Millisecond {
		t.Errorf("second page came after %v; past the budget it waits about a second", took)
	}
	if m := p.within("history", 500*time.Millisecond); m != nil {
		t.Errorf("a page asked while one was waiting was answered too: before=%v", m["before"])
	}
}
