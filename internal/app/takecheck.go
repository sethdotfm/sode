package app

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

// The check before take: every take reads its routes from the router before its first connect. Then Prev (what
// undo restores) comes from the router, not from a cache that misses changes the router did not announce. A level
// that the router reported within checkFresh is not read again, since that report is as good as a read.
//
// takeAllowed reads the whole take before any route is prepared, one level at a time (checkRoutes). From bigTake
// routes, each level gets the cheaper of one interrogate per destination or one extended tally dump request. A
// smaller take interrogates each destination level.

// dumpPerAnswer: destinations in one extended tally dump answer (0x97), on the Ultrix and in swp08sim.
const dumpPerAnswer = 64

type dstLevel struct{ dst, wire int }

// tallyCheck waits for the answers to a check's reads. applyTally feeds it every crosspoint, so interrogate answers
// and dump answers both count.
type tallyCheck struct {
	want map[dstLevel]bool // still unanswered
	done chan struct{}
	shut bool // done is closed
}

func (c *tallyCheck) finish() {
	if !c.shut {
		c.shut = true
		close(c.done)
	}
}

// Caller holds mu.
func (c *tallyCheck) see(xp swp08.Crosspoint) {
	k := dstLevel{xp.Dst, xp.Level}
	if !c.want[k] {
		return
	}
	delete(c.want, k)
	if len(c.want) == 0 {
		c.finish()
	}
}

// levelRead is one level's part of a check: the destinations to read. When dumpAnswers is above 0, one tally dump
// request reads them all, and the router sends that many answers.
type levelRead struct {
	wire, ui    int
	dsts        []int
	dumpAnswers int
}

// checkRoutes reads every route of a take on router u before the first route is prepared. read is false when some
// level got no answer, so Prev comes from the cache for it. The take's routes use ext, the tracker that the check
// started on. Then a router change during the check refuses the routes too.
func (a *App) checkRoutes(r *runtime, u *routerUnit, c *caller, items []routeReq) (ext *extTracker, read bool) {
	why := a.whyOf(c, swp08.ReasonCheck)
	a.mu.Lock()
	ext = u.ext
	reads := u.planReadsMu(r, items)
	a.mu.Unlock()
	unread := a.runCheck(r, u, ext, why, reads)
	if len(unread) > 0 {
		markUnread(items, unread)
		parts := make([]string, len(unread))
		for i, lr := range unread {
			parts[i] = fmt.Sprintf("level %s (%d %s)", r.levelsOf(u.uid()).label(lr.ui), len(lr.dsts), plural(len(lr.dsts), "destination", "destinations"))
		}
		log.Printf("take: %s: %d %s not read from the router: %s; using cached routes", a.routerName(u), len(items), plural(len(items), "route", "routes"), strings.Join(parts, ", "))
	}
	return ext, len(unread) == 0
}

// markUnread notes on each route the levels that got no answer, so its entry can say that Before was not read.
func markUnread(items []routeReq, unread []levelRead) {
	for i := range items {
		it := &items[i]
		it.Unread = nil
		for _, lr := range unread {
			if _, ok := slices.BinarySearch(lr.dsts, it.Dst); ok {
				if it.Unread == nil {
					it.Unread = map[int]bool{}
				}
				it.Unread[lr.wire] = true
			}
		}
	}
}

// freshMu: router u reported this destination level within checkFresh. Caller holds mu.
func (u *routerUnit) freshMu(dst, ui int) bool {
	at, ok := u.router.seenAt[[2]int{dst, ui}]
	return ok && time.Since(at) <= checkFresh
}

// planReadsMu groups the take's stale destination levels by level. It leaves out what prepare refuses anyway: a bad
// route (planRoute) and a route with a protected level (guardPhase). So no read goes to a protected destination.
// Only a take of bigTake routes or more can use a dump. Caller holds mu.
func (u *routerUnit) planReadsMu(r *runtime, items []routeReq) []levelRead {
	by := map[int]*levelRead{}
	seen := map[dstLevel]bool{}
	top := 0
	for _, it := range items {
		w, err := planRoute(r, u, it)
		if err != nil || len(u.heldMu(w.dst, uis(w.levels))) > 0 {
			continue
		}
		for _, l := range w.levels {
			k := dstLevel{w.dst, l.wire}
			if seen[k] || u.freshMu(w.dst, l.ui) {
				continue
			}
			seen[k] = true
			lr := by[l.wire]
			if lr == nil {
				lr = &levelRead{wire: l.wire, ui: l.ui}
				by[l.wire] = lr
			}
			lr.dsts = append(lr.dsts, w.dst)
			top = max(top, w.dst+1)
		}
	}
	n := u.routerDstsMu()
	if n > 0 {
		n = max(n, top) // the take's own destinations exist, so the dump answers for them too
	}
	answers := (n + dumpPerAnswer - 1) / dumpPerAnswer
	reads := make([]levelRead, 0, len(by))
	for _, lr := range by {
		slices.Sort(lr.dsts)
		// With no destination count known, a dump could cost more than it saves: interrogate.
		if len(items) >= bigTake && n > 0 && answers < len(lr.dsts) {
			lr.dumpAnswers = answers
		}
		reads = append(reads, *lr)
	}
	slices.SortFunc(reads, func(x, y levelRead) int { return x.wire - y.wire })
	return reads
}

// routerDstsMu: how many destinations a tally dump answers for, from the highest destination number that the
// router named or reported; 0 when it did neither. Caller holds mu.
func (u *routerUnit) routerDstsMu() int {
	n := 0
	for d := range u.router.dstNames {
		n = max(n, d+1)
	}
	for d := range u.router.tally {
		n = max(n, d+1)
	}
	return n
}

// runCheck sends the reads to router u and waits for their answers. It returns what got no answer, by level. The wait after the
// last message is written grows with the dump answers it waits for, since the router sends them after the request.
func (a *App) runCheck(r *runtime, u *routerUnit, ext *extTracker, why swp08.Why, reads []levelRead) []levelRead {
	c := &tallyCheck{want: map[dstLevel]bool{}, done: make(chan struct{})}
	for _, lr := range reads {
		for _, d := range lr.dsts {
			c.want[dstLevel{d, lr.wire}] = true
		}
	}
	if len(c.want) == 0 {
		return nil
	}
	a.mu.Lock()
	u.checks[c] = struct{}{}
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(u.checks, c)
		a.mu.Unlock()
	}()
	answers := 0
	mx := r.routerOf(u.uid()).Matrix
	var last <-chan struct{}
	var err error
send:
	for _, lr := range reads {
		if lr.dumpAnswers > 0 {
			if last, err = a.sendTracked(u, ext, swp08.ExtTallyDumpReq(mx, lr.wire), why); err != nil {
				break
			}
			answers += lr.dumpAnswers
			continue
		}
		for _, d := range lr.dsts {
			if last, err = a.sendTracked(u, ext, swp08.ExtInterrogate(mx, lr.wire, d), why); err != nil {
				break send
			}
		}
	}
	// A refused send means the link is down or full: no answers are coming.
	if err == nil {
		u.leftQueue(last)
		select {
		case <-c.done:
		case <-time.After(u.checkTimeout + time.Duration(answers)*u.checkTimeout/32):
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	var unread []levelRead
	for _, lr := range reads {
		u := levelRead{wire: lr.wire, ui: lr.ui, dumpAnswers: lr.dumpAnswers}
		for _, d := range lr.dsts {
			if c.want[dstLevel{d, lr.wire}] {
				u.dsts = append(u.dsts, d)
			}
		}
		if len(u.dsts) > 0 {
			unread = append(unread, u)
		}
	}
	return unread
}
