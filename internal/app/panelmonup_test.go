package app

import (
	"net/url"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

func hide(t *testing.T, a *App, method, id, key, device string, want int) {
	t.Helper()
	if rec := apiSend(a, method, "/api/v1/panels/"+id+"/instances/hide?instance="+url.QueryEscape(device), key, ""); rec.Code != want {
		t.Fatalf("%s hide %s: %d %s", method, device, rec.Code, rec.Body.String())
	}
}

func instByName(t *testing.T, p map[string]any, device string) map[string]any {
	t.Helper()
	for _, x := range p["instances"].([]any) {
		if i := x.(map[string]any); i["device"] == device {
			return i
		}
	}
	t.Fatalf("no instance %s in %v", device, p["instances"])
	return nil
}

func countsOf(p map[string]any) (float64, float64) {
	return p["instancesOnline"].(float64), p["instancesKnown"].(float64)
}

func TestInstanceUptimeRecordsLostAndBack(t *testing.T) {
	a, clk := monApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	start := clk.t
	keepalive(a, id, ana, "Lobby")
	clk.advance(50 * time.Second)
	a.monSweep()
	clk.advance(10 * time.Minute)
	keepalive(a, id, ana, "Lobby")

	up := instByName(t, panelOf(t, a, id, ana), "Lobby")["uptime"].(map[string]any)
	if up["start"] != "" || up["to"].(float64) != float64(clk.t.UnixMilli()) || up["from"].(float64) != float64(clk.t.Add(-monHistory).UnixMilli()) {
		t.Fatalf("window %v", up)
	}
	trans := up["trans"].([]any)
	want := []struct {
		at time.Time
		s  string
	}{{start, "up"}, {start.Add(monMiss), "down"}, {clk.t, "up"}}
	if len(trans) != len(want) {
		t.Fatalf("trans %v", trans)
	}
	for i, w := range want {
		got := trans[i].(map[string]any)
		if got["s"] != w.s || got["t"].(float64) != float64(w.at.UnixMilli()) {
			t.Errorf("trans[%d] = %v, want %s at %v", i, got, w.s, w.at)
		}
	}
}

func TestInstanceUptimeKeepsTheStateTheWindowStartsIn(t *testing.T) {
	in := &monInst{}
	t0 := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)
	in.mark(logstore.StateUp, t0)
	in.mark(logstore.StateUp, t0.Add(time.Minute)) // no change, not recorded
	in.mark(logstore.StateDown, t0.Add(time.Hour))
	in.mark(logstore.StateUp, t0.Add(2*time.Hour))
	now := t0.Add(monHistory + 90*time.Minute)
	in.mark(logstore.StateDown, now)
	if len(in.trans) != 3 || in.trans[0].S != logstore.StateDown {
		t.Fatalf("pruned %v", in.trans)
	}
	got := in.uptime(now)
	if got.Start != logstore.StateDown || len(got.Trans) != 2 || got.Trans[0].S != logstore.StateUp {
		t.Fatalf("uptime %+v", got)
	}
	for i := range monTransMax + 10 {
		in.mark([]string{logstore.StateUp, logstore.StateDown}[i%2], now.Add(time.Duration(i+1)*time.Second))
	}
	if len(in.trans) != monTransMax {
		t.Fatalf("kept %d changes", len(in.trans))
	}
}

