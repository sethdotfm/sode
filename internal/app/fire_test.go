package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// fakeSalvo: group salvo memory like the Ultrix: staged list per group shared by clients,
// 122 per 120, 123 per 121, no Connected after a Go. Guarded by fakeRouter.mu.
type fakeSalvo struct {
	off           bool // no group salvos: 120 and 121 are ignored
	loseStage     bool // stages, but never answers with 122
	loseExt       bool // stages with 248, but never answers with 250
	noGoAck       bool // carries out a Go set, but never answers it
	wipe          bool // the group is emptied (someone else's clear) immediately before each Go set
	announce      int
	announceAfter time.Duration
	pending       sync.WaitGroup
	staged        map[int][]swp08.Staged
	goes          int    // Go sets carried out
	mixed         bool   // a Go set crosspoints of more than one source
	seq           []byte // c clear, s stage, g go, in order
}

func (f *fakeRouter) salvoMsg(m []byte) {
	s := &f.salvo
	if s.off {
		return
	}
	if s.staged == nil {
		s.staged = map[int][]swp08.Staged{}
	}
	if x, ok := swp08.StagedOf(m); ok {
		s.seq = append(s.seq, 's')
		s.staged[x.Group] = append(s.staged[x.Group], x)
		if !(s.loseStage || (s.loseExt && x.Ext)) {
			f.out <- swp08.StageAck(x)
		}
		return
	}
	g := int(m[2])
	if m[1] == 1 {
		s.seq = append(s.seq, 'c')
		st := swp08.GoNothing
		if len(s.staged[g]) > 0 {
			st = swp08.GoCleared
		}
		delete(s.staged, g)
		f.out <- swp08.GoDoneAck(st, g)
		return
	}
	s.seq = append(s.seq, 'g')
	if s.wipe {
		delete(s.staged, g)
	}
	st := swp08.GoNothing
	var tell []swp08.Staged
	if xs := s.staged[g]; len(xs) > 0 {
		st = swp08.GoSet
		s.goes++
		for _, x := range xs {
			k := [2]int{x.Dst, x.Level}
			if old, ok := f.tally[k]; !ok || old != x.Src {
				tell = append(tell, x)
			}
			f.tally[k] = x.Src // all at once
			if x.Src != xs[0].Src {
				s.mixed = true
			}
		}
	}
	f.announceGo(tell)
	delete(s.staged, g)
	if !s.noGoAck {
		f.out <- swp08.GoDoneAck(st, g)
	}
}

func (f *fakeRouter) announceGo(xs []swp08.Staged) {
	s := &f.salvo
	if s.announce == 0 || len(xs) == 0 {
		return
	}
	slices.SortFunc(xs, func(a, b swp08.Staged) int { return cmp.Or(a.Dst-b.Dst, a.Level-b.Level) })
	var tell []swp08.Staged
	for i, x := range xs {
		if s.announce == 1 || i%2 == 0 {
			tell = append(tell, x)
		}
	}
	after := s.announceAfter
	s.pending.Add(1)
	go func() {
		defer s.pending.Done()
		time.Sleep(after)
		for _, x := range tell {
			f.out <- swp08.ExtConnected(x.Matrix, x.Level, x.Dst, x.Src)
			time.Sleep(4 * time.Millisecond)
		}
	}()
}

func (f *fakeRouter) settle() {
	f.salvo.pending.Wait()
	for len(f.out) > 0 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond) // the last one handled
}

func fireLeftovers(t *testing.T, a *App) {
	t.Helper()
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.firstUnit().waiters) != 0 {
		t.Fatalf("left behind: %d waiters", len(a.firstUnit().waiters))
	}
	later := time.Now().Add(salvoAnnounceFor + 50*time.Millisecond)
	for k, until := range a.firstUnit().ext.own {
		if until.After(later) {
			t.Fatalf("own key %v lasts until %v, past the Go's Connecteds", k, until)
		}
	}
	a.firstUnit().ext.ownership.expire(later)
	if len(a.firstUnit().ext.own) != 0 {
		t.Fatalf("own keys left after expiry: %v", a.firstUnit().ext.own)
	}
}

