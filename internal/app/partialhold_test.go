package app

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// holdLevel holds one level of a destination for another system (device 77), as holdDst does for every level.
func holdLevel(a *App, uid string, dst, level int, on bool) {
	u, _ := a.unit(uid)
	a.mu.Lock()
	defer a.mu.Unlock()
	l := a.r().levelsOf(uid).byUI[level]
	a.applyProtect(u, a.r(), swp08.Protect{Matrix: a.r().routerOf(uid).Matrix, Level: l.Wire, Dst: dst, Device: 77, Protected: on, Kind: swp08.KindProtect}, true)
}

// The Confirms say what these tests prove (refusedGroups in web/protectrules.js). A route with one held level is refused on
// all its levels. The unit is the route: one source to one destination. So a destination with two sources can get one.
func TestPartHeldRefusesTheWholeRoute(t *testing.T) {
	const why = "destination is protected on levels 2"
	for _, c := range []struct {
		name  string
		m     inMsg
		ok    []bool // each item's History entry
		wires int    // connects sent
	}{
		{"plain take", inMsg{Items: []routeReq{{ID: 1, Src: 7, Dst: 5, Levels: []int{1, 2, 3}}}}, []bool{false}, 0},
		{"plain take of two destinations", inMsg{Items: []routeReq{{ID: 1, Src: 7, Dst: 5, Levels: []int{1, 2, 3}}, {ID: 2, Src: 7, Dst: 6, Levels: []int{1, 2, 3}}}}, []bool{false, true}, 3},
		{"preset", inMsg{Preset: "Show", Items: []routeReq{{ID: 1, Src: 7, Dst: 5, Levels: []int{1, 2}}}}, []bool{false}, 0},
		{"preset with two sources", inMsg{Preset: "Show", Items: []routeReq{{ID: 1, Src: 7, Dst: 5, Levels: []int{1, 2}}, {ID: 2, Src: 8, Dst: 5, Levels: []int{3}}}}, []bool{false, true}, 1},
	} {
		for _, mode := range []string{"parallel", "native"} {
			t.Run(c.name+" "+mode, func(t *testing.T) {
				a := newTestApp(t, func(cfg *config.Config) { cfg.Routers[0].FireMode = mode })
				f := newFakeRouter(t, a)
				f.seed(5, 1, 0, 1, 2)
				f.seed(6, 1, 0, 1, 2)
				holdLevel(a, a.firstUnit().uid(), 5, 2, true)
				cl := &client{ip: "10.0.0.1"}
				m := c.m
				m.Items = slices.Clone(m.Items)
				a.serveTake(cl, &m)
				var es []logstore.Entry
				for until := time.Now().Add(5 * time.Second); len(es) < len(c.ok) && time.Now().Before(until); time.Sleep(5 * time.Millisecond) {
					es, _ = a.hist.Page(-1, 9)
					es = slices.DeleteFunc(es, func(e logstore.Entry) bool { return e.Protect != "" })
				}
				for i, ok := range c.ok {
					it := c.m.Items[i]
					j := slices.IndexFunc(es, func(e logstore.Entry) bool { return e.Src == it.Src && e.Dst == it.Dst })
					if j < 0 || es[j].OK != ok || (!ok && !strings.Contains(es[j].Err, why)) {
						t.Errorf("route %d: want ok %v, entries %+v", i+1, ok, es)
					}
				}
				if n := f.cmds(swp08.CmdExtConnect); mode == "parallel" && n != c.wires {
					t.Errorf("%d connects, want %d", n, c.wires)
				}
				f.mu.Lock()
				defer f.mu.Unlock()
				for l := range 2 {
					if got := f.tally[[2]int{5, l}]; got != 1 {
						t.Errorf("wire level %d of the held destination has source %d, want 1", l, got)
					}
				}
			})
		}
	}
}

// A Grid panel and a Buttons panel send their takes here.
func TestAPIPartHeldRefusesTheWholeRoute(t *testing.T) {
	a, f, key := takerApp(t, nil)
	f.seed(5, 1, 0, 1, 2)
	holdLevel(a, a.firstUnit().uid(), 5, 2, true)
	n := f.cmds(swp08.CmdExtConnect)
	rec := apiPost(a, "/api/v1/takes", key, `{"routes":[{"src":4,"dst":5,"levels":[1,2]}]}`, nil)
	r := tieTakeAnswer(t, rec.Body)
	if len(r.Results) != 1 || r.OK || !strings.Contains(r.Results[0].Error, "destination is protected on levels 2") {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	if got := f.cmds(swp08.CmdExtConnect); got != n {
		t.Errorf("%d connects to a held destination", got-n)
	}
}

// TestAPITieTakeRefusesProtectedHop has the hop with one held level. This is the destination.
func TestAPITieTakePartHeldRefusesTheWholeRoute(t *testing.T) {
	a, fa, fb, key := tieApp(t, func(c *config.Config) { c.Routers[1].Levels = 2 })
	holdLevel(a, "b2b2b2b2", 2, 2, true)
	log := connectLog(fa, fb)
	body := strings.Replace(tieRoutes(a.r().cfg.Routers[0].UID, [2]int{4, 2}), `"levels":[1]`, `"levels":[1,2]`, 1)
	rec := apiPost(a, "/api/v1/takes", key, body, nil)
	b := tieTakeAnswer(t, rec.Body)
	if rec.Code != http.StatusOK || len(b.Results) != 1 || !strings.Contains(b.Results[0].Error, "not sent: the destination is protected on levels 2: Protected by another system (device 77)") {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	if got := log(); len(got) != 0 {
		t.Errorf("connects %v, want none", got)
	}
}
