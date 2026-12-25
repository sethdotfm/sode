package stress

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// crew makes the callers, one time for each rig. People are browsers: two of the Administrator, then each user in turn, and
// from the 25th on each second one is a guest. Agents are API clients, panels, users' keys and assistants.
func (g *rig) crew(people, agents int) []*actor {
	g.t.Helper()
	var out []*actor
	own := firstOwn
	add := func(a *actor) *actor {
		a.ip, a.own = fmt.Sprintf("10.1.%d.%d", len(out)/250, len(out)%250+1), own
		own++
		out = append(out, a)
		return a
	}
	limitedUser := func(i int) bool { return i >= limitedFrom }
	for i := range people {
		switch n := i - 2; {
		case n < 0:
			add(&actor{door: "browser", by: chief, user: chief, saver: true})
		case i >= 24 && i%2 == 0:
			a := add(&actor{door: "browser", limited: true})
			a.by = a.ip
		default:
			u := n % userCount
			a := add(&actor{door: "browser", by: userName(u), user: userName(u), limited: limitedUser(u)})
			if n < guards {
				a.guard = firstGuard + n
			}
		}
	}
	admin, err := dialPage(g.base, "10.9.0.1")
	if err != nil {
		g.t.Fatal(err)
	}
	defer admin.close()
	id := 0
	must := func(what string, err error) {
		g.t.Helper()
		if err != nil {
			g.t.Fatalf("setup: %s: %v", what, err)
		}
	}
	must("sign in", admin.signIn(1, chief, g.pins[chief]))
	key := func(p *page, m map[string]any) string {
		id++
		var r struct{ Key, Err string }
		must("key", p.ask(m["t"].(string)+"Result", id, m, &r))
		if r.Key == "" {
			g.t.Fatalf("setup: key: %s", r.Err)
		}
		return r.Key
	}
	var ok struct {
		OK  bool
		Err string
	}
	// A key for another owner is a Critical action.
	must("PIN recheck", admin.ask("pinRecheckResult", 2, map[string]any{"t": "pinRecheck", "pin": g.pins[chief]}, &ok))
	userKey := func(u int, name string, scopes []string) string {
		p, err := dialPage(g.base, "10.9.0.2")
		must("page", err)
		defer p.close()
		must("sign in", p.signIn(1, userName(u), g.pins[userName(u)]))
		m := map[string]any{"t": "keyCreate", "keyName": name, "pin": g.pins[userName(u)]}
		if scopes != nil {
			m["assistant"] = map[string]any{"scopes": scopes}
		}
		return key(p, m)
	}
	type panel struct{ id, name string }
	var panels []panel
	var maker *caller
	if agents > 0 {
		maker = newCaller(g.base, "10.9.0.3", userKey(0, "Panel maker", nil))
		defer maker.close()
		for i := range panelCount {
			body := map[string]any{"name": fmt.Sprintf("Desk %d", i+1), "acts": "api"}
			if i == 0 { // the others have tie lines Off, as each new panel has
				body["tieLines"] = map[string]any{"mode": "reserved", "reserved": []string{fmt.Sprintf("t%d", ties)}}
			}
			if i == panelCount-1 {
				body["clientRights"] = rightsWithout(g.routers[0].dsts)
			}
			st, b, err := maker.do("POST", "/api/v1/panels", body, "")
			must("panel", err)
			var p struct{ ID, Name string }
			if json.Unmarshal(b, &p) != nil || st != http.StatusCreated {
				g.t.Fatalf("setup: panel: %d %s", st, b)
			}
			panels = append(panels, panel{p.ID, p.Name})
		}
	}
	var nc, np, na int
	for i := range agents {
		name := fmt.Sprintf("Key %d", i+1)
		switch i % 10 {
		case 0, 1, 2, 3:
			app := nc % clients
			nc++
			add(&actor{door: "client", by: appName(app) + " (" + name + ")", keyName: name, limited: app >= clients-limitedApps,
				key: key(admin, map[string]any{"t": "keyCreateFor", "keyName": name, "owner": map[string]any{"kind": "client", "name": appName(app)}})})
		case 4, 5, 6:
			p, inst := panels[np%panelCount], fmt.Sprintf("Tablet %d", np+1)
			st, b, err := maker.do("POST", "/api/v1/panels/"+p.id+"/key", map[string]any{"instance": inst}, "")
			must("panel key", err)
			var k struct{ Key string }
			if json.Unmarshal(b, &k) != nil || k.Key == "" {
				g.t.Fatalf("setup: panel key: %d %s", st, b)
			}
			add(&actor{door: "panel", ties: np%panelCount == 0, by: userName(0) + " (Panel " + p.id + ")", keyName: inst, key: k.Key, limited: np%panelCount == panelCount-1,
				panelID: p.id, panelName: p.name, instance: inst})
			np++
		case 7, 8:
			// One assistant of a caller with no limits, then one with Rights.
			u := []int{4, limitedFrom}[na%2]
			na++
			add(&actor{door: "assistant", by: userName(u) + " (" + name + ")", user: userName(u), keyName: name, limited: limitedUser(u),
				key: userKey(u, name, []string{"names", "tally", "status", "history", "take"})})
		default:
			add(&actor{door: "userKey", by: userName(5) + " (" + name + ")", user: userName(5), keyName: name, key: userKey(5, name, nil)})
		}
	}
	return out
}

