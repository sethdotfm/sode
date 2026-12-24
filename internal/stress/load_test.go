package stress

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"sync"
	"time"
)

// actor is one caller, a person at a browser or an agent with a key.
type actor struct {
	door string // browser, client, panel, userKey or assistant
	// by is the name that History and the Communication Log must give this caller.
	by      string
	user    string // the user who signs in; blank for a guest
	key     string
	keyName string
	ip      string
	limited bool
	own     int // its own destination on each router
	guard   int // the destination that it Protects and frees; 0 is none
	saver   bool
	ties    bool // a panel whose settings let it go across routers

	panelID, panelName, instance string
}

func (a *actor) allows(dst, src int) bool { return !a.limited || dst != offDst && src != offSrc }

// route is one route that a caller asked for and that has a History entry.
type route struct {
	by         *actor
	router     int
	dst, src   int
	levels     []int
	start, end time.Time
	ok         bool
	err        string
	entry      int
	undo       bool
}

// hold is a time in which Sode said that a destination was Protected: from the answer of the set to the request of
// the free.
type hold struct {
	router, dst int
	from, to    time.Time
}

// save is one Settings save of one field.
type save struct {
	field, value string
	start, end   time.Time
}

// view is what one page saw from its hello until it closed.
type view struct {
	recent map[int]bool
	seen   map[int]int
	lost   []string
	last   int // each entry up to this id had time to reach the page
}

// tape is everything that the callers saw. The checks compare it with the simulators, History and the log.
type tape struct {
	mu        sync.Mutex
	routes    []route
	holds     []hold
	saves     []save
	views     []view
	lat       map[string][]time.Duration
	codes     map[string]int // refusals, by door and code
	sent      map[string]int // take commands that Sode ran, by the name of the caller
	tried     map[string]int // things that Sode must refuse
	replays   int
	problems  []string
	slowGone  int
	slowLeft  int
	conflicts int
	cuts      []span // of both routers; a zero to is a cut that goes on
}

// downSince: a link was down for some of the time from start to now. Caller holds mu.
func (p *tape) downSince(start time.Time) bool {
	return slices.ContainsFunc(p.cuts, func(c span) bool { return c.to.IsZero() || c.to.After(start) })
}

func newTape() *tape {
	return &tape{lat: map[string][]time.Duration{}, codes: map[string]int{}, sent: map[string]int{}, tried: map[string]int{}}
}

func (p *tape) problem(format string, args ...any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.problems = append(p.problems, fmt.Sprintf(format, args...))
}

func (p *tape) took(what string, start time.Time) {
	d := time.Since(start)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.downSince(start) {
		what = whileDown + what
	}
	p.lat[what] = append(p.lat[what], d)
}

const whileDown = "link down: "

func (p *tape) add(rs ...route) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.routes = append(p.routes, rs...)
}

func (p *tape) count(m map[string]int, k string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	m[k]++
}

// load is one wave of callers on a rig.
type load struct {
	g     *rig
	p     *tape
	think time.Duration
	until time.Time
}

func (l *load) id() int { return int(l.g.ids.Add(1)) }

func (l *load) pause() {
	d := time.Duration(float64(l.think) * (0.5 + rand.Float64()))
	time.Sleep(min(d, max(0, time.Until(l.until))))
}

func (l *load) over() bool { return !time.Now().Before(l.until) }

func someLevels(n int) []int {
	switch rand.IntN(4) {
	case 0:
		return []int{1 + rand.IntN(n)}
	case 1:
		return []int{1}
	}
	out := []int{}
	for i := range n {
		out = append(out, i+1)
	}
	return out
}

// want is a route before it is sent.
type want struct {
	router, dst, src int
	levels           []int
}

func (l *load) wantOn(router, dst int) want {
	return want{router, dst, rand.IntN(takeSrcs), someLevels(l.g.routers[router].levels)}
}

