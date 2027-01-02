package logstore

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Sent struct {
	Seq     int64     `json:"seq"`
	Time    time.Time `json:"time"`
	Kind    string    `json:"kind"` // swp08.Request kinds, plus keepalive and the event kinds (internal/app, kindBrowser…)
	Cmd     int       `json:"cmd"`
	Level   int       `json:"level"` // UI level; 0 = none or not one of ours
	Wire    int       `json:"wire"`  // level on the wire; -1 = none
	Dst     int       `json:"dst"`   // -1 = none
	DstName string    `json:"dstName,omitempty"`
	Src     int       `json:"src"` // -1 = none
	SrcName string    `json:"srcName,omitempty"`
	By      string    `json:"by,omitempty"`  // the browser's address, for take traffic
	Why     string    `json:"why,omitempty"` // take, check, confirm, resync, names, keepalive; for events, what happened
	Tries   int       `json:"tries"`
	Result  string    `json:"result"` // ack, nak, noack, write, dropped, unsent; for events, see internal/app event()
	Err     string    `json:"err,omitempty"`
	Hex     string    `json:"hex"`
	Note    string    `json:"note,omitempty"`  // events: the detail (a count, an address)
	AckMs   float64   `json:"ackMs,omitempty"` // how long the router took to ACK
	// Assistant: an assistant key caused the row (ADR 0016): an `api` or Settings saves row, or a router message.
	Assistant bool `json:"assistant,omitempty"`
	// Router messages and link events only; as on Entry.
	Router      string `json:"router,omitempty"`
	RouterTitle string `json:"routerTitle,omitempty"`
	// Sign-in rows only, and only for an Administrator (internal/app, forReader). AddrProxy: Addr is that of a proxy.
	Addr      string `json:"addr,omitempty"`
	AddrProxy bool   `json:"addrProxy,omitempty"`
	// ClientAddr: By is the address of an API client, not of a browser, so each reader of the log gets it.
	ClientAddr bool `json:"clientAddr,omitempty"`
	// Settings saves rows only (savelog.go).
	ID   int64         `json:"id,omitempty"`
	Save *SettingsSave `json:"save,omitempty"`
}

// sentMem: entries kept in memory when there is no file.
const sentMem = 20000

// segment: line i starts at offs[i] and holds seqs[i]. The seqs rise, with a gap where the other file has the row.
type segment struct {
	f    *os.File
	offs []int64
	seqs []int64
	size int64
	torn bool // the file can hold part of a line past size
}

// below is how many lines have a seq under before.
func (s *segment) below(before int64) int { i, _ := slices.BinarySearch(s.seqs, before); return i }

func (s *segment) end(i int) int64 {
	if i+1 < len(s.offs) {
		return s.offs[i+1]
	}
	return s.size
}

// add writes one line. A failed write can leave part of a line past size; the next add cuts it first, as openSegment
// does.
func (s *segment) add(b []byte, seq int64) error {
	if s.torn {
		if err := s.f.Truncate(s.size); err != nil {
			return err
		}
		s.torn = false
	}
	if _, err := s.f.WriteAt(b, s.size); err != nil {
		s.torn = s.f.Truncate(s.size) != nil
		return err
	}
	s.offs, s.seqs = append(s.offs, s.size), append(s.seqs, seq)
	s.size += int64(len(b))
	return nil
}

// SentLog: one log in two stores with one run of seqs. Router messages are in path and path.1, together under a size
// cap; when path passes half the cap it replaces .1. Event rows are in their own file (eventfile.go). An install from
// before that file has event rows in path too, and they go with it. With no path, the newest sentMem entries live in
// memory. mu guards all of it. Append writes the file under mu, so never call it with App.mu held.
type SentLog struct {
	mu       sync.Mutex
	path     string
	half     int64
	cur, old *segment // old is nil until the first rotation (or a .1 on disk)
	ev       *segment // event rows
	evCap    int64
	now      func() time.Time
	agedAt   time.Time // the last look for event rows past KeepAge
	fullAt   time.Time // the last try to make room in the event file that failed
	next     int64
	mem      []Sent
	total    atomic.Int64
	damaged  []string
	lostF    *os.File // lostPath; nil with no file
	lost     int64    // what it said at the open
}