// stall is a browser that asks for much and reads nothing.
type stall struct {
	conn *websocket.Conn
	done chan struct{}
}

func (g *rig) stall(ip string, until time.Time) (*stall, error) {
	d := net.Dialer{Control: func(_, _ string, c syscall.RawConn) error {
		return c.Control(func(fd uintptr) { _ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 4096) })
	}}
	hc := &http.Client{Transport: &http.Transport{DialContext: d.DialContext}}
	ctx, cancel := context.WithTimeout(context.Background(), answerWait)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+g.base[len("http"):]+"/ws", &websocket.DialOptions{HTTPClient: hc, HTTPHeader: http.Header{"X-Forwarded-For": {ip}}})
	if err != nil {
		return nil, err
	}
	s := &stall{c, make(chan struct{})}
	go func() {
		defer close(s.done)
		for time.Now().Before(until) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			err := c.Write(ctx, websocket.MessageText, []byte(`{"t":"history","before":-1,"n":500}`))
			cancel()
			if err != nil {
				return // Sode ended it
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()
	return s, nil
}

type waveOpts struct {
	people, agents, stalled int
	length, think           time.Duration
	cuts                    bool
	arrive                  int // how many open the page at the same moment; 0 is all
}

// wave is one shift: everyone comes, works and leaves. It compares each open page with the routers before they close.
func (g *rig) wave(p *tape, actors []*actor, o waveOpts) {
	g.t.Helper()
	l := &load{g: g, p: p, think: o.think}
	var pages []*person
	var agents []*agent
	var streams []*listener
	var wg sync.WaitGroup
	var mu sync.Mutex
	door := make(chan struct{}, max(1, len(actors)))
	if o.arrive > 0 {
		door = make(chan struct{}, o.arrive)
	}
	for _, a := range actors {
		if a.door != "browser" {
			c := newCaller(g.base, a.ip, a.key)
			if a.panelID != "" {
				c.head = map[string]string{"X-Sode-Instance": a.instance}
			}
			agents = append(agents, &agent{load: l, a: a, c: c})
			if a.door == "panel" || len(agents)%4 == 1 {
				s, err := c.openStream("topics=tally,status&router="+uidA, true)
				if err != nil {
					g.t.Fatalf("stream of %s: %v", a.by, err)
				}
				streams = append(streams, s)
			}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			door <- struct{}{}
			defer func() { <-door }()
			pg, err := l.open(a)
			if err != nil {
				p.problem("%s: open: %v", a.by, err)
				return
			}
			mu.Lock()
			pages = append(pages, &person{load: l, a: a, p: pg})
			mu.Unlock()
		}()
	}
	wg.Wait()
	l.until = time.Now().Add(o.length)
	var stalls []*stall
	for i := range o.stalled {
		s, err := g.stall(fmt.Sprintf("10.8.0.%d", i+1), l.until)
		if err != nil {
			g.t.Fatal(err)
		}
		stalls = append(stalls, s)
	}
	for _, x := range pages {
		wg.Add(1)
		go func() { defer wg.Done(); x.run() }()
	}
	for _, x := range agents {
		wg.Add(1)
		go func() { defer wg.Done(); x.run() }()
	}
	if o.cuts {
		for i, r := range g.routers {
			time.Sleep(time.Until(l.until.Add(-o.length * time.Duration(3-i) / 4)))
			g.outage(p, r, 3*time.Second)
		}
	}
	wg.Wait()
	if !g.healthy(20 * time.Second) {
		p.problem("a router link did not come back")
	}
	time.Sleep(1500 * time.Millisecond) // the last broadcasts and log rows
	g.compareViews(p, l, pages, agents)
	for _, x := range pages {
		x.p.close()
		l.closed(x.p, true)
	}
	for _, x := range agents {
		x.c.close()
	}
	for _, s := range streams {
		s.close()
	}
	for _, s := range stalls {
		<-s.done
		p.mu.Lock()
		if time.Now().Before(l.until) || g.dropped(s) {
			p.slowGone++
		} else {
			p.slowLeft++
		}
		p.mu.Unlock()
		_ = s.conn.CloseNow()
	}
}

// dropped: Sode closed the connection. What it sent before is still in the buffers, so read to the end.
func (g *rig) dropped(s *stall) bool {
	s.conn.SetReadLimit(1 << 27)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		if _, _, err := s.conn.Read(ctx); err != nil {
			return ctx.Err() == nil
		}
	}
}

