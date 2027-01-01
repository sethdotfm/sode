package app

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/sethdotfm/sode/internal/logstore"
)

// Panel monitoring (docs/panels-design.md). A panel is online while an instance holds a stream and was heard
// within monMiss, or within monGrace after its last stream closed. Instances live in memory only, so a restart
// alerts nothing.

const (
	monKeepalive = 15 * time.Second // what the panel page sends; documented, not enforced
	monMiss      = 45 * time.Second // the fallback: a page without a stream, or a stream that went quiet
	monGrace     = 8 * time.Second  // a page that held a stream is lost this long after it closes
	monBeat      = 10 * time.Second // a write on the stream, so a dead peer shows up as a failed write
	monForget    = 24 * time.Hour   // a lost instance is dropped so a retired tablet stops showing
	monDevices   = 100              // per panel, without the instances of Public pages
	monDeviceMax = 40
	// A Public key is anyone's, so the instances of Public pages have slots of their own (publicSlotLocked).
	monPublicPerKey = 4
	monPublicMax    = 50
	watchFile       = "panelwatch.yaml"
)

var errMonCap = errors.New("too many devices on this panel")

type monInst struct {
	device      string
	pubKey      string                 // the Public key that named it; "" once any other caller used the name
	pubAddr     string                 // the address of that key's page (addrShare)
	heldStreams                        // seen is the last keepalive, stream open or stream close
	lost        bool                   // a lost notice went out
	streamed    bool                   // it held a stream and no keepalive has come since the last one closed
	silent      bool                   // it went lost with no closed stream, so the link is lost and nobody closed the page
	trans       []logstore.UptimeTrans // up and down changes for the uptime strip, see mark

	// Set by the last stream to open and kept after it closes, for the Assign to list. page is not
	// streamed: a keepalive clears streamed, and a timed-out page must still be told from an API client.
	page bool
	who  streamWho
	// holder: who opened the first stream under this name. Anyone who can use the panel can open a
	// stream under any name. So a key from an Assign goes only to a stream of the holder.
	holder streamWho
	held   bool
}

// streamWho is who opened a stream and from where. signIn is "client" or "user" ("none" for a guest),
// and user is the user id.
type streamWho struct {
	addr, signIn, user string
}

// limit is how long after seen the instance still counts: short when its stream is gone, since a
// closed page sends no more keepalives.
func (in *monInst) limit() time.Duration {
	if in.closed() {
		return monGrace
	}
	return monMiss
}

func (in *monInst) live(now time.Time) bool { return now.Sub(in.seen) <= in.limit() }

// closed: its last stream ended, as when a person closes the page.
func (in *monInst) closed() bool { return in.streamed && len(in.conns) == 0 }

// monConn is one held stream: cancel ends it, and out carries its last line, an Assign or a rename.
type monConn struct {
	cancel context.CancelFunc
	out    chan lastLine
	pub    chan struct{} // keyless streams only: a public line, which does not end the stream (publicback.go)
	who    streamWho     // named streams only
}

// lastLine is a stream's last line. got (buffered 1) answers whether the handler wrote it, false when the
// stream closed with it still queued.
type lastLine struct {
	b   []byte
	got chan bool
}

// lastWait outlasts the stream handlers' 5s write deadline twice: a beat being written, then the line.
const lastWait = 11 * time.Second

// offer queues b without blocking and answers the channel that says whether it was written; nil when a line
// is already queued.
func (c monConn) offer(b []byte) <-chan bool {
	l := lastLine{b, make(chan bool, 1)}
	select {
	case c.out <- l:
		return l.got
	default:
		return nil
	}
}

// conns must not be empty.
func newestConn(conns map[int]monConn) monConn {
	return conns[slices.Max(slices.Collect(maps.Keys(conns)))]
}

// Call it with no lock held.
func written(got <-chan bool) bool {
	if got == nil {
		return false
	}
	select {
	case ok := <-got:
		return ok
	case <-time.After(lastWait):
		return false
	}
}

// unsent answers false for a line still queued on a closing stream. Caller holds mu, after removing the conn, so
// nothing more is queued on it.
func unsent(out chan lastLine) {
	select {
	case l := <-out:
		l.got <- false
	default:
	}
}

