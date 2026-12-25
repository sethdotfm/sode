package logstore

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func openHist(t *testing.T, path string, capBytes int64) *History {
	t.Helper()
	h, err := OpenHistoryCap(path, capBytes)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func wantIDs(t *testing.T, h *History, lo, hi int) []Entry {
	t.Helper()
	page, err := h.Page(-1, 10000)
	if err != nil || len(page) != hi-lo {
		t.Fatalf("%d entries, want %d to %d (%v)", len(page), lo, hi-1, err)
	}
	for i, e := range page {
		if e.ID != hi-1-i || e.Dst != e.ID {
			t.Fatalf("entry %d is %+v", hi-1-i, e)
		}
	}
	return page
}

// Entries that the file did not take keep ids of their own and all they hold, and reach the file when it works again.
func TestHistoryFailedWritesKeepTheirEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, HistoryCap)
	if err := h.Append(&Entry{Dst: 0}); err != nil {
		t.Fatal(err)
	}
	h.cur.f.Close() // stands for a disk that refuses each write
	for i := 1; i < 200; i++ {
		e := &Entry{Dst: i, Prev: [][2]int{{1, i}}}
		if err := h.Append(e); err == nil || e.ID != i {
			t.Fatalf("append %d: id %d, %v", i, e.ID, err)
		}
	}
	if e, ok := h.Get(7); !ok || e.Dst != 7 || e.Prev[0][1] != 7 {
		t.Fatalf("entry 7: %+v %v", e, ok)
	}
	if _, ok := h.Update(7, func(e *Entry) { e.Err = "late" }); !ok {
		t.Fatal("no update of an entry that is not saved")
	}
	if n, why := h.Unsaved(); n != 199 || why == "" || strings.Contains(why, path) {
		t.Fatalf("unsaved %d %q", n, why)
	}
	h.Retry(time.Hour)
	if n, _ := h.Unsaved(); n != 199 {
		t.Fatalf("retry came too early: %d unsaved", n)
	}
	h.Retry(0)
	if n, why := h.Unsaved(); n != 0 || why != "" {
		t.Fatalf("after the disk works again: %d unsaved, %q", n, why)
	}
	if err := h.Append(&Entry{Dst: 200}); err != nil {
		t.Fatal(err)
	}
	wantIDs(t, h, 0, 201)
	h2 := openHist(t, path, HistoryCap)
	page := wantIDs(t, h2, 0, 201)
	if page[200-7].Err != "late" {
		t.Fatalf("the change of entry 7 is gone: %+v", page[200-7])
	}
}

// A change of an old entry that the file did not take shows at once and reaches the file later.
func TestHistoryFailedUpdateIsNotLost(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, HistoryCap)
	for i := 0; i < 300; i++ {
		h.Append(&Entry{Dst: i})
	}
	h.cur.f.Close()
	if _, ok := h.Update(290, func(e *Entry) { e.Err = "late" }); !ok {
		t.Fatal("update refused")
	}
	if n, why := h.Unsaved(); n != 1 || why == "" {
		t.Fatalf("unsaved %d %q", n, why)
	}
	if e, _ := h.Get(290); e.Err != "late" {
		t.Fatalf("entry %+v", e)
	}
	h.Retry(0)
	if e, _ := openHist(t, path, HistoryCap).Get(290); e.Err != "late" || e.Dst != 290 {
		t.Fatalf("after a restart %+v", e)
	}
}

// While a write waits for the disk, new entries, reads and changes go on.
func TestHistorySlowDiskHoldsNoCaller(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, HistoryCap)
	h.Append(&Entry{Dst: 0})
	h.fileMu.Lock() // a write that does not end
	start := time.Now()
	for i := 1; i < 50; i++ {
		h.Append(&Entry{Dst: i})
	}
	h.Update(0, func(e *Entry) { e.Err = "late" })
	page := wantIDs(t, h, 0, 50)
	if page[49].Err != "late" {
		t.Fatalf("entry 0 %+v", page[49])
	}
	if d := time.Since(start); d > 20*time.Second { // one caller waits diskWaitTest, the 49 others do not
		t.Fatalf("it took %v", d)
	}
	if n, why := h.Unsaved(); n != 0 {
		t.Fatalf("a write on its way reads as not saved: %d %q", n, why)
	}
	h.mu.Lock()
	h.since = time.Now().Add(-time.Minute)
	h.mu.Unlock()
	if n, why := h.Unsaved(); n != 50 || why != "the disk does not answer" {
		t.Fatalf("unsaved %d %q", n, why)
	}
	h.fileMu.Unlock()
	for !h.disk.Do(func() {}) {
		time.Sleep(time.Millisecond)
	}
	page = wantIDs(t, openHist(t, path, HistoryCap), 0, 50)
	if page[49].Err != "late" {
		t.Fatalf("after a restart entry 0 %+v", page[49])
	}
}

