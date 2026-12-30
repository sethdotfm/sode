package app

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// leaveOut unticks Notify me on one instance, as the panels page does.
func leaveOut(t *testing.T, a *App, id, key, device string) {
	t.Helper()
	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+id+"/watch?instance="+url.QueryEscape(device), key, ""); rec.Code != 204 {
		t.Fatalf("leave out %s: %d %s", device, rec.Code, rec.Body)
	}
}

func strs(v any) (out []string) {
	l, _ := v.([]any)
	for _, x := range l {
		out = append(out, x.(string))
	}
	return out
}

// lostOf are the notices as "device" for one instance and "device!" for the whole panel.
func lostOf(msgs []map[string]any) string {
	var out []string
	for _, n := range notices(msgs, "panelNotice") {
		s := n["state"].(string) + " " + n["device"].(string)
		if n["offline"] == true {
			s += "!"
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

func rowsOf(a *App, user string) string {
	var out []string
	for _, r := range a.offlineFor(idOf(a, user)) {
		if r.Instance == "" {
			out = append(out, r.Name+"!")
		} else {
			out = append(out, r.Name+"/"+r.Instance)
		}
	}
	return strings.Join(out, ", ")
}

func TestLeftOutInstanceGivesNoNotice(t *testing.T) {
	a, clk := monApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	watchPanel(t, a, id, ana)
	leaveOut(t, a, id, ana, "Lobby")
	p := panelOf(t, a, id, ana)
	if got := strs(p["leftOutInstances"]); p["watching"] != true || len(got) != 1 || got[0] != "lobby" {
		t.Fatalf("watching %v, left out %v", p["watching"], got)
	}
	_, next := signedIn(t, a, "10.0.0.1", "1234")
	next()
	beat := func(devices ...string) {
		for _, d := range devices {
			keepalive(a, id, ana, d)
		}
	}
	want := func(what, notice, rows string) {
		t.Helper()
		a.monSweep()
		if got := lostOf(next()); got != notice {
			t.Errorf("%s: notices %q, want %q", what, got, notice)
		}
		if got := rowsOf(a, "Ana"); got != rows {
			t.Errorf("%s: alerts %q, want %q", what, got, rows)
		}
	}
	beat("Lobby", "Stage", "Desk")
	clk.advance(40 * time.Second)
	beat("Stage", "Desk")
	clk.advance(10 * time.Second)
	want("the left-out one", "", "")
	clk.advance(30 * time.Second)
	beat("Desk")
	clk.advance(10 * time.Second)
	want("another one", "lost Stage", "Wall/stage")
	clk.advance(40 * time.Second)
	want("the whole panel", "lost Desk!", "Wall!")
	beat("Lobby")
	want("the panel is back through the left-out one", "back Lobby!", "Wall/desk, Wall/stage")
	beat("Desk", "Stage")
	want("the others are back", "back Desk, back Stage", "")

	// The left-out one is the last one that goes.
	clk.advance(40 * time.Second)
	beat("Lobby")
	clk.advance(10 * time.Second)
	want("the others", "lost Desk, lost Stage", "Wall/desk, Wall/stage")
	clk.advance(40 * time.Second)
	want("the left-out one is the last", "lost Lobby!", "Wall!")

	watchInst(t, a, id, ana, "LOBBY", 204)
	p = panelOf(t, a, id, ana)
	if len(strs(p["leftOutInstances"])) != 0 || len(strs(p["watchingInstances"])) != 0 || p["watching"] != true {
		t.Errorf("after Notify me again: %v", p)
	}
}

func TestLeftOutInstanceIsStoredAndMoves(t *testing.T) {
	a, _ := monApp(t)
	dir := t.TempDir()
	a.mon.path = filepath.Join(dir, watchFile)
	ana, cy := userKey(t, a, "Ana"), userKey(t, a, "Cy")
	id, user := makePanel(t, a, ana, `{"name":"Wall"}`), idOf(a, "Ana")
	watchPanel(t, a, id, ana)
	watchPanel(t, a, id, cy)
	leaveOut(t, a, id, ana, "Studio A")
	if got := strs(panelOf(t, a, id, cy)["leftOutInstances"]); len(got) != 0 {
		t.Errorf("another user's list has it: %v", got)
	}
	b, _ := os.ReadFile(a.mon.path)
	if want := user + ":\n    - " + id + "\n    - except " + id + "/studio a\n"; !strings.Contains(string(b), want) {
		t.Fatalf("file %q, want %q in it", b, want)
	}
	load := func() []string {
		t.Helper()
		m := loadPanelMon(filepath.Join(dir, "config.yaml"))
		if !m.watching(user, id) {
			t.Fatal("the watch did not load")
		}
		return m.leftOutInstances(user, id)
	}
	if got := load(); len(got) != 1 || got[0] != "studio a" {
		t.Fatalf("after a restart: %v", got)
	}

	monHold(t, a, id, ana, "Studio+A")
	if rec := apiSend(a, "POST", "/api/v1/panels/"+id+"/instances/rename", ana, `{"instance":"Studio A","name":"Control"}`); rec.Code != 200 {
		t.Fatalf("rename: %d %s", rec.Code, rec.Body)
	}
	if got := load(); len(got) != 1 || got[0] != "control" {
		t.Fatalf("after a rename: %v", got)
	}

	// A new watch of the whole panel starts with each instance.
	for _, m := range []string{"DELETE", "POST"} {
		apiSend(a, m, "/api/v1/panels/"+id+"/watch", ana, "")
	}
	if got := load(); len(got) != 0 {
		t.Errorf("the end of the watch kept %v", got)
	}
	leaveOut(t, a, id, ana, "Control")
	a.mon.forget(id, true)
	if got := a.mon.leftOutInstances(user, id); len(got) != 0 {
		t.Errorf("a deleted panel kept %v", got)
	}
	watchPanel(t, a, id, ana)
	leaveOut(t, a, id, ana, "Control")
	a.mon.dropUsers(map[string]bool{user: true})
	if got := a.mon.leftOutInstances(user, id); len(got) != 0 {
		t.Errorf("a deleted user kept %v", got)
	}
}

func TestAlarmStopsOneInstanceOfAWatchedPanel(t *testing.T) {
	a, clk := monApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	watchPanel(t, a, id, ana)
	c, next := signedIn(t, a, "10.0.0.1", "1234")
	_, other := signedIn(t, a, "10.0.0.2", "1234")
	next()
	alarm := func(inst, action string) {
		a.serveAlarm(c, &inMsg{T: "panelAlarm", Panel: id, Instance: inst, Action: action})
	}
	want := func(what, rows string) {
		t.Helper()
		if got := rowsOf(a, "Ana"); got != rows {
			t.Errorf("%s: alerts %q, want %q", what, got, rows)
		}
	}
	keepalive(a, id, ana, "Lobby")
	keepalive(a, id, ana, "Stage")
	clk.advance(40 * time.Second)
	keepalive(a, id, ana, "Desk")
	clk.advance(10 * time.Second)
	a.monSweep()
	want("two lost", "Wall/lobby, Wall/stage")
	other()

	alarm("nobody", "stop")
	if got := a.mon.leftOutInstances(idOf(a, "Ana"), id); len(got) != 0 {
		t.Errorf("a name that no instance has is left out: %v", got)
	}
	alarm("lobby", "stop")
	want("a stop for one", "Wall/stage")
	if m := notices(other(), "panelsOffline"); len(m) != 1 || len(m[0]["offline"].([]any)) != 1 {
		t.Errorf("the user's other page heard %v", m)
	}
	alarm("stage", "clear")
	want("Clear for now", "")

	// On the alert of the whole panel, a stop for its last instance takes this alert away, and the next one still comes.
	clk.advance(50 * time.Second)
	a.monSweep()
	want("the whole panel", "Wall!")
	alarm("desk", "stop")
	want("a stop for the last one", "")
	if !a.mon.watching(idOf(a, "Ana"), id) {
		t.Fatal("a stop for one instance ended the panel's watch")
	}
	keepalive(a, id, ana, "Desk")
	clk.advance(50 * time.Second)
	a.monSweep()
	want("the next outage of the panel", "Wall!")

	// Clear for now on the panel takes the instances under it away too.
	alarm("", "clear")
	keepalive(a, id, ana, "Desk")
	want("one is back after a clear of the panel", "")

	watchInst(t, a, id, ana, "Stage", 204)
	alarm("", "stop")
	want("a stop for the panel", "")
	p := panelOf(t, a, id, ana)
	if p["watching"] != false || len(strs(p["watchingInstances"])) != 0 || len(strs(p["leftOutInstances"])) != 0 {
		t.Errorf("a stop for the panel kept %v", p)
	}
}

// Someone who watches one instance by name can stop the panel from that alert.
func TestAlarmStopPanelFromOneWatchedInstance(t *testing.T) {
	a, _ := monApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	watchInst(t, a, id, ana, "Lobby", 204)
	watchInst(t, a, id, ana, "Stage", 204)
	c, _ := signedIn(t, a, "10.0.0.1", "1234")
	a.serveAlarm(c, &inMsg{T: "panelAlarm", Panel: id, Action: "stop"})
	if got := a.mon.watchedInstances(idOf(a, "Ana"), id); len(got) != 0 {
		t.Errorf("still watched: %v", got)
	}
}