// lostPath holds the count of rows that are not in the files, so the next start can tell of them. It has one length and
// is written in its place, so a full disk takes it.
func lostPath(path string) string { return path + ".lost" }

const lostForm = "%020d\n"

func (l *SentLog) openLost() {
	f, err := os.OpenFile(lostPath(l.path), os.O_RDWR|os.O_CREATE, logFileMode)
	if err != nil {
		log.Printf("sent log: %v", err)
		return
	}
	l.lostF = f
	b, _ := io.ReadAll(io.LimitReader(f, 64))
	l.lost, _ = strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if len(b) == 0 {
		if err := l.SetLost(0); err != nil {
			log.Printf("sent log: %v", err)
		}
	}
}

// Lost is the count that an earlier run left.
func (l *SentLog) Lost() int64 { return l.lost }

func (l *SentLog) SetLost(n int64) error {
	if l.lostF == nil {
		return nil
	}
	_, err := l.lostF.WriteAt(fmt.Appendf(nil, lostForm, n), 0)
	return err
}

func rotatedPath(path string) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext) + ".1" + ext
}

var errDamaged = errors.New("damaged")

func badPath(path string) string { return path + ".bad-" + time.Now().Format("20060102-150405") }

func (l *SentLog) quarantine(path string, why error) error {
	bad := badPath(path)
	l.noteDamage(fmt.Sprintf("%v; moved to %s", why, bad))
	return os.Rename(path, bad)
}

func (l *SentLog) noteDamage(text string) {
	log.Printf("sent log: %s", text)
	l.damaged = append(l.damaged, text)
}

// Damaged names the files that the open set aside.
func (l *SentLog) Damaged() []string { return l.damaged }

func OpenSentLog(path string, capBytes int64) (*SentLog, error) {
	return openSentLog(path, capBytes, eventCap, time.Now)
}

func openSentLog(path string, capBytes, evCap int64, now func() time.Time) (*SentLog, error) {
	l := &SentLog{path: path, half: capBytes / 2, evCap: evCap, now: now}
	if path == "" {
		return l, nil
	}
	if l.half < 1 {
		return nil, errors.New("sent log: size cap too small")
	}
	if err := l.open(); err != nil {
		for _, s := range l.segments() {
			s.f.Close()
		}
		return nil, err
	}
	for _, s := range l.segments() {
		if n := len(s.seqs); n > 0 {
			l.next = max(l.next, s.seqs[n-1]+1)
		}
	}
	l.count()
	l.openLost()
	log.Printf("sent log: %s, next seq %d", path, l.next)
	return l, nil
}