// pick gives the routes of the next plain take.
func (l *load) pick(a *actor) []want {
	n := rand.IntN(100)
	switch {
	case n < 45:
		return []want{l.wantOn(0, a.own)}
	case n < 58:
		return []want{l.wantOn(1, a.own)}
	case n < 74:
		return []want{l.wantOn(rand.IntN(2), rand.IntN(sharedDsts))}
	case n < 84: // Protected, or free at this moment
		return []want{l.wantOn(rand.IntN(2), []int{lockedDst, firstGuard, firstGuard + 1, firstGuard + 2}[rand.IntN(4)])}
	case n < 92 || !a.limited:
		return []want{l.wantOn(0, a.own), l.wantOn(1, a.own), l.wantOn(0, rand.IntN(sharedDsts))}
	}
	return l.off(a)
}

// off is a take outside the Rights of a: the destination or the source.
func (l *load) off(a *actor) []want {
	if rand.IntN(2) == 0 {
		return []want{l.wantOn(rand.IntN(2), offDst)}
	}
	w := l.wantOn(rand.IntN(2), a.own)
	w.src = offSrc
	return []want{w}
}

func allowed(a *actor, ws []want) bool {
	return !slices.ContainsFunc(ws, func(w want) bool { return !a.allows(w.dst, w.src) })
}

func (l *load) uid(router int) string { return l.g.routers[router].uid }

// person is one browser on the main page, from its sign-in to its close.
type person struct {
	*load
	a *actor
	p *page
}

func (l *load) open(a *actor) (*page, error) {
	start := time.Now()
	p, err := dialPage(l.g.base, a.ip)
	if err != nil {
		return nil, err
	}
	l.p.took("open the main page", start)
	if a.user == "" {
		return p, nil
	}
	start = time.Now()
	if err := p.signIn(l.id(), a.user, l.g.pins[a.user]); err != nil {
		return nil, fmt.Errorf("sign in: %w", err)
	}
	l.p.took("sign in with a PIN", start)
	return p, nil
}

// closed keeps what the page saw. all: every take ended before the close, so the page must have each entry.
func (l *load) closed(p *page, all bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	v := view{recent: p.recent, seen: p.seen, lost: p.lost, last: -1}
	for id := range p.seen {
		v.last = max(v.last, id)
	}
	if all {
		l.p.mu.Lock()
		for _, r := range l.p.routes {
			v.last = max(v.last, r.entry)
		}
		l.p.mu.Unlock()
	} else {
		// Two takes that end together can come in either order, and the page can close between them.
		v.last -= 20
	}
	l.p.mu.Lock()
	l.p.views = append(l.p.views, v)
	l.p.mu.Unlock()
}

// run works until the wave is over. The page stays open, so the checks can compare it with the routers.
func (h *person) run() {
	guardUntil := time.Time{}
	var held *hold
	free := func() {
		held.to = time.Now()
		if h.protect(held.router, held.dst, false) {
			h.load.p.mu.Lock()
			h.load.p.holds = append(h.load.p.holds, *held)
			h.load.p.mu.Unlock()
			held = nil
		} else {
			held.to = time.Time{}
		}
	}
	// Each limited caller tries this one time in each wave, so the check never depends on luck.
	if h.pause(); h.a.limited {
		h.take(h.off(h.a))
	}
	for h.pause(); !h.over(); h.pause() {
		if h.p.left() {
			h.load.p.problem("%s: Sode closed the page: %v", h.a.by, h.p.err)
			return
		}
		if h.a.guard > 0 && time.Now().After(guardUntil) {
			guardUntil = time.Now().Add(2*time.Second + rand.N(2*time.Second))
			if held != nil {
				free()
			} else if r := rand.IntN(2); h.protect(r, h.a.guard, true) {
				held = &hold{router: r, dst: h.a.guard, from: time.Now()}
				h.take([]want{h.wantOn(r, h.a.guard)}) // Sode must refuse this, from the owner of the Protect too
			}
			continue
		}
		if h.a.saver && rand.IntN(3) == 0 {
			h.save()
			continue
		}
		switch n := rand.IntN(100); {
		case n < 78:
			h.take(h.pick(h.a))
		case n < 87:
			h.tie()
		case n < 94:
			h.history()
		case n < 97:
			h.steal()
		default:
			h.reload()
		}
	}
	for try := 0; held != nil && try < 20 && !h.p.left(); try++ {
		if free(); held != nil {
			time.Sleep(500 * time.Millisecond)
		}
	}
	if held != nil {
		h.load.p.problem("%s: the Protect of %d on router %d could not be freed", h.a.by, held.dst, held.router)
	}
}