func nativeApp(t *testing.T, n int) (*App, *fakeRouter) {
	t.Helper()
	h, _ := logstore.OpenHistory("")
	cfg := config.Defaults()
	cfg.Routers[0].Levels = n
	cfg.Routers[0].FireMode = "native"
	cfg.Normalize()
	a, err := New(cfg, "", h, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	shortTimers(a)
	return a, newFakeRouter(t, a)
}

func takeOf(t *testing.T, a *App, src int, dsts []int, levels ...int) []logstore.Entry {
	t.Helper()
	var items []routeReq
	for i, d := range dsts {
		items = append(items, routeReq{ID: i + 1, Src: src, Dst: d, Levels: levels})
	}
	a.take(&client{ip: "10.0.0.1"}, items)
	es, _ := a.hist.Page(-1, len(dsts))
	if len(es) != len(dsts) {
		t.Fatalf("entries %+v", es)
	}
	return es
}

func (f *fakeRouter) cmds(cmd byte) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, w := range f.whys {
		if w.cmd == cmd {
			n++
		}
	}
	return n
}

func (f *fakeRouter) salvoSeq() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return string(f.salvo.seq)
}

func TestNativeFire(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name     string
		announce int
		after    time.Duration
	}{
		{"no Connected", 0, 0},
		{"all late", 1, 100 * time.Millisecond},
		{"some late", 2, 100 * time.Millisecond},
		{"all at once", 1, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			testNativeFire(t, c.announce, c.after)
		})
	}
}

func testNativeFire(t *testing.T, announce int, after time.Duration) {
	a, f := nativeApp(t, 3)
	f.salvo.announce, f.salvo.announceAfter = announce, after
	f.seed(5, 1, 0, 1, 2)
	f.seed(6, 1, 0, 1, 2)
	f.seed(7, 1, 0, 1)
	f.seed(7, 9, 2) // dst 7 level 3 is on src 9 already
	es := takeOf(t, a, 9, []int{5, 6, 7}, 1, 2, 3)
	if got := f.salvoSeq(); got != "csssssssssgc" {
		t.Fatalf("salvo messages %q, want clear, 9 stages, go, clear", got)
	}
	if n := f.cmds(swp08.CmdExtConnect); n != 0 {
		t.Fatalf("%d ordinary connects sent", n)
	}
	group := es[0].Group
	for _, e := range es {
		if !e.OK || e.Err != "" || group == "" || e.Group != group || e.GroupN != 3 {
			t.Fatalf("take %+v", e)
		}
		want := [][2]int{{1, 1}, {2, 1}, {3, 1}}
		if e.Dst == 7 {
			want[2][1] = 9
			if !equalInts(e.Already, []int{3}) {
				t.Fatalf("already %v", e.Already)
			}
		} else if len(e.Already) != 0 {
			t.Fatalf("a salvo's tally confirm counted as already: %+v", e)
		}
		if !equalPrev(e.Prev, want) {
			t.Fatalf("dst %d prev %v, want %v", e.Dst, e.Prev, want)
		}
	}
	f.settle()
	if announce == 1 {
		leftovers(t, a)
	}
	fireLeftovers(t, a)
	a.mu.Lock()
	for _, c := range a.firstUnit().ext.causes {
		if c.first.IsZero() || c.sent.IsZero() {
			t.Errorf("cause not marked at the Go: %+v", c)
		}
		if announce != 0 && after > 0 && c.last.Sub(c.first) < after/2 {
			t.Errorf("late Connected not seen as the take's change: %+v", c)
		}
	}
	a.mu.Unlock()
	timed := false
	for len(a.evq) > 0 {
		if e := <-a.evq; e.Why == "salvo" && strings.Contains(e.Note, "9 of 9 crosspoints confirmed, the last") {
			timed = true
		}
	}
	if !timed {
		t.Error("no salvo timing event")
	}
	endBurst(a)
	if n := a.hist.Len(); n != 3 {
		t.Fatalf("%d entries, want the 3 takes", n)
	}
	for _, e := range es {
		f.mu.Lock()
		if f.tally[[2]int{e.Dst, 0}] != 9 {
			t.Fatalf("router dst %d on %d", e.Dst, f.tally[[2]int{e.Dst, 0}])
		}
		f.mu.Unlock()
	}
}

func TestNativeFits(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name     string
		announce int
		after    time.Duration
	}{
		{"no Connected", 0, 0},
		{"all late", 1, 100 * time.Millisecond},
		{"some late", 2, 100 * time.Millisecond},
		{"all at once", 1, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			testNativeExt(t, c.announce, c.after)
		})
	}
}

