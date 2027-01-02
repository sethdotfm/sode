package logstore

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

const (
	// HistoryCap is the size of the two History files together, when SODE_HISTORY_MB does not give another.
	HistoryCap = 128 << 20
	// histTail entries stay in memory after their write, so the History page of a hello reads no file.
	histTail = 64
	// histSlow: a write that takes longer counts as a disk that does not answer.
	histSlow = 10 * time.Second
	// histWaiting entries can wait in memory for the disk. After that the oldest of them go, some at a time.
	histWaiting = 50_000
)

// logFileMode: History, the sent log and the Settings saves log hold names, addresses and settings, so only Sode's user
// reads them.
const logFileMode = 0o600

// histSeg is one History file. Line i holds the entry with id first+i.
type histSeg struct {
	f     *os.File // nil with no file
	offs  []int64
	size  int64
	first int
	named bool // a line gave first; else the file has no entry
	bad   int  // lines that hold no entry and are not the empty line of a lost one
	cut   bool // the last line had no end, and went
}

func (s *histSeg) end() int { return s.first + len(s.offs) }

func (s *histSeg) line(i int) (off, n int64) {
	end := s.size
	if i+1 < len(s.offs) {
		end = s.offs[i+1]
	}
	return s.offs[i], end - s.offs[i]
}

// History is JSONL in path and path.1 (rotatedPath), together under a size cap. When path passes half the cap it
// replaces .1, and OnDrop hears of the entries that went. With no path, entries live in memory.
//
// An entry gets its id and is in memory first. Its write comes after that, and a failed write is done again (Retry).
// So a read, a take or a new entry never waits for the disk, and an entry keeps its id while the disk is full.
//
// fileMu is held for a whole write and comes before mu. mu guards the fields and is never held across disk work, so
// Append, Page and Get cannot stop on it. Append, Update, Retry and Clear write, so never call them with App.mu held.
type History struct {
	fileMu sync.Mutex
	disk   config.WriteQueue
	torn   bool // cur can hold part of a line past cur.size; under fileMu

	updMu sync.Mutex // one Update at a time: each one reads, changes and stores an entry

	mu       sync.Mutex
	path     string
	half     int64
	old, cur *histSeg // old is nil until the first rotation
	mem      []Entry  // the newest entries, oldest first
	saved    int      // how many of mem are in the file too; 0 while lost is not
	lost     int      // ids after the file and before mem whose entries are gone. The file gets an empty line for each.
	writing  bool     // mem[saved], or the first lost id when it went meanwhile, is on its way to the file
	queued   bool     // a save waits in disk that has not begun
	waiting  int      // histWaiting, but in tests
	changed  map[int]*Entry
	failed   error     // of the last write; nil when it was good
	failedAt time.Time // when that was
	since    time.Time // the last progress of the writes, while an entry waits
	// oldRouter gives the router of an entry with no router (an older release wrote it). In Sode it is routerUIDOf's
	// answer for a blank UID. That is the one router, or blank with two or more routers, so the entry is on no router.
	// The file keeps the blank.
	oldRouter func() string
	onDrop    func(n int, last time.Time, lost bool)

	damaged []string // what the open could not read

	clearStep func() // a test seam: after each step of Clear on the disk
}

// first and next are the id of the oldest entry and the id that the next one gets. Caller holds mu.
func (h *History) first() int {
	if h.old != nil {
		return h.old.first
	}
	return h.cur.first
}

func (h *History) next() int { return h.cur.end() + h.lost + len(h.mem) - h.saved }

// basePath holds the next id at the last Clear, or at a stop of Sode with entries that the file did not take (Flush).
// Thus an id that a caller has never names a new entry, also after a restart.
func basePath(path string) string { return path + ".base" }

func OpenHistory(path string) (*History, error) { return OpenHistoryCap(path, HistoryCap) }

