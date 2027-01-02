package logstore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestHistoryBadLineHidesNothingOlder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	os.WriteFile(path, []byte(`{"id":0,"src":1}`+"\n"+`{"id":1,"src":`+"\n"+`{"id":2,"src":3}`+"\n"), 0o600)
	h, err := OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	page, err := h.Page(-1, 10)
	if err != nil || len(page) != 2 || page[1].Src != 1 {
		t.Fatalf("page %+v err %v", page, err)
	}
	if d := h.Damaged(); len(d) != 1 || !strings.Contains(d[0], "1 damaged lines") {
		t.Fatalf("damaged %q", d)
	}
}

func TestHistoryPagingAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h, err := OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 25; i++ {
		if err := h.Append(&Entry{Src: i, OK: true}); err != nil {
			t.Fatal(err)
		}
	}
	page, err := h.Page(-1, 10)
	if err != nil || len(page) != 10 || page[0].ID != 24 || page[9].ID != 15 || page[0].Src != 24 {
		t.Fatalf("first page %+v err %v", page, err)
	}
	page, _ = h.Page(5, 10)
	if len(page) != 5 || page[4].ID != 0 {
		t.Fatalf("last page %+v", page)
	}

	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`{"id":25,"src":`)
	f.Close()
	h2, err := OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	if d := h2.Damaged(); len(d) != 1 || !strings.Contains(d[0], "the last entry") {
		t.Fatalf("damaged %q", d)
	}
	if h2.Len() != 25 {
		t.Fatalf("reopened len %d", h2.Len())
	}
	h2.Append(&Entry{Src: 99})
	page, _ = h2.Page(-1, 1)
	if page[0].ID != 25 || page[0].Src != 99 {
		t.Fatalf("after reopen %+v", page)
	}
}

// Ids go on after Clear, so an id from before it never names a new entry. A reopen keeps them going.
func TestHistoryClearKeepsIDsGoing(t *testing.T) {
	for _, path := range []string{filepath.Join(t.TempDir(), "h.jsonl"), ""} {
		h, _ := OpenHistory(path)
		for i := 0; i < 3; i++ {
			h.Append(&Entry{Src: i})
		}
		if n, err := h.Clear(); err != nil || n != 3 {
			t.Fatalf("clear: %d, %v", n, err)
		}
		if n, err := h.Clear(); err != nil || n != 0 {
			t.Fatalf("a second clear: %d, %v", n, err)
		}
		if h.Len() != 0 {
			t.Fatalf("len after clear %d", h.Len())
		}
		e := &Entry{Src: 7}
		h.Append(e)
		if _, ok := h.Get(0); ok || e.ID != 3 {
			t.Fatalf("%q: id %d after clear; entry 0 still found: %v", path, e.ID, ok)
		}
		if got, ok := h.Get(3); !ok || got.Src != 7 {
			t.Fatalf("%q: entry 3 %+v %v", path, got, ok)
		}
		if _, ok := h.Update(1, func(e *Entry) { e.Src = 9 }); ok {
			t.Errorf("%q: update of a cleared id passed", path)
		}
		if page, _ := h.Page(-1, 10); len(page) != 1 || page[0].ID != 3 || page[0].Src != 7 {
			t.Fatalf("%q: page %+v", path, page)
		}
		if page, _ := h.Page(3, 10); len(page) != 0 {
			t.Fatalf("%q: page before 3 %+v", path, page)
		}
		if path == "" {
			continue
		}
		h2, _ := OpenHistory(path)
		e = &Entry{Src: 8}
		h2.Append(e)
		page, _ := h2.Page(-1, 10)
		if e.ID != 4 || len(page) != 2 || page[1].ID != 3 || page[1].Src != 7 {
			t.Fatalf("after reopen: id %d, page %+v", e.ID, page)
		}
	}
}

func TestHistoryPageKeepsGroups(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h, err := OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 7; i++ {
		e := &Entry{Dst: i}
		if i >= 2 && i <= 5 {
			e.Group, e.GroupN = "g", 4
		}
		h.Append(e)
	}
	page, _ := h.Page(-1, 2)
	if len(page) != 5 || page[4].ID != 2 {
		t.Fatalf("page %+v", page)
	}
	page, _ = h.Page(2, 2)
	if len(page) != 2 || page[1].ID != 0 {
		t.Fatalf("next page %+v", page)
	}
	h2, err := OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	page, _ = h2.Page(4, 1)
	if page[0].Group != "g" || page[0].GroupN != 4 {
		t.Fatalf("after reopen %+v", page[0])
	}
}