func (l *SentLog) open() error {
	old, err := openSegment(rotatedPath(l.path), false)
	if errors.Is(err, errDamaged) {
		err = l.quarantine(rotatedPath(l.path), err)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if old != nil && len(old.offs) == 0 {
		old.f.Close()
		old = nil
	}
	l.old = old
	cur, err := openSegment(l.path, true)
	if errors.Is(err, errDamaged) {
		if err = l.quarantine(l.path, err); err == nil {
			cur, err = openSegment(l.path, true)
		}
	}
	if err != nil {
		return err
	}
	l.cur = cur
	return l.openEvents()
}

func (l *SentLog) segments() []*segment {
	return slices.DeleteFunc([]*segment{l.ev, l.cur, l.old}, func(s *segment) bool { return s == nil })
}

// readSegment: line gets each whole line. current: the file is made if it is missing, and a torn last line is cut off.
func readSegment(path string, current bool, line func(s *segment, b []byte)) (*segment, error) {
	flag := os.O_RDWR
	if current {
		flag |= os.O_CREATE
	}
	f, err := os.OpenFile(path, flag, logFileMode)
	if err != nil {
		return nil, err
	}
	f.Chmod(logFileMode)
	s := &segment{f: f}
	r := bufio.NewReader(f)
	for {
		b, err := r.ReadBytes('\n')
		if err == io.EOF {
			if len(b) > 0 && current {
				log.Printf("sent log: dropping %d-byte partial last line of %s", len(b), path)
				if err := f.Truncate(s.size); err != nil {
					f.Close()
					return nil, err
				}
			}
			return s, nil
		}
		if err != nil {
			f.Close()
			return nil, err
		}
		s.offs = append(s.offs, s.size)
		s.size += int64(len(b))
		line(s, b)
	}
}

// seqOf reads the seq of a line. Every line starts with it, so a long file opens without a decode of each row.
func seqOf(b []byte) (int64, bool) {
	rest, ok := bytes.CutPrefix(b, []byte(`{"seq":`))
	n := bytes.IndexByte(rest, ',')
	if !ok || n < 0 || !bytes.HasSuffix(b, []byte("}\n")) {
		return 0, false
	}
	seq, err := strconv.ParseInt(string(rest[:n]), 10, 64)
	return seq, err == nil && seq >= 0
}

// openSegment opens a file of router messages. A bad line in the middle keeps its place, and the reads skip it. A bad
// first or last line, or seqs that do not rise, is damage.
func openSegment(path string, current bool) (*segment, error) {
	var first, last []byte
	var broken error
	s, err := readSegment(path, current, func(s *segment, b []byte) {
		prev := int64(-1)
		if n := len(s.seqs); n > 0 {
			prev = s.seqs[n-1]
		}
		seq, ok := seqOf(b)
		switch {
		case !ok:
			seq = prev + 1
		case seq <= prev && broken == nil:
			broken = fmt.Errorf("%s %w: seq %d after %d on line %d", path, errDamaged, seq, prev, len(s.offs))
		}
		s.seqs = append(s.seqs, seq)
		if first == nil {
			first = b
		}
		last = b
	})
	if err != nil || first == nil {
		return s, err
	}
	for _, b := range [][]byte{first, last} {
		var e Sent
		if err := json.Unmarshal(b, &e); err != nil && broken == nil {
			broken = fmt.Errorf("%s %w: first or last line: %v", path, errDamaged, err)
		}
	}
	if broken != nil {
		s.f.Close()
		return nil, broken
	}
	return s, nil
}

// Append: on a failed write the seq stays unused (no gaps) and e must not be shown as
// logged.
func (l *SentLog) Append(e *Sent) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	defer l.count()
	e.Seq = l.next
	if l.cur == nil {
		l.next++
		l.mem = append(l.mem, *e)
		// Trimmed at twice the size so the copy happens once per sentMem appends.
		if len(l.mem) > 2*sentMem {
			l.mem = append(l.mem[:0:0], l.mem[len(l.mem)-sentMem:]...)
		}
		return nil
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	s := l.cur
	if e.Cmd < 0 && l.eventRoom(int64(len(b))) {
		s = l.ev
	} else if l.cur.size > 0 && l.cur.size+int64(len(b)) > l.half {
		if err := l.rotate(); err != nil {
			log.Printf("sent log: rotating: %v", err)
		}
		s = l.cur
	}
	if err := s.add(b, e.Seq); err != nil {
		return err
	}
	l.next++
	return nil
}

func (l *SentLog) rotate() error {
	if err := os.Rename(l.path, rotatedPath(l.path)); err != nil {
		return err
	}
	f, err := os.OpenFile(l.path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, logFileMode)
	if err != nil {
		return err
	}
	if l.old != nil {
		l.old.f.Close()
	}
	l.old, l.cur = l.cur, &segment{f: f}
	return nil
}

func (l *SentLog) Next() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.next
}

// Next when there is none.
func (l *SentLog) Oldest() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cur == nil {
		return l.next - int64(len(l.mem))
	}
	oldest := l.next
	for _, s := range l.segments() {
		if len(s.seqs) > 0 {
			oldest = min(oldest, s.seqs[0])
		}
	}
	return oldest
}

// Total takes no lock, so it is safe under App.mu while Append waits for the disk.
func (l *SentLog) Total() int64 { return l.total.Load() }

// Size is the bytes of the log files. It is 0 in memory mode.
func (l *SentLog) Size() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	var n int64
	for _, s := range l.segments() {
		n += s.size
	}
	return n
}

// Caller holds mu.
func (l *SentLog) count() {
	n := len(l.mem)
	for _, s := range l.segments() {
		n += len(s.offs)
	}
	l.total.Store(int64(n))
}

// lineReader gives the rows of one file, oldest first. It skips a line that does not decode.
type lineReader struct {
	f  *os.File
	r  *bufio.Reader
	e  Sent
	ok bool // e is a row that Each did not give yet
}