func OpenHistoryCap(path string, capBytes int64) (*History, error) {
	h := &History{path: path, half: capBytes / 2, waiting: histWaiting, cur: &histSeg{}, changed: map[int]*Entry{}}
	if path == "" {
		return h, nil
	}
	if h.half < 1 {
		return nil, errors.New("history: size cap too small")
	}
	// A write cut short by a kill leaves its temp file.
	temps, _ := filepath.Glob(path + ".tmp-*")
	for _, p := range temps {
		os.Remove(p)
	}
	cur, err := openHistSeg(path, true)
	if err != nil {
		return nil, err
	}
	old, err := openHistSeg(rotatedPath(path), false)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		cur.f.Close()
		return nil, err
	}
	if old != nil && len(old.offs) == 0 {
		old.f.Close()
		old = nil
	}
	b, _ := os.ReadFile(basePath(path))
	base, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	switch {
	case !cur.named && old != nil:
		cur.first = old.end()
	case len(cur.offs) == 0:
		cur.first = max(base, 0)
	case old != nil && old.end() != cur.first:
		// A release with no .1 file cleared or started the ids again. An id must name one entry.
		old.f.Close()
		bad := rotatedPath(path) + ".bad-" + time.Now().Format("20060102-150405")
		log.Printf("history: the ids of %s do not go on in %s; moved to %s", rotatedPath(path), path, bad)
		if err := os.Rename(rotatedPath(path), bad); err != nil {
			cur.f.Close()
			return nil, err
		}
		old = nil
	}
	h.old, h.cur = old, cur
	for _, s := range []struct {
		path string
		seg  *histSeg
	}{{rotatedPath(path), old}, {path, cur}} {
		if s.seg != nil {
			h.noteDamage(s.path, s.seg)
		}
	}
	for _, d := range h.damaged {
		log.Printf("history: %s", d)
	}
	if n := base - cur.end(); n > maxLost {
		log.Printf("history: %s gives %d as the next id, which is too far ahead; it goes on at %d", basePath(path), base, cur.end())
	} else if n > 0 {
		h.lost = n
		h.write()
	}
	h.loadTail()
	log.Printf("history: %s, %d entries", path, h.next()-h.first())
	return h, nil
}

// loadTail puts the newest entries in memory, for the first hello after a start. A line with no entry is lostEntry.
func (h *History) loadTail() {
	if h.lost > 0 { // mem starts after the lost ids
		return
	}
	var tail []Entry
	for id := max(h.first(), h.next()-histTail); id < h.next(); id++ {
		e, err := h.load(id)
		if err != nil {
			if !errors.Is(err, errLost) {
				log.Printf("history: entry %d skipped: %v", id, err)
			}
			e = Entry{ID: lostEntry}
		}
		tail = append(tail, e)
	}
	h.mem, h.saved = tail, len(tail)
}

// openHistSeg: only the current file is created if missing and has a torn last line cut off.
func openHistSeg(path string, current bool) (*histSeg, error) {
	flag := os.O_RDWR
	if current {
		flag |= os.O_CREATE
	}
	f, err := os.OpenFile(path, flag, logFileMode)
	if err != nil {
		return nil, err
	}
	f.Chmod(logFileMode) // a file an older release made 0644
	s := &histSeg{f: f}
	r := bufio.NewReader(f)
	for {
		line, err := r.ReadBytes('\n')
		if err == io.EOF {
			if len(line) > 0 && current { // torn final write: drop it
				log.Printf("history: dropping %d-byte partial last line", len(line))
				if err := f.Truncate(s.size); err != nil {
					f.Close()
					return nil, err
				}
				s.cut = true
			}
			return s, nil
		}
		if err != nil {
			f.Close()
			return nil, err
		}
		if !s.named { // the first good line gives the id of line 0
			var e struct {
				ID *int `json:"id"`
			}
			if json.Unmarshal(line, &e) == nil && e.ID != nil {
				s.first, s.named = max(*e.ID-len(s.offs), 0), true
			}
		}
		if len(line) > 1 && !json.Valid(line) {
			s.bad++
		}
		s.offs = append(s.offs, s.size)
		s.size += int64(len(line))
	}
}

// Damaged says what the open could not read, for the start row. A damaged line stays in its file, so each start says it
// again.
func (h *History) Damaged() []string {
	if h == nil {
		return nil
	}
	return h.damaged
}

func (h *History) noteDamage(path string, s *histSeg) {
	if s.bad > 0 {
		h.damaged = append(h.damaged, fmt.Sprintf("%s: %d damaged lines, and History does not show their entries", path, s.bad))
	}
	if s.cut {
		h.damaged = append(h.damaged, path+": the last entry was not whole, as after a power cut, so it is gone")
	}
}

// Append gives e its id. An error means that the entry is not in the file yet: it stays in memory with its id, and
// Retry writes it later.
func (h *History) Append(e *Entry) error {
	h.mu.Lock()
	h.waitingMu()
	e.ID = h.next()
	h.mem = append(h.mem, e.Clone())
	n, last, tell := h.loseMu()
	h.mu.Unlock()
	if n > 0 {
		log.Printf("history: too many entries wait for the disk, so the oldest %d of them are lost", n)
		if tell != nil {
			tell(n, last, true)
		}
	}
	return h.write()
}

