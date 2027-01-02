package logstore

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// uptimeKeep: prune drops older lines, so older ranges show no data. The byte cap is in savelog.go.
const uptimeKeep = KeepAge

// SlowAckMs: ACK time above which a message is slow (yellow in the graph); under the
// client's 1 s ACK timeout.
const SlowAckMs = 300

// The link states of an UptimeTrans. StateOff is the time Sode was not running.
const (
	StateUp   = "up"
	StateDown = "down"
	StateOff  = "off"
)

type UptimeTrans struct {
	T int64  `json:"t"`
	S string `json:"s"`
}

type UptimeSlot struct {
	I    int `json:"i"`
	Bad  int `json:"bad"`  // messages the router did not ACK, or only after a retry
	Slow int `json:"slow"` // ACKs slower than SlowAckMs
}

// UptimeRange: Start is the state at the range's start ("" = nothing recorded).
type UptimeRange struct {
	Start  string
	Trans  []UptimeTrans
	Counts []UptimeSlot
}

// UptimeMinute is a minute with its count of bad and slow messages. M is in minutes since 1970.
type UptimeMinute struct{ M, Bad, Slow int64 }

type uptimeLine struct {
	T    int64  `json:"t,omitempty"`
	S    string `json:"s,omitempty"`
	M    int64  `json:"m,omitempty"`
	Bad  int64  `json:"bad,omitempty"`
	Slow int64  `json:"slow,omitempty"`
}

// Uptime: router link history for /log: state changes and per-minute bad-message counts.
// JSONL at path plus path.alive, a stamp rewritten each minute so time Sode was not running
// shows as down. No path = memory only. Only State, Note, Range, Record and Snapshot are
// safe under App.mu: the others wait on disk.
type Uptime struct {
	mu    sync.Mutex
	path  string // changes under fileMu and mu
	base  string // the SODE_UPTIME path, for the own file of another router (OpenFor); "" for that file itself
	now   func() time.Time
	trans []UptimeTrans
	mins  []UptimeMinute // completed minutes with problems, oldest first
	cur   UptimeMinute
	pend  []byte // lines not yet in the file
	size  int    // bytes
	cap   int
	began int64 // when this run started, until the first known state; then 0

	damaged []string // what the open could not read

	fileMu sync.Mutex // held for a whole write, before mu
	stale  bool       // the last write failed; under fileMu
}

func OpenUptime(path string) (*Uptime, error) {
	return openUptime(path, time.Now)
}

func openUptime(path string, now func() time.Time) (*Uptime, error) {
	return openUptimeCap(path, now, keepBytes)
}

func openUptimeCap(path string, now func() time.Time, capBytes int) (*Uptime, error) {
	u := &Uptime{path: path, now: now, cap: capBytes}
	t := now()
	if path != "" {
		_, damaged, err := readLines("uptime", path, func(line []byte) bool {
			var l uptimeLine
			if json.Unmarshal(line, &l) != nil || (l.S == "" && l.M == 0) {
				return false
			}
			if l.S != "" {
				u.trans = append(u.trans, UptimeTrans{l.T, l.S})
			} else {
				u.mins = append(u.mins, UptimeMinute{l.M, l.Bad, l.Slow})
			}
			return true
		})
		if err != nil {
			return nil, err
		}
		u.damaged = damaged
	}
	sort.SliceStable(u.trans, func(i, j int) bool { return u.trans[i].T < u.trans[j].T })
	sort.SliceStable(u.mins, func(i, j int) bool { return u.mins[i].M < u.mins[j].M })

	if n := len(u.trans); n > 0 && u.trans[n-1].S != StateOff {
		at := u.trans[n-1].T
		if b, err := os.ReadFile(alivePath(path)); path != "" && err == nil {
			if s, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(string(b))); err == nil && s.UnixMilli() > at {
				at = s.UnixMilli()
			}
		}
		u.trans = append(u.trans, UptimeTrans{min(at, t.UnixMilli()), StateOff})
	}
	u.prune(t)
	u.began = t.UnixMilli()
	u.cur = UptimeMinute{M: t.Unix() / 60}
	if path != "" {
		if err := u.rewrite(); err != nil {
			return nil, err
		}
		u.writeAlive()
	}
	return u, nil
}

