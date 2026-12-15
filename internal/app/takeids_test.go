package app

import (
	"slices"
	"testing"
)

// A page chooses its own item IDs. The results of the steps of a page's tie Retry go to that Retry. The result of
// an item must never go there, whatever its ID.

// The page sends a Retry of a tie take with item ID -1. The page gets one result for it.
func TestPageRetryItemIDOfFirstStepStillGetsItsResult(t *testing.T) {
	a, _, fb, _, hop := partialTie(t)
	dest := hop + 1
	fb.mu.Lock()
	fb.deaf = map[[2]int]bool{}
	fb.mu.Unlock()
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

// While a page's tie Retry waits for its step, the same page sends a plain take with item ID -1. The page gets the
// result of that item.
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
	slices.Sort(ids)
	if !slices.Equal(ids, []int{-1, 7}) {
		t.Errorf("the page got results for items %v, want one each for -1 and 7.", ids)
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
