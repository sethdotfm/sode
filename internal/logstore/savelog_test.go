package logstore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func saveRow(by string) Sent {
	e := Sent{Kind: KindSettings, Why: "save", By: by, Result: "ok", Cmd: -1, Wire: -1, Dst: -1, Src: -1}
	e.Save = &SettingsSave{Fields: []SavedField{{Key: "hiddenDsts", Old: []byte(`"a"`), New: []byte(`"b"`)}}}
	return e
}

func TestSaveLogKeepsRowsAcrossRestartAndDropsOld(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings-saves.jsonl")
	c := &clock{time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l, err := openSaveLog(path, c.now, keepBytes)
	if err != nil {
		t.Fatal(err)
	}
	for i, by := range []string{"Ada", "Ana", "Bo", "Cy"} {
		e := saveRow(by)
		e.Time, e.Seq = c.t, int64(10*(i+1))
		if err := l.Append(&e); err != nil {
			t.Fatal(err)
		}
		c.add(100 * 24 * time.Hour)
	}
	// Ada's row is now 400 days old, Ana's 300.
	l2, err := openSaveLog(path, c.now, keepBytes)
	if err != nil {
		t.Fatal(err)
	}
	rows := l2.Between(-1, 1<<62)
	if len(rows) != 3 || rows[2].By != "Ana" || rows[2].Save == nil || rows[2].ID != 2 {
		t.Fatalf("rows after 400 days = %+v", rows)
	}
	if n := l2.TakeUnsure(); n != 1 {
		t.Fatalf("%d rows went with a gap of 100 days between the saves, want 1", n)
	}
	e := saveRow("Di")
	if err := l2.Append(&e); err != nil || e.ID != 5 {
		t.Fatalf("next id = %d, %v", e.ID, err)
	}
}

// A clock that is years ahead or in 1970 for one save takes out no row.
func TestSaveLogOutlivesAClockJump(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings-saves.jsonl")
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	c := &clock{now}
	for i, at := range []time.Time{now, now.Add(time.Hour), time.Unix(60, 0), now.Add(2 * time.Hour), now.Add(3 * KeepAge), now.Add(3 * time.Hour)} {
		l, err := openSaveLog(path, c.now, keepBytes)
		if err != nil {
			t.Fatal(err)
		}
		c.t = at
		e := saveRow("Ada")
		e.Time, e.Seq = at, int64(i)
		if err := l.Append(&e); err != nil {
			t.Fatal(err)
		}
		if n := len(l.Between(-1, 100)); n != i+1 || l.TakeUnsure() != 0 {
			t.Fatalf("%d of %d rows are left after the save at %v", n, i+1, at)
		}
	}
}

// A damaged line goes from the file, and a copy of the whole file stays and has a name for the start row.
func TestSaveLogKeepsACopyOfADamagedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings-saves.jsonl")
	l, _ := OpenSaveLog(path)
	for range 3 {
		e := saveRow("Ada")
		e.Time = time.Now()
		if err := l.Append(&e); err != nil {
			t.Fatal(err)
		}
	}
	bad := strings.Replace(readFile(t, path), `"id":2`, `"id":\x00`, 1)
	os.WriteFile(path, []byte(bad), 0o600)
	l, err := OpenSaveLog(path)
	if err != nil || len(l.Between(-1, 100)) != 2 {
		t.Fatalf("%d rows, %v", len(l.Between(-1, 100)), err)
	}
	copies, _ := filepath.Glob(path + ".damaged-*")
	if len(copies) != 1 || readFile(t, copies[0]) != bad {
		t.Fatalf("copies %v", copies)
	}
	if d := l.Damaged(); len(d) != 1 || !strings.Contains(d[0], "1 damaged lines") || !strings.Contains(d[0], copies[0]) {
		t.Fatalf("damaged %q", d)
	}
	if l, _ := OpenSaveLog(path); len(l.Damaged()) != 0 {
		t.Fatalf("the next start says it again: %q", l.Damaged())
	}
}

func TestSaveLogDropsOldestOverSizeCap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings-saves.jsonl")
	c := &clock{time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l, err := openSaveLog(path, c.now, 2000)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 40 {
		e := saveRow("Ada")
		e.Time, e.Seq = c.t, int64(i)
		if err := l.Append(&e); err != nil {
			t.Fatal(err)
		}
	}
	fi, err := os.Stat(path)
	if err != nil || fi.Size() > 2000 {
		t.Fatalf("file size %v over the cap: %v", fi.Size(), err)
	}
	rows := l.Between(-1, 1<<62)
	if len(rows) == 0 || rows[0].Seq != 39 || rows[len(rows)-1].Seq == 0 {
		t.Fatalf("kept %d rows, newest %d", len(rows), rows[0].Seq)
	}
	// Anchors in (lo, hi], newest first.
	got := l.Between(36, 38)
	if len(got) != 2 || got[0].Seq != 38 || got[1].Seq != 37 {
		t.Fatalf("Between(36, 38) = %+v", got)
	}
}

func TestUptimeDropsOldestOverSizeCap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uptime.jsonl")
	c := &clock{time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)}
	u, err := openUptimeCap(path, c.now, 600)
	if err != nil {
		t.Fatal(err)
	}
	for range 40 {
		c.add(time.Minute)
		u.State(true)
		c.add(time.Minute)
		u.State(false)
	}
	u.flush()
	v, err := openUptimeCap(path, c.now, 600)
	if err != nil {
		t.Fatal(err)
	}
	fi, _ := os.Stat(path)
	if fi.Size() > 600 {
		t.Fatalf("uptime file %d bytes, over the cap", fi.Size())
	}
	if n := len(v.trans); n < 3 || v.trans[n-1].S != StateOff {
		t.Fatalf("kept %d changes", n)
	}
}

// A row of any size loads again, and so do the rows after it. No id is given two times.
func TestSaveLogLongRowHidesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings-saves.jsonl")
	c := &clock{time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l, _ := openSaveLog(path, c.now, 64<<20)
	for i := range 3 {
		e := saveRow("Ada")
		e.Time, e.Seq = c.t, int64(i)
		if i == 1 {
			e.Note = strings.Repeat("x", 4<<20+10)
		}
		if err := l.Append(&e); err != nil {
			t.Fatal(err)
		}
	}
	l2, err := openSaveLog(path, c.now, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	e := saveRow("Bo")
	if err := l2.Append(&e); err != nil || e.ID != 4 {
		t.Fatalf("next id %d, %v", e.ID, err)
	}
	if n := len(l2.Between(-1, 100)); n != 4 {
		t.Fatalf("%d rows, want 4", n)
	}
}

// A last line cut short by a crash does not join the next row.
func TestSaveLogMendsACutLastLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings-saves.jsonl")
	c := &clock{time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	for i := range 3 {
		l, err := openSaveLog(path, c.now, keepBytes)
		if err != nil {
			t.Fatal(err)
		}
		e := saveRow("Ada")
		e.Time = c.t
		if err := l.Append(&e); err != nil || e.ID != int64(i+1) {
			t.Fatalf("id %d, %v", e.ID, err)
		}
		b := readFile(t, path)
		os.WriteFile(path, []byte(strings.TrimSuffix(b, "\n")), 0o600)
	}
}
