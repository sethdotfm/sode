package app

import (
	"slices"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

// inFlight registers a take of src to destination 5, level 1, whose connect is on its way.
func inFlight(t *testing.T, a *App, src int) *waiter {
	t.Helper()
	w, err := planRoute(a.r(), a.firstUnit(), routeReq{Src: src, Dst: 5, Levels: []int{1}})
	if err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	w.ext = a.firstUnit().ext
	w.register()
	return w
}

// Two operators take the same source at one moment, and a third take comes between them. The router then answers the
// same route two times, and each answer is Sode's own.
func TestTwoTakesOfOneRouteAreNoExternal(t *testing.T) {
	for _, first := range []string{"in flight", "recorded"} {
		a := newTestApp(t)
		a.onUnitMsg(a.firstUnit(), swp08.ExtTally(0, 0, 5, 1))
		ana, _, bo := inFlight(t, a, 7), inFlight(t, a, 8), inFlight(t, a, 7)
		a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 7))
		if first == "recorded" {
			ana.unregister(&a.mu, 1)
		}
		a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 8))
		a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 7))
		bo.unregister(&a.mu, 2)
		endBurst(a)
		if es, _ := a.hist.Page(-1, 5); len(es) != 0 {
			t.Fatalf("first take %s: Sode's own answer is an External: %+v", first, es[0])
		}
		// The keys are used up: the same route made elsewhere is an External again.
		a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 1))
		endBurst(a)
		a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 7))
		endBurst(a)
		if n := a.hist.Len(); n != 2 {
			t.Fatalf("first take %s: two changes made elsewhere gave %d entries", first, n)
		}
	}
}

// With no change between two takes of one route, the router answers only the first. The key of the second must not
// wait for long, or it hides a change made elsewhere.
func TestSecondTakeWithNoAnswerHoldsItsKeyShortly(t *testing.T) {
	a := newTestApp(t)
	a.onUnitMsg(a.firstUnit(), swp08.ExtTally(0, 0, 5, 1))
	ana, bo := inFlight(t, a, 7), inFlight(t, a, 7)
	a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 7))
	ana.unregister(&a.mu, 1)
	bo.unregister(&a.mu, 2)
	a.mu.Lock()
	until, ok := a.firstUnit().ext.own[ownKey{5, 0, 7}]
	a.mu.Unlock()
	if ok && time.Until(until) > sharedKeyFor {
		t.Fatalf("the key of the second take waits %v", time.Until(until))
	}
}

// A take that fails gives up its own key only, not that of another take of the same route.
func TestFailedTakeKeepsTheKeyOfTheOther(t *testing.T) {
	a := newTestApp(t)
	a.onUnitMsg(a.firstUnit(), swp08.ExtTally(0, 0, 5, 1))
	ana := inFlight(t, a, 7)
	inFlight(t, a, 7)
	a.mu.Lock()
	ana.levels[0].unsent = true
	a.mu.Unlock()
	ana.unregister(&a.mu, 1)
	a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 7))
	endBurst(a)
	if es, _ := a.hist.Page(-1, 5); len(es) != 0 {
		t.Fatalf("the answer to the other take is an External: %+v", es[0])
	}
}

// A take waits in the queue for a level that is already on its source. Another take changes the level first, so the
// connect of the first take does change it back. That answer is Sode's own too.
func TestQueuedTakeOfTheRouteOfNowIsNoExternal(t *testing.T) {
	for _, confirmed := range []bool{false, true} {
		queuedTake(t, confirmed)
	}
}

