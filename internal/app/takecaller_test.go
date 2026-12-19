package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// The take engine reads who a page is at each use: its name, its Rights and its step-in. These tests hold that for
// the page paths.

// stepInPage signs Ana in on a page of a and steps in as Bo.
func stepInPage(t *testing.T, a *App) *client {
	t.Helper()
	setFlags(t, a, "Ana", false, true)
	c := &client{ip: "10.0.0.1"}
	read := peerOf(a, c)
	a.Hi(c, "main", "")
	if err := a.UserUnlockAs(c, "Ana", "1234"); err != nil {
		t.Fatal(err)
	}
	if a.issueSession(c) == "" {
		t.Fatal("no token for Ana")
	}
	mustStepIn(t, a, c, read, "Bo", "567890")
	read()
	return c
}

// setUserRights changes the Rights of the user name, as a Settings save does. The PIN hash stays.
func setUserRights(t *testing.T, a *App, name string, edit func(*config.Rights)) {
	t.Helper()
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	_, nr, err := a.nextRuntime(func(cfg *config.Config) error {
		for i := range cfg.Users {
			if cfg.Users[i].Name == name {
				edit(&cfg.Users[i].Rights)
			}
		}
		return nil
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	a.rt.Store(nr)
	a.mu.Unlock()
}

// A page's Retry of a tie take during a step-in: each entry names the stepped-in user, and BrowserOf the user who
// stepped in.
func TestStepInPageTieRetryNamesBrowserOf(t *testing.T) {
	a, _, fb, _, hop := partialTie(t)
	dest := hop + 1
	fb.mu.Lock()
	fb.deaf = map[[2]int]bool{}
	fb.mu.Unlock()
	c := stepInPage(t, a)
	rs := takeResults(t, a, c, []routeReq{{ID: 7, Src: 5, Dst: 2, Levels: []int{1}, Router: "b2b2b2b2", Retry: &dest}})
	if len(rs) != 1 || rs[0].ID != 7 || !rs[0].OK {
		t.Fatalf("results %+v", rs)
	}
	es, _ := a.hist.Page(-1, 1)
	if len(es) != 1 || es[0].Retry == nil || es[0].Client != "Bo" || es[0].BrowserOf != "Ana" || es[0].Actor != nil {
		t.Fatalf("entries %+v, want the Retry by Bo (browser of Ana)", es)
	}
}

// A page's tieTake during a step-in: each entry names the stepped-in user, and BrowserOf the user who stepped in.
func TestStepInPageTieTakeNamesBrowserOf(t *testing.T) {
	a, _, _, _ := tieApp(t, nil)
	uidA := a.r().cfg.Routers[0].UID
	c := stepInPage(t, a)
	route := fmt.Sprintf(`[{"src":{"router":%q,"n":4},"dst":{"router":"b2b2b2b2","n":2},"levels":[1],"ties":[{"id":"t1","expect":{"router":%q,"n":3}}]}]`, uidA, uidA)
	if got := pageTieTake(t, a, c, 9, route); got.Status != http.StatusOK {
		t.Fatalf("%d %s", got.Status, got.Body)
	}
	es, _ := a.hist.Page(-1, 5)
	if len(es) != 2 {
		t.Fatalf("entries %+v", es)
	}
	for _, e := range es {
		if e.Client != "Bo" || e.BrowserOf != "Ana" || e.Actor != nil {
			t.Errorf("entry %d: client %q browserOf %q actor %+v, want Bo (browser of Ana)", e.ID, e.Client, e.BrowserOf, e.Actor)
		}
	}
}

// The Rights of a page are read at each use, also during one take. An edit that takes away the Protect right while
// the hops of a page's tieTake run applies to the Protect that comes after them.
func TestPageRightsLiveDuringTake(t *testing.T) {
	a, fa, fb, _ := tieProtectApp(t)
	uidA := a.r().cfg.Routers[0].UID
	setFlags(t, a, "Ana", true, false)
	c := tiePageClient(a)
	if err := a.UserUnlockAs(c, "Ana", "1234"); err != nil {
		t.Fatal(err)
	}
	arrived, open := gateConnects(fb)
	t.Cleanup(open)
	route := fmt.Sprintf(`[{"src":{"router":%q,"n":4},"dst":{"router":"b2b2b2b2","n":2},"levels":[1],"ties":[{"id":"t1","expect":{"router":%q,"n":3},"protect":true}]}]`, uidA, uidA)
	a.serveTieTake(c, &inMsg{T: "tieTake", ID: 4, Routes: json.RawMessage(route)})
	wait(t, "the connect of the last hop", arrived)
	off := false
	setUserRights(t, a, "Ana", func(r *config.Rights) { r.Protect = &off })
	open()
	var got tieTakeMsg
	for deadline := time.After(10 * time.Second); got.T != "tieTakeResult"; {
		select {
		case m := <-c.send:
			json.Unmarshal(m, &got)
		case <-deadline:
			t.Fatal("no tieTakeResult")
		}
	}
	if got.Status != http.StatusOK {
		t.Fatalf("%d %s", got.Status, got.Body)
	}
	var b tieProtectAnswer
	if err := json.Unmarshal(got.Body, &b); err != nil {
		t.Fatal(err)
	}
	if !b.OK || len(b.Protects) != 1 || b.Protects[0].OK || !strings.Contains(b.Protects[0].Error, "Protect is outside your Rights") {
		t.Fatalf("answer %s, want the take with its Protect refused", got.Body)
	}
	if hs := fa.holdsOn(10); len(hs) != 0 {
		t.Fatalf("holds %+v", hs)
	}
}

// A plain take of a page reads the sign-in of the page at each route, as a page's tieTake does. Routes beyond
// routeLimit start after the first ones end. The sign-in changes while the first routes wait. The entries of the
// first routes name Ana. The entry of the last route names Bo.
func TestPageNameLiveDuringPlainTake(t *testing.T) {
	a, fa, _, _ := tieProtectApp(t)
	setFlags(t, a, "Ana", true, false)
	setFlags(t, a, "Bo", true, false)
	c := tiePageClient(a)
	if err := a.UserUnlockAs(c, "Ana", "1234"); err != nil {
		t.Fatal(err)
	}
	var items []routeReq
	// Destinations 11 and up: the tie line of the app has dst 10, whose route would end at once and free its slot.
	for i := 1; i <= routeLimit+1; i++ {
		fa.seed(10+i, 1, 0)
		items = append(items, routeReq{ID: i, Src: 4, Dst: 10 + i, Levels: []int{1}, Router: fa.u.uid()})
	}
	// Hold every connect and signal when routeLimit of them wait: all those routes have their entries by then.
	gate, full := make(chan struct{}), make(chan struct{})
	var held atomic.Int32
	var opened sync.Once
	open := func() { opened.Do(func() { close(gate) }) }
	t.Cleanup(open)
	send := fa.u.sendMsg
	fa.u.sendMsg = func(m []byte, why swp08.Why) error {
		if m[0] != swp08.CmdExtConnect {
			return send(m, why)
		}
		if held.Add(1) == routeLimit {
			close(full)
		}
		go func() {
			<-gate
			send(m, why)
		}()
		return nil
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.take(c, items)
	}()
	wait(t, "the connects of the first routes", full)
	if err := a.UserUnlockAs(c, "Bo", "567890"); err != nil {
		t.Fatal(err)
	}
	open()
	wait(t, "the take", done)
	es, _ := a.hist.Page(-1, 20)
	if len(es) != len(items) {
		t.Fatalf("%d entries, want %d: %+v", len(es), len(items), es)
	}
	names := map[string]int{}
	for _, e := range es {
		names[e.Client]++
	}
	if names["Ana"] != routeLimit || names["Bo"] != 1 {
		t.Fatalf("entries by name %v, want %d by Ana and 1 by Bo", names, routeLimit)
	}
}

// The engine sends one result for each item through the caller's result. It does not hold mu then, so a result
// that locks mu does not stop the take.
func TestTakeResultWithoutMu(t *testing.T) {
	a := newTestApp(t)
	f := newFakeRouter(t, a)
	f.seed(5, 1, 0)
	uid := a.r().cfg.Routers[0].UID
	var mu sync.Mutex
	var ids []int
	var results []routeResult
	k := &caller{page: &client{ip: "10.0.0.1"}, result: func(rr routeResult) {
		a.mu.Lock()
		_ = len(a.clients)
		a.mu.Unlock()
		mu.Lock()
		ids = append(ids, rr.ID)
		results = append(results, rr)
		mu.Unlock()
	}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.takeAllowed(k, []routeReq{
			{ID: 1, Src: 7, Dst: 5, Levels: []int{1}, Router: uid},
			{ID: 2, Src: -1, Dst: 5, Levels: []int{1}, Router: uid},
			{ID: 3, Src: 1, Dst: 1, Levels: []int{1}, Router: "nope"},
		})
	}()
	wait(t, "the take", done)
	slices.Sort(ids)
	if !slices.Equal(ids, []int{1, 2, 3}) {
		t.Fatalf("results for items %v, want one each for 1, 2 and 3", ids)
	}
	mu.Lock()
	for _, rr := range results {
		if rr.ID == 1 && !rr.OK {
			t.Fatalf("item 1 %+v, want OK", rr)
		}
	}
	mu.Unlock()
	if f.sends() == 0 {
		t.Fatal("no message reached the router, want the real take path")
	}
}

// A stored result has its own Already: the result of a route has the same slice as its entry.
func TestStoredResultOwnsAlready(t *testing.T) {
	s := &resultStore{by: map[int]routeResult{}}
	already := []int{1, 2}
	s.add(routeResult{ID: 3, Already: already})
	already[0] = 9
	if rr, ok := s.get(3); !ok || !slices.Equal(rr.Already, []int{1, 2}) {
		t.Fatalf("stored %+v %v, want Already [1 2]", rr, ok)
	}
}

// A page's tieTake is a take of the page. It runs when the API take cap is full, and it holds no slot of the cap.
func TestPageTieTakeSkipsTakeCap(t *testing.T) {
	a, _, _, _ := tieApp(t, func(c *config.Config) { c.API.TakeCap = 1 })
	uidA := a.r().cfg.Routers[0].UID
	if !a.apiS.takeStart(1) {
		t.Fatal("the cap is full before the test")
	}
	defer a.apiS.takeEnd()
	c := tiePageClient(a)
	route := fmt.Sprintf(`[{"src":{"router":%q,"n":4},"dst":{"router":"b2b2b2b2","n":2},"levels":[1],"ties":[{"id":"t1","expect":{"router":%q,"n":3}}]}]`, uidA, uidA)
	if got := pageTieTake(t, a, c, 5, route); got.Status != http.StatusOK {
		t.Fatalf("%d %s, want the take to run with the cap full", got.Status, got.Body)
	}
	a.apiS.mu.Lock()
	in := a.apiS.inflight
	a.apiS.mu.Unlock()
	if in != 1 {
		t.Fatalf("%d API takes in flight, want only the one of the test", in)
	}
	if es, _ := a.hist.Page(-1, 5); len(es) != 2 {
		t.Fatalf("entries %+v, want the hop and the destination", es)
	}
}