// Over the cap the oldest file goes, and OnDrop hears how many entries went with it. The ids go on.
func TestHistoryCapTellsWhatItDrops(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	const capBytes = 40_000
	h := openHist(t, path, capBytes)
	at := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	dropped := 0
	var last time.Time
	h.OnDrop(func(n int, l time.Time, _ bool) { dropped += n; last = l })
	const all = 1000
	for i := 0; i < all; i++ {
		if err := h.Append(&Entry{Dst: i, Time: at.Add(time.Duration(i) * time.Minute)}); err != nil {
			t.Fatal(err)
		}
		if h.First() != dropped {
			t.Fatalf("the oldest entry is %d, and OnDrop heard of %d", h.First(), dropped)
		}
	}
	if dropped == 0 || !last.Equal(at.Add(time.Duration(dropped-1)*time.Minute)) {
		t.Fatalf("dropped %d, the last at %v", dropped, last)
	}
	size := int64(0)
	for _, p := range []string{path, rotatedPath(path)} {
		st, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		size += st.Size()
	}
	if size > capBytes {
		t.Fatalf("%d bytes, cap %d", size, capBytes)
	}
	wantIDs(t, h, dropped, all)
	for _, id := range []int{dropped, all - 200, all - 1} { // one in each file, and one in memory
		if _, ok := h.Update(id, func(e *Entry) { e.Err = "a longer line than the one it replaces" }); !ok {
			t.Fatalf("no update of %d", id)
		}
	}
	if _, ok := h.Update(dropped-1, func(e *Entry) { e.Err = "x" }); ok {
		t.Fatal("changed an entry that went")
	}
	h2 := openHist(t, path, capBytes)
	page := wantIDs(t, h2, dropped, all)
	for _, id := range []int{dropped, all - 200, all - 1} {
		if page[all-1-id].Err == "" {
			t.Fatalf("the change of %d is gone", id)
		}
	}
	if n, err := h2.Clear(); err != nil || n != all-dropped {
		t.Fatalf("clear %d %v", n, err)
	}
	if h3 := openHist(t, path, capBytes); h3.Len() != 0 || h3.First() != all {
		t.Fatalf("after a clear and a restart: %d entries from %d", h3.Len(), h3.First())
	}
}

// A file from a release with no cap is bigger than the cap. An update drops nothing of it before the log goes on.
func TestHistoryBigOldFileStays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, HistoryCap)
	for i := 0; i < 500; i++ {
		h.Append(&Entry{Dst: i})
	}
	h2 := openHist(t, path, 2000)
	h2.OnDrop(func(n int, _ time.Time, _ bool) { t.Errorf("dropped %d", n) })
	h2.Append(&Entry{Dst: 500})
	wantIDs(t, h2, 0, 501)
	wantIDs(t, openHist(t, path, 2000), 0, 501)
}

// A release that knows only the one file can start the ids again. The older file then goes aside: one id, one entry.
func TestHistoryOlderFileThatDoesNotFit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	os.WriteFile(rotatedPath(path), []byte(`{"id":0,"dst":0}`+"\n"+`{"id":1,"dst":1}`+"\n"), 0o600)
	os.WriteFile(path, []byte(`{"id":0,"dst":0}`+"\n"), 0o600)
	wantIDs(t, openHist(t, path, HistoryCap), 0, 1)
	if m, _ := filepath.Glob(rotatedPath(path) + ".bad-*"); len(m) != 1 {
		t.Fatalf("set aside: %v", m)
	}
}

