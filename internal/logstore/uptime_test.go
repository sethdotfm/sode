package logstore

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }
func ms(t time.Time) int64           { return t.UnixMilli() }
func openAt(t *testing.T, path string, c *clock) *Uptime {
	t.Helper()
	u, err := openUptime(path, c.now)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// The time that the first connect takes is not a drop. A first try that fails was down from the start.
func TestUptimeCountsFromTheFirstConnect(t *testing.T) {
	for _, up := range []bool{true, false} {
		c := &clock{time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)}
		u := openAt(t, "", c)
		start := c.t
		c.add(20 * time.Second)
		u.State(up)
		want := UptimeTrans{ms(start), StateDown}
		if up {
			want = UptimeTrans{ms(c.t), StateUp}
		}
		c.add(time.Hour)
		if r := u.Range(ms(start)-1, ms(c.t), 60_000); r.Start != "" || len(r.Trans) != 1 || r.Trans[0] != want {
			t.Fatalf("up %v: %+v, want only %+v", up, r, want)
		}
	}
}

func TestUptimeRangeSlotsAndCurrentMinute(t *testing.T) {
	c := &clock{time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)}
	u := openAt(t, "", c)
	start := c.t
	c.add(time.Minute)
	u.State(true)
	c.add(10 * time.Minute) // 12:11
	u.Note(Sent{Result: "nak", Tries: 3})
	u.Note(Sent{Result: "ack", Tries: 1, AckMs: SlowAckMs + 1})
	u.Note(Sent{Result: "ack", Tries: 1, AckMs: 5}) // fine: not counted
	c.add(20 * time.Minute)                         // 12:31
	u.State(false)

	r := u.Range(ms(start), ms(start.Add(time.Hour)), 15*60_000)
	if r.Start != "" {
		t.Fatalf("start = %q", r.Start)
	}
	if len(r.Trans) != 2 || r.Trans[0].S != StateUp || r.Trans[1].S != StateDown {
		t.Fatalf("trans = %+v", r.Trans)
	}
	if len(r.Counts) != 1 || r.Counts[0] != (UptimeSlot{I: 0, Bad: 1, Slow: 1}) {
		t.Fatalf("counts = %+v", r.Counts)
	}
	if r := u.Range(ms(start.Add(-time.Hour)), ms(start.Add(-time.Minute)), 60_000); r.Start != "" || len(r.Trans) != 0 {
		t.Fatalf("before the record: %+v", r)
	}
}

func TestUptimeReopenAfterCrashIsDownFromLastAlive(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "uptime.jsonl")
	c := &clock{time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)}
	u := openAt(t, path, c)
	c.add(time.Minute)
	u.State(true)
	c.add(time.Minute)
	u.Note(Sent{Result: "noack", Tries: 3})
	c.add(2 * time.Minute) // 12:04
	u.flush()
	u.writeAlive()
	c.add(time.Hour)
	v := openAt(t, path, c)

	var states []string
	for _, tr := range v.trans {
		states = append(states, tr.S)
	}
	if got := strings.Join(states, ","); got != "up,off" {
		t.Fatalf("states = %s", got)
	}
	if off := v.trans[1]; off.T != ms(time.Date(2026, 10, 29, 12, 4, 0, 0, time.UTC)) {
		t.Fatalf("off at %v, want the alive stamp", time.UnixMilli(off.T).UTC())
	}
	if len(v.mins) != 1 || v.mins[0].Bad != 1 {
		t.Fatalf("minutes = %+v", v.mins)
	}
}

func TestUptimeCleanStopIsNotCutShort(t *testing.T) {
	path := filepath.Join(t.TempDir(), "u.jsonl")
	c := &clock{time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)}
	u := openAt(t, path, c)
	c.add(time.Minute)
	u.setState(StateOff, c.t)
	u.flush()
	c.add(time.Hour)
	v := openAt(t, path, c)
	if n := len(v.trans); n != 1 || v.trans[0].S != StateOff || v.trans[0].T != ms(c.t.Add(-time.Hour)) {
		t.Fatalf("trans = %+v", v.trans)
	}
}