func testNativeExt(t *testing.T, announce int, after time.Duration) {
	a, f := nativeApp(t, 17)
	f.salvo.announce, f.salvo.announceAfter = announce, after
	for _, d := range []int{5, 1100, 7} {
		f.seed(d, 1, 0, 15, 16)
	}
	items := []routeReq{
		{ID: 1, Src: 9, Dst: 5, Levels: []int{1, 17}},
		{ID: 2, Src: 1500, Dst: 1100, Levels: []int{1, 17}}, // all past 1023: 248
		{ID: 3, Src: 9, Dst: 7, Levels: []int{16, 17}},
	}
	a.take(&client{ip: "10.0.0.1"}, items)
	es, _ := a.hist.Page(-1, 3)
	if len(es) != 3 {
		t.Fatalf("entries %+v", es)
	}
	for _, e := range es {
		if !e.OK || len(e.Already) != 0 || e.Err != "" {
			t.Fatalf("take %+v", e)
		}
	}
	if got := f.salvoSeq(); got != "csssssssgc"[:1]+"ssssss"+"gc" {
		t.Fatalf("salvo messages %q, want clear, 6 stages, go, clear", got)
	}
	if n := f.cmds(swp08.CmdConnectOnGo); n != 2 {
		t.Fatalf("%d standard stages, want 2", n)
	}
	if n := f.cmds(swp08.CmdExtConnectOnGo); n != 4 {
		t.Fatalf("%d extended stages, want 4", n)
	}
	if n := f.cmds(swp08.CmdExtConnect); n != 0 {
		t.Fatalf("%d ordinary connects", n)
	}
	f.mu.Lock()
	goes := f.salvo.goes
	f.mu.Unlock()
	if goes != 1 || f.cmds(swp08.CmdGoSalvo) != 3 {
		t.Fatalf("%d Go sets, %d Go commands (want 1 set and 2 clears)", goes, f.cmds(swp08.CmdGoSalvo))
	}
	f.settle()
	fireLeftovers(t, a)
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, w := range []struct{ dst, level, src int }{{5, 0, 9}, {5, 16, 9}, {1100, 0, 1500}, {1100, 16, 1500}, {7, 15, 9}, {7, 16, 9}} {
		if got := f.tally[[2]int{w.dst, w.level}]; got != w.src {
			t.Errorf("router dst %d wire %d on %d, want %d", w.dst, w.level, got, w.src)
		}
	}
}

func TestNativeNoExtStageAck(t *testing.T) {
	slowTest(t)
	t.Parallel()
	a, f := nativeApp(t, 17)
	f.salvo.loseExt = true
	f.seed(5, 1, 16)
	f.seed(6, 1, 16)
	es := takeOf(t, a, 9, []int{5, 6}, 17)
	for _, e := range es {
		if !e.OK || len(e.Already) != 0 {
			t.Fatalf("take %+v", e)
		}
	}
	if got := f.salvoSeq(); got != "cssc" {
		t.Fatalf("salvo messages %q: want clear, 2 stages, no go, clear", got)
	}
	f.mu.Lock()
	left := len(f.salvo.staged[127])
	f.mu.Unlock()
	if left != 0 {
		t.Fatalf("%d crosspoints left staged", left)
	}
	if n := f.cmds(swp08.CmdExtConnect); n != 2 {
		t.Fatalf("%d connects, want 2", n)
	}
	fireLeftovers(t, a)
}

func TestMarkStages(t *testing.T) {
	cfg := config.Defaults()
	cfg.Normalize()
	r, _ := newRuntime(cfg)
	uid := cfg.Routers[0].UID
	items := []routeReq{
		{Src: 1, Dst: 5, Levels: []int{1, 17}, Router: uid},
		{Src: 1, Dst: 6, Levels: []int{1}, Router: uid},
		{Src: 2, Dst: 6, Levels: []int{1, 2}, Router: uid}, // dst 6 level 1 twice: neither staged
		{Src: 1024, Dst: 7, Levels: []int{1}, Router: uid},
		{Src: 1, Dst: 1023, Levels: []int{16}, Router: uid},
	}
	if n := markStages(r, items); n != 4 {
		t.Fatalf("%d items staged", n)
	}
	want := []map[int]bool{{0: true, 16: true}, nil, {1: true}, {0: true}, {15: true}}
	for i, it := range items {
		if len(it.Stage) != len(want[i]) {
			t.Fatalf("item %d stage %v, want %v", i, it.Stage, want[i])
		}
		for k := range want[i] {
			if !it.Stage[k] {
				t.Fatalf("item %d stage %v, want %v", i, it.Stage, want[i])
			}
		}
	}
}

