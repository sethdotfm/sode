package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// addrEntries: one entry for each place that has the address of a browser. Src and Dst are inside the Rights of the
// panel in the test.
func addrEntries(uid, panel string) []logstore.Entry {
	hop := 1
	return []logstore.Entry{
		{Client: "10.7.7.7", Src: 1, Dst: 2, Group: "g1", GroupN: 1},
		{Client: "2001:db8::77", Src: -1, Dst: 2, Protect: "set"},
		{Client: "Bo", BrowserOf: "10.7.7.7", Src: 1, Dst: 2},
		{Client: "10.7.7.7", Src: 1, Dst: 2, Hops: []logstore.TieHop{
			{Router: uid, Src: 1, Dst: 4, Levels: []int{1}, Tie: "t", TieName: "TIE", Entry: &hop, Result: "connected", Prev: [][2]int{}, OneOff: &logstore.TieOneOff{By: "10.7.7.7"}}}},
		{Client: "Panel " + panel, Actor: &logstore.Actor{Kind: actorClient, Name: "Panel " + panel}, Panel: "Lobby Wall", PanelID: panel, Instance: "10.7.7.7", Src: 1, Dst: 2, Prev: [][2]int{{1, 3}}},
	}
}

func hasAddr(v any) bool {
	b, _ := json.Marshal(v)
	return strings.Contains(string(b), "10.7.7.7") || strings.Contains(string(b), "2001:db8::77")
}

// Each door that gives History: no address for a reader who is not an Administrator, and the words in its place.
func TestHistoryGivesNoBrowserAddress(t *testing.T) {
	a, _, _, id := keyedPanel(t)
	uid := a.firstUnit().uid()
	guest, bo, ada := dialPeer(t, a), dialPeer(t, a), dialPeer(t, a)
	key := apiTestKey(t, a, keyOwner{Kind: actorClient, Name: "PanelsBot"}, "Reader", time.Time{})
	s := strmDial(t, strmServer(t, a), key, "history")
	s.next() // hello
	bo.signIn("Bo", "567890")
	ada.signIn("Ada", "2468")

	record := func() {
		for _, e := range addrEntries(uid, id) {
			e.Time, e.Router, e.Levels, e.OK = time.Now(), uid, []int{1}, true
			if e.Prev == nil {
				e.Prev = [][2]int{}
			}
			a.record(&e)
		}
	}
	record()
	n := len(addrEntries(uid, id))
	narrow := func(door string, v any) {
		t.Helper()
		if b, _ := json.Marshal(v); hasAddr(v) || !strings.Contains(string(b), aBrowser) {
			t.Errorf("%s: %s", door, b)
		}
	}
	for i := range n {
		narrow("the live push to a Guest", guest.until("entry"))
		narrow("the live push to Bo", bo.until("entry"))
		if m := ada.until("entry"); !hasAddr(m) || strings.Contains(fmt.Sprint(m), aBrowser) {
			t.Errorf("the live push to an Administrator, entry %d: %v", i, m)
		}
		narrow("the stream", s.next())
	}
	a.mu.Lock()
	e, _ := a.hist.Get(0)
	a.histChangedMu(recentMsg{T: "entry", E: &e, Update: true})
	a.mu.Unlock()
	narrow("an update to a Guest", guest.until("entry"))
	narrow("an update on the stream", s.next())

	for who, p := range map[string]*wsPeer{"a Guest": guest, "Bo": bo} {
		p.send(map[string]any{"t": "history", "before": 5, "n": 50})
		narrow("a page of "+who, p.until("history"))
	}
	ada.send(map[string]any{"t": "history", "before": 5, "n": 50})
	m := ada.until("history")
	for m["before"] != float64(5) { // the newest page of the sign-in comes first
		m = ada.until("history")
	}
	if !hasAddr(m) {
		t.Errorf("a page of an Administrator: %v", m)
	}
	narrow("the hello of a new page", dialPeer(t, a).hello["history"])

	// A save sends each page a hello.
	a.cfgMu.Lock()
	err := a.commit(func(c *config.Config) error { c.ConfirmLockoutMs = 700; return nil }, commitOpts{})
	a.cfgMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	narrow("the hello of a save to a Guest", guest.until("hello")["history"])
	narrow("the hello of a save to Bo", bo.until("hello")["history"])
	if h := ada.until("hello")["history"]; !hasAddr(h) {
		t.Errorf("the hello of a save to an Administrator: %v", h)
	}

	get := func(path, key string, hdr map[string]string) any {
		t.Helper()
		rec := apiDo(a, http.MethodGet, "/api/v1"+path, key, hdr)
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
		return apiBody(t, rec)
	}
	narrow("GET /history", get("/history", key, nil))
	narrow("GET /history/groups/last", get("/history/groups/last", key, nil))
	ana := userKey(t, a, "Ada")
	narrow("GET /history with the key of an Administrator", get("/history", ana, nil))
	narrow("GET /panels/{id}/undo", get("/panels/"+id+"/undo", ana, map[string]string{"X-Sode-Panel": id, "X-Sode-Instance": "10.7.7.7"}))
	bot := assistantKey(t, a, "Cy", nil)
	narrow("sode_history", mcpDo(t, a, bot, "sode_history", map[string]any{"limit": 50}))
	if m := mcpDo(t, a, bot, "sode_history", map[string]any{"find": "10.7.7.7"}); len(m["entries"].([]any)) != 0 {
		t.Errorf("a search finds the address: %v", m)
	}

	for i, want := range addrEntries(uid, id) {
		got, _ := a.hist.Get(i)
		if got.Client != want.Client || got.BrowserOf != want.BrowserOf || got.Instance != want.Instance || got.Who != "" ||
			len(want.Hops) > 0 && got.Hops[0].OneOff.By != want.Hops[0].OneOff.By {
			t.Errorf("the stored entry %d changed: %+v", i, got)
		}
	}
}