func (h *person) fail(what string, err error) {
	h.load.p.problem("%s: %s: %v", h.a.by, what, err)
}

func (h *person) take(ws []want) {
	items := make([]map[string]any, len(ws))
	keys := make([]string, len(ws))
	for i, w := range ws {
		id := h.id()
		items[i] = map[string]any{"id": id, "src": w.src, "dst": w.dst, "levels": w.levels, "router": h.uid(w.router)}
		keys[i] = fmt.Sprintf("takeResult/%d", id)
	}
	chs := h.p.expect(keys...)
	start := time.Now()
	if err := h.p.send(map[string]any{"t": "take", "items": items}); err != nil {
		h.fail("take", err)
		return
	}
	h.load.p.count(h.load.p.sent, h.a.by)
	may := allowed(h.a, ws)
	if !may {
		h.load.p.count(h.load.p.tried, "outside Rights, browser")
	}
	for i, w := range ws {
		var r struct {
			OK    bool
			Err   string
			Entry *int
		}
		if err := h.p.await(chs[i], &r); err != nil {
			h.fail("take", err)
			return
		}
		end := time.Now()
		switch {
		case !may && (r.OK || r.Entry != nil):
			h.load.p.problem("RIGHTS: %s: a take outside its Rights ran: %+v", h.a.by, w)
		case !may:
		case r.Entry == nil:
			h.load.p.problem("%s: a take with no History entry: %+v: %s", h.a.by, w, r.Err)
		default:
			h.load.p.add(route{h.a, w.router, w.dst, w.src, w.levels, start, end, r.OK, r.Err, *r.Entry, false})
			if r.OK {
				h.load.p.took("browser take", start)
			}
		}
	}
}

func (h *person) protect(router, dst int, set bool) bool {
	t := "protectClear"
	if set {
		t = "protectSet"
	}
	var r struct {
		OK      bool
		Err     string
		Results []struct{ Err string }
	}
	start := time.Now()
	err := h.p.ask(t+"Result", h.id(), map[string]any{"t": t, "protect": map[string]any{"dsts": []any{map[string]any{"dst": dst, "router": h.uid(router)}}}}, &r)
	if err != nil {
		h.fail(t, err)
		return false
	}
	if r.OK {
		h.load.p.took("Protect or free", start)
	}
	return r.OK
}

// steal tries to free the Protect of another user, or as a guest.
func (h *person) steal() {
	if h.a.guard > 0 || h.a.user == chief {
		return
	}
	// The Trusted users share their names, so a second browser of the owner is not a thief.
	if i := slices.IndexFunc([]string{userName(0), userName(1), userName(2)}, func(n string) bool { return n == h.a.user }); i >= 0 {
		return
	}
	h.load.p.count(h.load.p.tried, "free the Protect of another user")
	r, dst := rand.IntN(2), firstGuard+rand.IntN(guards)
	if h.protect(r, dst, false) {
		h.load.p.problem("PROTECT: %s freed %d on router %d, which it did not Protect", h.a.by, dst, r)
	}
}

func (h *person) history() {
	ch := h.p.expect("history")[0]
	start := time.Now()
	if err := h.p.send(map[string]any{"t": "history", "before": -1, "n": 100}); err != nil {
		h.fail("history", err)
		return
	}
	var r struct{ Entries []json.RawMessage }
	if err := h.p.await(ch, &r); err != nil {
		h.fail("history", err)
		return
	}
	h.load.p.took("History, 100 entries (browser)", start)
}

func (h *person) save() {
	field := []string{"resultDismissSeconds", "confirmLockoutMs"}[rand.IntN(2)]
	value := fmt.Sprint(300 + rand.IntN(1500))
	h.p.mu.Lock()
	version := h.p.version[field]
	h.p.mu.Unlock()
	var r struct {
		OK      bool
		Err     string
		Results map[string]struct{ Status, Reason, Err string }
	}
	start := time.Now()
	err := h.p.ask("settingsSaveResult", h.id(), map[string]any{"t": "settingsSave", "fields": map[string]any{
		field: map[string]any{"value": json.RawMessage(value), "version": version}}}, &r)
	if err != nil {
		h.fail("settings save", err)
		return
	}
	switch x := r.Results[field]; {
	case x.Status == "saved":
		h.load.p.took("Settings save", start)
		h.load.p.mu.Lock()
		h.load.p.saves = append(h.load.p.saves, save{field, value, start, time.Now()})
		h.load.p.mu.Unlock()
	case x.Reason == "conflict":
		h.load.p.mu.Lock()
		h.load.p.conflicts++
		h.load.p.mu.Unlock()
	case x.Status != "unchanged":
		h.load.p.problem("%s: a Settings save was refused: %+v", h.a.by, r)
	}
}