func TestNativeNoStageAck(t *testing.T) {
	slowTest(t)
	t.Parallel()
	a, f := nativeApp(t, 3)
	f.salvo.loseStage = true
	f.seed(5, 1, 0, 1, 2)
	f.seed(6, 1, 0, 1, 2)
	es := takeOf(t, a, 9, []int{5, 6}, 1, 2, 3)
	for _, e := range es {
		if !e.OK || len(e.Already) != 0 {
			t.Fatalf("take %+v", e)
		}
	}
	if got := f.salvoSeq(); got != "cssssssc" {
		t.Fatalf("salvo messages %q: want clear, 6 stages, no go, clear", got)
	}
	f.mu.Lock()
	left := len(f.salvo.staged[127])
	f.mu.Unlock()
	if left != 0 {
		t.Fatalf("%d crosspoints left staged", left)
	}
	if n := f.cmds(swp08.CmdExtConnect); n != 6 {
		t.Fatalf("%d connects, want 6", n)
	}
	fireLeftovers(t, a)
	endBurst(a)
	if n := a.hist.Len(); n != 2 {
		t.Fatalf("entries %d", n)
	}
}

func TestNativeUnsupported(t *testing.T) {
	slowTest(t)
	t.Parallel()
	a, f := nativeApp(t, 3)
	f.salvo.off = true
	f.seed(5, 1, 0)
	f.seed(6, 1, 0)
	es := takeOf(t, a, 9, []int{5, 6}, 1)
	for _, e := range es {
		if !e.OK {
			t.Fatalf("take %+v", e)
		}
	}
	if n := f.cmds(swp08.CmdConnectOnGo); n != 0 {
		t.Fatalf("%d staged after an unanswered clear", n)
	}
	if n := f.cmds(swp08.CmdExtConnect); n != 2 {
		t.Fatalf("%d connects", n)
	}
	fireLeftovers(t, a)
}

func TestNativeProtected(t *testing.T) {
	t.Parallel()
	a, f := nativeApp(t, 3)
	for _, d := range []int{5, 6, 7} {
		f.seed(d, 1, 0, 1)
	}
	a.mu.Lock()
	a.firstUnit().router.protect[6] = map[int]protHold{2: {9, 1}}
	a.mu.Unlock()
	es := takeOf(t, a, 9, []int{5, 6, 7}, 1, 2)
	for _, e := range es {
		switch {
		case e.Dst == 6 && (e.OK || !strings.Contains(e.Err, "protected on level 2")):
			t.Fatalf("protected take %+v", e)
		case e.Dst != 6 && !e.OK:
			t.Fatalf("take %+v", e)
		}
	}
	if got := f.salvoSeq(); got != "cssssgc" {
		t.Fatalf("salvo messages %q", got)
	}
	if n := f.cmds(swp08.CmdConnectOnGo); n != 4 {
		t.Fatalf("%d staged, want 4 (dst 6 left out)", n)
	}
	f.mu.Lock()
	on := f.tally[[2]int{6, 0}]
	f.mu.Unlock()
	if on != 1 {
		t.Fatalf("protected dst 6 switched to %d", on)
	}
	fireLeftovers(t, a)
}

