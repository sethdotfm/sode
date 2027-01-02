package app

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// ints: Rights levels of the one router; Normalize fills the router.
func ints(v ...int) config.RouterLevels { return config.RouterLevels{"": v} }

// rightsApp is userApp with Ana's rights set and a fake router.
func rightsApp(t *testing.T, r config.Rights) (*App, *fakeRouter, *client) {
	t.Helper()
	a := userApp(t, false)
	f := newFakeRouter(t, a)
	cfg := a.r().cfg
	for i := range cfg.Users {
		if cfg.Users[i].Name == "Ana" {
			cfg.Users[i].Rights = r
		}
	}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return a, f, rightsSignedIn(t, a, "Ana")
}

func takeResults(t *testing.T, a *App, c *client, items []routeReq) []routeResult {
	t.Helper()
	a.take(c, items)
	return sentResults(c)
}

// sentResults reads the takeResults that c got until none comes for a short time.
func sentResults(c *client) []routeResult {
	var out []routeResult
	for {
		select {
		case b := <-c.send:
			var r routeResult
			if json.Unmarshal(b, &r) == nil && r.T == "takeResult" {
				out = append(out, r)
			}
		case <-time.After(50 * time.Millisecond):
			return out
		}
	}
}

func allFailed(t *testing.T, rs []routeResult, n int, want string) {
	t.Helper()
	if len(rs) != n {
		t.Fatalf("results %+v, want %d", rs, n)
	}
	for _, r := range rs {
		if r.OK || !strings.Contains(r.Err, want) || r.Entry != nil {
			t.Fatalf("result %+v, want failure with %q and no entry", r, want)
		}
	}
}

func TestRightsRefuseWholeTake(t *testing.T) {
	a, f, c := rightsApp(t, config.Rights{Dsts: nums(5)})
	defer startLog(t, a)()
	f.seed(5, 1, 0, 1, 2)
	n := f.sends()
	rs := takeResults(t, a, c, []routeReq{
		{ID: 1, Src: 7, Dst: 5, Levels: []int{1}},
		{ID: 2, Src: 7, Dst: 6, Levels: []int{1}},
	})
	allFailed(t, rs, 2, "destination 7")
	if f.sends() != n {
		t.Fatal("something was sent for a refused take")
	}
	if a.hist.Len() != 0 {
		t.Fatalf("history has %d entries", a.hist.Len())
	}
	rows := waitLogged(t, a, 1)
	e := rows[len(rows)-1]
	if e.Kind != kindAPI || e.By != "Ana" || e.Why != "take" || e.Result != "refused" || !strings.Contains(e.Err, "destination 7") {
		t.Fatalf("row %+v", e)
	}
	leftovers(t, a)
}

func TestRightsAllowInside(t *testing.T) {
	a, f, c := rightsApp(t, config.Rights{Sources: nums(7), Dsts: nums(5), Levels: ints(1)})
	f.seed(5, 1, 0)
	rs := takeResults(t, a, c, []routeReq{{ID: 1, Src: 7, Dst: 5, Levels: []int{1}}})
	if len(rs) != 1 || !rs[0].OK {
		t.Fatalf("results %+v", rs)
	}
}

func TestRightsEachKind(t *testing.T) {
	for name, tc := range map[string]struct {
		r    config.Rights
		want string
	}{
		"source": {config.Rights{Sources: nums(1)}, "source 8"},
		"level":  {config.Rights{Levels: ints(1)}, "level"},
		"none":   {config.Rights{Dsts: nums()}, "destination 6"},
	} {
		t.Run(name, func(t *testing.T) {
			a, f, c := rightsApp(t, tc.r)
			n := f.sends()
			rs := takeResults(t, a, c, []routeReq{{ID: 1, Src: 7, Dst: 5, Levels: []int{1, 2}}})
			allFailed(t, rs, 1, tc.want)
			if f.sends() != n {
				t.Fatal("sent")
			}
		})
	}
}

func TestRightsPreset(t *testing.T) {
	items := func(preset string, dst int) []routeReq {
		return []routeReq{{ID: 1, Src: 7, Dst: dst, Levels: []int{1}, Preset: preset, PresetID: "id-" + preset}}
	}
	a, f, c := rightsApp(t, config.Rights{Dsts: nums(5), Presets: &[]string{"id-Show"}})
	f.seed(5, 1, 0)
	allFailed(t, takeResults(t, a, c, items("Other", 5)), 1, `preset "Other"`)
	allFailed(t, takeResults(t, a, c, items("Show", 6)), 1, "destination 7")
	if rs := takeResults(t, a, c, items("Show", 5)); len(rs) != 1 || !rs[0].OK {
		t.Fatalf("allowed preset: %+v", rs)
	}
}