func (h *person) reload() {
	h.p.close()
	h.closed(h.p, false)
	p, err := h.open(h.a)
	if err != nil {
		h.fail("open the page again", err)
		return
	}
	h.p = p
}

type tieEnd struct {
	Router string `json:"router"`
	N      int    `json:"n"`
}

type tiePlan struct {
	Routes []struct {
		Paths []struct {
			Protected bool
			Hops      []struct {
				Src *tieEnd
				Tie *struct{ ID string }
				Now *struct {
					Origin  *tieEnd
					Mixed   bool
					Nothing bool
					Levels  []*tieEnd
				}
			}
		}
	}
}

// choose picks one path of the plan as a person does, and gives the ties and the real source on the last router.
func (t tiePlan) choose() (ties []any, src int, ok bool) {
	if len(t.Routes) == 0 || len(t.Routes[0].Paths) == 0 {
		return nil, 0, false
	}
	p := t.Routes[0].Paths[rand.IntN(len(t.Routes[0].Paths))]
	if p.Protected {
		return nil, 0, false
	}
	for _, h := range p.Hops[:len(p.Hops)-1] {
		var expect any
		if n := h.Now; n != nil && n.Mixed {
			expect = n.Levels
		} else if n != nil && n.Origin != nil {
			expect = n.Origin
		}
		ties = append(ties, map[string]any{"id": h.Tie.ID, "expect": expect})
	}
	return ties, p.Hops[len(p.Hops)-1].Src.N, true
}

type takeOut struct {
	Results []struct {
		Src, Dst int
		Levels   []int
		OK       bool
		Error    string
		Entry    *int
	}
}

func acrossBody(src, dst int, levels []int, ties []any) []any {
	r := map[string]any{"src": tieEnd{uidA, src}, "dst": tieEnd{uidB, dst}, "levels": levels}
	if ties != nil {
		r["ties"] = ties
	}
	return []any{r}
}

// tie takes a source of A to the caller's own destination on B: the plan, a path, the take. Another caller can
// change the tie line between the two, and then the caller asks for the plan again.
func (h *person) tie() {
	src, levels := rand.IntN(takeSrcs), someLevels(2)
	for range 4 {
		var m struct {
			Status int
			Body   json.RawMessage
		}
		start := time.Now()
		if err := h.p.ask("tiePlanResult", h.id(), map[string]any{"t": "tiePlan", "routes": acrossBody(src, h.a.own, levels, nil)}, &m); err != nil {
			h.fail("plan across routers", err)
			return
		}
		h.load.p.took("plan across routers", start)
		var plan tiePlan
		_ = json.Unmarshal(m.Body, &plan)
		ties, real, ok := plan.choose()
		if !ok {
			h.load.p.count(h.load.p.codes, "browser across: "+errCode(m.Status, m.Body))
			return
		}
		start = time.Now()
		if err := h.p.ask("tieTakeResult", h.id(), map[string]any{"t": "tieTake", "routes": acrossBody(src, h.a.own, levels, ties)}, &m); err != nil {
			h.fail("take across routers", err)
			return
		}
		if m.Status == http.StatusOK {
			h.load.p.count(h.load.p.sent, h.a.by)
			h.load.ran(h.a, "browser take across routers", start, m.Body, []want{{1, h.a.own, real, levels}}, false)
			return
		}
		code := errCode(m.Status, m.Body)
		h.load.p.count(h.load.p.codes, "browser across: "+code)
		if code != "tie_line_changed" {
			return
		}
	}
}

