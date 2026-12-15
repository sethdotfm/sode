package app

import (
	"testing"
)

// pageTieRetry gives the steps of a page's tie Retry IDs below zero and keeps a tap for each (stepTaps). A page
// chooses its own item IDs, so the result of an item must never go to a tap, whatever its ID.

// The page sends a Retry of a tie take with item ID -1. The first step of a Retry on a new App gets ID -1 too.
// pageTieRetry sends the result of the item before it removes its taps, so the tap takes that result and the page
// gets no answer.
func TestPageRetryItemIDOfFirstStepStillGetsItsResult(t *testing.T) {
	a, _, fb, _, hop := partialTie(t)
	dest := hop + 1
	fb.mu.Lock()
	fb.deaf = map[[2]int]bool{}
	fb.mu.Unlock()
	if n := a.stepTaps.seq.Load(); n != 0 {
		t.Fatalf("seq %d, want 0: the first step must get ID -1", n)
	}
	c := pageClient(a)
	rs := takeResults(t, a, c, []routeReq{{ID: -1, Src: 5, Dst: 2, Levels: []int{1}, Router: "b2b2b2b2", Retry: &dest}})
	// The Retry ran: its entry is in History.
	if es, _ := a.hist.Page(-1, 1); len(es) != 1 || es[0].Retry == nil || *es[0].Retry != dest || !es[0].OK {
		t.Fatalf("no Retry entry: %+v", es)
	}
	if len(rs) != 1 || rs[0].ID != -1 {
		t.Errorf("the page got results %+v for its Retry item -1, want one.", rs)
	}
}

// While a page's tie Retry waits for its step (ID -1), the same page sends a plain take with item ID -1. That
// item's result goes to the Retry's tap, so the page never gets it.
func TestPlainItemIDBelowZeroNotTakenByOtherRetry(t *testing.T) {
	a, _, fb, _, hop := partialTie(t)
	dest := hop + 1
	fb.mu.Lock()
	fb.deaf = map[[2]int]bool{}
	fb.mu.Unlock()
	arrived, open := gateConnects(fb)
	t.Cleanup(open)
	c := pageClient(a)
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.take(c, []routeReq{{ID: 7, Src: 5, Dst: 2, Levels: []int{1}, Router: "b2b2b2b2", Retry: &dest}})
	}()
	wait(t, "the connect of the Retry's step", arrived)
	if _, ok := a.stepTaps.m.Load(stepTap{c, -1}); !ok {
		t.Fatal("no tap for step -1 while the Retry waits")
	}
	// A router that Sode does not have: byRouter answers at once with "unknown router".
	a.take(c, []routeReq{{ID: -1, Src: 1, Dst: 1, Levels: []int{1}, Router: "nope"}})
	open()
	wait(t, "the Retry", done)
	rs := takeResults(t, a, c, nil)
	var ids []int
	for _, r := range rs {
		ids = append(ids, r.ID)
	}
	got7, gotMinus1 := false, false
	for _, id := range ids {
		got7 = got7 || id == 7
		gotMinus1 = gotMinus1 || id == -1
	}
	if !got7 {
		t.Fatalf("no result for the Retry item 7: %v", ids)
	}
	if !gotMinus1 {
		t.Errorf("the page got results for items %v, want 7 and -1.", ids)
	}
}

// A page gets exactly one takeResult for each item, for IDs above zero, zero and below zero.
func TestPageGetsOneResultForEachItemID(t *testing.T) {
	a, _, _, _, _ := partialTie(t)
	c := pageClient(a)
	var items []routeReq
	for _, id := range []int{3, 0, -4} {
		items = append(items, routeReq{ID: id, Src: 1, Dst: 1, Levels: []int{1}, Router: "nope"})
	}
	rs := takeResults(t, a, c, items)
	if len(rs) != len(items) {
		t.Fatalf("got %d results, want %d: %+v", len(rs), len(items), rs)
	}
	for i, r := range rs {
		if r.ID != items[i].ID {
			t.Errorf("result %d has ID %d, want %d", i, r.ID, items[i].ID)
		}
	}
}