// Damaged says what the open could not read, and where the file from before is.
func (u *Uptime) Damaged() []string { return u.damaged }

func alivePath(path string) string { return path + ".alive" }

// routerPath: the UID of the router that the uptime file is about (App.SetUptime).
func routerPath(path string) string { return path + ".router" }

// ownPath is the uptime file of a router that the SODE_UPTIME file is not about.
func ownPath(path, uid string) string { return path + ".uid-" + uid }

// Router is the UID of the router that the file is about, from SetRouter. It is "" with no file, or with a file that
// an older release wrote.
func (u *Uptime) Router() string {
	if u.path == "" {
		return ""
	}
	b, _ := os.ReadFile(routerPath(u.path))
	return strings.TrimSpace(string(b))
}

// OpenFor opens the uptime of another router, in its own file beside the file of u. It is in memory when u is.
func (u *Uptime) OpenFor(uid string) (*Uptime, error) {
	if u.path == "" || uid == "" || strings.ContainsAny(uid, `/\.`) {
		return openUptimeCap("", u.now, u.cap)
	}
	o, err := openUptimeCap(ownPath(u.path, uid), u.now, u.cap)
	if err != nil {
		return nil, err
	}
	o.base = u.path
	return o, nil
}

// TakeOver gives the file to router uid, since Sode no longer has the router that it was about. The record is that of
// uid's own file, or empty.
func (u *Uptime) TakeOver(uid string) {
	if _, err := os.Stat(ownPath(u.path, uid)); err != nil {
		u.Clear()
		return
	}
	o, err := u.OpenFor(uid)
	if err != nil {
		log.Printf("uptime: %v", err)
		u.Clear()
		return
	}
	u.mu.Lock()
	u.trans, u.mins, u.cur, u.pend = o.trans, o.mins, o.cur, nil
	b := u.lines()
	u.size = len(b)
	u.mu.Unlock()
	if err := config.AtomicWrite(u.path, b); err != nil {
		log.Printf("uptime: %v", err)
		return
	}
	o.Remove()
}

// SetRouter records uid as the router that the file is about, and does nothing with no file. A file of its own gets
// the name of uid.
func (u *Uptime) SetRouter(uid string) {
	u.fileMu.Lock()
	defer u.fileMu.Unlock()
	if u.path == "" {
		return
	}
	if u.base == "" {
		if err := config.AtomicWrite(routerPath(u.path), []byte(uid+"\n")); err != nil {
			log.Printf("uptime: %v", err)
		}
		return
	}
	next := ownPath(u.base, uid)
	if err := os.Rename(u.path, next); err != nil && !os.IsNotExist(err) { // no file yet: the next write makes it
		log.Printf("uptime: %v", err)
		return // the record goes on in the file that has it
	}
	os.Rename(alivePath(u.path), alivePath(next))
	u.mu.Lock()
	u.path = next
	u.mu.Unlock()
}

// Remove deletes the own file of a router that Sode no longer has, and writes no more. The SODE_UPTIME file stays: at the
// next start it goes to the first router (TakeOver).
func (u *Uptime) Remove() {
	u.fileMu.Lock()
	defer u.fileMu.Unlock()
	if u.base == "" {
		return
	}
	os.Remove(u.path)
	os.Remove(alivePath(u.path))
	u.mu.Lock()
	u.path = ""
	u.mu.Unlock()
}

// Snapshot is a copy of what u holds: every state change, the completed minutes with a count, and the minute in
// progress.
func (u *Uptime) Snapshot() (trans []UptimeTrans, mins []UptimeMinute, cur UptimeMinute) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return slices.Clone(u.trans), slices.Clone(u.mins), u.cur
}