// ran keeps the routes of an answered take. The answer gives them in the order that they were sent.
func (l *load) ran(a *actor, what string, start time.Time, body []byte, ws []want, undo bool) {
	end := time.Now()
	var out takeOut
	if err := json.Unmarshal(body, &out); err != nil || !undo && len(out.Results) != len(ws) {
		l.p.problem("%s: %s: an answer that does not match: %s", a.by, what, body)
		return
	}
	good := true
	for i, r := range out.Results {
		w := want{0, r.Dst, r.Src, r.Levels}
		if !undo {
			w = ws[i]
		}
		if r.Entry == nil {
			l.p.problem("%s: %s with no History entry: %s", a.by, what, body)
			continue
		}
		good = good && r.OK
		l.p.add(route{a, w.router, w.dst, w.src, w.levels, start, end, r.OK, r.Error, *r.Entry, undo})
	}
	if good {
		l.p.took(what, start)
	}
}

// agent is one API caller. It works as an automation does: it takes, reads, and waits when Sode says so.
type agent struct {
	*load
	a    *actor
	c    *caller
	last int // the entry of its last take on its own destination of A
}

func (g *agent) run() {
	g.last = -1
	if g.pause(); g.a.limited {
		if g.a.door == "assistant" {
			g.askTake(g.off(g.a))
		} else {
			g.take(g.off(g.a))
		}
	}
	for g.pause(); !g.over(); g.pause() {
		n := rand.IntN(100)
		switch {
		case g.a.door == "assistant" && n < 60:
			g.askTake(g.pick(g.a))
		case g.a.door == "assistant" && n < 75:
			g.askTie()
		case g.a.door == "assistant":
			g.tool("sode_tally", map[string]any{"router": uidA, "dst_n": g.a.own})
		case n < 55:
			g.take(g.pick(g.a))
		case n < 64 && (g.a.door != "panel" || g.a.ties):
			g.tie()
		case g.a.door == "panel" && n < 90: // a panel's key has no History scope
			g.get("GET /tally", "/api/v1/tally?router="+g.uid(rand.IntN(2)))
		case n < 70:
			g.undo()
		case n < 80:
			g.get("GET /tally", "/api/v1/tally?router="+g.uid(rand.IntN(2)))
		case n < 90:
			g.get("GET /history", "/api/v1/history?n=50")
		case n < 95:
			g.get("GET /names", "/api/v1/names?router="+g.uid(rand.IntN(2)))
		default:
			g.get("GET /status", "/api/v1/status")
		}
	}
}

func (g *agent) get(what, path string) {
	start := time.Now()
	st, b, err := g.c.do("GET", path, nil, "")
	switch {
	case err != nil:
		g.p.problem("%s: %s: %v", g.a.by, what, err)
	case st == http.StatusTooManyRequests:
		g.p.count(g.p.codes, g.a.door+": "+errCode(st, b))
	case st != http.StatusOK:
		g.p.problem("%s: %s: %d %s", g.a.by, what, st, b)
	default:
		g.p.took(what, start)
	}
}

// post sends a take until Sode has room for it (take_cap). The Idempotency-Key stays, as a careful client does it.
// start is the time of the request that ran.
func (g *agent) post(path string, body any, idem string) (st int, b []byte, start time.Time, err error) {
	for try := 0; ; try++ {
		start = time.Now()
		st, b, err = g.c.do("POST", path, body, idem)
		if err != nil || st != http.StatusTooManyRequests || try == 200 {
			return
		}
		g.p.count(g.p.codes, g.a.door+": "+errCode(st, b))
		time.Sleep(50*time.Millisecond + rand.N(200*time.Millisecond))
	}
}

func apiRoutes(l *load, ws []want) []any {
	out := make([]any, len(ws))
	for i, w := range ws {
		out[i] = map[string]any{"src": tieEnd{l.uid(w.router), w.src}, "dst": tieEnd{l.uid(w.router), w.dst}, "levels": w.levels}
	}
	return out
}