// A take can wait for the fire lock for seconds. A Protect that comes in that time refuses its route, and the other
// routes go in the salvo.
func TestNativeProtectedWhileItWaits(t *testing.T) {
	t.Parallel()
	for _, held := range [][]int{{6}, {5, 6}, {5, 6, 7}} {
		a, f := nativeApp(t, 3)
		for _, d := range []int{5, 6, 7} {
			f.seed(d, 1, 0, 1)
		}
		u := a.firstUnit()
		a.lockFire(u, "another fire")
		got := make(chan []logstore.Entry, 1)
		go func() {
			a.take(&client{ip: "10.0.0.1"}, []routeReq{{ID: 1, Src: 9, Dst: 5, Levels: []int{1, 2}}, {ID: 2, Src: 9, Dst: 6, Levels: []int{1, 2}}, {ID: 3, Src: 9, Dst: 7, Levels: []int{1, 2}}})
			es, _ := a.hist.Page(-1, 3)
			got <- es
		}()
		waitFor(t, "the three routes", func() bool { a.mu.Lock(); defer a.mu.Unlock(); return len(u.waiters) == 3 })
		for _, d := range held {
			holdLevel(a, u.uid(), d, 2, true)
		}
		a.unlockFire(u)
		for _, e := range <-got {
			if slices.Contains(held, e.Dst) {
				if e.OK || e.Err != "destination is protected on level 2" || fakeTally(f, e.Dst) != 1 {
					t.Errorf("held %v: entry %+v, source %d", held, e, fakeTally(f, e.Dst))
				}
			} else if !e.OK || fakeTally(f, e.Dst) != 9 {
				t.Errorf("held %v: entry %+v", held, e)
			}
		}
		want := "c" + strings.Repeat("s", 2*(3-len(held))) + "gc"
		if len(held) == 3 {
			want = "cc"
		}
		if seq := f.salvoSeq(); seq != want || f.cmds(swp08.CmdExtConnect) != 0 {
			t.Errorf("held %v: salvo messages %q, want %q, and %d connects", held, seq, want, f.cmds(swp08.CmdExtConnect))
		}
		f.mu.Lock()
		if n := len(f.salvo.staged[a.r().cfg.Routers[0].SalvoGroup]); n != 0 {
			t.Errorf("held %v: %d crosspoints still staged", held, n)
		}
		f.mu.Unlock()
		if !u.fireMu.TryLock() {
			t.Errorf("held %v: the fire lock is still held", held)
		}
		fireLeftovers(t, a)
	}
}

// The link refuses a stage, so no Go goes out and the routes go as connects. A Protect that came after the stages still
// refuses its route, since a stage with no Go changed nothing.
func TestNativeProtectedBeforeTheFallback(t *testing.T) {
	t.Parallel()
	a, f := nativeApp(t, 3)
	f.seed(5, 1, 0)
	f.seed(6, 1, 0)
	u := a.firstUnit()
	stages := 0
	protectOn(a, u, u, 5, 1, func(m []byte) bool {
		if m[0] == swp08.CmdConnectOnGo {
			stages++
		}
		return stages == 2
	})
	send := u.sendMsg
	u.sendMsg = func(m []byte, why swp08.Why) error {
		err := send(m, why)
		if stages == 2 && m[0] == swp08.CmdConnectOnGo {
			return swp08.ErrDown
		}
		return err
	}
	for _, e := range takeOf(t, a, 9, []int{5, 6}, 1) {
		if want := e.Dst == 6; e.OK != want || (fakeTally(f, e.Dst) == 9) != want {
			t.Errorf("entry %+v, source %d", e, fakeTally(f, e.Dst))
		}
	}
	if n := f.cmds(swp08.CmdExtConnect); n != 1 {
		t.Errorf("%d connects, want 1 (destination 6)", n)
	}
	fireLeftovers(t, a)
}

func TestNativeSingleTake(t *testing.T) {
	t.Parallel()
	a, f := nativeApp(t, 3)
	f.seed(5, 1, 0)
	takeOf(t, a, 9, []int{5}, 1)
	if n := f.cmds(swp08.CmdGoSalvo) + f.cmds(swp08.CmdConnectOnGo); n != 0 {
		t.Fatalf("%d salvo messages for one take", n)
	}
	f.seed(6, 1, 0)
	a.mu.Lock()
	a.firstUnit().router.protect[6] = map[int]protHold{1: {9, 1}}
	a.mu.Unlock()
	es := takeOf(t, a, 9, []int{5, 6}, 1)
	if n := f.cmds(swp08.CmdGoSalvo) + f.cmds(swp08.CmdConnectOnGo); n != 0 {
		t.Fatalf("%d salvo messages when one take is left", n)
	}
	for _, e := range es {
		if e.Dst == 5 && !e.OK {
			t.Fatalf("take %+v", e)
		}
	}
	fireLeftovers(t, a)
}