// Ids go on after Clear and a restart, so an id that an API client kept never names a new entry.
func TestHistoryIDsGoOnAfterClearAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, HistoryCap)
	for i := 0; i < 13; i++ {
		h.Append(&Entry{Dst: i})
	}
	if _, err := h.Clear(); err != nil {
		t.Fatal(err)
	}
	h = openHist(t, path, HistoryCap)
	e := &Entry{Dst: 13}
	h.Append(e)
	if _, ok := h.Get(12); ok || e.ID != 13 {
		t.Fatalf("the first entry after a clear and a restart has id %d", e.ID)
	}
	wantIDs(t, openHist(t, path, HistoryCap), 13, 14)
}

// A kill at any step of Clear gives no id again, and brings back no entry without all the newer ones.
func TestHistoryKilledClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, 4000)
	for h.First() == 0 {
		h.Append(&Entry{Dst: h.Len()})
	}
	first, next := h.First(), h.First()+h.Len()
	cur := h.cur.first
	var lens []int
	h.clearStep = func() {
		killed := filepath.Join(t.TempDir(), "h.jsonl")
		for _, from := range []func(string) string{basePath, rotatedPath, func(p string) string { return p }} {
			if b, err := os.ReadFile(from(path)); err == nil {
				os.WriteFile(from(killed), b, 0o600)
			}
		}
		k := openHist(t, killed, 4000)
		lens = append(lens, k.Len())
		if k.First()+k.Len() != next {
			t.Errorf("step %d: the next id is %d, want %d", len(lens), k.First()+k.Len(), next)
		}
	}
	if _, err := h.Clear(); err != nil {
		t.Fatal(err)
	}
	if want := []int{next - first, next - cur, 0}; !slices.Equal(lens, want) {
		t.Fatalf("entries after each step %v, want %v", lens, want)
	}
}

// Entries that never reached the file are gone after a restart, and their ids go to no other entry.
func TestHistoryLostIDsAreNotGivenAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, HistoryCap)
	h.Append(&Entry{Dst: 0})
	h.cur.f.Close()
	for i := 1; i < 5; i++ {
		h.Append(&Entry{Dst: i})
	}
	h.Flush(time.Second)
	for range 2 { // the empty lines load too
		h = openHist(t, path, HistoryCap)
		if _, ok := h.Get(3); ok || h.First() != 0 || h.Len() != 5 {
			t.Fatalf("entry 3 %v, %d ids from %d", ok, h.Len(), h.First())
		}
		if page, err := h.Page(-1, 10); err != nil || len(page) != 1 || page[0].ID != 0 {
			t.Fatalf("page %+v %v", page, err)
		}
	}
	e := &Entry{Dst: 5}
	h.Append(e)
	h.Update(0, func(e *Entry) { e.Err = "late" }) // writes the file again
	h = openHist(t, path, HistoryCap)
	page, _ := h.Page(-1, 10)
	if e.ID != 5 || len(page) != 2 || page[0].ID != 5 || page[1].Err != "late" {
		t.Fatalf("id %d, page %+v", e.ID, page)
	}

	// With no entry in the file, the ids go on too.
	path = filepath.Join(t.TempDir(), "h.jsonl")
	h = openHist(t, path, HistoryCap)
	h.cur.f.Close()
	h.Append(&Entry{})
	h.Flush(time.Second)
	if h = openHist(t, path, HistoryCap); h.First() != 1 || h.Len() != 0 {
		t.Fatalf("%d ids from %d", h.Len(), h.First())
	}
}

// Flush waits for a slow disk, also after an earlier write took too long.
func TestHistoryFlushWaitsForASlowDisk(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, HistoryCap)
	h.fileMu.Lock()
	h.Append(&Entry{Dst: 0})
	h.Append(&Entry{Dst: 1})
	time.AfterFunc(600*time.Millisecond, h.fileMu.Unlock)
	h.Flush(20 * time.Second)
	wantIDs(t, openHist(t, path, HistoryCap), 0, 2)

	h.fileMu.Lock()
	defer h.fileMu.Unlock()
	start := time.Now()
	h.Flush(300 * time.Millisecond)
	if d := time.Since(start); d < 200*time.Millisecond || d > 10*time.Second {
		t.Fatalf("a silent disk held Flush for %v", d)
	}
}