// outage cuts the link of r under the load, and keeps the time until Sode says that it is up again.
func (g *rig) outage(p *tape, r *router, d time.Duration) {
	from := time.Now()
	set := func(s span) {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.cuts = append(slices.DeleteFunc(p.cuts, func(x span) bool { return x.from.Equal(from) }), s)
	}
	set(span{from: from})
	r.cut()
	time.Sleep(d)
	r.back()
	if !g.healthy(30 * time.Second) {
		p.problem("router %s did not come back", r.prefix)
	}
	s := span{from, time.Now()}
	set(s)
	r.mu.Lock()
	r.cuts = append(r.cuts, s)
	r.mu.Unlock()
}

// compareViews: what Sode shows, on each open page and in GET /tally, is what the routers have.
func (g *rig) compareViews(p *tape, l *load, pages []*person, agents []*agent) {
	want := map[string]map[[2]int]int{}
	for _, r := range g.routers {
		d, err := r.dump()
		if err != nil {
			p.problem("router %s: %v", r.prefix, err)
			return
		}
		m := map[[2]int]int{}
		for k, v := range d {
			m[[2]int{k.dst, k.level}] = v
		}
		want[r.uid] = m
	}
	diff := func(who string, uid string, got map[[2]int]int) {
		n, one := 0, ""
		for k, v := range want[uid] {
			if x, ok := got[k]; !ok || x != v {
				n++
				one = fmt.Sprintf("destination %d level %d shows %d (known %t), the router has %d", k[0], k[1], x, ok, v)
			}
		}
		if n > 0 {
			p.problem("VIEW: %s, router %s: %d levels are wrong: %s", who, uid, n, one)
		}
	}
	for _, x := range pages {
		x.p.mu.Lock()
		for uid := range want {
			diff("the page of "+x.a.by, uid, x.p.tally[uid])
		}
		x.p.mu.Unlock()
	}
	for _, x := range agents {
		if x.a.door != "client" || x.a.limited {
			continue
		}
		for uid := range want {
			st, b, err := x.c.do("GET", "/api/v1/tally?router="+uid, nil, "")
			var t struct {
				Routes []struct{ Dst, Level, Src int }
			}
			if err != nil || st != http.StatusOK || json.Unmarshal(b, &t) != nil {
				p.problem("GET /tally: %d %v", st, err)
				continue
			}
			got := map[[2]int]int{}
			for _, r := range t.Routes {
				got[[2]int{r.Dst, r.Level}] = r.Src
			}
			diff("GET /tally", uid, got)
		}
		return
	}
}

