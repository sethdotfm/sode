package app

import (
	"errors"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// routerUIDOf: a known UID gives itself. Blank gives the one router only when Sode has one router. With two or more
// routers, blank is refused, also after a reorder.
func TestRouterUIDOf(t *testing.T) {
	one := config.Config{Routers: []config.Router{{UID: "a"}}}
	three := config.Config{Routers: []config.Router{{UID: "a"}, {UID: "b"}, {UID: "c"}}}
	reordered := config.Config{Routers: []config.Router{{UID: "b"}, {UID: "a"}, {UID: "c"}}}
	for _, tc := range []struct {
		name string
		cfg  config.Config
		uid  string
		want string
		err  error
	}{
		{"blank with one router", one, "", "a", nil},
		{"the one router", one, "a", "a", nil},
		{"unknown with one router", one, "gone", "", errNoSuchRouter},
		{"blank with three routers", three, "", "", errRouterNeeded},
		{"the default UID", three, "a", "a", nil},
		{"another UID", three, "b", "b", nil},
		{"unknown with three routers", three, "gone", "", errNoSuchRouter},
		{"blank after a reorder", reordered, "", "", errRouterNeeded},
		{"the old default after a reorder", reordered, "a", "a", nil},
	} {
		got, err := routerUIDOf(tc.cfg, tc.uid)
		if got != tc.want || !errors.Is(err, tc.err) {
			t.Errorf("%s: routerUIDOf(%q) = %q, %v; want %q, %v", tc.name, tc.uid, got, err, tc.want, tc.err)
		}
	}
}

// The WebSocket edge with two or more routers: a take, a Protect, a Swap and an uptime request with no router get a
// refusal. They send nothing. An unknown UID is refused too. Neither goes to the default router.
func TestWebSocketBlankRouterWithThreeRouters(t *testing.T) {
	a, fs := threeRouters(t)
	c := &client{ip: "10.0.0.1"}
	next := registerAll(a, c)
	before := fs[0].sends()
	a.take(c, []routeReq{{ID: 1, Src: 1, Dst: 2, Levels: []int{1}}, {ID: 2, Src: 1, Dst: 2, Levels: []int{1}, Router: "gone"}})
	errs := map[float64]string{}
	for _, m := range next() {
		if m["t"] == "takeResult" {
			errs[m["id"].(float64)], _ = m["err"].(string)
		}
	}
	if errs[1] != errRouterNeeded.Error() || errs[2] != errNoSuchRouter.Error() {
		t.Errorf("take results %v", errs)
	}
	if o := a.protectMany(a.pageCaller(c), []protectDst{{Dst: 2}}, true, nil)[0]; o.Entry != nil || o.Err == nil || !strings.Contains(o.Err.Error(), "no router given") {
		t.Errorf("Protect with no router: %+v", o)
	}
	if _, err := a.newSwapper(a.r().cfg, swapReq{Side: config.MissingSource, From: 1, To: 2}); !errors.Is(err, errRouterNeeded) {
		t.Errorf("Swap with no router: %v", err)
	}
	if m := a.uptimeReply(1, "", 0, 0, 60_000); m.Router != "" || len(m.Trans) != 0 {
		t.Errorf("uptime with no router: %+v", m)
	}
	if n := fs[0].sends(); n != before {
		t.Errorf("the default router got %d messages", n-before)
	}
}

// With one router, a take with no router goes to that router.
func TestWebSocketBlankRouterWithOneRouter(t *testing.T) {
	a := newTestApp(t)
	f := newFakeRouter(t, a)
	c := &client{ip: "10.0.0.1"}
	registerAll(a, c)
	a.take(c, []routeReq{{ID: 1, Src: 1, Dst: 2, Levels: []int{1}}})
	es, _ := a.hist.Page(-1, 1)
	if len(es) != 1 || es[0].Router != a.r().cfg.Routers[0].UID || f.sends() == 0 {
		t.Fatalf("entries %+v, sends %d", es, f.sends())
	}
}

// The load edge: a History entry with no router (an older release wrote it) is on the one router. With two or more
// routers it is on no router, so an Undo of it is refused and never goes to the default router.
func TestOldHistoryEntryRouter(t *testing.T) {
	old := func(a *App) int {
		e := &logstore.Entry{Dst: 4, Levels: []int{1}, Protect: "set", OK: true}
		if err := a.hist.Append(e); err != nil {
			t.Fatal(err)
		}
		return e.ID
	}
	one := newTestApp(t)
	id := old(one)
	uid := one.r().cfg.Routers[0].UID
	if e, ok := one.hist.Get(id); !ok || e.Router != uid {
		t.Errorf("one router: entry router %q, want %q", e.Router, uid)
	}
	if err := one.undoOf(&id, uid, 4, "set"); err != nil {
		t.Errorf("one router: undo refused: %v", err)
	}

	three, _ := threeRouters(t)
	id = old(three)
	if e, _ := three.hist.Get(id); e.Router != "" {
		t.Errorf("three routers: entry router %q, want none", e.Router)
	}
	if err := three.undoOf(&id, three.r().cfg.Routers[0].UID, 4, "set"); err == nil {
		t.Error("three routers: the Undo went to the default router")
	}
}