// After a start, the page of a hello comes from memory.
func TestHistoryNewestEntriesAreInMemoryAfterAStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, 12_000)
	for i := range 200 { // the newest ones are in both files
		h.Append(&Entry{Dst: i})
	}
	h = openHist(t, path, 12_000)
	if n := len(h.cur.offs); n >= histTail {
		t.Fatalf("%d entries in the newest file: the test needs both files", n)
	}
	h.old.f.Close()
	h.cur.f.Close()
	page, err := h.Page(-1, histTail)
	if err != nil || len(page) != histTail || page[0].Dst != 199 || page[histTail-1].Dst != 200-histTail {
		t.Fatalf("%d entries, %v", len(page), err)
	}
}

// A disk that stays silent does not fill the memory. The oldest entries that wait go, and OnDrop hears of them. The ids
// of the rest stay as they are.
func TestHistoryWaitingEntriesHaveALimit(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, HistoryCap)
	h.waiting = 100
	gone := 0
	var last time.Time
	h.OnDrop(func(n int, at time.Time, lost bool) {
		gone += n
		last = at
		if !lost {
			t.Error("reads as the size cap")
		}
	})
	at := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	add := func(from, to int) {
		for i := from; i < to; i++ {
			e := &Entry{Dst: i, Time: at.Add(time.Duration(i) * time.Second)}
			if h.Append(e); e.ID != i {
				t.Fatalf("entry %d has id %d", i, e.ID)
			}
		}
	}
	add(0, 5)
	h.fileMu.Lock()
	add(5, 300)
	h.mu.Lock()
	waiting, queued := len(h.mem)-h.saved, h.queued
	h.mu.Unlock()
	if waiting > 100 || !queued || gone < 195 || !last.Equal(at.Add(time.Duration(4+gone)*time.Second)) {
		t.Fatalf("%d wait, %d went, the last at %v", waiting, gone, last)
	}
	if _, ok := h.Get(10); ok {
		t.Fatal("entry 10 is still there")
	}
	h.fileMu.Unlock()
	h.Flush(20 * time.Second)
	add(300, 302)
	h.Flush(20 * time.Second) // the queue can still count as late, and then Append does not wait
	for _, x := range []*History{h, openHist(t, path, HistoryCap)} {
		page, err := x.Page(-1, 1000)
		if err != nil || len(page) != 302-gone || x.Len() != 302 {
			t.Fatalf("%d entries of %d, %d went, %v", len(page), x.Len(), gone, err)
		}
		for _, e := range page {
			if e.ID != e.Dst || (e.ID >= 5 && e.ID < 5+gone) {
				t.Fatalf("entry %+v", e)
			}
		}
	}
}

// An entry can go while its own write is under way. It is then in the file after all, and the others keep their ids.
func TestHistoryEntryGoesDuringItsWrite(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "h.jsonl")
	h := openHist(t, path, 4000)
	h.waiting = 3
	next, lost := 0, 0
	var mid atomic.Bool
	done := make(chan struct{})
	add := func() {
		next++
		h.Append(&Entry{Dst: next - 1})
	}
	h.OnDrop(func(n int, _ time.Time, gone bool) {
		if gone {
			lost += n
		} else if !mid.Swap(true) { // the size cap, in the middle of the write of the newest entry
			for range 6 {
				add()
			}
			close(done)
		}
	})
	for !mid.Load() {
		add()
	}
	<-done
	h.Flush(20 * time.Second)
	if lost != 4 {
		t.Fatalf("%d went", lost)
	}
	for _, x := range []*History{h, openHist(t, path, 4000)} {
		page, _ := x.Page(-1, 1000)
		if x.First()+x.Len() != next || len(page) != x.Len()-lost+1 {
			t.Fatalf("%d entries of %d, next %d", len(page), x.Len(), next)
		}
		for _, e := range page {
			if e.ID != e.Dst {
				t.Fatalf("entry %d has the id of another: %+v", e.Dst, e)
			}
		}
	}
}