func TestNativeFireLock(t *testing.T) {
	t.Parallel()
	a, f := nativeApp(t, 3)
	for d := 5; d < 11; d++ {
		f.seed(d, 1, 0, 1, 2)
	}
	var wg sync.WaitGroup
	for i, src := range []int{20, 30} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d := 5 + i*3
			a.take(&client{ip: "10.0.0.1"}, []routeReq{
				{ID: 1, Src: src, Dst: d, Levels: []int{1, 2, 3}},
				{ID: 2, Src: src, Dst: d + 1, Levels: []int{1, 2, 3}},
				{ID: 3, Src: src, Dst: d + 2, Levels: []int{1, 2, 3}},
			})
		}()
	}
	wg.Wait()
	f.mu.Lock()
	mixed, goes, seq := f.salvo.mixed, f.salvo.goes, string(f.salvo.seq)
	f.mu.Unlock()
	if mixed || goes != 2 {
		t.Fatalf("mixed %v, %d goes", mixed, goes)
	}
	if want := "csssssssssgc"; seq != want+want {
		t.Fatalf("salvo messages %q interleaved", seq)
	}
	es, _ := a.hist.Page(-1, 6)
	for _, e := range es {
		if !e.OK {
			t.Fatalf("take %+v", e)
		}
	}
	fireLeftovers(t, a)
}

// salvoRows drains a.evq and returns the salvo command rows as "result: note".
func salvoRows(a *App) []string {
	var out []string
	for len(a.evq) > 0 {
		if e := <-a.evq; e.Kind == kindCommand && e.Why == "salvo" {
			out = append(out, e.Result+": "+e.Note)
		}
	}
	return out
}

// A fire that waits for fireMu says so in its lock row. The set time leaves the wait out.
func TestNativeFireLockRows(t *testing.T) {
	t.Parallel()
	a, f := nativeApp(t, 3)
	for d := 5; d < 8; d++ {
		f.seed(d, 1, 0, 1, 2)
	}
	a.lockFire(a.firstUnit(), "a fire by Test")
	done := make(chan struct{})
	go func() {
		defer close(done)
		takeOf(t, a, 20, []int{5, 6, 7}, 1, 2, 3)
	}()
	const hold = 150 * time.Millisecond
	time.Sleep(hold)
	a.unlockFire(a.firstUnit())
	<-done
	rows := salvoRows(a)
	if len(rows) < 4 || !strings.HasPrefix(rows[0], "lock: fire lock: waited ") || !strings.HasSuffix(rows[0], " ms for a fire by Test") ||
		!strings.HasPrefix(rows[1], "release: fire lock: held ") || !strings.HasPrefix(rows[2], "ok: 9 crosspoints set in ") {
		t.Fatalf("rows %q", rows)
	}
	var waited, set int
	if _, err := fmt.Sscanf(rows[0], "lock: fire lock: waited %d ms", &waited); err != nil || waited < int((hold/2).Milliseconds()) {
		t.Fatalf("lock row %q", rows[0])
	}
	if _, err := fmt.Sscanf(rows[2], "ok: 9 crosspoints set in %d ms", &set); err != nil || set >= waited {
		t.Fatalf("set row %q counts the wait of %d ms", rows[2], waited)
	}

	// With no other fire, the lock row says there was no wait.
	takeOf(t, a, 30, []int{5, 6, 7}, 1, 2, 3)
	if rows := salvoRows(a); len(rows) < 2 || rows[0] != "lock: fire lock: no wait" {
		t.Fatalf("rows %q", rows)
	}
	f.settle()
}

// Against swp08sim, the Communication Log shows a fire's rows in this order: lock, Go-clear, stages, Go-set,
// Go-clear, release.
func TestNativeFireRowsWithSimulator(t *testing.T) {
	slowTest(t)
	sim, _ := simServer(t)
	a := simApp(t, sim, func(c *config.Config) { c.Routers[0].FireMode = "native" })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		a.mu.Lock()
		n := len(a.firstUnit().router.tally)
		a.mu.Unlock()
		if n >= 120 {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the app never read the tally from swp08sim")
		}
	}
	time.Sleep(200 * time.Millisecond) // the salvo clear after the connect
	from := a.sent.Next()
	a.take(&client{ip: "10.0.0.1"}, []routeReq{{ID: 1, Src: 30, Dst: 40, Levels: []int{1, 2}}, {ID: 2, Src: 30, Dst: 41, Levels: []int{1, 2}}})
	var seq []string
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		rows, _, _ := a.sent.Page(-1, 500)
		slices.SortFunc(rows, func(x, y logstore.Sent) int { return cmp.Compare(x.Seq, y.Seq) })
		seq = seq[:0]
		for _, s := range rows {
			switch {
			case s.Seq < from:
			case s.Kind == kindCommand && s.Why == "salvo":
				seq = append(seq, s.Result)
			case strings.HasPrefix(s.Kind, "salvo"):
				seq = append(seq, kindWords(s))
			}
		}
		if slices.Contains(seq, "release") {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("no release row: %q", seq)
		}
	}
	want := []string{"lock", "clear", "stage", "stage", "stage", "stage", "go", "clear", "release"}
	if len(seq) < len(want) || !slices.Equal(seq[:len(want)], want) {
		t.Fatalf("rows %q, want %q first", seq, want)
	}
}