// loseMu takes out the oldest entries that wait for the disk when there are too many. A tenth goes at one time, so
// there are few rows about it. Caller holds mu.
func (h *History) loseMu() (n int, last time.Time, tell func(int, time.Time, bool)) {
	if h.path == "" || len(h.mem)-h.saved <= h.waiting {
		return 0, last, nil
	}
	n = max(h.waiting/10, 1)
	last = h.mem[h.saved+n-1].Time
	from := h.next() - len(h.mem) + h.saved
	for id := range h.changed {
		if id >= from && id < from+n {
			delete(h.changed, id)
		}
	}
	h.mem = slices.Clone(h.mem[h.saved+n:])
	h.saved = 0
	h.lost += n
	return n, last, h.onDrop
}

// waitingMu starts the clock of a write that comes now. Caller holds mu.
func (h *History) waitingMu() {
	if h.unsavedMu() == 0 {
		h.since = time.Now()
	}
}

// write brings the file up to date, or lets a slow disk go on alone.
func (h *History) write() error {
	if h.path == "" {
		return nil
	}
	h.mu.Lock()
	// While the disk does not answer, one waiting save is enough: it writes all that is new.
	skip := h.queued && h.disk.Late()
	h.queued = true
	h.mu.Unlock()
	if !skip {
		h.disk.Do(h.save)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.failed
}

// Flush writes what waits, at the end of Sode. The ids of entries that the file does not take go to .base. It waits for
// the disk, but no longer than limit.
func (h *History) Flush(limit time.Duration) {
	if h.path == "" {
		return
	}
	h.disk.Wait(limit, func() {
		h.save()
		h.fileMu.Lock()
		defer h.fileMu.Unlock()
		h.mu.Lock()
		next, end := h.next(), h.cur.end()
		h.mu.Unlock()
		if next == end {
			return
		}
		log.Printf("history: %d entries did not reach the file", next-end)
		if err := h.writeBase(next); err != nil {
			log.Printf("history: %v", err)
		}
	})
}

func (h *History) save() {
	h.fileMu.Lock()
	defer h.fileMu.Unlock()
	h.mu.Lock()
	h.queued = false
	h.mu.Unlock()
	err := h.saveNew()
	if err == nil {
		err = h.saveChanged()
	}
	h.mu.Lock()
	was := h.failed
	h.failed = err
	if err != nil {
		h.failedAt = time.Now()
	}
	h.mu.Unlock()
	switch {
	case err != nil && was == nil:
		log.Printf("history: not saved, so new entries stay in memory: %v", err)
	case err == nil && was != nil:
		log.Printf("history: saved again")
	}
}

// saveNew writes the entries that are only in memory, in order. Caller holds fileMu.
func (h *History) saveNew() error {
	for {
		h.mu.Lock()
		if h.saved > 2*histTail { // no copy: a long backlog would copy itself again and again
			h.mem, h.saved = h.mem[h.saved-histTail:], histTail
		}
		if h.old == nil && len(h.cur.offs) == 0 { // an empty line gives no id, so the first entry must
			h.cur.first += h.lost
			h.lost = 0
		}
		if n := h.lost; n > 0 {
			h.mu.Unlock()
			if err := h.put(bytes.Repeat([]byte("\n"), n)); err != nil {
				return err
			}
			h.mu.Lock()
			for range n {
				h.cur.offs = append(h.cur.offs, h.cur.size)
				h.cur.size++
			}
			h.lost -= n
			h.mu.Unlock()
			continue
		}
		if h.saved == len(h.mem) {
			h.mu.Unlock()
			return nil
		}
		e := h.mem[h.saved]
		h.writing = true
		h.mu.Unlock()
		b, err := marshalFile(e)
		if err == nil {
			b = append(b, '\n')
			err = h.put(b)
		}
		h.mu.Lock()
		h.writing = false
		if err == nil {
			h.cur.offs = append(h.cur.offs, h.cur.size)
			h.cur.size += int64(len(b))
			if h.lost > 0 { // loseMu took it out during the write, as the first of the lost ones
				h.lost--
			} else {
				h.saved++
			}
			h.since = time.Now()
		}
		h.mu.Unlock()
		if err != nil {
			return err
		}
	}
}

// put writes b at the end of the current file. Caller holds fileMu.
func (h *History) put(b []byte) error {
	// A failed write can leave part of a line past size; cut it before the next line, as openHistSeg does.
	if h.torn {
		if err := h.cur.f.Truncate(h.cur.size); err != nil {
			return err
		}
		h.torn = false
	}
	if h.cur.size > 0 && h.cur.size+int64(len(b)) > h.half {
		if err := h.rotate(); err != nil {
			log.Printf("history: rotating: %v", err)
		}
	}
	if _, err := h.cur.f.WriteAt(b, h.cur.size); err != nil {
		h.torn = h.cur.f.Truncate(h.cur.size) != nil
		return err
	}
	return nil
}

// rotate makes the current file .1 and starts a new one. The new file is made first, so a full disk changes nothing.
// Caller holds fileMu.
func (h *History) rotate() error {
	f, err := os.CreateTemp(filepath.Dir(h.path), filepath.Base(h.path)+".tmp-*")
	if err != nil {
		return err
	}
	if err := os.Rename(h.path, rotatedPath(h.path)); err != nil {
		f.Close()
		os.Remove(f.Name())
		return err
	}
	if err := os.Rename(f.Name(), h.path); err != nil {
		os.Rename(rotatedPath(h.path), h.path)
		f.Close()
		os.Remove(f.Name())
		return err
	}
	h.mu.Lock()
	gone := h.old
	h.old, h.cur = h.cur, &histSeg{f: f, first: h.cur.end()}
	for id := range h.changed {
		if id < h.old.first {
			delete(h.changed, id)
		}
	}
	tell := h.onDrop
	h.mu.Unlock()
	if gone == nil {
		return nil
	}
	var last Entry
	for i := len(gone.offs) - 1; i >= 0 && last.Time.IsZero(); i-- { // a lost entry has no time
		off, n := gone.line(i)
		b := make([]byte, n)
		if _, err := gone.f.ReadAt(b, off); err == nil {
			_ = json.Unmarshal(b, &last)
		}
	}
	gone.f.Close()
	log.Printf("history: over the size cap, so the oldest %d entries went", len(gone.offs))
	if tell != nil {
		tell(len(gone.offs), last.Time, false)
	}
	return nil
}

// saveChanged writes the files that hold a changed entry again, since a line's length changes. Caller holds fileMu.
func (h *History) saveChanged() error {
	for _, old := range []bool{true, false} {
		h.mu.Lock()
		s, path := h.cur, h.path
		if old {
			s, path = h.old, rotatedPath(h.path)
		}
		lines := map[int]*Entry{}
		for id, e := range h.changed {
			if s != nil && id >= s.first && id < s.end() {
				lines[id-s.first] = e
			}
		}
		h.mu.Unlock()
		if len(lines) == 0 {
			continue
		}
		next, err := rewriteSeg(path, h.path+".tmp-*", s, lines)
		if err != nil {
			return err
		}
		h.mu.Lock()
		if old {
			h.old = next
		} else {
			h.cur = next
		}
		for i, e := range lines {
			if h.changed[s.first+i] == e { // else it changed again during the write
				delete(h.changed, s.first+i)
			}
		}
		h.since = time.Now()
		h.mu.Unlock()
		s.f.Close() // a read under way ends first; a later one gets ErrClosed and looks again (load)
	}
	return nil
}

// rewriteSeg replaces the lines of s by index: temp file, then rename.
func rewriteSeg(path, temp string, s *histSeg, lines map[int]*Entry) (*histSeg, error) {
	tmp, err := os.CreateTemp(filepath.Dir(temp), filepath.Base(temp))
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name()) // a no-op after the rename
	w := bufio.NewWriterSize(tmp, 1<<16)
	r := bufio.NewReaderSize(io.NewSectionReader(s.f, 0, s.size), 1<<16)
	out := &histSeg{f: tmp, first: s.first, offs: make([]int64, 0, len(s.offs))}
	for i := range s.offs {
		_, n := s.line(i)
		out.offs = append(out.offs, out.size)
		if e := lines[i]; e != nil {
			b, _ := marshalFile(*e)
			b = append(b, '\n')
			if _, err = r.Discard(int(n)); err == nil {
				_, err = w.Write(b)
			}
			n = int64(len(b))
		} else {
			_, err = io.CopyN(w, r, n)
		}
		if err != nil {
			break
		}
		out.size += n
	}
	if err == nil {
		err = w.Flush()
	}
	if err == nil && config.SyncWrites() {
		err = tmp.Sync()
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		tmp.Close()
		return nil, err
	}
	return out, nil
}