// heldStreams is an instance's open streams, keyed or keyless. Caller holds panelMon.mu.
type heldStreams struct {
	seen  time.Time
	since time.Time // when conns last went from none to one
	conns map[int]monConn
	next  int
}

func (h *heldStreams) streamSince() *time.Time {
	if len(h.conns) == 0 {
		return nil
	}
	s := h.since.UTC()
	return &s
}

// holdLocked adds c and returns the func that drops it. The last drop sets seen.
func (h *heldStreams) holdLocked(m *panelMon, c monConn) func() {
	if len(h.conns) == 0 {
		h.conns = map[int]monConn{}
		h.since = m.now()
	}
	h.next++
	n := h.next
	h.conns[n] = c
	return func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		delete(h.conns, n)
		unsent(c.out)
		if len(h.conns) == 0 {
			h.seen = m.now()
		}
	}
}

type monEvent struct {
	panel, device string
	state         string // "lost" or "back"
	secs          int
	offline       bool // no instance is online: after a "lost", or before a "back"
}

type panelMon struct {
	fileMu sync.Mutex // held for a whole save of the watches, before mu

	mu    sync.Mutex
	now   func() time.Time // a test seam
	path  string           // "" = memory only
	inst  map[string]map[string]*monInst
	watch map[string]map[string]bool // lowercased user -> watch keys, see watchKey
	// lowercased user -> keys of the instances that a watch of their whole panel leaves out. A user holds a watch of an
	// instance or its key here, never both.
	leftOut map[string]map[string]bool
	clear   map[string]map[string]bool // lowercased user -> watch keys whose current outage was cleared
	hide    map[string]map[string]bool // lowercased user -> watch keys of instances hidden on the panels page

	keyless map[string]*keylessInst // panelkeyless.go, by keylessKey
	addrs   map[string]addrName     // the last name a stream from each address carried

	damaged damagedFiles
}

func loadPanelMon(cfgPath string) *panelMon {
	m := &panelMon{now: time.Now, inst: map[string]map[string]*monInst{}, watch: map[string]map[string]bool{}, leftOut: map[string]map[string]bool{}, clear: map[string]map[string]bool{}, hide: map[string]map[string]bool{}}
	if cfgPath == "" {
		return m
	}
	m.path = filepath.Join(filepath.Dir(cfgPath), watchFile)
	var by map[string][]string
	b, ok := m.damaged.read(m.path, "panels", "watches", func(b []byte) error { return yaml.Unmarshal(b, &by) })
	if !ok {
		return m
	}
	skipped := 0
	for u, keys := range by {
		m.watch[strings.ToLower(u)] = map[string]bool{}
		for _, k := range keys {
			k, out := strings.CutPrefix(k, leftOutMark)
			switch id, inst := splitWatchKey(k); {
			case !validPanelID(id) || out && inst == "":
				skipped++
			case out:
				put(m.leftOut, strings.ToLower(u), watchKey(id, inst))
			default:
				m.watch[strings.ToLower(u)][watchKey(id, inst)] = true
			}
		}
	}
	m.damaged.keep(m.path, "panels", "watches", b, skipped)
	return m
}

// forget drops a panel's instances and every watch of it. The panel was deleted, or its key was ended
// on purpose, so the silence that follows is no alert.
func (m *panelMon) forget(id string, watches bool) {
	m.mu.Lock()
	m.forgetLocked(id)
	m.mu.Unlock()
	if !watches {
		return
	}
	m.logWatches(func() (changed bool) {
		for _, sets := range []map[string]map[string]bool{m.watch, m.leftOut} {
			for _, set := range sets {
				changed = dropPanelKeys(set, id) || changed
			}
		}
		return changed
	})
}

func (m *panelMon) forgetLocked(id string) {
	for _, in := range m.inst[id] {
		for _, c := range in.conns {
			c.cancel()
		}
	}
	delete(m.inst, id)
	m.unclearLocked(id, "")
	m.unhideLocked(id, "")
}

func (m *panelMon) onlineLocked(id string, now time.Time) bool {
	for _, in := range m.inst[id] {
		if in.live(now) {
			return true
		}
	}
	return false
}

func (m *panelMon) online(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.onlineLocked(id, m.now())
}