func TestRightsUndoSkipsBeforeSource(t *testing.T) {
	a, f, c := rightsApp(t, config.Rights{Sources: nums(7), Dsts: nums(5)})
	f.seed(5, 1, 0)
	a.record(&logstore.Entry{Src: 7, Dst: 5, Levels: []int{1}, Prev: [][2]int{{1, 1}}, OK: true})
	undo := 0
	// Undo restores source 1, which is outside the rights.
	if rs := takeResults(t, a, c, []routeReq{{ID: 1, Src: 1, Dst: 5, Levels: []int{1}, Undo: &undo}}); len(rs) != 1 || !rs[0].OK {
		t.Fatalf("undo: %+v", rs)
	}
	allFailed(t, takeResults(t, a, c, []routeReq{{ID: 2, Src: 1, Dst: 5, Levels: []int{1}}}), 1, "source 2")
	retry := 0
	allFailed(t, takeResults(t, a, c, []routeReq{{ID: 3, Src: 1, Dst: 5, Levels: []int{1}, Retry: &retry}}), 1, "source 2")
	// Undo still checks the destination.
	allFailed(t, takeResults(t, a, c, []routeReq{{ID: 4, Src: 7, Dst: 6, Levels: []int{1}, Undo: &undo}}), 1, "destination 7")
}

// The undo tag comes from the browser, so it only skips the source check for the route the
// entry really had before.
func TestRightsForgedUndoTagStillChecksSource(t *testing.T) {
	a, f, c := rightsApp(t, config.Rights{Sources: nums(7), Dsts: nums(5)})
	f.seed(5, 1, 0)
	a.record(&logstore.Entry{Src: 7, Dst: 5, Levels: []int{1}, Prev: [][2]int{{1, 1}}, OK: true})
	id, missing := 0, 12345
	for name, it := range map[string]routeReq{
		"other source":  {Src: 3, Dst: 5, Levels: []int{1}, Undo: &id},
		"other level":   {Src: 1, Dst: 5, Levels: []int{2}, Undo: &id},
		"other dst":     {Src: 1, Dst: 6, Levels: []int{1}, Undo: &id},
		"unknown entry": {Src: 1, Dst: 5, Levels: []int{1}, Undo: &missing},
	} {
		t.Run(name, func(t *testing.T) {
			n := f.sends()
			it.ID = 1
			rs := takeResults(t, a, c, []routeReq{it})
			if len(rs) != 1 || rs[0].OK {
				t.Fatalf("forged undo went through: %+v", rs)
			}
			if f.sends() != n {
				t.Fatal("sent")
			}
		})
	}
}

func TestRightsGuestApplyToSignedOutBrowser(t *testing.T) {
	a, f, _ := rightsApp(t, config.Rights{})
	cfg := a.r().cfg
	cfg.GuestRights = config.Rights{Dsts: nums(5)}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	c := &client{ip: "10.0.0.2", send: make(chan []byte, 8)}
	register(a, c)
	n := f.sends()
	allFailed(t, takeResults(t, a, c, []routeReq{{ID: 1, Src: 7, Dst: 6, Levels: []int{1}}}), 1, "destination 7")
	if f.sends() != n {
		t.Fatal("sent")
	}
}

func TestRightsNativeFireRefusedBeforeStaging(t *testing.T) {
	a, f := nativeApp(t, 3)
	cfg := a.r().cfg
	cfg.GuestRights = config.Rights{Dsts: nums(1, 2)}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	c := &client{ip: "10.0.0.2", send: make(chan []byte, 8)}
	register(a, c)
	rs := takeResults(t, a, c, []routeReq{
		{ID: 1, Src: 7, Dst: 1, Levels: []int{1}},
		{ID: 2, Src: 7, Dst: 9, Levels: []int{1}},
	})
	allFailed(t, rs, 2, "destination 10")
	if f.sends() != 0 {
		t.Fatalf("%d messages sent, none expected (no salvo clear, stage or Go)", f.sends())
	}
}