// Retry writes again after a failed write, when every has passed since then.
func (h *History) Retry(every time.Duration) {
	h.mu.Lock()
	due := h.failed != nil && !h.disk.Late() && time.Since(h.failedAt) >= every
	if due {
		h.failedAt = time.Now()
	}
	h.mu.Unlock()
	if due {
		h.disk.Do(func() { h.reopen(); h.save() })
	}
}

// reopen takes a new handle of the current file: the disk was perhaps away and came back, which leaves a dead one.
// The file must hold what Sode wrote.
func (h *History) reopen() {
	h.fileMu.Lock()
	defer h.fileMu.Unlock()
	f, err := os.OpenFile(h.path, os.O_RDWR, logFileMode)
	if err != nil {
		return
	}
	s := h.cur
	st, err := f.Stat()
	ok := err == nil && st.Size() >= s.size
	if n := len(s.offs); ok && n > 0 {
		off, size := s.line(n - 1)
		b, e := make([]byte, size), Entry{ID: -1}
		_, err := f.ReadAt(b, off)
		ok = err == nil && (string(b) == "\n" || (json.Unmarshal(b, &e) == nil && e.ID == s.end()-1))
	}
	if !ok {
		f.Close()
		return
	}
	h.mu.Lock()
	h.cur = &histSeg{f: f, offs: s.offs, size: s.size, first: s.first}
	h.mu.Unlock()
	h.torn = true
	s.f.Close()
}