func (g *agent) take(ws []want) {
	body := map[string]any{"routes": apiRoutes(g.load, ws)}
	idem := fmt.Sprintf("take-%d", g.id())
	// Sometimes the agent sends the same request two times at once, as a client with a bad network does. Sode must
	// run one take.
	twin := make(chan []byte, 1)
	twins := rand.IntN(8) == 0
	if twins {
		go func() {
			_, b, _, _ := g.post("/api/v1/takes", body, idem)
			twin <- b
		}()
	}
	first := time.Now()
	st, b, start, err := g.post("/api/v1/takes", body, idem)
	if err != nil {
		g.p.problem("%s: take: %v", g.a.by, err)
		return
	}
	if twins {
		if other := <-twin; string(other) != string(b) {
			g.p.problem("%s: one Idempotency-Key gave two answers: %s and %s", g.a.by, b, other)
		}
		g.p.mu.Lock()
		g.p.replays++
		g.p.mu.Unlock()
		start = first // the twin can be the one that ran
	}
	if st == http.StatusTooManyRequests { // no room in 200 tries: past the limit
		g.p.count(g.p.codes, "gave up: "+errCode(st, b))
		return
	}
	if !allowed(g.a, ws) {
		g.p.count(g.p.tried, "outside Rights, "+g.a.door)
		if code := errCode(st, b); st != http.StatusForbidden || code != "outside_rights" {
			g.p.problem("RIGHTS: %s: a take outside its Rights got %d %s", g.a.by, st, b)
		}
		return
	}
	if st != http.StatusOK {
		g.p.problem("%s: take: %d %s", g.a.by, st, b)
		return
	}
	g.p.count(g.p.sent, g.a.by)
	g.ran(g.a, g.a.door+" take", start, b, ws, false)
	var out takeOut
	if json.Unmarshal(b, &out) == nil && ws[0].router == 0 && ws[0].dst == g.a.own && out.Results[0].OK {
		g.last = *out.Results[0].Entry
	}
}

func (g *agent) undo() {
	if g.last < 0 {
		return
	}
	st, b, start, err := g.post(fmt.Sprintf("/api/v1/history/%d/undo", g.last), map[string]any{}, "")
	g.last = -1
	switch code := errCode(st, b); {
	case err != nil:
		g.p.problem("%s: undo: %v", g.a.by, err)
	case st == http.StatusOK:
		g.p.count(g.p.sent, g.a.by)
		g.ran(g.a, "undo", start, b, nil, true)
	case code == "nothing_to_do", code == "outside_rights", st == http.StatusTooManyRequests:
		g.p.count(g.p.codes, "undo: "+code)
	default:
		g.p.problem("%s: undo: %d %s", g.a.by, st, b)
	}
}

func (g *agent) tie() {
	src, levels := rand.IntN(takeSrcs), someLevels(2)
	for range 4 {
		st, b, start, err := g.post("/api/v1/takes/plan", map[string]any{"routes": acrossBody(src, g.a.own, levels, nil)}, "")
		if err != nil || st != http.StatusConflict {
			g.p.problem("%s: plan across routers: %d %s %v", g.a.by, st, b, err)
			return
		}
		g.p.took("plan across routers", start)
		var plan tiePlan
		_ = json.Unmarshal(b, &plan)
		ties, real, ok := plan.choose()
		if !ok {
			g.p.count(g.p.codes, g.a.door+" across: "+errCode(st, b))
			return
		}
		st, b, start, err = g.post("/api/v1/takes", map[string]any{"routes": acrossBody(src, g.a.own, levels, ties)}, fmt.Sprintf("tie-%d", g.id()))
		if err != nil {
			g.p.problem("%s: take across routers: %v", g.a.by, err)
			return
		}
		if st == http.StatusOK {
			g.p.count(g.p.sent, g.a.by)
			g.ran(g.a, g.a.door+" take across routers", start, b, []want{{1, g.a.own, real, levels}}, false)
			return
		}
		code := errCode(st, b)
		g.p.count(g.p.codes, g.a.door+" across: "+code)
		if code != "tie_line_changed" {
			return
		}
	}
}

func (g *agent) tool(name string, args map[string]any) {
	var out json.RawMessage
	start := time.Now()
	code, err := g.c.tool(name, args, &out)
	switch {
	case err != nil:
		g.p.problem("%s: %s: %v", g.a.by, name, err)
	case code == "rate_limited":
		g.p.count(g.p.codes, "assistant: "+code)
	case code != "":
		g.p.problem("%s: %s: %s", g.a.by, name, code)
	default:
		g.p.took(name, start)
	}
}