// An API caller brings its own actor and rights; the take labels History with the actor.
func TestRightsAPICaller(t *testing.T) {
	a := newTestApp(t)
	f := newFakeRouter(t, a)
	f.seed(5, 1, 0)
	act := Actor{Kind: actorClient, Name: "PanelsBot", Key: "Panel 43"}
	cl := &apiCtx{Actor: act, Rights: config.Rights{Dsts: nums(5)}, IP: "10.0.0.3"}
	// As the page path runs a take (routersOfTake; the API resolves with routeUnits): the routers resolved, the rights check, then the take. Each result
	// goes to a store by ID.
	take := func(items []routeReq) []routeResult {
		store := &resultStore{by: map[int]routeResult{}}
		k := apiTakeCaller(cl, store.add)
		items = a.routersOfTake(k, items)
		if a.rightsPass(a.r(), k, items) == "" {
			a.takeAllowed(k, items)
		}
		var out []routeResult
		for _, it := range items {
			if rr, ok := store.get(it.ID); ok {
				out = append(out, rr)
			}
		}
		return out
	}
	allFailed(t, take([]routeReq{{ID: 1, Src: 7, Dst: 6, Levels: []int{1}}}), 1, "destination 7")
	rs := take([]routeReq{{ID: 2, Src: 7, Dst: 5, Levels: []int{1}}})
	if len(rs) != 1 || !rs[0].OK {
		t.Fatalf("results %+v", rs)
	}
	es, _ := a.hist.Page(-1, 1)
	if len(es) != 1 || es[0].Client != "PanelsBot (Panel 43)" || es[0].Actor == nil || es[0].Actor.Key != "Panel 43" {
		t.Fatalf("entry %+v", es)
	}
}