// unsavedMu counts the entries that the file does not have as they are now. Caller holds mu.
func (h *History) unsavedMu() int {
	n := len(h.mem) - h.saved
	for id := range h.changed {
		if id < h.cur.end() {
			n++
		}
	}
	return n
}

// Unsaved is the count of entries that a restart would lose, and why. It is 0 with no file, and while a write is only
// on its way.
func (h *History) Unsaved() (n int, why string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.path == "" {
		return 0, ""
	}
	n = h.unsavedMu()
	switch {
	case n == 0:
	case h.failed != nil:
		// Pages show it, so it has no path.
		var pe *fs.PathError
		var le *os.LinkError
		switch {
		case errors.As(h.failed, &pe):
			return n, pe.Err.Error()
		case errors.As(h.failed, &le):
			return n, le.Err.Error()
		}
		return n, h.failed.Error()
	case time.Since(h.since) > histSlow:
		return n, "the disk does not answer"
	}
	return 0, ""
}

// Update changes entry id. The file follows after that, since a changed line writes the whole file again.
func (h *History) Update(id int, fn func(*Entry)) (Entry, bool) {
	h.updMu.Lock()
	defer h.updMu.Unlock()
	e, err := h.load(id)
	if err != nil {
		if !errors.Is(err, errNoEntry) && !errors.Is(err, errLost) {
			log.Printf("history: update %d: %v", id, err)
		}
		return Entry{}, false
	}
	was, _ := marshalFile(e)
	fn(&e)
	e.ID = id
	b, err := marshalFile(e)
	if err != nil {
		log.Printf("history: update %d: %v", id, err)
		return e, false
	}
	if string(b) == string(was) {
		return e, true
	}
	h.mu.Lock()
	if id < h.first() { // cleared since the read
		h.mu.Unlock()
		return Entry{}, false
	}
	h.waitingMu()
	i := id - (h.next() - len(h.mem))
	if i >= 0 {
		h.mem[i] = e.Clone()
	}
	if i < h.saved || (i == h.saved && h.writing) {
		c := e.Clone()
		h.changed[id] = &c
	}
	h.mu.Unlock()
	h.write()
	return e, true
}