func TestHistoryUpdate(t *testing.T) {
	for _, name := range []string{"", "h.jsonl"} {
		path := name
		if path != "" {
			path = filepath.Join(t.TempDir(), name)
		}
		h, err := OpenHistory(path)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 5; i++ {
			h.Append(&Entry{Src: i, Failed: []int{1, 2}, Err: "short"})
		}
		long := "a much longer error than the one it replaces"
		e, ok := h.Update(2, func(e *Entry) { e.Failed, e.Late, e.Err, e.ID = []int{2}, []int{1}, long, 99 })
		if !ok || e.ID != 2 || e.Err != long {
			t.Fatalf("%q: update %+v %v", name, e, ok)
		}
		if _, ok := h.Update(5, func(*Entry) {}); ok {
			t.Fatal("updated an entry that isn't there")
		}
		if _, ok := h.Update(1, func(*Entry) {}); !ok {
			t.Fatal("no-op update failed")
		}
		check := func(h *History) {
			t.Helper()
			page, err := h.Page(-1, 10)
			if err != nil || len(page) != 5 {
				t.Fatalf("%q: page %+v err %v", name, page, err)
			}
			for i, e := range page {
				id := 4 - i
				if e.ID != id || e.Src != id {
					t.Fatalf("%q: entry %d is %+v", name, id, e)
				}
				if (id == 2) != (e.Err == long) || (id == 2) != (len(e.Late) == 1) {
					t.Fatalf("%q: entry %d amended wrongly: %+v", name, id, e)
				}
			}
		}
		check(h)
		h.Append(&Entry{Src: 5})
		if h.Len() != 6 {
			t.Fatalf("%q: len %d", name, h.Len())
		}
		h.Update(5, func(e *Entry) { e.Err = long })
		if path == "" {
			continue
		}
		h2, err := OpenHistory(path)
		if err != nil || h2.Len() != 6 {
			t.Fatalf("reopen: %v, len %d", err, h2.Len())
		}
		page, _ := h2.Page(-1, 10)
		if page[0].ID != 5 || page[0].Err != long || page[3].Err != long || page[3].ID != 2 {
			t.Fatalf("reopened %+v", page)
		}
		if m, _ := filepath.Glob(path + ".tmp-*"); len(m) != 0 {
			t.Fatalf("temp files left: %v", m)
		}
	}
}

// An entry handed out before an Update keeps its own slices: the update
// must not change them under a reader (a broadcast being marshalled).
func TestHistoryUpdateMemoryDoesNotAlias(t *testing.T) {
	h, _ := OpenHistory("")
	h.Append(&Entry{Failed: []int{1, 2, 3}, Now: [][2]int{{1, 5}}})
	before, _ := h.Page(-1, 1)
	h.Update(0, func(e *Entry) {
		e.Failed = slices.DeleteFunc(e.Failed, func(x int) bool { return x == 2 })
		e.Late = append(e.Late, 2)
	})
	if !slices.Equal(before[0].Failed, []int{1, 2, 3}) || len(before[0].Late) != 0 {
		t.Fatalf("earlier copy changed: %+v", before[0])
	}
	after, _ := h.Page(-1, 1)
	if !slices.Equal(after[0].Failed, []int{1, 3}) {
		t.Fatalf("update lost: %+v", after[0])
	}
}

// Pins every persisted key, so a Go rename cannot change what old files hold. TestOldWireKeysStillLoad in internal/app
// pins the keys that browsers send.
func TestOldHistoryKeysStillLoad(t *testing.T) {
	line := `{"id":3,"time":"2026-11-02T10:00:00Z","client":"c","src":1,"srcName":"s","dst":2,"dstName":"d","levels":[1],"prev":[[1,4]],"ok":false,"err":"e","undo":1,"retry":2,"failed":[1],"now":[[1,-1]],"already":[2],"group":"g","groupN":2,"preset":"P","ext":true,"followGroup":"f","follow":5,"found":true,"late":[3],"unsent":[4],"sendErr":"x","cut":true}`
	var e Entry
	if err := json.Unmarshal([]byte(line), &e); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var got, want map[string]any
	_ = json.Unmarshal(b, &got)
	_ = json.Unmarshal([]byte(line), &want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("history entry keys changed:\n got %s\nwant %s", b, line)
	}
}

// The file keeps the instance ID of a page, through a rewrite and a reopen. The entry as JSON never has it, since that
// is what Sode sends.
func TestHistoryKeepsTheInstanceIDInTheFileOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h, err := OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	h.Append(&Entry{Src: 1, InstanceID: "a1b2c3d4e5f60718"})
	h.Append(&Entry{Src: 2})
	if _, ok := h.Update(0, func(e *Entry) { e.OK = true }); !ok {
		t.Fatal("no update")
	}
	for range 2 {
		e, ok := h.Get(0)
		if !ok || e.InstanceID != "a1b2c3d4e5f60718" || !e.OK || e.Src != 1 {
			t.Fatalf("entry %+v", e)
		}
		if b, _ := json.Marshal(e); strings.Contains(string(b), e.InstanceID) {
			t.Fatalf("the entry as JSON holds the ID: %s", b)
		}
		if h, err = OpenHistory(path); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(path)
	if n := strings.Count(string(b), `"instanceId"`); n != 1 {
		t.Fatalf("%d lines have an ID, want 1: %s", n, b)
	}
}