// Instances a Public key named are left out with keyedOnly: each Public page has its own key and rate.
func (m *panelMon) liveCount(id string, keyedOnly bool) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	now, n := m.now(), 0
	for _, in := range m.inst[id] {
		if in.live(now) && (!keyedOnly || in.pubKey == "") {
			n++
		}
	}
	return n
}

type instOut struct {
	Device string     `json:"device"`
	Seen   time.Time  `json:"seen"`
	Online bool       `json:"online"`
	Stream bool       `json:"stream"` // it holds a stream now, so it is one of Sode's own panel pages and can be assigned
	Uptime instUptime `json:"uptime"`
	// From the last stream it opened, only for one of Sode's own panel pages (page).
	Page        bool       `json:"page,omitempty"`
	Addr        string     `json:"addr,omitempty"`
	SignIn      string     `json:"signIn,omitempty"`
	User        string     `json:"user,omitempty"`    // the live name
	Trusted     bool       `json:"trusted,omitempty"` // User's flag, live: a Trusted user can open every panel
	StreamSince *time.Time `json:"streamSince,omitempty"`
	userID      string
}

func (m *panelMon) instances(id string) []instOut {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	out := []instOut{}
	for _, in := range m.inst[id] {
		o := instOut{Device: in.device, Seen: in.seen.UTC(), Online: in.live(now), Stream: len(in.conns) > 0, Uptime: in.uptime(now), StreamSince: in.streamSince()}
		if in.page {
			o.Page, o.Addr, o.SignIn, o.userID = true, in.who.addr, in.who.signIn, in.who.user
		}
		out = append(out, o)
	}
	slices.SortFunc(out, func(a, b instOut) int { return strings.Compare(strings.ToLower(a.Device), strings.ToLower(b.Device)) })
	return out
}

func (m *panelMon) beat(id, device, pubKey, addr string) (*monEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, ev, err := m.touchLocked(id, device, pubKey, addr)
	if err == nil && len(in.conns) == 0 {
		// A page alive without its stream falls back to the keepalive timing instead of flapping.
		in.streamed = false
	}
	return ev, err
}

// The returned func drops the stream.
func (m *panelMon) openStream(id, device, pubKey string, who streamWho, cancel context.CancelFunc) (func(), <-chan lastLine, *monEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, ev, err := m.touchLocked(id, device, pubKey, who.addr)
	if err != nil {
		return nil, nil, nil, err
	}
	in.page, in.who = true, who
	if !in.held {
		in.holder, in.held = who, true
	}
	m.noteAddrLocked(who.addr, device)
	out := make(chan lastLine, 1)
	in.streamed = true
	return in.holdLocked(m, monConn{cancel: cancel, out: out, who: who}), out, ev, nil
}

// A device that was lost yields "back".
func (m *panelMon) touchLocked(id, device, pubKey, addr string) (*monInst, *monEvent, error) {
	now, addr := m.now(), addrShare(addr)
	k := strings.ToLower(device)
	set := m.inst[id]
	if set == nil {
		set = map[string]*monInst{}
		m.inst[id] = set
	}
	in, known := set[k]
	if !known {
		pub, mine := 0, 0
		for _, x := range set {
			if x.pubKey != "" {
				pub++
			}
			if x.pubKey == pubKey {
				mine++
			}
		}
		switch {
		case pubKey == "" && len(set)-pub >= monDevices, pubKey != "" && mine >= monPublicPerKey:
			return nil, nil, errMonCap
		case pubKey != "" && pub >= monPublicMax && !m.publicSlotLocked(id, addr):
			return nil, nil, errMonCap
		}
		in = &monInst{pubKey: pubKey, pubAddr: addr}
		set[k] = in
	} else if pubKey == "" {
		in.pubKey = "" // a signed-in page has the name now, so it needs no Public slot
	}
	was, lost, offline := in.seen, in.lost, !m.onlineLocked(id, now)
	in.device, in.seen, in.lost, in.silent = device, now, false, false
	in.mark(logstore.StateUp, now)
	if !known || lost {
		m.unhideLocked(id, device)
	}
	if !lost {
		return in, nil, nil
	}
	return in, &monEvent{panel: id, device: device, state: "back", secs: int(now.Sub(was).Seconds()), offline: offline}, nil
}

