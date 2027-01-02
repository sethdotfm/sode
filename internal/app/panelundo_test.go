package app

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

func undoNext(t *testing.T, a *App, id, key string, hdr map[string]string) map[string]any {
	t.Helper()
	rec := apiDo(a, "GET", "/api/v1/panels/"+id+"/undo", key, hdr)
	if rec.Code != 200 {
		t.Fatalf("GET undo: %d %s", rec.Code, rec.Body.String())
	}
	u, _ := apiBody(t, rec)["undo"].(map[string]any)
	return u
}

func undoDsts(u map[string]any) []int {
	var out []int
	for _, r := range u["routes"].([]any) {
		out = append(out, int(r.(map[string]any)["dst"].(float64)))
	}
	return out
}

func fakeTally(f *fakeRouter, dst int) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.tally[[2]int{dst, 0}]
}

func TestPanelUndoStepsBackThisInstanceOnly(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	defer startLog(t, a)()
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, slugPanel)
	secret, _ := mintKey(t, a, cy, id) // instance Lobby
	f.seed(2, 1, 0)
	f.seed(4, 1, 0)
	lobby := map[string]string{"X-Sode-Instance": "Lobby"}

	if u := undoNext(t, a, id, secret, lobby); u != nil {
		t.Fatalf("nothing taken yet, got %v", u)
	}
	take := func(key, body string, hdr map[string]string) {
		t.Helper()
		if rec := apiPost(a, "/api/v1/takes", key, body, hdr); rec.Code != 200 {
			t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
		}
	}
	take(secret, `{"routes":[{"src":2,"dst":2,"levels":[1]}]}`, lobby)
	take(cy, `{"routes":[{"src":2,"dst":4,"levels":[1]}]}`, nil) // the user's own take, no panel
	take(secret, `{"routes":[{"src":3,"dst":4,"levels":[1]}]}`, lobby)
	take(secret, `{"routes":[{"src":3,"dst":2,"levels":[1]}]}`, map[string]string{"X-Sode-Instance": "Front desk"})

	es, _ := a.hist.Page(-1, 10)
	for _, e := range es {
		if (e.PanelID == id) != (e.Instance != "") {
			t.Fatalf("panelId %q on %+v", e.PanelID, e)
		}
	}

	u := undoNext(t, a, id, secret, lobby)
	if u == nil || u["allowed"] != true || !slices.Equal(undoDsts(u), []int{4}) {
		t.Fatalf("next undo %v", u)
	}
	rec := apiPost(a, "/api/v1/panels/"+id+"/undo", secret, ``, lobby)
	if rec.Code != 200 || apiBody(t, rec)["ok"] != true {
		t.Fatalf("first undo: %d %s", rec.Code, rec.Body.String())
	}
	if s := fakeTally(f, 4); s != 2 {
		t.Fatalf("dst 4 has %d after the first undo, want the user's 2", s)
	}

	// The second press steps one take further back: Lobby's first, not Front desk's later one.
	rec = apiPost(a, "/api/v1/panels/"+id+"/undo", secret, ``, lobby)
	if rec.Code != 200 {
		t.Fatalf("second undo: %d %s", rec.Code, rec.Body.String())
	}
	if s := fakeTally(f, 2); s != 1 {
		t.Fatalf("dst 2 has %d after the second undo, want 1", s)
	}
	es, _ = a.hist.Page(-1, 2)
	if es[0].Undo == nil || es[0].PanelID != id || es[0].Instance != "Lobby" {
		t.Fatalf("undo entry %+v", es[0])
	}

	if u := undoNext(t, a, id, secret, lobby); u != nil {
		t.Fatalf("all undone, got %v", u)
	}
	wantErr(t, apiPost(a, "/api/v1/panels/"+id+"/undo", secret, ``, lobby), 422, "nothing_to_do")

	if u := undoNext(t, a, id, secret, map[string]string{"X-Sode-Instance": "Front desk"}); u == nil || !slices.Equal(undoDsts(u), []int{2}) {
		t.Fatalf("Front desk %v", u)
	}
}