func TestHiddenInstanceLeavesTheCountUntilItIsBack(t *testing.T) {
	a, clk := monApp(t)
	ana, cy := userKey(t, a, "Ana"), userKey(t, a, "Cy")
	id := makePanel(t, a, ana, `{"name":"Wall","share":{"mode":"everyone"}}`)
	keepalive(a, id, ana, "Lobby")
	keepalive(a, id, ana, "Desk")
	clk.advance(40 * time.Second)
	keepalive(a, id, ana, "Lobby")
	clk.advance(10 * time.Second)
	a.monSweep()
	if on, known := countsOf(panelOf(t, a, id, ana)); on != 1 || known != 2 {
		t.Fatalf("counts %v of %v", on, known)
	}
	watchInst(t, a, id, ana, "Desk", 204)

	hide(t, a, "POST", id, ana, "desk", 204)
	p := panelOf(t, a, id, ana)
	if on, known := countsOf(p); on != 1 || known != 1 {
		t.Fatalf("counts after hide %v of %v", on, known)
	}
	if h := p["hiddenInstances"].([]any); len(h) != 1 || h[0] != "desk" {
		t.Fatalf("hiddenInstances %v", h)
	}
	if w := p["watchingInstances"].([]any); len(w) != 1 {
		t.Fatalf("a hide ended the watch: %v", w)
	}
	// A hide is the hider's own.
	if on, known := countsOf(panelOf(t, a, id, cy)); on != 1 || known != 2 {
		t.Fatalf("Cy's counts %v of %v", on, known)
	}

	keepalive(a, id, ana, "Desk")
	p = panelOf(t, a, id, ana)
	if h := p["hiddenInstances"].([]any); len(h) != 0 {
		t.Fatalf("still hidden after coming back: %v", h)
	}
	if on, known := countsOf(p); on != 2 || known != 2 {
		t.Fatalf("counts after back %v of %v", on, known)
	}

	hide(t, a, "POST", id, ana, "Lobby", 204)
	hide(t, a, "DELETE", id, ana, "Lobby", 204)
	if h := panelOf(t, a, id, ana)["hiddenInstances"].([]any); len(h) != 0 {
		t.Fatalf("unhide left %v", h)
	}
}

func TestHideNeedsAnInstanceAndAnEditor(t *testing.T) {
	a, _ := monApp(t)
	ana, bo := userKey(t, a, "Ana"), userKey(t, a, "Bo")
	id := makePanel(t, a, ana, `{"name":"Wall","share":{"mode":"everyone"}}`)
	hide(t, a, "POST", id, ana, "", 400)
	hide(t, a, "POST", id, bo, "Lobby", 403)
}

func TestWatchedInstanceNotSeenCountsAsKnownAndOffline(t *testing.T) {
	a, _ := monApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	watchInst(t, a, id, ana, "Lobby", 204)
	if on, known := countsOf(panelOf(t, a, id, ana)); on != 0 || known != 1 {
		t.Fatalf("counts %v of %v", on, known)
	}
	hide(t, a, "POST", id, ana, "Lobby", 204)
	if on, known := countsOf(panelOf(t, a, id, ana)); on != 0 || known != 0 {
		t.Fatalf("hidden watched instance still counted: %v of %v", on, known)
	}
}

// A page that a person closed is not a lost link. One that goes silent is, until it comes back.
func TestInstancesLostCountsOnlyALostLink(t *testing.T) {
	a, clk := monApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	lost := func(want float64, when string) {
		t.Helper()
		if got := panelOf(t, a, id, ana)["instancesLost"]; got != want {
			t.Errorf("%s: %v lost, want %v", when, got, want)
		}
	}
	drop, _, _, err := a.mon.openStream(id, "Desk", "", streamWho{}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	keepalive(a, id, ana, "Lobby")
	lost(0, "both open")
	drop()
	clk.advance(10 * time.Second)
	a.monSweep()
	lost(0, "Desk was closed")
	clk.advance(50 * time.Second)
	lost(1, "Lobby is silent, before the sweep")
	a.monSweep()
	lost(1, "Lobby is silent")
	keepalive(a, id, ana, "Lobby")
	lost(0, "Lobby is back")

	drop, _, _, err = a.mon.openStream(id, "Desk", "", streamWho{}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	clk.advance(monMiss + time.Second)
	keepalive(a, id, ana, "Lobby")
	a.monSweep()
	drop()
	clk.advance(monGrace + time.Second)
	lost(1, "the stream of Desk ended a long time after its link was lost")
}