// Clear drops the history: the file was about a router that Sode no longer has. It writes the file.
func (u *Uptime) Clear() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.trans, u.began = nil, u.now().UnixMilli()
	u.mins, u.pend = nil, nil
	u.cur = UptimeMinute{M: u.now().Unix() / 60}
	if u.path != "" {
		if err := u.rewrite(); err != nil {
			log.Printf("uptime: %v", err)
		}
	}
}

// prune keeps the last transition before the cutoff: the state the oldest kept range
// starts in.
func (u *Uptime) prune(now time.Time) {
	cut := max(now.Add(-uptimeKeep).UnixMilli(), u.sizeCut())
	i := sort.Search(len(u.trans), func(i int) bool { return u.trans[i].T > cut })
	if i > 1 {
		u.trans = u.trans[i-1:]
	}
	j := sort.Search(len(u.mins), func(i int) bool { return u.mins[i].M*60_000 >= cut })
	u.mins = u.mins[j:]
}

// sizeCut: the time before which lines go so the file keeps under cap, with room for the kept
// state line. Caller holds mu or owns u.
func (u *Uptime) sizeCut() int64 {
	type line struct {
		t int64
		n int
	}
	var ls []line
	for _, t := range u.trans {
		l, _ := json.Marshal(uptimeLine{T: t.T, S: t.S})
		ls = append(ls, line{t.T, len(l) + 1})
	}
	for _, m := range u.mins {
		l, _ := json.Marshal(uptimeLine{M: m.M, Bad: m.Bad, Slow: m.Slow})
		ls = append(ls, line{m.M * 60_000, len(l) + 1})
	}
	sort.Slice(ls, func(i, j int) bool { return ls[i].t > ls[j].t })
	total := 0
	for _, l := range ls {
		total += l.n
	}
	if total <= u.cap {
		return 0
	}
	room := lowWater(u.cap)
	for _, l := range ls {
		if room -= l.n; room < 0 {
			return l.t
		}
	}
	return 0
}

func (u *Uptime) rewrite() error { return config.AtomicWrite(u.path, u.lines()) }

// Caller holds mu or owns u.
func (u *Uptime) lines() []byte {
	var b []byte
	for _, t := range u.trans {
		l, _ := json.Marshal(uptimeLine{T: t.T, S: t.S})
		b = append(append(b, l...), '\n')
	}
	for _, m := range u.mins {
		l, _ := json.Marshal(uptimeLine{M: m.M, Bad: m.Bad, Slow: m.Slow})
		b = append(append(b, l...), '\n')
	}
	u.size = len(b)
	return b
}

func (u *Uptime) writeAlive() {
	u.fileMu.Lock()
	defer u.fileMu.Unlock()
	if u.path == "" {
		return
	}
	if err := config.AtomicWrite(alivePath(u.path), []byte(u.now().UTC().Format(time.RFC3339Nano))); err != nil {
		log.Printf("uptime: %v", err)
	}
}

// State records the link. A run's record starts at its first connect, since the connect time after a start is no drop.
// A link that fails first was down from the start.
func (u *Uptime) State(up bool) {
	if up {
		u.setState(StateUp, u.now())
		return
	}
	at := u.now()
	u.mu.Lock()
	if u.began != 0 {
		at = time.UnixMilli(u.began)
	}
	u.mu.Unlock()
	u.setState(StateDown, at)
}

func (u *Uptime) setState(s string, at time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.began = 0
	if n := len(u.trans); n > 0 && u.trans[n-1].S == s {
		return
	}
	u.trans = append(u.trans, UptimeTrans{at.UnixMilli(), s})
	if u.path != "" {
		l, _ := json.Marshal(uptimeLine{T: at.UnixMilli(), S: s})
		u.pend = append(append(u.pend, l...), '\n')
	}
}

