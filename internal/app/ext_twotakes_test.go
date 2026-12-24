package app

import (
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