// Clear gives the number of entries it cleared. The next id goes to .base first, and the oldest entries go first. So a
// kill at any step brings no old entry back after a newer one went, and gives no id again.
func (h *History) Clear() (int, error) {
	h.fileMu.Lock()
	defer h.fileMu.Unlock()
	h.mu.Lock()
	first, next := h.first(), h.next()
	h.mu.Unlock()
	if h.path != "" {
		step := func() {
			if h.clearStep != nil {
				h.clearStep()
			}
		}
		based := h.writeBase(next)
		step()
		if err := os.Remove(rotatedPath(h.path)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return 0, err
		}
		h.mu.Lock()
		if h.old != nil { // the entries are gone, also when the next step fails
			h.old.f.Close()
			h.old = nil
		}
		h.mu.Unlock()
		step()
		if err := h.cur.f.Truncate(0); err != nil {
			return 0, err
		}
		step()
		if based != nil { // a full disk has room now
			based = h.writeBase(next)
		}
		if based != nil {
			log.Printf("history: clear: %v", based)
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	came := h.next() - next // during the clear
	keep := min(came, len(h.mem))
	h.mem = slices.Clone(h.mem[len(h.mem)-keep:])
	h.saved, h.lost, h.torn = 0, came-keep, false
	h.old, h.cur = nil, &histSeg{f: h.cur.f, first: next}
	for id := range h.changed {
		if id < next {
			delete(h.changed, id)
		}
	}
	return next - first, nil
}

func (h *History) writeBase(next int) error {
	return config.AtomicWrite(basePath(h.path), []byte(strconv.Itoa(next)+"\n"))
}

// Page is n entries older than before (< 0 = newest), newest first. A page that ends inside a group runs to the end of
// the group, so a confirm's takes come back together.
func (h *History) Page(before, n int) ([]Entry, error) {
	h.mu.Lock()
	first, next := h.first(), h.next()
	h.mu.Unlock()
	if before < 0 || before > next {
		before = next
	}
	out := []Entry{}
	for id := before - 1; id >= first; id-- {
		e, err := h.read(id)
		if errors.Is(err, errNoEntry) { // cleared or rotated away during the read
			break
		}
		if errors.Is(err, errLost) {
			continue
		}
		if err != nil { // one bad line must not hide all older entries
			log.Printf("history: entry %d skipped: %v", id, err)
			continue
		}
		if len(out) >= n && (e.Group == "" || e.Group != out[len(out)-1].Group) {
			break
		}
		out = append(out, e)
	}
	return out, nil
}

// SetOldRouter sets the function that gives the router of an entry with no router.
func (h *History) SetOldRouter(fn func() string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.oldRouter = fn
}

// OnDrop sets the function that hears of the entries that the size cap took out: the count, and the time of the newest
// one. lost: they never reached the file, and went since too many waited for the disk. It can run during a write, so it
// must not call h.
func (h *History) OnDrop(fn func(n int, last time.Time, lost bool)) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onDrop = fn
}

func (h *History) Get(id int) (Entry, bool) {
	e, err := h.read(id)
	return e, err == nil
}

// Len is the number of entries since the last Clear.
func (h *History) Len() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.next() - h.first()
}

// First is the id of the oldest entry. With no entry, it is the id that the next one gets.
func (h *History) First() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.first()
}

// read is load with the router of an older entry filled (oldRouter).
func (h *History) read(id int) (Entry, error) {
	e, err := h.load(id)
	if err != nil {
		return Entry{}, err
	}
	h.mu.Lock()
	fill := h.oldRouter
	h.mu.Unlock()
	if e.Router == "" && fill != nil {
		e.Router = fill()
	}
	return e, nil
}

var (
	errNoEntry = errors.New("no such History entry")
	errLost    = errors.New("this History entry did not reach the file") // its id has an empty line there
)

// maxLost: a damaged .base file must not fill the disk with empty lines.
const maxLost = 1_000_000

// lostEntry is the ID in mem of a line that holds no entry.
const lostEntry = -1

// load reads entry id. It reads the file with no lock held.
func (h *History) load(id int) (Entry, error) {
	for {
		h.mu.Lock()
		if id < h.first() || id >= h.next() {
			h.mu.Unlock()
			return Entry{}, errNoEntry
		}
		if e := h.changed[id]; e != nil {
			defer h.mu.Unlock()
			return e.Clone(), nil
		}
		if i := id - (h.next() - len(h.mem)); i >= 0 {
			defer h.mu.Unlock()
			if h.mem[i].ID == lostEntry {
				return Entry{}, errLost
			}
			return h.mem[i].Clone(), nil
		}
		s := h.cur
		if id < s.first {
			s = h.old
		}
		if id >= h.cur.end() {
			h.mu.Unlock()
			return Entry{}, errLost
		}
		off, n := s.line(id - s.first)
		h.mu.Unlock()
		if n == 1 {
			return Entry{}, errLost
		}
		b := make([]byte, n)
		_, err := s.f.ReadAt(b, off)
		h.mu.Lock()
		same := s == h.cur || s == h.old
		h.mu.Unlock()
		if !same {
			continue // a rewrite, a rotation or a Clear replaced the file during the read
		}
		if err != nil {
			return Entry{}, err
		}
		e, err := unmarshalFile(b)
		if err != nil {
			return Entry{}, fmt.Errorf("history entry %d: %w", id, err)
		}
		e.ID = id
		return e, nil
	}
}