func TestPanelUndoWithAUsersKey(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, `{"name":"Desk"}`)
	f.seed(2, 1, 0)
	hdr := map[string]string{"X-Sode-Panel": id, "X-Sode-Instance": "Desk 1"}
	if rec := apiPost(a, "/api/v1/takes", cy, `{"routes":[{"src":3,"dst":2,"levels":[1]}]}`, hdr); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
	}
	if u := undoNext(t, a, id, cy, hdr); u == nil || !slices.Equal(undoDsts(u), []int{2}) {
		t.Fatalf("next undo %v", u)
	}
	if rec := apiPost(a, "/api/v1/panels/"+id+"/undo", cy, ``, hdr); rec.Code != 200 {
		t.Fatalf("undo: %d %s", rec.Code, rec.Body.String())
	}
	if s := fakeTally(f, 2); s != 1 {
		t.Fatalf("dst 2 has %d", s)
	}
	// Another panel's page reaches nothing of this one.
	other := makePanel(t, a, cy, `{"name":"Other"}`)
	if u := undoNext(t, a, other, cy, map[string]string{"X-Sode-Panel": other, "X-Sode-Instance": "Desk 1"}); u != nil {
		t.Fatalf("other panel %v", u)
	}
}

func TestPanelUndoNeedsTheTakeScope(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, slugPanel)
	secret, _ := mintKey(t, a, cy, id)
	f.seed(2, 1, 0)
	if rec := apiPost(a, "/api/v1/takes", secret, `{"routes":[{"src":2,"dst":2,"levels":[1]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
	}
	p, _ := a.panels.Get(id)
	lifeCommit(t, a, func(c *config.Config) {
		for i := range c.APIClients {
			if c.APIClients[i].Name == p.Client {
				c.APIClients[i].Scopes = slices.DeleteFunc(slices.Clone(c.APIClients[i].Scopes), func(s string) bool { return s == config.ScopeTake })
			}
		}
	})
	wantErr(t, apiDo(a, "GET", "/api/v1/panels/"+id+"/undo", secret, nil), 403, "scope")
	wantErr(t, apiPost(a, "/api/v1/panels/"+id+"/undo", secret, ``, nil), 403, "scope")
	if slices.Contains(config.PanelClientScopes, config.ScopeHistory) {
		t.Fatal("panel keys must not gain the history scope")
	}
}

// Undo never checks the source it restores (rights.go), so a take falls outside Rights by its destination: the
// Rights narrowed since. The cell is unavailable and a press is refused.
func TestPanelUndoOutsideRights(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, slugPanel)
	secret, _ := mintKey(t, a, cy, id)
	f.seed(2, 1, 0)
	if rec := apiPost(a, "/api/v1/takes", secret, `{"routes":[{"src":2,"dst":2,"levels":[1]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
	}
	p, _ := a.panels.Get(id)
	lifeCommit(t, a, func(c *config.Config) {
		for i := range c.APIClients {
			if c.APIClients[i].Name == p.Client {
				c.APIClients[i].Rights.Dsts = nums(4)
			}
		}
	})
	u := undoNext(t, a, id, secret, nil)
	if u == nil || u["allowed"] != false || u["reason"] == "" {
		t.Fatalf("next undo %v", u)
	}
	wantErr(t, apiPost(a, "/api/v1/panels/"+id+"/undo", secret, ``, nil), 403, "outside_rights")
	if s := fakeTally(f, 2); s != 2 {
		t.Fatalf("dst 2 has %d", s)
	}
}

func TestPanelUndoTakesBackAWholeGroup(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, slugPanel)
	secret, _ := mintKey(t, a, cy, id)
	f.seed(2, 1, 0)
	f.seed(4, 1, 0)
	if rec := apiPost(a, "/api/v1/takes", secret, `{"routes":[{"src":2,"dst":2,"levels":[1]},{"src":3,"dst":4,"levels":[1]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
	}
	if u := undoNext(t, a, id, secret, nil); u == nil || !slices.Equal(slices.Sorted(slices.Values(undoDsts(u))), []int{2, 4}) {
		t.Fatalf("next undo %v", u)
	}
	if rec := apiPost(a, "/api/v1/panels/"+id+"/undo", secret, ``, nil); rec.Code != 200 {
		t.Fatalf("undo: %d %s", rec.Code, rec.Body.String())
	}
	if fakeTally(f, 2) != 1 || fakeTally(f, 4) != 1 {
		t.Fatalf("tally %d %d", fakeTally(f, 2), fakeTally(f, 4))
	}
	if u := undoNext(t, a, id, secret, nil); u != nil {
		t.Fatalf("left %v", u)
	}
}

func TestPanelUndoRefusedLeavesTheTake(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, slugPanel)
	secret, _ := mintKey(t, a, cy, id)
	f.seed(2, 1, 0)
	if rec := apiPost(a, "/api/v1/takes", secret, `{"routes":[{"src":2,"dst":2,"levels":[1]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
	}
	before := undoNext(t, a, id, secret, nil)
	a.mu.Lock()
	a.firstUnit().router.protect[2] = map[int]protHold{1: {0, 1}}
	a.mu.Unlock()
	rec := apiPost(a, "/api/v1/panels/"+id+"/undo", secret, ``, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"result":"failed"`) {
		t.Fatalf("undo of a protected destination: %d %s", rec.Code, rec.Body.String())
	}
	u := undoNext(t, a, id, secret, nil)
	if u == nil || u["id"] != before["id"] || !slices.Equal(undoDsts(u), []int{2}) {
		t.Fatalf("after a refused undo %v, want %v", u, before)
	}
}

func TestPanelUndoNamesTheTake(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, slugPanel)
	secret, _ := mintKey(t, a, cy, id)
	f.seed(2, 1, 0)
	f.seed(4, 1, 0)
	take := func(body string) {
		t.Helper()
		if rec := apiPost(a, "/api/v1/takes", secret, body, nil); rec.Code != 200 {
			t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
		}
	}
	take(`{"routes":[{"src":2,"dst":2,"levels":[1]}]}`)
	shown := undoNext(t, a, id, secret, nil)
	take(`{"routes":[{"src":3,"dst":4,"levels":[1]}]}`)
	wantErr(t, apiPost(a, "/api/v1/panels/"+id+"/undo", secret, fmt.Sprintf(`{"id":%v}`, shown["id"]), nil), 409, "conflict")
	if fakeTally(f, 2) != 2 || fakeTally(f, 4) != 3 {
		t.Fatalf("a conflict changed the router: %d %d", fakeTally(f, 2), fakeTally(f, 4))
	}
	wantErr(t, apiPost(a, "/api/v1/panels/"+id+"/undo", secret, `{"id":`, nil), 400, "bad_request")
	now := undoNext(t, a, id, secret, nil)
	if rec := apiPost(a, "/api/v1/panels/"+id+"/undo", secret, fmt.Sprintf(`{"id":%v}`, now["id"]), nil); rec.Code != 200 {
		t.Fatalf("undo: %d %s", rec.Code, rec.Body.String())
	}
	if fakeTally(f, 4) != 1 {
		t.Fatalf("dst 4 has %d", fakeTally(f, 4))
	}
}

// undoEntry writes a take of src to dst on level 1 by instance Lobby straight to History.
func undoEntry(t *testing.T, a *App, panel string, src, dst int, group string, n int) {
	t.Helper()
	e := &logstore.Entry{Src: src, Dst: dst, Levels: []int{1}, Prev: [][2]int{{1, 1}}, OK: true, PanelID: panel, Instance: "Lobby", Group: group, GroupN: n}
	if err := a.hist.Append(e); err != nil {
		t.Fatal(err)
	}
}

// The walk reads undoScan entries at most, even where a Group makes a History page run past historyMax.
func TestPanelUndoScanHoldsExactly(t *testing.T) {
	for _, at := range []int{undoScan, undoScan + 1} { // the take's place, newest first from 1
		a, _ := clientApp(t)
		cy := userKey(t, a, "Cy")
		id := makePanel(t, a, cy, slugPanel)
		secret, _ := mintKey(t, a, cy, id)
		undoEntry(t, a, id, 2, 2, "", 0)
		for pos := at - 1; pos >= 1; pos-- {
			if pos >= historyMax-1 && pos <= historyMax+1 {
				undoEntry(t, a, "other", 2, 4, "h", 3)
			} else {
				undoEntry(t, a, "other", 2, 4, "", 0)
			}
		}
		if u, want := undoNext(t, a, id, secret, nil), at <= undoScan; (u != nil) != want {
			t.Fatalf("take at newest %d: found %v, want %v", at, u != nil, want)
		}
	}
}

func TestPanelUndoGroupAcrossAPage(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, slugPanel)
	secret, _ := mintKey(t, a, cy, id)
	undoEntry(t, a, id, 2, 2, "g", 4)
	undoEntry(t, a, id, 2, 4, "g", 4)
	undoEntry(t, a, "other", 3, 4, "h", 2)
	undoEntry(t, a, id, 2, 2, "g", 4)
	undoEntry(t, a, id, 2, 4, "g", 4)
	for range historyMax - 2 {
		undoEntry(t, a, "other", 2, 4, "", 0)
	}
	if u := undoNext(t, a, id, secret, nil); u == nil || len(u["entries"].([]any)) != 4 {
		t.Fatalf("undo %v", u)
	}
}

// web/test/stepback.test.mjs reads the same cases for Ctrl+Z on Home and for the Undone mark.
func TestUndoneMatchesThePage(t *testing.T) {
	b, err := os.ReadFile("../../web/test/undone_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cs struct {
		Cases []struct {
			Name  string
			Hist  []json.RawMessage
			Step  []int
			Marks map[int]string
		}
	}
	if err := json.Unmarshal(b, &cs); err != nil || len(cs.Cases) == 0 {
		t.Fatalf("%d cases: %v", len(cs.Cases), err)
	}
	a, _ := clientApp(t)
	act := Actor{panel: "desk", instance: "Lobby"}
	cl := &apiCtx{Actor: act, Rights: config.Rights{}}
	for _, c := range cs.Cases {
		a.hist, _ = logstore.OpenHistory("")
		undone := &undoneIndex{get: a.hist.Get, back: map[int]map[int]bool{}}
		var hist []logstore.Entry
		for id, raw := range c.Hist {
			e := logstore.Entry{Src: 3, Dst: 2, Levels: []int{1, 2}, Prev: [][2]int{{1, 1}, {2, 1}}, OK: true, PanelID: act.panel, Instance: act.instance, Router: a.firstUnit().uid()}
			if err := json.Unmarshal(raw, &e); err != nil {
				t.Fatalf("%s: %v", c.Name, err)
			}
			if err := a.hist.Append(&e); err != nil || e.ID != id {
				t.Fatalf("%s: entry %d got id %d: %v", c.Name, id, e.ID, err)
			}
			hist = append(hist, e)
		}
		for _, e := range slices.Backward(hist) {
			undone.see(e)
		}
		for _, e := range hist {
			if want := c.Marks[e.ID] == "undone"; undone.whole(e) != want {
				t.Errorf("%s: entry %d undone %t, want %t", c.Name, e.ID, !want, want)
			}
		}
		var got []int
		if u := a.panelUndoTarget(cl, act.panel); u != nil {
			for _, e := range u.Entries {
				got = append(got, e.ID)
			}
		}
		if slices.Sort(got); !slices.Equal(got, c.Step) {
			t.Errorf("%s: the next to undo is %v, want %v", c.Name, got, c.Step)
		}
	}
}