// Who tells two hidden browsers apart, and an entry with no hidden address has none.
func TestHiddenBrowsersStayApart(t *testing.T) {
	who := func(client, of string) string {
		e, _ := pageEntry(logstore.Entry{Client: client, BrowserOf: of})
		return e.Who
	}
	if a, b := who("10.0.0.5", ""), who("10.0.0.6", ""); a == "" || a == b || a != who("10.0.0.5", "") {
		t.Errorf("two browsers: %q %q", a, b)
	}
	if a, b := who("Bo", "10.0.0.5"), who("Bo", "10.0.0.6"); a == "" || a == b {
		t.Errorf("two step-ins: %q %q", a, b)
	}
	if w := who("Bo", "Ana"); w != "" {
		t.Errorf("no address, but who %q", w)
	}
}

// A page gets its newest History again when it starts or stops to be an Administrator's. So no address stays on it for
// the next person.
func TestHistoryFollowsTheRoleOfThePage(t *testing.T) {
	a := userApp(t, false)
	a.record(&logstore.Entry{Client: "10.7.7.7", Src: 1, Dst: 2, Levels: []int{1}, Prev: [][2]int{}, OK: true})
	p := dialPeer(t, a)
	if hasAddr(p.hello["history"]) {
		t.Fatalf("hello %v", p.hello["history"])
	}
	p.send(map[string]any{"t": "userSignIn", "user": "Ada", "pin": "2468", "id": 1})
	if m := p.until("history"); m["before"] != float64(-1) || !hasAddr(m) {
		t.Fatalf("after the sign-in: %v", m)
	}
	p.send(map[string]any{"t": "userSignOut"})
	if m := p.until("history"); m["before"] != float64(-1) || hasAddr(m) {
		t.Fatalf("after the sign-out: %v", m)
	}
	// Two Roles that see the same get nothing new.
	p.signIn("Bo", "567890")
	p.send(map[string]any{"t": "history", "before": 1})
	if m := p.until("history"); m["before"] != float64(1) {
		t.Fatalf("Bo got the History again: %v", m)
	}
}

// With no users, each page acts as an Administrator and keeps the address.
func TestHistoryWithNoUsersKeepsTheAddress(t *testing.T) {
	cfg := config.Defaults()
	cfg.Normalize()
	hist, _ := logstore.OpenHistory("")
	sl, _ := logstore.OpenSentLog("", 0)
	a, err := New(cfg, "", hist, sl, false)
	if err != nil {
		t.Fatal(err)
	}
	p := dialPeer(t, a)
	a.record(&logstore.Entry{Client: "10.7.7.7", Src: 1, Dst: 2, Levels: []int{1}, Prev: [][2]int{}, OK: true})
	if m := p.until("entry"); !hasAddr(m) {
		t.Fatalf("live %v", m)
	}
	if h := dialPeer(t, a).hello["history"]; !hasAddr(h) {
		t.Fatalf("hello %v", h)
	}
}

// Undo and Redo of a signed-out browser go by the id of the entry, so they work with the address hidden.
func TestSignedOutUndoAndRedo(t *testing.T) {
	a := userApp(t, false)
	shortTimers(a)
	f := newFakeRouter(t, a)
	f.seed(5, 9, 0)
	p := dialPeer(t, a)
	step := func(id, src int, extra map[string]any) (entry float64) {
		t.Helper()
		it := map[string]any{"id": id, "src": src, "dst": 5, "levels": []int{1}}
		for k, v := range extra {
			it[k] = v
		}
		p.send(map[string]any{"t": "take", "items": []map[string]any{it}})
		e := p.until("entry")["e"].(map[string]any)
		if e["ok"] != true || e["client"] != aBrowser || e["who"] == nil {
			t.Fatalf("entry %v", e)
		}
		if u, want := e["undo"], extra["undo"]; want != nil && u != want {
			t.Fatalf("undo %v, want %v", u, want)
		}
		if r := p.until("takeResult"); r["ok"] != true || r["entry"] != e["id"] {
			t.Fatalf("result %v", r)
		}
		return e["id"].(float64)
	}
	first := step(1, 7, nil)
	step(2, 9, map[string]any{"undo": first})
	step(3, 7, nil)
}