// publicSlotLocked frees a Public slot for a new instance from addr, and says whether it did. A lost instance of
// addr itself goes first, then a lost one of an address that has more slots than addr, then any lost one. Then a live
// one goes, of an address that keeps at least as many slots as addr gets. So no address holds the slots that another
// one needs. A watched instance keeps its slot.
func (m *panelMon) publicSlotLocked(id, addr string) bool {
	set, by := m.inst[id], map[string]int{}
	for _, in := range set {
		if in.pubKey != "" {
			by[in.pubAddr]++
		}
	}
	rank := func(in *monInst) int { // 0: it keeps its slot
		n := by[in.pubAddr]
		switch {
		case in.lost && in.pubAddr == addr:
			return 4
		case in.lost && n > by[addr]:
			return 3
		case in.lost:
			return 2
		case !in.lost && n > by[addr]+1:
			return 1
		}
		return 0
	}
	gone := ""
	for k, in := range set {
		if in.pubKey == "" || rank(in) == 0 || m.watchedLocked(id, k) {
			continue
		}
		if was := set[gone]; was == nil ||
			cmp.Or(cmp.Compare(rank(was), rank(in)), cmp.Compare(by[was.pubAddr], by[in.pubAddr]), in.seen.Compare(was.seen)) < 0 {
			gone = k
		}
	}
	if gone == "" {
		return false
	}
	m.forgetDeviceLocked(id, gone)
	return true
}

// watchedLocked: some user watches this one instance.
func (m *panelMon) watchedLocked(id, device string) bool {
	for _, set := range m.watch {
		if set[watchKey(id, device)] {
			return true
		}
	}
	return false
}

func (m *panelMon) sweep(now time.Time) []monEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []monEvent
	m.sweepKeylessLocked(now)
	for id, set := range m.inst {
		for k, in := range set {
			age := now.Sub(in.seen)
			switch {
			case in.lost && age > monForget:
				delete(set, k)
			case !in.lost && age > in.limit():
				in.lost, in.silent = true, !in.closed()
				in.mark(logstore.StateDown, in.seen.Add(in.limit()))
				out = append(out, monEvent{panel: id, device: in.device, state: "lost", secs: int(age.Seconds()), offline: !m.onlineLocked(id, now)})
			}
		}
		if len(set) == 0 {
			delete(m.inst, id)
		}
	}
	slices.SortFunc(out, func(a, b monEvent) int { return strings.Compare(a.panel+a.device, b.panel+b.device) })
	return out
}

func (a *App) monSweep() {
	for _, ev := range a.mon.sweep(a.mon.now()) {
		a.monNotify(ev)
	}
}

func (a *App) monFields(m map[string]any, cl *apiCtx, p Panel, edit bool) {
	m["online"] = a.mon.online(p.ID)
	full := a.seesAddrs(cl)
	names := func(devices []string) []string {
		if full {
			return devices
		}
		return instAliases(devices)
	}
	m["watching"] = cl.Actor.Kind == actorUser && a.mon.watching(cl.Actor.User, p.ID)
	user := ""
	if cl.Actor.Kind == actorUser {
		user = cl.Actor.User
		m["watchingInstances"] = names(a.mon.watchedInstances(user, p.ID))
		m["leftOutInstances"] = names(a.mon.leftOutInstances(user, p.ID))
		m["hiddenInstances"] = names(a.mon.hiddenInstances(user, p.ID))
	}
	m["instancesOnline"], m["instancesKnown"], m["instancesLost"] = a.mon.counts(user, p.ID)
	if edit {
		rows := a.mon.instances(p.ID)
		for i := range rows {
			if id := rows[i].userID; rows[i].SignIn == "user" {
				rows[i].Trusted, rows[i].User = a.trusted(id), a.r().cfg.UserName(id)
			}
			if !full {
				rows[i].Device, rows[i].Addr = instAlias(rows[i].Device), ""
			}
		}
		m["instances"] = rows
		keyless := a.mon.keylessOf(p)
		for i := range keyless {
			if !full {
				keyless[i].Device, keyless[i].Addr = instAlias(keyless[i].Device), ""
			}
		}
		m["keyless"] = keyless
	}
}

func cleanDevice(s string) string { return cleanText(strings.TrimSpace(s), monDeviceMax) }