// rest waits until the goroutines of Sode are back at want, or the limit is over.
func (g *rig) rest(want int, limit time.Duration) probeOut {
	end := time.Now().Add(limit)
	for {
		m := g.mem()
		if want > 0 && m.Goroutines <= want || time.Now().After(end) {
			return m
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// heapPerRoute is more than two times what the soak measured (about 60 bytes). It is for the offsets of the History
// entry and of the rows of the log. heapSlack is for the rest, such as the answers for Idempotency-Keys (2048 at most).
const (
	heapPerRoute = 160
	heapSlack    = 3 << 20
)

type outcome struct {
	checks []*check
	tape   *tape
	mem    []probeOut // the start level, then after each wave
	takes  []int      // after each wave
	length time.Duration
	load   []string
}

func (o *outcome) failed() bool {
	return slices.ContainsFunc(o.checks, func(c *check) bool { return len(c.bad) > 0 || c.n == 0 })
}

// measure runs the waves on a new rig, stops Sode and does every check.
func measure(t *testing.T, bin string, paced bool, waves int, o waveOpts) *outcome {
	t.Helper()
	g := newRig(t, bin, o.people+o.agents, paced)
	p := newTape()
	// One short wave first: pools, caches and the first use of each door are not leaks.
	warm := o
	warm.stalled, warm.length, warm.cuts = 0, 3*time.Second, false
	crew := g.crew(o.people, o.agents)
	g.wave(p, crew, warm)
	out := &outcome{tape: p}
	time.Sleep(2 * time.Second)
	base := g.mem()
	out.mem, out.takes = append(out.mem, base), append(out.takes, len(p.routes))
	leak := &check{name: "memory and goroutines go back to the start level"}
	for i := range waves {
		start := time.Now()
		g.wave(p, crew, o)
		out.length += time.Since(start)
		m := g.rest(base.Goroutines, 20*time.Second)
		out.mem, out.takes = append(out.mem, m), append(out.takes, len(p.routes))
		out.load = append(out.load, loadAverage())
		leak.n++
		if m.Goroutines > base.Goroutines {
			leak.fail("wave %d: %d goroutines, %d at the start\n%s", i+1, m.Goroutines, base.Goroutines, g.stacks())
		}
		if most := base.Heap + heapSlack + uint64(len(p.routes)*heapPerRoute); m.Heap > most {
			leak.fail("wave %d: the heap is %s, more than %s", i+1, mb(m.Heap), mb(most))
		}
	}
	exit := g.stop()
	ev, err := g.evidence()
	if err != nil {
		t.Fatal(err)
	}
	views := &check{name: "each open page and GET /tally show the routes of the routers", n: len(p.views)}
	p.problems = slices.DeleteFunc(p.problems, func(s string) bool {
		if strings.HasPrefix(s, "VIEW: ") {
			views.fail("%s", s)
			return true
		}
		return false
	})
	out.checks = []*check{g.checkRoutes(p, ev), g.checkHistory(p, ev), g.checkLog(p, ev), g.checkGuards(p, ev), checkDoors(p), g.checkLost(p), checkSaves(p, ev),
		checkPages(p, ev), views, leak, g.checkClean(p, ev, exit)}
	return out
}

func mb(n uint64) string { return fmt.Sprintf("%.1f MB", float64(n)/(1<<20)) }

func loadAverage() string {
	b, _ := os.ReadFile("/proc/loadavg")
	if f := strings.Fields(string(b)); len(f) > 2 {
		return strings.Join(f[:3], " ")
	}
	return "unknown"
}

func quantile(ds []time.Duration, q float64) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	s := slices.Sorted(slices.Values(ds))
	return s[min(len(s)-1, int(q*float64(len(s))))]
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%.1f", float64(d.Microseconds())/1000)
}

func (p *tape) all(whats ...string) []time.Duration {
	var out []time.Duration
	for _, w := range whats {
		out = append(out, p.lat[w]...)
	}
	return out
}

var plainTakes = []string{"browser take", "client take", "panel take", "userKey take", "assistant take"}

// say prints the result, for a person and for the document.
func (o *outcome) say(t *testing.T, title string) {
	var b strings.Builder
	p := o.tape
	took := time.Duration(0)
	took += o.length
	fmt.Fprintf(&b, "\n== %s\n", title)
	fmt.Fprintf(&b, "machine: %d CPUs, %s/%s, race detector %t; load average after each wave: %s\n", runtime.NumCPU(), runtime.GOOS, runtime.GOARCH, raceOn, strings.Join(o.load, " | "))
	ok := 0
	for _, r := range p.routes {
		if r.ok {
			ok++
		}
	}
	fmt.Fprintf(&b, "%d routes in %s, %d accepted; %d Settings saves (%d conflicts); %d requests sent two times; %d stalled browsers ended by Sode, %d left\n",
		len(p.routes), took.Round(time.Second), ok, len(p.saves), p.conflicts, p.replays, p.slowGone, p.slowLeft)
	fmt.Fprintf(&b, "%-46s %7s %9s %9s %9s  (ms)\n", "latency", "n", "median", "p95", "worst")
	for _, k := range sortedKeys(p.lat) {
		ds := p.lat[k]
		fmt.Fprintf(&b, "%-46s %7d %9s %9s %9s\n", k, len(ds), ms(quantile(ds, 0.5)), ms(quantile(ds, 0.95)), ms(slices.Max(ds)))
	}
	for i, m := range o.mem {
		name := "start level"
		if i > 0 {
			name = fmt.Sprintf("after wave %d", i)
		}
		fmt.Fprintf(&b, "%-13s %3d goroutines, heap %s, RSS %s, CPU %s, %d routes\n", name, m.Goroutines, mb(m.Heap), mb(m.RSS), m.CPU.Round(100*time.Millisecond), o.takes[i])
	}
	for _, k := range sortedKeys(p.codes) {
		fmt.Fprintf(&b, "refused, then handled: %-50s %d\n", k, p.codes[k])
	}
	for _, c := range o.checks {
		word := "PASS"
		if len(c.bad) > 0 || c.n == 0 {
			word = "FAIL"
		}
		fmt.Fprintf(&b, "%s  %s (%d compared)\n", word, c.name, c.n)
		for i, s := range c.bad {
			if i == 12 {
				fmt.Fprintf(&b, "      ... and %d more\n", len(c.bad)-i)
				break
			}
			fmt.Fprintf(&b, "      %s\n", s)
		}
	}
	verdict := "STRESS PASS"
	if o.failed() {
		verdict = "STRESS FAIL"
	}
	fmt.Fprintf(&b, "%s: %s\n", verdict, title)
	t.Log(b.String())
}

func sortedKeys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func envDuration(name string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(name)); err == nil {
		return d
	}
	return def
}

// TestStress is off without SODE_STRESS. It loads the machine for a minute or more, and that would disturb the timing
// of the checks that run beside it. See docs/research/stress-2026-12-24.md.
//
//	quick: 30 people and 20 agents for about a minute. CI runs it in a job of its own, with the race detector.
//	soak:  the same crew for SODE_STRESS_TIME (default 30m), in waves of 2 minutes.
//	limit: more callers at each step until a check fails or a take is slow.
func TestStress(t *testing.T) {
	mode := os.Getenv("SODE_STRESS")
	if mode == "" || testing.Short() {
		t.Skip("set SODE_STRESS to quick, soak or limit")
	}
	bin := buildSim(t)
	busy := waveOpts{people: 30, agents: 20, stalled: 3, think: 2 * time.Second, cuts: true}
	switch mode {
	case "quick":
		busy.length = 18 * time.Second
		o := measure(t, bin, true, 2, busy)
		o.say(t, "quick: 30 people and 20 agents")
		if o.failed() {
			t.Fail()
		}
	case "soak":
		busy.length = 2 * time.Minute
		waves := max(1, int(envDuration("SODE_STRESS_TIME", 30*time.Minute)/busy.length))
		o := measure(t, bin, true, waves, busy)
		o.say(t, fmt.Sprintf("soak: 30 people and 20 agents, %d waves of %s", waves, busy.length))
		if o.failed() {
			t.Fail()
		}
	case "limit":
		limit(t, bin, busy)
	default:
		t.Fatalf("SODE_STRESS=%s: want quick, soak or limit", mode)
	}
}

// slowTake is where a take is too slow for a person at a live show.
const slowTake = time.Second

// limit adds callers until something gives: a check fails or a take is slow. A failed check fails the test. Read it,
// as it can be a bug or the limit. SODE_STRESS_FROM=4 starts at four times the busy crew. SODE_STRESS_PACE=0 takes the
// pace of the router away, so the limit is that of Sode and the machine.
func limit(t *testing.T, bin string, o waveOpts) {
	o.cuts, o.length = false, envDuration("SODE_STRESS_TIME", 40*time.Second)
	// Else a step finds the cost of many PIN checks at once and not the cost of the takes. SODE_STRESS_ARRIVE=0 is that.
	if o.arrive = 8; os.Getenv("SODE_STRESS_ARRIVE") == "0" {
		o.arrive = 0
	}
	paced := os.Getenv("SODE_STRESS_PACE") != "0"
	var rows []string
	from, _ := strconv.ParseFloat(os.Getenv("SODE_STRESS_FROM"), 64)
	for _, x := range []float64{1, 1.5, 2, 3, 4, 6, 8, 12} {
		if x < from {
			continue
		}
		s := o
		s.people, s.agents = int(float64(o.people)*x), int(float64(o.agents)*x)
		r := measure(t, bin, paced, 1, s)
		r.say(t, fmt.Sprintf("limit: %d people and %d agents, router pace %t", s.people, s.agents, paced))
		browser, all := r.tape.all("browser take"), r.tape.all(plainTakes...)
		p95 := quantile(browser, 0.95)
		cap := 0
		for k, n := range r.tape.codes {
			if strings.HasSuffix(k, "take_cap") {
				cap += n
			}
		}
		rows = append(rows, fmt.Sprintf("%3d people %3d agents: %.1f routes/s, browser take median %s p95 %s worst %s ms; all takes p95 %s ms; take_cap %d; Sode CPU %.0f%%",
			s.people, s.agents, float64(r.takes[1]-r.takes[0])/o.length.Seconds(), ms(quantile(browser, 0.5)), ms(p95), ms(slices.Max(browser)),
			ms(quantile(all, 0.95)), cap, 100*(r.mem[1].CPU-r.mem[0].CPU).Seconds()/r.length.Seconds()))
		if r.failed() {
			t.Fail()
			rows = append(rows, "a check failed: stop")
			break
		}
		if p95 > slowTake {
			rows = append(rows, fmt.Sprintf("the p95 of a browser take is over %s: stop", slowTake))
			break
		}
	}
	t.Log("\n" + strings.Join(rows, "\n"))
}
