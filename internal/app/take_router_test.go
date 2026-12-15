package app

import (
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// secondRouter gives a with a second router unit, B, and a fake router on its link. The first router keeps its
// default timers, so a take that waits on them would take seconds.
func secondRouter(t *testing.T) (a *App, first, second *fakeRouter, u *routerUnit) {
	t.Helper()
	a = newTestApp(t, func(c *config.Config) {
		c.Routers = append(c.Routers[:1:1], []config.Router{moreRouter("B", "Second", "10.0.0.9:8910", 3)}...)
	})
	first = newFakeRouter(t, a)
	a.firstUnit().checkTimeout, a.firstUnit().routeTimeout, a.firstUnit().routeGrace = defaultCheckTimeout, defaultRouteTimeout, defaultRouteGrace
	second, u = addFakeUnit(t, a, a.r().cfg.Routers[1])
	return a, first, second, u
}

// A take names its router: the check, the connects, the waiter, the own keys and the timers are that router's.
func TestTakeUsesItsRouter(t *testing.T) {
	a, first, second, u := secondRouter(t)
	wire := a.r().levelsOf(a.r().cfg.Routers[0].UID).byUI[1].Wire
	a.takeResolved(&client{ip: "10.0.0.1"}, []routeReq{{ID: 1, Src: 4, Dst: 2, Levels: []int{1}, Router: u.uid()}})
	if n := first.sends(); n != 0 {
		t.Fatalf("the first router got %d messages", n)
	}
	second.mu.Lock()
	got := second.tally[[2]int{2, wire}]
	second.mu.Unlock()
	if got != 4 {
		t.Fatalf("second router tally %v", second.tally)
	}
	es, _ := a.hist.Page(-1, 1)
	if len(es) != 1 || !es[0].OK || es[0].Router != u.uid() || es[0].RouterTitle != "Second" {
		t.Fatalf("entry %+v", es)
	}
	a.mu.Lock()
	// The Connected used up the own key in the second router's tracker, so it is the take's, not an External.
	tally, own, causes, firstTally := u.router.tally[2][1], len(u.ext.own), len(u.ext.causes), len(a.firstUnit().router.tally)
	waiting := len(u.waiters) + len(a.firstUnit().waiters)
	a.mu.Unlock()
	if tally != 4 || own != 0 || causes != 1 || firstTally != 0 || waiting != 0 {
		t.Errorf("second tally %d, own keys %d, causes %d, first tally %d, waiters %d", tally, own, causes, firstTally, waiting)
	}

	// The second router never answers: its short timers end the take, not the first router's 3 s.
	second.mu.Lock()
	second.ignore[3] = true
	second.mu.Unlock()
	start := time.Now()
	a.takeResolved(&client{ip: "10.0.0.1"}, []routeReq{{ID: 2, Src: 4, Dst: 3, Levels: []int{1}, Router: u.uid()}})
	if d := time.Since(start); d > time.Second {
		t.Errorf("the take waited %v: not the second router's timers", d)
	}
	if es, _ := a.hist.Page(-1, 1); len(es) != 1 || es[0].OK {
		t.Errorf("silent router: entry %+v", es)
	}
}

// A route on a router that Sode does not have is refused and sends nothing.
func TestTakeOnUnknownRouterRefused(t *testing.T) {
	a := newTestApp(t)
	f := newFakeRouter(t, a)
	if unread := a.takeResolved(&client{ip: "10.0.0.1"}, []routeReq{{ID: 1, Src: 4, Dst: 2, Levels: []int{1}, Router: "b0b0b0b0"}}); unread {
		t.Error("unread with nothing read")
	}
	if n := f.sends(); n != 0 {
		t.Errorf("sent %d messages", n)
	}
	if es, _ := a.hist.Page(-1, 1); len(es) != 0 {
		t.Errorf("entries %+v", es)
	}
}

// A Communication Log row for a message names the router it went to, with that router's names.
func TestLogRowUsesItsRouter(t *testing.T) {
	a, _, _, u := secondRouter(t)
	a.mu.Lock()
	u.router.dstNames[2] = "B MON 2"
	a.firstUnit().router.dstNames[2] = "A MON 2"
	a.mu.Unlock()
	e := a.describe(swp08.TxEvent{Msg: swp08.ExtConnect(0, 0, 2, 4), Why: swp08.Why{Reason: swp08.ReasonTake, Router: u.uid()}})
	if e.Router != u.uid() || e.DstName != "B MON 2" {
		t.Errorf("row router %q dst name %q", e.Router, e.DstName)
	}
}

// After a save removes router B, nothing of B goes to the first router. An Undo or a route of B is refused. A late
// entry of B keeps B's UID, so the page offers no Redo of it.
func TestRemovedRouterNeverFallsToFirst(t *testing.T) {
	a, first, _, u := secondRouter(t)
	ub := u.uid()
	c := &client{ip: "10.0.0.1"}
	a.takeResolved(c, []routeReq{{ID: 1, Src: 4, Dst: 2, Levels: []int{1}, Router: ub}})
	es, _ := a.hist.Page(-1, 1)
	if len(es) != 1 || es[0].Router != ub {
		t.Fatalf("entry %+v", es)
	}
	id := es[0].ID
	if err := a.commit(func(c *config.Config) error { c.Routers = c.Routers[:1]; return nil }, commitOpts{}); err != nil {
		t.Fatal(err)
	}
	r := a.r()
	if rc := r.routerOf(ub); rc.UID != ub || rc.Address != "" {
		t.Errorf("routerOf of removed B: %+v", rc)
	}
	if _, err := r.levelsOf(ub).typed([]int{1}); err == nil {
		t.Error("levelsOf of removed B allows level 1")
	}
	a.takeResolved(c, []routeReq{{ID: 2, Src: 4, Dst: 2, Levels: []int{1}, Router: ub}})
	a.takeResolved(c, []routeReq{{ID: 3, Src: 1, Dst: 2, Levels: []int{1}, Undo: &id}})
	if n := first.sends(); n != 0 {
		t.Errorf("the first router got %d messages for routes of B", n)
	}
	a.record(&logstore.Entry{Router: ub, Src: 4, Dst: 2, Levels: []int{1}, OK: true})
	if es, _ := a.hist.Page(-1, 1); len(es) != 1 || es[0].Router != ub {
		t.Errorf("late entry of B: %+v", es)
	}
}