// kindWords: what the page's kindLabel tells apart for a router salvo row.
func kindWords(s logstore.Sent) string {
	switch {
	case s.Kind == "salvoGo" && strings.Contains(s.Note, ": clear"):
		return "clear"
	case s.Kind == "salvoGo":
		return "go"
	}
	return "stage"
}

// A big native take reads every route before its first Go-clear, and Prev comes from the router.
func TestNativeBigReadsFirst(t *testing.T) {
	t.Parallel()
	a, f := nativeApp(t, 3)
	dsts := []int{5, 6, 7, 8, 9, 10}
	for _, d := range dsts {
		f.seed(d, 1, 0, 1, 2)
	}
	f.mu.Lock()
	f.tally[[2]int{8, 1}] = 3 // not announced
	f.mu.Unlock()
	takeOf(t, a, 20, dsts, 1, 2, 3)
	if c, last := f.at(swp08.CmdGoSalvo, "", false), f.at(0, swp08.ReasonCheck, true); last < 0 || c < 0 || last > c {
		t.Fatalf("last check %d, first salvo message %d", last, c)
	}
	if e := takeEntry(t, a, 8); !e.OK || !equalPrev(e.Prev, [][2]int{{1, 1}, {2, 3}, {3, 1}}) {
		t.Fatalf("entry %+v", e)
	}
	f.settle()
	fireLeftovers(t, a)
}

func TestNativeNoGoAck(t *testing.T) {
	slowTest(t)
	t.Parallel()
	a, f := nativeApp(t, 3)
	f.salvo.noGoAck = true
	f.seed(5, 1, 0)
	f.seed(6, 1, 0)
	es := takeOf(t, a, 9, []int{5, 6}, 1)
	for _, e := range es {
		if !e.OK {
			t.Fatalf("take %+v", e)
		}
	}
	if got := f.salvoSeq(); got != "cssgc" {
		t.Fatalf("salvo messages %q", got)
	}
	if n := f.cmds(swp08.CmdExtConnect); n != 0 {
		t.Fatalf("%d connects after a Go", n)
	}
	fireLeftovers(t, a)
}

func TestNativeGoNothing(t *testing.T) {
	t.Parallel()
	a, f := nativeApp(t, 3)
	f.salvo.wipe = true
	f.seed(5, 1, 0)
	f.seed(6, 1, 0)
	es := takeOf(t, a, 9, []int{5, 6}, 1)
	for _, e := range es {
		if e.OK || !equalInts(e.Failed, []int{1}) || !strings.Contains(e.Err, "level 1 still on source 2") {
			t.Fatalf("take %+v", e)
		}
	}
	if n := f.cmds(swp08.CmdExtConnect); n != 0 || f.salvoSeq() != "cssgc" {
		t.Fatalf("%d connects, salvo %q", n, f.salvoSeq())
	}
	fireLeftovers(t, a)
}

func TestNativeOneStageable(t *testing.T) {
	t.Parallel()
	a, f := nativeApp(t, 3)
	f.seed(8, 1, 0)
	f.seed(9, 1, 0)
	items := []routeReq{{ID: 1, Src: 3, Dst: 8, Levels: []int{1}}, {ID: 2, Src: 4, Dst: 9, Levels: []int{1}}, {ID: 3, Src: 4, Dst: 9, Levels: []int{1}}}
	stages, conns := f.cmds(swp08.CmdConnectOnGo), f.cmds(swp08.CmdExtConnect)
	a.take(&client{ip: "10.0.0.1"}, items)
	if n := f.cmds(swp08.CmdConnectOnGo) - stages; n != 0 {
		t.Fatalf("%d staged, want 0", n)
	}
	if n := f.cmds(swp08.CmdExtConnect) - conns; n != 3 {
		t.Fatalf("%d connects, want 3", n)
	}
	fireLeftovers(t, a)
}