// askTake is a take through sode_take. It gives false when Sode refused it.
func (g *agent) askTake(ws []want) {
	args := map[string]any{"take": map[string]any{"routes": apiRoutes(g.load, ws)}}
	b, code, start, err := g.askUntil(args)
	switch may := allowed(g.a, ws); {
	case err != nil:
		g.p.problem("%s: sode_take: %v", g.a.by, err)
	case !may && code == "rate_limited":
		g.p.count(g.p.codes, "gave up: "+code)
	case !may:
		g.p.count(g.p.tried, "outside Rights, assistant")
		if code != "outside_rights" {
			g.p.problem("RIGHTS: %s: a take outside its Rights got %q %s", g.a.by, code, b)
		}
	case code == "take_cap", code == "rate_limited": // no room in 200 tries: past the limit
		g.p.count(g.p.codes, "gave up: "+code)
	case code != "":
		g.p.problem("%s: sode_take: %s", g.a.by, code)
	default:
		g.p.count(g.p.sent, g.a.by)
		g.askRan("assistant take", start, b, ws)
	}
}

// askRan turns the answer of sode_take into the shape of POST /takes. The tool gives a result word and no ok.
func (g *agent) askRan(what string, start time.Time, b []byte, ws []want) {
	var out struct {
		Results []struct {
			Result, Error string
			Entry         *int
		}
	}
	if err := json.Unmarshal(b, &out); err != nil {
		g.p.problem("%s: %s: %v: %s", g.a.by, what, err, b)
		return
	}
	var as takeOut
	as.Results = make([]struct {
		Src, Dst int
		Levels   []int
		OK       bool
		Error    string
		Entry    *int
	}, len(out.Results))
	for i, r := range out.Results {
		as.Results[i].OK, as.Results[i].Error, as.Results[i].Entry = r.Result != "failed", r.Error, r.Entry
	}
	body, _ := json.Marshal(as)
	g.ran(g.a, what, start, body, ws, false)
}

func (g *agent) askUntil(args map[string]any) (b json.RawMessage, code string, start time.Time, err error) {
	for try := 0; ; try++ {
		start = time.Now()
		code, err = g.c.tool("sode_take", args, &b)
		if err != nil || code != "take_cap" && code != "rate_limited" || try == 200 {
			return
		}
		g.p.count(g.p.codes, "assistant: "+code)
		time.Sleep(50*time.Millisecond + rand.N(200*time.Millisecond))
	}
}

func (g *agent) askTie() {
	src, levels := rand.IntN(takeSrcs), someLevels(2)
	r := map[string]any{"src": tieEnd{uidA, src}, "dst": tieEnd{uidB, g.a.own}, "levels": levels}
	args := map[string]any{"take": map[string]any{"routes": []any{r}}}
	for range 4 {
		delete(r, "tie_lines")
		delete(r, "seen")
		b, code, _, err := g.askUntil(args)
		var look struct {
			Routes []struct {
				Paths []struct {
					Ties      []string `json:"tie_lines"`
					Seen      string   `json:"seen"`
					CannotUse string   `json:"cannotUse"`
				}
			}
		}
		if err == nil && code == "" {
			err = json.Unmarshal(b, &look)
		}
		if err == nil && code == "" && (len(look.Routes) == 0 || len(look.Routes[0].Paths) == 0) {
			err = errors.New("no path in " + string(b))
		}
		if err != nil {
			g.p.problem("%s: sode_take across routers: %v", g.a.by, err)
			return
		}
		if code != "" {
			g.p.count(g.p.codes, "assistant across: "+code)
			return
		}
		p := look.Routes[0].Paths[rand.IntN(len(look.Routes[0].Paths))]
		if p.CannotUse != "" || p.Seen == "" {
			g.p.count(g.p.codes, "assistant across: a path that cannot be used")
			return
		}
		r["tie_lines"], r["seen"] = p.Ties, p.Seen
		var start time.Time
		b, code, start, err = g.askUntil(args)
		if err != nil {
			g.p.problem("%s: sode_take across routers: %v", g.a.by, err)
			return
		}
		if code == "" {
			real := tieSrc + int(p.Ties[len(p.Ties)-1][1]-'1')
			g.p.count(g.p.sent, g.a.by)
			g.askRan("assistant take across routers", start, b, []want{{1, g.a.own, real, levels}})
			return
		}
		g.p.count(g.p.codes, "assistant across: "+code)
		if code != "tie_line_changed" {
			return
		}
	}
}
