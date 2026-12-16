package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// Seam checks: each one holds two changes that went in apart against each other.

// readUntil reads p's messages until done is true for the read so far. It gives each message to see.
func (p *wsPeer) readUntil(see func(m map[string]any), done func() bool) {
	p.t.Helper()
	for !done() {
		m, ok := <-p.reads
		if !ok {
			p.t.Fatal("the connection closed")
		}
		see(m)
	}
}

// wantTally fails t when the router of f does not route src to dst on level 1.
func wantTally(t *testing.T, a *App, f *fakeRouter, dst, src int) {
	t.Helper()
	wire := a.r().levelsOf(f.u.uid()).byUI[1].Wire
	f.mu.Lock()
	defer f.mu.Unlock()
	if got := f.tally[[2]int{dst, wire}]; got != src {
		t.Errorf("router: dst %d level 1 = %d, want %d", dst, got, src)
	}
}

// A take from a page during a Settings save gets exactly one result, and the page gets the hello of the save. The
// take runs in the window between the file write and the runtime swap, or its Connect is in flight across the swap.
func TestSeamTakeDuringSettingsSave(t *testing.T) {
	toName := func(c *config.Config) error { c.RouterShow = "name"; return nil }
	take := func(p *wsPeer, id, dst int) {
		p.send(map[string]any{"t": "take", "items": []map[string]any{{"id": id, "src": 3, "dst": dst, "levels": []int{1}}}})
	}
	// check reads until a take result for id and a hello with the new settings came. results is the count of results
	// for id read before. Then it makes a second take and reads to its result, and counts the results for id.
	check := func(t *testing.T, p *wsPeer, id, results int) {
		t.Helper()
		hello := false
		see := func(m map[string]any) {
			switch m["t"] {
			case "takeResult":
				if m["id"] == float64(id) {
					results++
					if m["ok"] != true {
						t.Errorf("take result %v", m)
					}
				}
			case "hello":
				cfg, _ := m["cfg"].(map[string]any)
				hello = hello || cfg["routerShow"] == "name"
			}
		}
		p.readUntil(see, func() bool { return results > 0 && hello })
		take(p, id+1, 6)
		second := false
		p.readUntil(func(m map[string]any) {
			see(m)
			second = second || m["t"] == "takeResult" && m["id"] == float64(id+1)
		}, func() bool { return second })
		if results != 1 {
			t.Errorf("%d take results for id %d, want 1", results, id)
		}
	}

	t.Run("the take runs in the save window", func(t *testing.T) {
		a := newTestApp(t)
		f := newFakeRouter(t, a)
		p := dialPeer(t, a)
		var during map[string]any
		applyHeld(t, a, toName, func() {
			take(p, 1, 4)
			during = p.until("takeResult")
		})
		if during["id"] != 1.0 || during["ok"] != true {
			t.Fatalf("take result in the window %v", during)
		}
		check(t, p, 1, 1)
		wantTally(t, a, f, 4, 3)
	})

	t.Run("the Connect is in flight across the swap", func(t *testing.T) {
		a := newTestApp(t)
		f := newFakeRouter(t, a)
		arrived, open := gateConnects(f)
		p := dialPeer(t, a)
		applyHeld(t, a, toName, func() {
			take(p, 1, 4)
			<-arrived
		})
		open()
		check(t, p, 1, 0)
		wantTally(t, a, f, 4, 3)
	})
}

// The `config` message is gone, so the read loop drops it. A page message with no router goes through routerUIDOf.
// With two routers it is refused and the first router gets nothing. With one router it acts on that router.
func TestSeamWebSocketBlankRouter(t *testing.T) {
	if _, ok := policy["config"]; ok {
		t.Fatal("the message table has a config message")
	}
	asks := func(p *wsPeer) (take, prot, up map[string]any) {
		p.send(map[string]any{"t": "take", "items": []map[string]any{{"id": 1, "src": 3, "dst": 5, "levels": []int{1}}}})
		p.readUntil(func(m map[string]any) {
			if m["t"] == "takeResult" && m["id"] == 1.0 {
				take = m
			}
		}, func() bool { return take != nil })
		prot = p.ask("protectSet", 2, map[string]any{"protect": map[string]any{"dsts": []map[string]any{{"dst": 6}}}})
		up = p.ask("uptime", 3, map[string]any{"slot": 60_000})
		return take, prot, up
	}

	t.Run("two routers", func(t *testing.T) {
		a, first, second, _ := protectTwoRouters(t)
		p := dialPeer(t, a)
		p.signIn("Ana", "1234")
		was := a.r().cfg
		p.send(map[string]any{"t": "config", "id": 9, "cfg": map[string]any{"routerShow": "none"}})
		before, beforeB := first.sends(), second.sends()
		take, prot, up := asks(p)
		if take["ok"] == true || take["err"] != errRouterNeeded.Error() {
			t.Errorf("take with no router: %v", take)
		}
		if res, _ := prot["results"].([]any); prot["ok"] == true || len(res) != 1 || !strings.Contains(res[0].(map[string]any)["err"].(string), "no router given") {
			t.Errorf("Protect with no router: %v", prot)
		}
		if up["router"] != nil || len(up["trans"].([]any)) != 0 {
			t.Errorf("uptime with no router: %v", up)
		}
		if n, nb := first.sends()-before, second.sends()-beforeB; n != 0 || nb != 0 {
			t.Errorf("the routers got %d and %d messages", n, nb)
		}
		if len(first.holdsOn(6)) != 0 || len(first.holdsOn(5)) != 0 {
			t.Errorf("holds on the first router: %+v %+v", first.holdsOn(5), first.holdsOn(6))
		}
		if es, _ := a.hist.Page(-1, 5); len(es) != 0 {
			t.Errorf("History entries %+v", es)
		}
		if !reflect.DeepEqual(was, a.r().cfg) {
			t.Error("the config message changed the settings")
		}
	})

	t.Run("one router", func(t *testing.T) {
		a, first := protectApp(t)
		a.mu.Lock()
		a.firstUnit().status.Router = string(swp08.StateUp)
		a.mu.Unlock()
		uid := a.r().cfg.Routers[0].UID
		p := dialPeer(t, a)
		p.signIn("Ana", "1234")
		take, prot, up := asks(p)
		if take["ok"] != true {
			t.Errorf("take with no router: %v", take)
		}
		if prot["ok"] != true || len(first.holdsOn(6)) == 0 {
			t.Errorf("Protect with no router: %v, holds %+v", prot, first.holdsOn(6))
		}
		if up["router"] != uid {
			t.Errorf("uptime with no router: %v", up)
		}
		es, _ := a.hist.Page(-1, 5)
		for _, e := range es {
			if e.Router != uid {
				t.Errorf("entry on router %q, want %q: %+v", e.Router, uid, e)
			}
		}
		if len(es) != 2 {
			t.Errorf("%d History entries, want 2", len(es))
		}
	})
}