// confirmed: the answer to an interrogate of another take confirmed the level, with the connect still in the queue.
func queuedTake(t *testing.T, confirmed bool) {
	t.Helper()
	a := newTestApp(t)
	a.onUnitMsg(a.firstUnit(), swp08.ExtTally(0, 0, 5, 7))
	bo := inFlight(t, a, 8)
	ana, err := planRoute(a.r(), a.firstUnit(), routeReq{Src: 7, Dst: 5, Levels: []int{1}})
	if err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	ana.ext, ana.levels[0].same = a.firstUnit().ext, true
	ana.register()
	a.mu.Unlock()
	if confirmed {
		a.onUnitMsg(a.firstUnit(), swp08.ExtTally(0, 0, 5, 7))
	}
	a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 8))
	bo.unregister(&a.mu, 1)
	a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 7))
	ana.unregister(&a.mu, 2)
	endBurst(a)
	if es, _ := a.hist.Page(-1, 5); len(es) != 0 {
		t.Fatalf("confirmed %t: Sode's own answer is an External: %+v", confirmed, es[0])
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if n := len(a.firstUnit().ext.own); n != 0 {
		t.Fatalf("%d keys left", n)
	}
}

// Ana's answer came, so her take has no part in the key when it ends. The key that is left is Bo's.
func TestEndOfAnAnsweredTakeKeepsTheKeyOfTheOther(t *testing.T) {
	a := newTestApp(t)
	a.onUnitMsg(a.firstUnit(), swp08.ExtTally(0, 0, 5, 7))
	ana, err := planRoute(a.r(), a.firstUnit(), routeReq{Src: 7, Dst: 5, Levels: []int{1}})
	if err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	ana.ext, ana.levels[0].same = a.firstUnit().ext, true
	ana.register()
	a.mu.Unlock()
	a.onUnitMsg(a.firstUnit(), swp08.ExtTally(0, 0, 5, 7)) // a re-read confirms Ana's level: already there
	inFlight(t, a, 8)
	a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 8))
	inFlight(t, a, 7) // Bo
	a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 7))
	ana.unregister(&a.mu, 1)
	inFlight(t, a, 9)
	a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 9))
	a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 7))
	endBurst(a)
	if es, _ := a.hist.Page(-1, 5); len(es) != 0 {
		t.Fatalf("the answer to Bo's take is an External: %+v", es[0])
	}
}

// orders gives each order of n takes.
func orders(n int) [][]int {
	if n == 0 {
		return [][]int{nil}
	}
	var out [][]int
	for _, o := range orders(n - 1) {
		for i := 0; i <= len(o); i++ {
			out = append(out, slices.Insert(slices.Clone(o), i, n-1))
		}
	}
	return out
}

// Many takes of one route get one answer when nothing comes between them. When the last of them ends, in any order, no
// key waits for long. Else changes at a router panel are not in History.
func TestManyTakesOfOneRouteHideNoPanelChange(t *testing.T) {
	k := ownKey{5, 0, 7}
	for n := 2; n <= 4; n++ {
		for _, order := range orders(n) {
			for _, failed := range []int{-1, 0, n - 1} { // the link refused the connect of this take
				a := newTestApp(t)
				a.onUnitMsg(a.firstUnit(), swp08.ExtTally(0, 0, 5, 1))
				var ws []*waiter
				for range n {
					ws = append(ws, inFlight(t, a, 7))
				}
				if failed >= 0 {
					a.mu.Lock()
					ws[failed].levels[0].unsent = true
					a.mu.Unlock()
				}
				a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, 7))
				for _, i := range order {
					ws[i].unregister(&a.mu, i)
				}
				a.mu.Lock()
				if until, ok := a.firstUnit().ext.own[k]; ok {
					if d := time.Until(until); d > sharedKeyFor {
						t.Fatalf("%d takes, ends %v, failed %d: the key waits %v", n, order, failed, d)
					}
					a.firstUnit().ext.own[k] = time.Now().Add(-time.Millisecond) // that time is over
				}
				a.mu.Unlock()
				for i, src := range []int{1, 7, 1, 7} {
					a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 5, src))
					endBurst(a)
					if got := a.hist.Len(); got != i+1 {
						t.Fatalf("%d takes, ends %v, failed %d: %d panel changes gave %d entries", n, order, failed, i+1, got)
					}
				}
			}
		}
	}
}
