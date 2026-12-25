package stress

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// check is one pass criterion with what it found. n is how many things it compared: a check that compared nothing
// fails, since it proved nothing.
type check struct {
	name string
	n    int
	bad  []string
}

func (c *check) fail(format string, args ...any) { c.bad = append(c.bad, fmt.Sprintf(format, args...)) }

func readLines[T any](path string) ([]T, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []T
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<24)
	for sc.Scan() {
		var v T
		if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		out = append(out, v)
	}
	return out, sc.Err()
}

// attempt is one try to put src on a cell. ok: the caller was told that it is there. Else the router can have done
// it or not.
type attempt struct {
	src        int
	ok         bool
	start, end time.Time
}

// possible gives the sources that a cell can have now. An attempt that ended before the start of a take that worked
// cannot be the last one. Two that overlap can be in either order.
func possible(as []attempt, first int) []int {
	var newest time.Time
	any := false
	for _, a := range as {
		if a.ok {
			any = true
			if a.start.After(newest) {
				newest = a.start
			}
		}
	}
	var out []int
	if !any {
		out = append(out, first)
	}
	for _, a := range as {
		if !any || !a.end.Before(newest) {
			out = append(out, a.src)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func protectedErr(s string) bool { return strings.HasPrefix(s, "destination is protected") }

// evidence is all that a finished run left, read after Sode stopped.
type evidence struct {
	entries []logstore.Entry
	byID    map[int]*logstore.Entry
	rows    []logstore.Sent
	dump    map[cell]int
	log     string
	cfg     config.Config
}

func (g *rig) evidence() (*evidence, error) {
	ev := &evidence{byID: map[int]*logstore.Entry{}, dump: map[cell]int{}, log: g.log()}
	var err error
	if ev.entries, err = readLines[logstore.Entry](filepath.Join(g.dir, "history.jsonl")); err != nil {
		return nil, err
	}
	for i := range ev.entries {
		ev.byID[ev.entries[i].ID] = &ev.entries[i]
	}
	if ev.rows, err = readLines[logstore.Sent](filepath.Join(g.dir, "commlog.jsonl")); err != nil {
		return nil, err
	}
	events, err := readLines[logstore.Sent](filepath.Join(g.dir, "commlog.events.jsonl"))
	if err != nil {
		return nil, err
	}
	ev.rows = append(ev.rows, events...)
	slices.SortFunc(ev.rows, func(a, b logstore.Sent) int { return cmp.Compare(a.Seq, b.Seq) })
	for _, r := range g.routers {
		d, err := r.dump()
		if err != nil {
			return nil, fmt.Errorf("router %s: %w", r.prefix, err)
		}
		for k, v := range d {
			ev.dump[k] = v
		}
	}
	ev.cfg, _, err = config.Load(filepath.Join(g.dir, "config.yaml"))
	return ev, err
}

func levelsOf(e *logstore.Entry) []int {
	ls := slices.Clone(e.Levels)
	slices.Sort(ls)
	return ls
}

// attempts gives each cell its takes: the routes, and the hops that their History entries name.
func attempts(p *tape, ev *evidence) map[cell][]attempt {
	out := map[cell][]attempt{}
	put := func(router, dst, src int, r route, e *logstore.Entry, ok bool) {
		for _, l := range levelsOf(e) {
			a := attempt{src, ok, r.start, r.end}
			if !ok {
				if protectedErr(e.Err) || slices.Contains(e.Unsent, l) {
					continue // Sode sent nothing for this level
				}
				a.ok = !slices.Contains(e.Failed, l)
			}
			k := cell{router, dst, l}
			out[k] = append(out[k], a)
		}
	}
	for _, r := range p.routes {
		e := ev.byID[r.entry]
		if e == nil {
			continue // the History check reports it
		}
		put(r.router, r.dst, r.src, r, e, r.ok)
		for _, h := range e.Hops {
			if h.Entry != nil && ev.byID[*h.Entry] != nil {
				he := ev.byID[*h.Entry]
				put(0, he.Dst, he.Src, r, he, he.OK)
			}
		}
	}
	return out
}

func (g *rig) checkRoutes(p *tape, ev *evidence) *check {
	c := &check{name: "final routes match the last accepted take"}
	at := attempts(p, ev)
	sure := 0
	for k, got := range ev.dump {
		can := possible(at[k], k.dst%sources)
		if !slices.Contains(can, got) {
			c.fail("router %d destination %d level %d has source %d, the takes allow %v", k.router, k.dst, k.level, got, can)
		}
		if len(at[k]) > 0 {
			c.n++
			if len(can) == 1 {
				sure++
			}
		}
	}
	if sure*2 < c.n {
		c.fail("only %d of %d levels have one possible source: the check is too weak", sure, c.n)
	}
	// The tap has the order on the wire, so the last connect that a router got decides with no doubt.
	for _, r := range g.routers {
		last := map[cell]int{}
		for _, m := range r.sent() {
			if m.req.Kind == "connect" {
				last[cell{r.idx, m.req.Dst, m.req.Level + 1}] = m.req.Src
			}
		}
		for k, want := range last {
			held := k.dst >= firstGuard && k.dst < firstGuard+guards // the simulator refuses some of these in silence
			if got := ev.dump[k]; got != want && !held {
				c.fail("router %d destination %d level %d has source %d, the last connect on the wire was %d", k.router, k.dst, k.level, got, want)
			}
		}
	}
	return c
}

func (g *rig) index(uid string) int {
	return slices.IndexFunc(g.routers, func(r *router) bool { return r.uid == uid })
}

// checkFacts: the entry names the caller and the door that the take came through.
func checkFacts(c *check, r route, e *logstore.Entry) {
	a := r.by
	if e.Client != a.by {
		c.fail("entry %d is by %q, the take was by %q", e.ID, e.Client, a.by)
	}
	act := e.Actor
	if a.door == "browser" {
		if act != nil {
			c.fail("entry %d of a browser take has an API actor", e.ID)
		}
		return
	}
	if act == nil || act.Key != a.keyName || act.Assistant != (a.door == "assistant") || (act.Kind == "user") != (a.user != "") {
		c.fail("entry %d of %s (%s) has actor %+v", e.ID, a.by, a.door, act)
	}
	if e.PanelID != a.panelID || e.Panel != a.panelName || e.Instance != a.instance {
		c.fail("entry %d of %s names panel %q %q instance %q, want %q %q %q", e.ID, a.by, e.PanelID, e.Panel, e.Instance, a.panelID, a.panelName, a.instance)
	}
}

func (g *rig) checkHistory(p *tape, ev *evidence) *check {
	c := &check{name: "History holds each take one time, with the right name"}
	claims := map[int]int{}
	for _, r := range p.routes {
		c.n++
		claims[r.entry]++
		e := ev.byID[r.entry]
		if e == nil {
			c.fail("%s got entry %d, which History does not have", r.by.by, r.entry)
			continue
		}
		want := slices.Clone(r.levels)
		slices.Sort(want)
		if g.index(e.Router) != r.router || e.Dst != r.dst || e.Src != r.src || !slices.Equal(levelsOf(e), want) {
			c.fail("entry %d is router %s %d>%d levels %v, the take was router %d %d>%d levels %v", e.ID, e.Router, e.Src, e.Dst, e.Levels, r.router, r.src, r.dst, want)
		}
		if e.OK != r.ok && len(e.Late) == 0 {
			c.fail("entry %d has ok %t, the caller was told %t", e.ID, e.OK, r.ok)
		}
		if r.undo != (e.Undo != nil) {
			c.fail("entry %d: undo %v, want %t", e.ID, e.Undo, r.undo)
		}
		checkFacts(c, r, e)
		for _, h := range e.Hops {
			if h.Entry == nil {
				continue
			}
			claims[*h.Entry]++
			he := ev.byID[*h.Entry]
			if he == nil || he.Tie != h.Tie || he.Group != e.Group {
				c.fail("entry %d names hop entry %d, which is %+v", e.ID, *h.Entry, he)
				continue
			}
			checkFacts(c, r, he)
		}
	}
	for i, e := range ev.entries {
		if i > 0 && e.ID != ev.entries[i-1].ID+1 {
			c.fail("entry %d comes after %d", e.ID, ev.entries[i-1].ID)
		}
		switch n := claims[e.ID]; {
		case e.Ext:
			if !g.nearCut(e.Time, e.Time) {
				c.fail("entry %d calls a change of Sode an External: %s", e.ID, e.LogLine(0))
			}
		case e.Protect != "":
			if n != 0 {
				c.fail("entry %d is a Protect and a take", e.ID)
			}
		case n != 1:
			c.fail("entry %d (%s) belongs to %d takes", e.ID, e.LogLine(0), n)
		}
	}
	return c
}

type sentKey struct {
	by                      string
	router, dst, src, level int
	unsent                  bool // the link was down, so the row says that nothing went out
}

func (g *rig) checkLog(p *tape, ev *evidence) *check {
	c := &check{name: "the Communication Log holds each take one time, with the right name"}
	want, got := map[sentKey]int{}, map[sentKey]int{}
	for i := range ev.entries {
		e := &ev.entries[i]
		if e.Ext || e.Protect != "" || protectedErr(e.Err) {
			continue
		}
		for _, l := range e.Levels {
			if !slices.Contains(e.Unsent, l) {
				want[sentKey{e.Client, g.index(e.Router), e.Dst, e.Src, l, false}]++
			}
		}
		// The link refuses the first level, and Sode does not ask it for the others. A hop after a failed hop has no
		// SendErr: nobody asked the link.
		if e.SendErr != "" {
			want[sentKey{e.Client, g.index(e.Router), e.Dst, e.Src, 0, true}]++
		}
	}
	asked := map[string]int{}
	for i, s := range ev.rows {
		if i > 0 && s.Seq != ev.rows[i-1].Seq+1 {
			c.fail("row %d comes after %d", s.Seq, ev.rows[i-1].Seq)
		}
		switch {
		case s.Kind == "connect":
			k := sentKey{s.By, g.index(s.Router), s.Dst, s.Src, s.Level, s.Result == "unsent"}
			if k.unsent {
				k.level = 0
			}
			got[k]++
		case (s.Kind == "command" || s.Kind == "api") && s.Result == "sent" && slices.Contains([]string{"take", "undo", "retry"}, s.Why):
			asked[s.By]++
		}
	}
	for k, n := range want {
		if got[k] != n {
			c.fail("take %+v: %d connect rows, want %d", k, got[k], n)
		}
	}
	for k := range got {
		if want[k] == 0 {
			c.fail("a connect row that no take made: %+v", k)
		}
	}
	for by, n := range p.sent {
		c.n += n
		if asked[by] != n {
			c.fail("%s sent %d takes, the log has %d", by, n, asked[by])
		}
	}
	for by, n := range asked {
		if p.sent[by] == 0 {
			c.fail("the log has %d takes by %s, who sent none", n, by)
		}
	}
	for _, s := range []string{"queue full", "sent log: not saved", "history: "} {
		for line := range strings.Lines(ev.log) {
			if strings.Contains(line, s) && !strings.Contains(line, " entries") {
				c.fail("server log: %s", strings.TrimSpace(line))
			}
		}
	}
	// What went to the router is what the log says. A cut can stop a message between Sode and the tap.
	type xp struct{ router, dst, src, level int }
	sure, most, wire := map[xp]int{}, map[xp]int{}, map[xp]int{}
	for _, s := range ev.rows {
		if s.Kind != "connect" || s.Tries == 0 {
			continue
		}
		k := xp{g.index(s.Router), s.Dst, s.Src, s.Level}
		most[k] += s.Tries
		if s.Result == "ack" {
			sure[k]++
		}
	}
	for _, r := range g.routers {
		for _, m := range r.sent() {
			if m.req.Kind == "connect" {
				wire[xp{r.idx, m.req.Dst, m.req.Src, m.req.Level + 1}]++
			}
		}
	}
	for k, n := range wire {
		if n < sure[k] || n > most[k] {
			c.fail("the router got connect %+v %d times, the log has %d to %d", k, n, sure[k], most[k])
		}
	}
	for k, n := range sure {
		if wire[k] == 0 {
			c.fail("the log has connect %+v %d times, the router got none", k, n)
		}
	}
	return c
}

func (g *rig) checkGuards(p *tape, ev *evidence) *check {
	c := &check{name: "no Protect or Rights breach"}
	for _, s := range p.problems {
		if strings.HasPrefix(s, "RIGHTS: ") || strings.HasPrefix(s, "PROTECT: ") {
			c.fail("%s", s)
		}
	}
	stopped := 0
	for _, r := range p.routes {
		in := func(h hold) bool {
			return h.router == r.router && h.dst == r.dst && r.start.After(h.from) && r.end.Before(h.to)
		}
		if r.dst != lockedDst && !slices.ContainsFunc(p.holds, in) {
			continue
		}
		c.n++
		if r.ok {
			c.fail("%s took %d>%d on router %d while it was Protected (entry %d)", r.by.by, r.src, r.dst, r.router, r.entry)
		} else if r.dst != lockedDst {
			stopped++
		}
	}
	for _, r := range g.routers {
		for _, m := range r.sent() {
			q := m.req
			if q.Kind != "connect" {
				continue
			}
			if q.Dst == lockedDst || q.Dst == offDst || q.Src == offSrc {
				c.fail("router %s got the connect %d>%d", r.prefix, q.Src, q.Dst)
			}
			for _, h := range p.holds {
				if h.router != r.idx || h.dst != q.Dst || !m.at.After(h.from) || !m.at.Before(h.to) {
					continue
				}
				// A take that passed the check before the Protect can still be on its way.
				if !slices.ContainsFunc(p.routes, func(x route) bool {
					return x.router == h.router && x.dst == h.dst && x.src == q.Src && x.start.Before(h.from) && x.end.After(h.from)
				}) {
					c.fail("router %s got the connect %d>%d while the destination was Protected", r.prefix, q.Src, q.Dst)
				}
			}
		}
	}
	for k, v := range ev.dump {
		if (k.dst == lockedDst || k.dst == offDst) && v != k.dst%sources {
			c.fail("router %d destination %d changed to %d", k.router, k.dst, v)
		}
	}
	if stopped == 0 {
		c.fail("no take met a Protect that Sode set: nothing was tested")
	}
	for _, door := range []string{"browser", "client", "panel", "assistant"} {
		if n := p.tried["outside Rights, "+door]; n == 0 {
			c.fail("no %s tried a take outside its Rights: nothing was tested", door)
		} else {
			c.n += n
		}
	}
	return c
}

// nearCut: a link was down in the time from start to end, or a short time before.
func (g *rig) nearCut(start, end time.Time) bool {
	for _, r := range g.routers {
		for _, s := range r.cutSpans() {
			if start.Before(s.to.Add(2*time.Second)) && end.After(s.from.Add(-time.Second)) {
				return true
			}
		}
	}
	return false
}

// checkLost: with the links up, each take on a destination that nobody else routes must work.
func (g *rig) checkLost(p *tape) *check {
	c := &check{name: "no take is lost while the links are up"}
	for _, r := range p.routes {
		if r.dst < firstOwn || g.nearCut(r.start, r.end) {
			continue
		}
		c.n++
		if !r.ok {
			c.fail("%s: %d>%d on router %d (entry %d) failed: %s", r.by.by, r.src, r.dst, r.router, r.entry, r.err)
		}
	}
	return c
}

// checkDoors: a take was accepted through each door.
func checkDoors(p *tape) *check {
	c := &check{name: "each door had a take that worked"}
	n := map[string]int{}
	for _, r := range p.routes {
		if r.ok {
			n[r.by.door]++
		}
	}
	for _, door := range []string{"browser", "client", "panel", "userKey", "assistant"} {
		if c.n += n[door]; n[door] == 0 {
			c.fail("no take through the door %s worked", door)
		}
	}
	return c
}

func checkSaves(p *tape, ev *evidence) *check {
	c := &check{name: "no Settings save is lost"}
	if len(p.saves) == 0 {
		c.fail("no save ran")
	}
	by := map[string][]save{}
	for _, s := range p.saves {
		c.n++
		by[s.field] = append(by[s.field], s)
	}
	file := map[string]string{"resultDismissSeconds": fmt.Sprint(ev.cfg.ResultDismissSeconds), "confirmLockoutMs": fmt.Sprint(ev.cfg.ConfirmLockoutMs)}
	for f, ss := range by {
		newest := slices.MaxFunc(ss, func(a, b save) int { return a.start.Compare(b.start) }).start
		if !slices.ContainsFunc(ss, func(s save) bool { return s.value == file[f] && !s.end.Before(newest) }) {
			c.fail("%s is %s in the file, not the last save", f, file[f])
		}
	}
	return c
}

// checkPages: each page got each new entry one time.
func checkPages(p *tape, ev *evidence) *check {
	c := &check{name: "each open page shows each entry one time"}
	for _, v := range p.views {
		for _, s := range v.lost {
			c.fail("%s", s)
		}
		first := -1
		for id := range v.recent {
			first = max(first, id)
		}
		for id, n := range v.seen {
			if n != 1 {
				c.fail("a page got entry %d %d times", id, n)
			}
		}
		for id := first + 1; id < len(ev.entries) && id <= v.last; id++ {
			c.n++
			if v.seen[id] == 0 {
				c.fail("a page that had entries up to %d in its hello never got entry %d", first, id)
			}
		}
	}
	return c
}

func (g *rig) checkClean(p *tape, ev *evidence, exit error) *check {
	c := &check{name: "no error, panic or data race", n: 1}
	for _, s := range p.problems {
		if !strings.HasPrefix(s, "RIGHTS: ") && !strings.HasPrefix(s, "PROTECT: ") {
			c.fail("%s", s)
		}
	}
	for _, s := range []string{"DATA RACE", "panic: ", "fatal error: ", "http: panic", "shutdown: stopped after"} {
		if n := strings.Count(ev.log, s); n > 0 {
			c.fail("the server log has %q %d times", s, n)
		}
	}
	if exit != nil {
		c.fail("Sode ended with %v", exit)
	}
	return c
}