// A panel that names its routers saves through the API. A new load of the store from disk reads it back the same.
// Cells, Grid members and fixed destinations keep their router UIDs. Fixed destinations are only on the default
// router. A stored file with no router is skipped
// with a problem and never filled from the default router.
func TestSeamPanelStoreKeepsRouters(t *testing.T) {
	a := panelsApp(t)
	uid := a.r().cfg.Routers[0].UID
	addRouter(t, a, reqRouterB, "B", map[int]string{}, map[int]string{})
	ana := userKey(t, a, "Ana")
	ids := []string{
		makePanel(t, a, ana, `{"name":"W","cells":[{"r":1,"c":1,"kind":"source","router":"`+uid+`","n":1},{"r":1,"c":2,"kind":"destination","router":"`+reqRouterB+`","n":2}],`+
			`"settings":{"mode":"take","levels":{"`+uid+`":[1],"`+reqRouterB+`":[2]},"fixedDests":[{"router":"`+uid+`","n":7}]}}`),
		makePanel(t, a, ana, `{"name":"G","type":"grid","settings":{"mode":"take"},"sources":{"members":[{"router":"`+uid+`","n":1},{"router":"`+reqRouterB+`","n":3}]},"destinations":{"members":[{"router":"`+reqRouterB+`","n":4}]}}`),
	}
	again := loadPanels(a.cfgPath)
	if len(again.problems()) != 0 {
		t.Fatalf("problems %v", again.problems())
	}
	for _, id := range ids {
		// As JSON: YAML gives other number and list types in the free maps than a request does.
		was, _ := a.panels.Get(id)
		now, ok := again.Get(id)
		bw, _ := json.Marshal(was)
		bn, _ := json.Marshal(now)
		if !ok || !bytes.Equal(bw, bn) {
			t.Errorf("panel %s after a new load:\n%s\nwant\n%s", id, bn, bw)
		}
	}
	a.panels = again
	w := readPanel(t, a, ana, ids[0])
	if cells := page1Cells(w); len(cells) != 2 || cells[0].(map[string]any)["router"] != uid || cells[1].(map[string]any)["router"] != reqRouterB {
		t.Errorf("cells %v", cells)
	}
	if fd := w["settings"].(map[string]any)["fixedDests"].([]any)[0].(map[string]any); fd["router"] != uid {
		t.Errorf("fixed destination %v", fd)
	}
	g := readPanel(t, a, ana, ids[1])
	if m := g["destinations"].(map[string]any)["members"].([]any)[0].(map[string]any); m["router"] != reqRouterB {
		t.Errorf("grid member %v", m)
	}

	// A body with no router is refused at decode with two routers.
	wantErr(t, apiSend(a, "POST", "/api/v1/panels", ana, `{"name":"X","cells":[{"kind":"source","n":1}]}`), 400, "router_needed")

	blank := []byte("id: p-0000abcd\nname: Old\nowner: Ana\nacts: session\nrows: 1\ncols: 1\ncells:\n    - {r: 1, c: 1, rs: 1, cs: 1, kind: source, n: 4}\n")
	if err := os.WriteFile(filepath.Join(filepath.Dir(a.cfgPath), panelsDir, "p-0000abcd.yaml"), blank, 0o644); err != nil {
		t.Fatal(err)
	}
	s := loadPanels(a.cfgPath)
	if _, ok := s.Get("p-0000abcd"); ok || len(s.problems()) != 1 || !strings.Contains(s.problems()[0], errNoRouter.Error()) {
		t.Errorf("a stored panel with no router: problems %v", s.problems())
	}
	for _, id := range ids {
		if _, ok := s.Get(id); !ok {
			t.Errorf("panel %s did not load next to a skipped one", id)
		}
	}
}