func (r *lineReader) next() error {
	r.ok = false
	for !r.ok {
		b, err := r.r.ReadBytes('\n')
		if len(b) > 0 {
			r.e = Sent{}
			if jerr := json.Unmarshal(b, &r.e); jerr != nil {
				log.Printf("sent log: skipping a line: %v", jerr)
			} else {
				r.ok = true
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// Each calls fn for every entry, oldest first, up to the newest one at the call. The files are
// opened under the lock, so a rotation after that does not cut the read. Lines are read after it.
func (l *SentLog) Each(fn func(Sent) error) error {
	l.mu.Lock()
	if l.cur == nil {
		mem := slices.Clone(l.mem)
		l.mu.Unlock()
		for _, e := range mem {
			if err := fn(e); err != nil {
				return err
			}
		}
		return nil
	}
	var files []*lineReader
	var err error
	open := func(path string, s *segment) {
		if err != nil || s == nil || s.size == 0 {
			return
		}
		var f *os.File
		if f, err = os.Open(path); err == nil {
			files = append(files, &lineReader{f: f, r: bufio.NewReader(io.NewSectionReader(f, 0, s.size))})
		}
	}
	open(eventPath(l.path), l.ev)
	open(rotatedPath(l.path), l.old)
	open(l.path, l.cur)
	l.mu.Unlock()
	defer func() {
		for _, r := range files {
			r.f.Close()
		}
	}()
	if err != nil {
		return err
	}
	for _, r := range files {
		if err := r.next(); err != nil {
			return err
		}
	}
	for {
		var from *lineReader
		for _, r := range files {
			if r.ok && (from == nil || r.e.Seq < from.e.Seq) {
				from = r
			}
		}
		if from == nil {
			return nil
		}
		if err := fn(from.e); err != nil {
			return err
		}
		if err := from.next(); err != nil {
			return err
		}
	}
}

// Page: n entries older than before (< 0 = newest), newest first. Lines are decoded after
// the lock is released so Append is not held up; undecodable lines are logged and skipped.
func (l *SentLog) Page(before int64, n int) ([]Sent, bool, error) {
	l.mu.Lock()
	if before < 0 || before > l.next {
		before = l.next
	}
	out := []Sent{}
	if l.cur == nil {
		defer l.mu.Unlock()
		first := l.next - int64(len(l.mem))
		seq := before - 1
		for ; seq >= first && len(out) < n; seq-- {
			out = append(out, l.mem[seq-first])
		}
		return out, seq >= first, nil
	}
	// Each file gives one run of its lines, lo to hi.
	type run struct {
		s      *segment
		lo, hi int
		buf    []byte
	}
	var runs []*run
	for _, s := range l.segments() {
		hi := s.below(before)
		runs = append(runs, &run{s: s, lo: hi, hi: hi})
	}
	type line struct {
		seq int64
		of  *run
		i   int
	}
	var lines []line
	newest := func() (top *run) {
		for _, r := range runs {
			if r.lo > 0 && (top == nil || r.s.seqs[r.lo-1] > top.s.seqs[top.lo-1]) {
				top = r
			}
		}
		return top
	}
	for len(lines) < n {
		r := newest()
		if r == nil {
			break
		}
		r.lo--
		lines = append(lines, line{r.s.seqs[r.lo], r, r.lo})
	}
	more := newest() != nil
	var err error
	texts := make([][]byte, len(lines))
	for _, r := range runs {
		if r.lo == r.hi {
			continue
		}
		from := r.s.offs[r.lo]
		r.buf = make([]byte, r.s.end(r.hi-1)-from)
		if _, rerr := r.s.f.ReadAt(r.buf, from); rerr != nil {
			err, r.buf = rerr, nil
		}
	}
	for i, ln := range lines {
		if r := ln.of; r.buf != nil {
			from := r.s.offs[r.lo]
			texts[i] = r.buf[r.s.offs[ln.i]-from : r.s.end(ln.i)-from]
		}
	}
	l.mu.Unlock()

	for i, b := range texts {
		if b == nil {
			continue
		}
		var e Sent
		if err := json.Unmarshal(b, &e); err != nil {
			log.Printf("sent log entry %d: %v", lines[i].seq, err)
			continue
		}
		out = append(out, e)
	}
	return out, more && err == nil, err
}