func TestUptimePrunesOldLinesKeepingTheStateBefore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "u.jsonl")
	now := time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)
	old := now.Add(-uptimeKeep - 48*time.Hour)
	body := `{"t":` + itoa(ms(old)) + `,"s":"up"}` + "\n" +
		`{"m":` + itoa(ms(old)/60_000) + `,"bad":2}` + "\n" +
		"garbage\n" +
		`{"t":` + itoa(ms(now.Add(-time.Hour))) + `,"s":"off"}` + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	u := openAt(t, path, &clock{now})
	if len(u.mins) != 0 {
		t.Fatalf("old minute kept: %+v", u.mins)
	}
	if len(u.trans) != 2 || u.trans[0].S != StateUp {
		t.Fatalf("trans = %+v", u.trans)
	}
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), "garbage") {
		t.Fatal("damaged line was written back")
	}
}

func TestUptimeRangeClampedAndSlotsBounded(t *testing.T) {
	c := &clock{time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)}
	u := openAt(t, "", c)
	for i := 0; i < 5; i++ {
		u.Note(Sent{Result: "nak", Tries: 1})
		c.add(time.Minute)
	}
	r := u.Range(ms(c.t.AddDate(-10, 0, 0)), ms(c.t), 3600_000)
	if len(r.Counts) != 1 {
		t.Fatalf("counts = %+v", r.Counts)
	}
	if first := r.Counts[0].I; first < 0 || first > int(uptimeKeep/time.Hour) {
		t.Fatalf("slot index %d outside the kept range", first)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// A flush that fails loses nothing: the next good one writes every state and count.
func TestUptimeFailedFlushIsWrittenLater(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	os.Mkdir(dir, 0o700)
	path := filepath.Join(dir, "uptime.jsonl")
	c := &clock{time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)}
	u := openAt(t, path, c)
	c.add(time.Minute)
	u.State(true)
	u.Note(Sent{Result: "nak", Tries: 3})
	c.add(time.Minute)
	os.Rename(dir, dir+"-away")
	u.flush()
	os.Rename(dir+"-away", dir)
	u.flush() // nothing new, and still something to write
	want := `{"t":1793275260000,"s":"up"}` + "\n" + `{"m":29887921,"bad":1}` + "\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("file\n got %s\nwant %s", got, want)
	}
	c.add(time.Minute)
	u.State(false)
	u.flush()
	if got := readFile(t, path); got != want+`{"t":1793275380000,"s":"down"}`+"\n" {
		t.Fatalf("after the next change\n%s", got)
	}
}

// A file that cannot be read to its end moves aside whole, and Sode starts.
func TestUptimeUnreadableFileMovesAside(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uptime.jsonl")
	os.Mkdir(path, 0o700) // a read of it fails
	u, err := OpenUptime(path)
	if err != nil {
		t.Fatal(err)
	}
	u.State(true)
	u.flush()
	if n := strings.Count(readFile(t, path), "\n"); n != 1 {
		t.Fatalf("%d lines", n)
	}
	if m, _ := filepath.Glob(path + ".bad-*"); len(m) != 1 {
		t.Fatalf("aside: %v", m)
	}
}

// A rename that fails keeps the record in the file that has it.
func TestUptimeFailedRenameKeepsItsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uptime.jsonl")
	c := &clock{time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)}
	u, err := openAt(t, path, c).OpenFor("old")
	if err != nil {
		t.Fatal(err)
	}
	u.State(true)
	u.flush()
	os.MkdirAll(filepath.Join(ownPath(path, "new"), "x"), 0o700) // a file cannot replace it
	u.SetRouter("new")
	c.add(time.Minute)
	u.State(false)
	u.flush()
	if n := strings.Count(readFile(t, ownPath(path, "old")), "\n"); n != 2 {
		t.Fatalf("%d lines in the file of the old UID, want 2", n)
	}
}