// A browser take of many routes uses the same path as the API: same failed result per item, same row.
func TestRightsBrowserBatchParity(t *testing.T) {
	a, f, c := rightsApp(t, config.Rights{Dsts: nums(5)})
	defer startLog(t, a)()
	n := f.sends()
	a.serveTake(c, &inMsg{Items: []routeReq{
		{ID: 1, Src: 7, Dst: 6, Levels: []int{1}},
		{ID: 2, Src: 7, Dst: 7, Levels: []int{1}},
	}})
	var rs []routeResult
	for len(rs) < 2 {
		select {
		case b := <-c.send:
			var r routeResult
			if json.Unmarshal(b, &r) == nil && r.T == "takeResult" {
				rs = append(rs, r)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("results %+v", rs)
		}
	}
	allFailed(t, rs, 2, "destination 7")
	if f.sends() != n {
		t.Fatal("sent")
	}
	var api *logstore.Sent
	for _, e := range waitLogged(t, a, 2) {
		if e.Kind == kindAPI {
			api = &e
		}
	}
	if api == nil || api.By != "Ana" || api.Result != "refused" || api.Why != "take" {
		t.Fatalf("rows %+v", logged(t, a))
	}
}

// A hidden caller's refusal says what kind is outside the rights and never the number.
func TestRightsRefusalHidesNumbersFromHiddenCaller(t *testing.T) {
	a, _, _ := rightsApp(t, config.Rights{})
	rt := a.r()
	uid := rt.cfg.Routers[0].UID
	hidden := config.Rights{Sources: nums(1), Dsts: nums(5), Presets: &[]string{"id-Show"}, Visibility: config.VisHidden}
	for name, it := range map[string]routeReq{
		"source":      {Src: 42, Dst: 5, Levels: []int{1}, Router: uid},
		"destination": {Src: 1, Dst: 41, Levels: []int{1}, Router: uid},
		"preset":      {Src: 1, Dst: 5, Levels: []int{1}, Preset: "Secret mix", Router: uid},
	} {
		msg := a.outsideRights(rt, hidden, []routeReq{it})
		if msg == "" || strings.ContainsAny(msg, "0123456789") || strings.Contains(msg, "Secret") {
			t.Errorf("%s: %q names a hidden thing", name, msg)
		}
	}
	readOnly := hidden
	readOnly.Visibility = ""
	if msg := a.outsideRights(rt, readOnly, []routeReq{{Src: 42, Dst: 5, Levels: []int{1}, Router: uid}}); !strings.Contains(msg, "source 43") {
		t.Errorf("read-only caller: %q", msg)
	}
}

// A take item with an undo tag that does not restore its entry is a plain take. Its entry is no Undo, so the named
// entry stays not undone.
func TestUndoTagRecordedOnlyWhenItRestores(t *testing.T) {
	a, f, c := rightsApp(t, config.Rights{})
	f.seed(5, 3, a.r().levelsOf(a.r().cfg.Routers[0].UID).byUI[1].Wire)
	rs := takeResults(t, a, c, []routeReq{{ID: 1, Src: 1, Dst: 5, Levels: []int{1}}})
	if len(rs) != 1 || rs[0].Entry == nil {
		t.Fatalf("take %+v", rs)
	}
	id := *rs[0].Entry
	takeResults(t, a, c, []routeReq{{ID: 2, Src: 2, Dst: 6, Levels: []int{1}, Undo: &id}})
	es, _ := a.hist.Page(-1, 1)
	if es[0].Dst != 6 || es[0].Undo != nil {
		t.Errorf("unrelated take recorded as an Undo: %+v", es[0])
	}
	e, _ := a.hist.Get(id)
	if len(e.Prev) != 1 || e.Prev[0][1] != 3 {
		t.Fatalf("prev %v", e.Prev)
	}
	takeResults(t, a, c, []routeReq{{ID: 3, Src: 3, Dst: 5, Levels: []int{1}, Undo: &id}})
	es, _ = a.hist.Page(-1, 1)
	if es[0].Undo == nil || *es[0].Undo != id {
		t.Errorf("real Undo not recorded: %+v", es[0])
	}
}

// The retry tag comes from the browser. On another route it would mark a failed entry Resolved.
func TestRetryTagOnAnotherRouteIsDropped(t *testing.T) {
	a := newTestApp(t)
	f := newFakeRouter(t, a)
	f.seed(5, 1, 0)
	f.seed(6, 1, 0)
	f.ignore[5] = true
	failed := routeOne(t, a, 7, 5, 1)
	if failed.OK {
		t.Fatalf("set-up: %+v", failed)
	}
	id := failed.ID
	a.takeResolved(&client{ip: "10.0.0.1"}, []routeReq{{ID: 2, Src: 9, Dst: 6, Levels: []int{1}, Retry: &id}})
	es, _ := a.hist.Page(-1, 1)
	e := es[0]
	if e.Dst != 6 || !e.OK {
		t.Fatalf("set-up: %+v", e)
	}
	if e.Retry != nil {
		t.Errorf("entry #%d (source 10 to destination 7) is recorded as the retry of #%d (source 8 to destination 6)", e.ID, *e.Retry)
	}
	// The same route keeps its tag.
	f.ignore[5] = false
	a.takeResolved(&client{ip: "10.0.0.1"}, []routeReq{{ID: 3, Src: 7, Dst: 5, Levels: []int{1}, Retry: &id}})
	if es, _ = a.hist.Page(-1, 1); es[0].Retry == nil || *es[0].Retry != id {
		t.Errorf("the Retry of #%d has no tag: %+v", id, es[0])
	}
}

// web/test/rightsrouters.test.mjs reads the same cases for planOutside.
func TestRightsMatchThePage(t *testing.T) {
	b, err := os.ReadFile("../../web/test/rights_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cs struct {
		Routers []string
		Cases   []struct {
			Name   string
			Rights config.Rights
			Route  struct {
				Router, Preset string
				Src, Dst       int
				Levels         []int
			}
			Refused string
		}
	}
	if err := json.Unmarshal(b, &cs); err != nil || len(cs.Cases) == 0 {
		t.Fatalf("%d cases: %v", len(cs.Cases), err)
	}
	a := newTestApp(t, func(c *config.Config) {
		r := c.Routers[0]
		c.Routers[0].UID, c.Routers[0].Prefix = cs.Routers[0], "A"
		r.UID, r.Prefix, r.Title, r.Address = cs.Routers[1], "B", "Second", "10.0.0.9:8910"
		c.Routers = append(c.Routers, r)
	})
	for _, c := range cs.Cases {
		it := routeReq{Src: c.Route.Src, Dst: c.Route.Dst, Levels: c.Route.Levels, Router: c.Route.Router, Preset: c.Route.Preset, PresetID: c.Route.Preset}
		if got, _, _ := strings.Cut(a.outsideRights(a.r(), c.Rights, []routeReq{it}), " "); got != c.Refused {
			t.Errorf("%s: refused for %q, want %q", c.Name, got, c.Refused)
		}
	}
}
