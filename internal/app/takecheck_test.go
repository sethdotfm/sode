package app

import (
	"context"
	"errors"
	"github.com/sethdotfm/sode/internal/swp08"
	"slices"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

// Against swp08sim, the Communication Log shows a big take's reads before its connects.
func TestTakeBigWithSimulator(t *testing.T) {
	slowTest(t)
	sim, _ := simServer(t)
	a := simApp(t, sim)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		a.mu.Lock()
		n := len(a.firstUnit().router.tally)
		a.mu.Unlock()
		if n >= 120 {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the app never read the tally from swp08sim")
		}
	}
	// As if the start-up dump were older than checkFresh.
	a.mu.Lock()
	clear(a.firstUnit().router.seenAt)
	a.mu.Unlock()
	items := bigItems(30, 40, 41, 42, 43, 44, 45, 46, 47)
	for i := range items {
		items[i].Levels = []int{1}
	}
	if a.takeResolved(&client{ip: "10.0.0.1"}, items) {
		t.Fatal("check did not finish")
	}
	var rows []logstore.Sent
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		rows, _, _ = a.sent.Page(-1, 500)
		if slices.ContainsFunc(rows, func(s logstore.Sent) bool { return s.Why == "take" && s.Kind == "connect" }) {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("no connect rows in %+v", rows)
		}
	}
	slices.SortFunc(rows, func(x, y logstore.Sent) int { return int(x.Seq - y.Seq) })
	first := slices.IndexFunc(rows, func(s logstore.Sent) bool { return s.Why == "take" && s.Kind == "connect" })
	var checks []string
	for _, s := range rows {
		if s.Why == "check" {
			checks = append(checks, s.Kind)
			if s.Seq > rows[first].Seq {
				t.Fatalf("check row %+v after the first connect %+v", s, rows[first])
			}
		}
	}
	// 120 destinations are 2 dump answers, fewer than the take's 8 destinations on level 1.
	if !slices.Equal(checks, []string{"tallyDump"}) {
		t.Fatalf("check rows %v, want one tally dump", checks)
	}
}

// The router reports a destination, and the link drops. Another panel changes it during the outage. A take immediately after
// the link is back must read it, since the last report is from before.
func TestCheckReadsAgainAfterALinkDrop(t *testing.T) {
	a := newTestApp(t)
	f := newFakeRouter(t, a)
	f.msg(swp08.ExtTally(0, 0, 5, 1)) // the router reports 5 ← 1 now: fresh
	f.drop(errors.New("no reply from router"))
	f.mu.Lock()
	f.tally[[2]int{5, 0}] = 4 // another panel, during the outage
	f.dropped = false
	f.mu.Unlock()
	a.onUnitState(f.u, swp08.StateUp, nil) // up; the dump answers have not come yet
	e := routeOne(t, a, 7, 5, 1)
	if !e.OK {
		t.Fatalf("take %+v", e)
	}
	if n := f.sentFor("check"); n != 1 {
		t.Errorf("check reads after the link came back: %d, want 1", n)
	}
	if !equalPrev(e.Prev, [][2]int{{1, 4}}) {
		t.Errorf("Before is %v, the router had source 4 (wire) on level 1: Undo would send the wrong source", e.Prev)
	}
}

// The router changed a destination in silence and does not answer the check before take. The entry says which levels have
// a Before that was not read.
func TestEntryNamesTheLevelsNotRead(t *testing.T) {
	a := newTestApp(t)
	f := newFakeRouter(t, a)
	f.seed(5, 1, 0)
	f.mu.Lock()
	f.tally[[2]int{5, 0}] = 4 // not announced
	f.mu.Unlock()
	f.mute[5] = true
	pc := &client{ip: "10.0.0.1"}
	unread := a.takeResolved(pc, []routeReq{{ID: 1, Src: 7, Dst: 5, Levels: []int{1}}})
	es, _ := a.hist.Page(-1, 1)
	e := es[0]
	if !unread || !e.OK || !equalPrev(e.Prev, [][2]int{{1, 1}}) {
		t.Fatalf("set-up: unread %t, entry %+v", unread, e)
	}
	if !slices.Equal(e.Unread, []int{1}) {
		t.Errorf("unread %v, want level 1", e.Unread)
	}
	// An answer that comes before the next take makes Before known again.
	f.mute[5] = false
	if e := routeOne(t, a, 8, 5, 1); len(e.Unread) != 0 {
		t.Errorf("unread %v after the router answered", e.Unread)
	}
}
