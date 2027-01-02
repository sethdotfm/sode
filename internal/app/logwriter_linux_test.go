package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// failingLog makes the event file and the router message file of a refuse each write. fix makes them work again.
func failingLog(t *testing.T, dir string) (fix func()) {
	t.Helper()
	var undo []func()
	for _, n := range []string{"sent.events.jsonl", "sent.jsonl"} {
		path := filepath.Join(dir, n)
		fix, _ := readOnlyUntil(t, path)
		undo = append(undo, fix)
	}
	return func() {
		for _, f := range undo {
			f()
		}
	}
}

func (a *App) logState() logUnsaved {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.logUnsaved
}

// A full disk loses no event row: it waits, each page hears of it at once, and it goes in when the disk works.
func TestLogRowsWaitForTheDisk(t *testing.T) {
	dir := settledTempDir(t)
	a := dataApp(t, dir)
	a.logRetry = 20 * time.Millisecond
	defer startLog(t, a)()
	got := registerAll(a, &client{ip: "10.0.0.9"})
	a.commandBy("Ana", "marker", "ok", "", nil)
	lastRow(t, a, "marker")
	fix := failingLog(t, dir)
	a.signInRow("Ana", "refused", "as Ana", nil, "10.0.0.5", false)
	a.commandBy("Ana", "userSignOutAll", "ok", "every session of Bo", nil)
	a.onTx(swp08.TxEvent{At: time.Now(), Msg: swp08.ExtConnect(0, 0, 1, 2), Result: "ack"})
	waitFor(t, "state with 2 rows that wait and 1 lost", func() bool { s := a.logState(); return s.N == 2 && a.txLost.Load() == 1 })
	told := false
	for _, m := range got() {
		told = told || m["t"] == "logUnsaved" && m["n"] == 2.0 && m["err"] != ""
	}
	if !told {
		t.Error("the open page heard nothing")
	}
	if m := helloMap(t, a); m["logUnsaved"] == nil {
		t.Error("a page that opens now gets nothing")
	}
	fix()
	e := lastRow(t, a, "logLost")
	if !strings.Contains(e.Note, "2 rows waited") || !strings.Contains(e.Note, "1 row is not in the log") || e.Result != "error" || e.Err == "" {
		t.Errorf("row %+v", e)
	}
	lastRow(t, a, "userSignIn")
	lastRow(t, a, "userSignOutAll")
	waitFor(t, "end of the banner", func() bool { return a.logState().Err == "" })
	if m := helloMap(t, a); m["logUnsaved"] != nil {
		t.Errorf("hello %v", m["logUnsaved"])
	}
	if last := got(); last[len(last)-1]["t"] != "logUnsaved" || last[len(last)-1]["err"] != nil {
		t.Errorf("the page did not hear the end: %v", last)
	}
}

// Sode stops while the disk takes no rows. The next start says how many are missing, one time.
func TestStartTellsOfLostLogRows(t *testing.T) {
	dir := settledTempDir(t)
	a := dataApp(t, dir)
	a.logRetry = 20 * time.Millisecond
	stop := startLog(t, a)
	a.commandBy("Ana", "marker", "ok", "", nil)
	lastRow(t, a, "marker")
	failingLog(t, dir)
	a.commandBy("Ana", "userSignOutAll", "ok", "", nil)
	waitFor(t, "row that waits", func() bool { return a.logState().N == 1 })
	stop() // with its stop row, 2 are lost
	for range 2 {
		a = dataApp(t, dir)
		stop = startLog(t, a)
		if e := lastRow(t, a, "logLost"); e.Note != "2 rows are not in the log, from before this start" {
			t.Errorf("row %+v", e)
		}
		stop()
	}
	n := 0
	for _, r := range logged(t, a) {
		if r.Why == "logLost" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d rows tell of it, want 1", n)
	}
}

// The Settings saves file fails alone: its row waits, and the other rows go on.
func TestSettingsSavesRowWaitsForTheDisk(t *testing.T) {
	dir := settledTempDir(t)
	a := dataApp(t, dir)
	a.logRetry = 20 * time.Millisecond
	defer startLog(t, a)()
	saves := filepath.Join(dir, "saves.jsonl")
	os.Remove(saves)
	os.Mkdir(saves, 0o700)
	e := event(logstore.KindSettings, "save", "Ana", "ok")
	e.Save = &logstore.SettingsSave{}
	a.logEvent(e)
	waitFor(t, "row that waits", func() bool { return a.logState().N == 1 })
	a.commandBy("Ana", "marker", "ok", "", nil)
	lastRow(t, a, "marker")
	os.Remove(saves)
	if e := lastRow(t, a, "logSaved"); !strings.Contains(e.Note, "1 row waited") {
		t.Errorf("row %+v", e)
	}
	if n := len(a.saves.Between(-1, 1<<62)); n != 1 {
		t.Errorf("%d Settings saves rows, want 1", n)
	}
}

// More rows than logWaiting: the oldest go, and they count as lost.
func TestWaitingLogRowsHaveALimit(t *testing.T) {
	dir := settledTempDir(t)
	a := dataApp(t, dir)
	a.logRetry = 20 * time.Millisecond
	failingLog(t, dir)
	w := logWriter{a: a}
	for range logWaiting + 1 {
		w.write(event(kindCommand, "marker", "Ana", "ok"))
	}
	if len(w.wait) != logWaiting+1-logWaiting/10 || w.owed != logWaiting/10 {
		t.Errorf("%d wait, %d lost", len(w.wait), w.owed)
	}
}

// Damaged lines in History, in the Settings saves and in the uptime record are in the start row.
func TestStartRowNamesDamagedLogLines(t *testing.T) {
	dir := settledTempDir(t)
	a := dataApp(t, dir)
	a.logRetry = 20 * time.Millisecond
	for i := range 3 {
		a.record(&logstore.Entry{Src: 1, Dst: 20 + i, Levels: []int{1}, Prev: [][2]int{}, OK: true})
		a.saves.Append(&logstore.Sent{Time: time.Now(), Kind: logstore.KindSettings, Cmd: -1, ID: int64(i), Save: &logstore.SettingsSave{}})
	}
	for f, old := range map[string]string{"history.jsonl": `"dst":21`, "saves.jsonl": `"id":2`} {
		p := filepath.Join(dir, f)
		b, _ := os.ReadFile(p)
		if !strings.Contains(string(b), old) {
			t.Fatalf("%s: %s", f, b)
		}
		os.WriteFile(p, []byte(strings.Replace(string(b), old, "\x00", 1)), 0o600)
	}
	os.WriteFile(filepath.Join(dir, "uptime.jsonl"), []byte("x\n"), 0o600)
	a = dataApp(t, dir)
	up, err := logstore.OpenUptime(filepath.Join(dir, "uptime.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	a.SetUptime(up)
	all := strings.Join(a.damaged, "\n")
	for _, want := range []string{"history.jsonl: 1 damaged lines", "saves.jsonl.damaged-", "uptime.jsonl.damaged-"} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q in %q", want, all)
		}
	}
}