func (u *Uptime) Note(e Sent) {
	bad := e.Result != "ack" || e.Tries > 1
	slow := e.AckMs > SlowAckMs
	if !bad && !slow {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.roll(false)
	if bad {
		u.cur.Bad++
	}
	if slow {
		u.cur.Slow++
	}
}

// Caller holds mu.
func (u *Uptime) roll(force bool) {
	m := u.now().Unix() / 60
	if u.cur.M == m && !force {
		return
	}
	if u.cur.Bad > 0 || u.cur.Slow > 0 {
		u.mins = append(u.mins, u.cur)
		if u.path != "" {
			l, _ := json.Marshal(uptimeLine{M: u.cur.M, Bad: u.cur.Bad, Slow: u.cur.Slow})
			u.pend = append(append(u.pend, l...), '\n')
		}
	}
	u.cur = UptimeMinute{M: m}
}

// flush writes what is new. After a failed write, the next flush writes the whole file. The failed one can have left
// part of a line, and its own lines are not in the file.
func (u *Uptime) flush(final ...bool) {
	u.fileMu.Lock()
	defer u.fileMu.Unlock()
	u.mu.Lock()
	u.roll(len(final) > 0 && final[0])
	b := u.pend
	u.pend = nil
	if u.path == "" || (len(b) == 0 && !u.stale) {
		u.mu.Unlock()
		return
	}
	u.size += len(b)
	whole := u.stale || u.size > u.cap
	if whole { // disk is written outside mu, so State and Note never wait on it
		u.prune(u.now())
		b = u.lines()
	}
	u.mu.Unlock()
	var err error
	if whole {
		err = config.AtomicWrite(u.path, b)
	} else {
		err = appendFile(u.path, b)
	}
	if err != nil && !u.stale {
		log.Printf("uptime: not saved: %v", err)
	}
	u.stale = err != nil
}

func (u *Uptime) Stop() {
	u.setState(StateOff, u.now())
	u.flush(true)
}

func (u *Uptime) Run(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	alive := u.now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			u.flush()
			if u.now().Sub(alive) >= time.Minute {
				u.writeAlive()
				alive = u.now()
			}
		}
	}
}

// Record: every state change and every minute with bad or slow messages, oldest first. The
// minute in progress is in it when it has a count.
func (u *Uptime) Record() ([]UptimeTrans, []UptimeMinute) {
	u.mu.Lock()
	defer u.mu.Unlock()
	mins := slices.Clone(u.mins)
	if u.cur.Bad > 0 || u.cur.Slow > 0 {
		mins = append(mins, u.cur)
	}
	return slices.Clone(u.trans), mins
}

func (u *Uptime) Range(from, to, slot int64) UptimeRange {
	if slot < 60_000 {
		slot = 60_000
	}
	if oldest := u.now().Add(-uptimeKeep).UnixMilli(); from < oldest {
		from = oldest
	}
	var r UptimeRange
	if to <= from {
		return r
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.roll(false)
	i := sort.Search(len(u.trans), func(i int) bool { return u.trans[i].T > from })
	if i > 0 {
		r.Start = u.trans[i-1].S
	}
	for ; i < len(u.trans) && u.trans[i].T <= to; i++ {
		r.Trans = append(r.Trans, u.trans[i])
	}
	add := map[int]*UptimeSlot{}
	put := func(m UptimeMinute) {
		at := m.M * 60_000
		if (m.Bad == 0 && m.Slow == 0) || at < from || at >= to {
			return
		}
		k := int((at - from) / slot)
		s := add[k]
		if s == nil {
			s = &UptimeSlot{I: k}
			add[k] = s
		}
		s.Bad += int(m.Bad)
		s.Slow += int(m.Slow)
	}
	j := sort.Search(len(u.mins), func(i int) bool { return u.mins[i].M*60_000 >= from })
	for ; j < len(u.mins); j++ {
		put(u.mins[j])
	}
	put(u.cur)
	for _, s := range add {
		r.Counts = append(r.Counts, *s)
	}
	sort.Slice(r.Counts, func(i, j int) bool { return r.Counts[i].I < r.Counts[j].I })
	return r
}
