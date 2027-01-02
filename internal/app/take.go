package app

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

type routeReq struct {
	ID     int   `json:"id"`
	Src    int   `json:"src"`
	Dst    int   `json:"dst"`
	Levels []int `json:"levels"`
	Undo   *int  `json:"undo"`  // history ID of the take to undo
	Retry  *int  `json:"retry"` // history ID of the failed take to retry
	// PutBack: with Undo of a hop entry, put the tie line back (tieputback.go). Sode sends it only while the tie line
	// still carries what the take set.
	PutBack bool `json:"putBack"`
	// Router: the UID of the router that the route is on, from the hello's routers list. take resolves it
	// (routersOfTake); blank is the router of an Undo or a Retry's entry, else routerUIDOf's answer.
	Router string `json:"router"`

	Group  string `json:"-"` // set by take for confirms of more than one route
	GroupN int    `json:"-"`
	Preset string `json:"-"` // set by the take handler: the preset this route came from (cleanPresetName)
	// PresetID is that preset's hidden id, which Rights check, so a rename keeps who can fire it.
	PresetID string `json:"-"`
	// Stage: levels, by wire number, that go in a native group salvo (fire.go); other levels go as ordinary connects.
	Stage map[int]bool `json:"-"`
	// Unread: levels, by wire number, that the check before take got no answer for (checkRoutes).
	Unread map[int]bool `json:"-"`
	// Tie: this route is a hop of a tie take (tietake.go), with what its entry keeps.
	Tie *tieMark `json:"-"`
}

// routeLimit: one take runs this many routes at one time; the link sends one message per ACK, so more would time out.
const routeLimit = 8

// bigTake: from this many routes per confirm, the check before take can read a level with a tally dump
// (takecheck.go). Under it, the check interrogates each destination level.
const bigTake = 6

// take is the one entry point for every take from a page (browser plan, Undo, Redo, Retry, presets). Results go
// to the socket of page pc. It returns the refusal when the rights of the caller do not cover every route, or when two
// routes conflict (twoSources). Nothing ran then. A Retry of a tie take runs as the API Retry does (pageTieRetry), and
// a put-back keeps only the levels that its hop changed (putBackLevels). The Undo of a tie take is judged again at send
// (tieUndoesHold).
func (a *App) take(pc *client, items []routeReq) (refused string) {
	c := a.pageCaller(pc)
	items = a.routersOfTake(c, items)
	items, ties := a.tieRetries(items)
	items = a.putBackLevels(c, items)
	msg := a.rightsPass(a.r(), c, items)
	if msg == "" {
		msg = a.oneSourcePass(a.r(), c, items)
	}
	if msg != "" {
		for _, it := range ties {
			c.result(routeResult{T: "takeResult", ID: it.ID, Err: msg})
		}
		return msg
	}
	items = a.tieUndoesHold(c, items)
	for _, it := range ties {
		a.pageTieRetry(c, it)
	}
	if len(items) > 0 {
		a.takeAllowed(c, items)
	}
	return ""
}

// twoSources says which destination level gets two sources from items, or "". The router would keep one of them, so one
// Result and its History entry would be false. skip (nil is none) leaves out an item. A take that can hold an Undo gives
// undoMatches: Undo all of an External burst can hold two entries of one destination. The undo tag comes from the
// browser, so the tag alone earns nothing. Each item names its router.
func twoSources(rt *runtime, items []routeReq, skip func(routeReq) bool) string {
	type at struct {
		router     string
		dst, level int
	}
	srcs := map[at]int{}
	for _, it := range items {
		if skip != nil && skip(it) {
			continue
		}
		lv := rt.levelsOf(it.Router)
		// planRoute refuses a bad level.
		uis, _ := lv.typed(it.Levels)
		for _, l := range uis {
			k := at{it.Router, it.Dst, l}
			if s, ok := srcs[k]; ok && s != it.Src {
				num := strconv.Itoa(it.Dst + lv.rc.NumberOffset)
				if len(rt.cfg.RouterUIDs()) > 1 && lv.rc.Prefix != "" {
					num = lv.rc.Prefix + "." + num
				}
				return fmt.Sprintf("this take has two sources for destination %s on level %s; nothing was sent. Give it one source. To redo a History Group, redo only one of its entries for that destination", num, lv.label(l))
			}
			srcs[k] = it.Src
		}
	}
	return ""
}

// oneSourcePass refuses a page's take when twoSources finds a conflict, as rightsPass does.
func (a *App) oneSourcePass(r *runtime, c *caller, items []routeReq) string {
	msg := twoSources(r, items, a.undoMatches)
	if msg == "" {
		return ""
	}
	for _, it := range items {
		c.result(routeResult{T: "takeResult", ID: it.ID, Err: msg})
	}
	act, _ := a.rightsOf(c)
	a.apiEvent(act, takeWhy(items), "refused", a.itemsNote("route", items), errors.New(msg))
	return msg
}

// routersOfTake gives each route of a page's take an explicit router UID. A route with no router takes the router of
// its Undo or Retry entry, then routerUIDOf resolves it. A route that routerUIDOf refuses gets its refusal here.
func (a *App) routersOfTake(c *caller, items []routeReq) []routeReq {
	cfg := a.r().cfg
	out := items[:0:0]
	for _, it := range items {
		uid, err := routerUIDOf(cfg, a.itemRouter(it))
		if err != nil {
			c.result(routeResult{T: "takeResult", ID: it.ID, Err: err.Error()})
			continue
		}
		it.Router = uid
		out = append(out, it)
	}
	return out
}

// takeAllowed runs items that already passed rightsPass. The API path calls it directly so its
// take cap sits between the rights check and the run. unread: the check before take did not finish for
// some route, so its Prev came from the cache.
func (a *App) takeAllowed(c *caller, items []routeReq) (unread bool) {
	r := a.r()
	// A take to the upstream destination of a tie line waits for a tie take that holds it (tielock.go).
	defer a.tieLocks.lock(a.upstreamTies(r, items))()
	if len(items) > 1 {
		g := strconv.FormatInt(time.Now().UnixNano(), 36)
		for i := range items {
			items[i].Group, items[i].GroupN = g, len(items)
		}
	}
	return a.runParts(r, c, items, true)
}

// runParts runs items, which already have their Group, on their routers side by side. Without stage, fireMode native
// stages nothing: a tie take sends ordinary connects (docs/tielines-design.md, "Order and failures").
func (a *App) runParts(r *runtime, c *caller, items []routeReq, stage bool) (unread bool) {
	parts := a.byRouter(r, c, items)
	reads := make([]bool, len(parts))
	// Each router has its own link and send queue, so the parts run side by side.
	runLimited(len(parts), len(parts), func(i int) { reads[i] = a.takeOnRouter(r, c, parts[i].u, parts[i].items, stage) })
	return slices.Contains(reads, false)
}

// routerPart is the routes of a take that are on one router.
type routerPart struct {
	u     *routerUnit
	items []routeReq
}

// byRouter puts each route with its router, in the order of the first route on each router. It fills Router. A
// route on a router that Sode does not have gets its refusal here.
func (a *App) byRouter(r *runtime, c *caller, items []routeReq) []routerPart {
	var parts []routerPart
	for _, it := range items {
		// An Undo or a Retry goes to the router of its entry.
		it.Router = a.itemRouter(it)
		u, ok := a.unitOfRouter(r.cfg, it.Router)
		if !ok {
			c.result(routeResult{T: "takeResult", ID: it.ID, Err: "unknown router"})
			continue
		}
		it.Router = u.uid()
		i := slices.IndexFunc(parts, func(p routerPart) bool { return p.u == u })
		if i < 0 {
			parts = append(parts, routerPart{u: u})
			i = len(parts) - 1
		}
		parts[i].items = append(parts[i].items, it)
	}
	return parts
}

// takeOnRouter runs the routes of a take that are on router u. read is false when the check before take did not
// finish for some route, so its Prev came from the cache.
func (a *App) takeOnRouter(r *runtime, c *caller, u *routerUnit, items []routeReq, stage bool) (read bool) {
	ext, read := a.checkRoutes(r, u, c, items)
	if stage && r.routerOf(u.uid()).FireMode == "native" && len(items) > 1 {
		if markStages(r, items) >= 2 {
			a.takeNative(r, u, c, items, ext)
			return read
		}
		// A lone staged take would wait for a Go that never comes.
		for i := range items {
			items[i].Stage = nil
		}
	}
	runLimited(routeLimit, len(items), func(i int) { a.route(u, c, items[i], ext) })
	return read
}

func runLimited(limit, n int, fn func(i int)) {
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-sem; wg.Done() }()
			fn(i)
		}()
	}
	wg.Wait()
}

const (
	defaultCheckTimeout = time.Second
	checkFresh          = 15 * time.Second
	// defaultQueueMax: default for routerUnit.queueMax, the cap on waiting in the send queue (one message per ACK, shared
	// by all takes); then timeouts start anyway.
	defaultQueueMax = 30 * time.Second
	// A tally of a route a take gave up on stays its own this long.
	lateFor             = 15 * time.Second
	defaultRouteTimeout = 3 * time.Second
	// After the timeout, unconfirmed levels are interrogated and get this long before failing.
	defaultRouteGrace = time.Second
)

// levelList names levels ls of a router in its Level numbering.
func levelList(lv *routerLevels, ls []int) string {
	sort.Ints(ls)
	parts := make([]string, len(ls))
	for i, l := range ls {
		parts[i] = lv.label(l)
	}
	return strings.Join(parts, ", ")
}

// levelWords is levelList with its noun: "level 2", "levels 1, 3".
func levelWords(lv *routerLevels, ls []int) string {
	return plural(len(ls), "level ", "levels ") + levelList(lv, ls)
}

func uis(ls []*routeLevel) []int {
	out := make([]int, len(ls))
	for i, l := range ls {
		out[i] = l.ui
	}
	return out
}

// cachePrev fills e.Prev (what undo restores) from the cache, with the levels that were not read (e.Unread). It sets each level's same
// (already on src: no own key, tally-confirmed). Caller holds mu.
func cachePrev(w *waiter, e *logstore.Entry) {
	e.Prev, e.Unread = e.Prev[:0], nil
	for _, l := range w.levels {
		if p, ok := w.u.router.tally[w.dst][l.ui]; ok {
			e.Prev = append(e.Prev, [2]int{l.ui, p})
			l.same = p == w.src
			// The router can answer after the check gave up and before this.
			if l.unread && !w.u.freshMu(w.dst, l.ui) {
				e.Unread = append(e.Unread, l.ui)
			}
		}
	}
}

func (a *App) planPhase(r *runtime, u *routerUnit, c *caller, req routeReq) (*waiter, *logstore.Entry, error) {
	w, err := planRoute(r, u, req)
	if err != nil {
		return nil, nil, err
	}
	w.why = a.whyOf(c, swp08.ReasonTake)
	// The tags come from the caller. Only a route that restores its entry is an Undo, so a tag on another route
	// cannot mark that entry undone. Nor can a Retry tag on another route mark a failed entry Resolved.
	undo := req.Undo
	if undo != nil && !a.undoMatches(req) {
		undo = nil
	}
	retry := req.Retry
	if retry != nil && req.Tie == nil && !a.retryMatches(req) { // the steps of a tie take get their tag here (planTieRetry)
		retry = nil
	}
	if undo != nil {
		w.why.Reason = swp08.ReasonUndo
	} else if retry != nil {
		w.why.Reason = swp08.ReasonRetry
	}
	e := &logstore.Entry{Time: time.Now(), Client: c.who(), Src: req.Src, Dst: req.Dst, Levels: uis(w.levels), Undo: undo, Retry: retry, Group: req.Group, GroupN: req.GroupN, Preset: req.Preset, PresetID: req.PresetID, Prev: [][2]int{}}
	e.Router = u.uid()
	if m := req.Tie; m != nil {
		e.Tie, e.Origin, e.Hops, e.ViaPrev = m.tie, m.origin, m.hops, m.viaPrev
	}
	e.BrowserOf = a.stepInOf(c)
	if c.apiCaller() {
		setActor(e, c.apiCl.Actor)
		e.Panel, e.Instance = a.panelNames(c.apiCl.Actor)
		e.PanelID, e.InstanceID = c.apiCl.Actor.panel, c.apiCl.Actor.instanceID
	}
	return w, e, nil
}

// guardPhase returns the levels dst is protected on; if any, e.Prev comes from the cache.
func (a *App) guardPhase(w *waiter, e *logstore.Entry) (protected []int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	rs := w.u.router
	e.SrcName, e.DstName = rs.srcNames[w.src], rs.dstNames[w.dst]
	if protected = w.u.heldMu(w.dst, uis(w.levels)); len(protected) > 0 {
		cachePrev(w, e)
	}
	return protected
}

// heldMu gives the levels of destination dst, out of uis, that a Protect or a Router lock holds. Each check before a
// send asks here, so they cannot differ. Caller holds mu.
func (u *routerUnit) heldMu(dst int, uis []int) (held []int) {
	on := u.router.protect[dst]
	for _, l := range uis {
		if _, ok := on[l]; ok {
			held = append(held, l)
		}
	}
	return held
}

// registerPhase takes Prev from the cache, which the check before take (takeAllowed) read from the router.
// The check's answers that differ from the cache are logged as found first.
func (a *App) registerPhase(w *waiter, e *logstore.Entry) {
	a.flushFound(w.u, w.dst)
	a.mu.Lock()
	defer a.mu.Unlock()
	e.Time = time.Now()
	cachePrev(w, e)
	w.register()
}

func (a *App) outcomePhase(r *runtime, w *waiter, e *logstore.Entry, missing []*routeLevel, sendErr error) error {
	a.mu.Lock()
	e.Cut = w.cut
	if len(missing) > 0 {
		a.whyMissing(e, missing)
	}
	e.Already = uis(w.filter(func(l *routeLevel) bool { return l.already() }))
	if unsent := w.filter(func(l *routeLevel) bool { return l.unsent }); len(unsent) > 0 {
		e.Unsent = uis(unsent)
		sort.Ints(e.Unsent)
		e.Failed = append(e.Failed, e.Unsent...)
		sort.Ints(e.Failed)
	}
	if sendErr != nil {
		e.SendErr = sendErr.Error()
	}
	names := nowNames(w.u, e)
	a.mu.Unlock()
	sort.Ints(e.Already)
	if msg := entryErr(r, names, e); msg != "" {
		return errors.New(msg)
	}
	return nil
}

// route runs one route on router u and its tracker ext. It does not read the router first: takeOnRouter does that
// for the whole take.
func (a *App) route(u *routerUnit, c *caller, req routeReq, ext *extTracker) {
	r := a.r()
	t := a.prepare(r, u, c, req, ext)
	if t == nil {
		return
	}
	a.sendAndWait(r, t)
}

// sendAndWait sends a prepared route and waits for its answers, or refuses it when a Protect came after prepare.
func (a *App) sendAndWait(r *runtime, t *routeRun) {
	err := a.sendRoute(r, t.w)
	var held heldError
	if errors.As(err, &held) {
		a.refuseRoute(r, t, held)
		return
	}
	a.complete(r, t, err)
}

// heldError: these levels of the route are held, and no byte of the route went out.
type heldError []int

func (h heldError) Error() string { return "destination is protected" }

// heldErr is the reason in the entry of a route that the guard refused, before or after its take registered.
func heldErr(r *runtime, u *routerUnit, held []int) error {
	return fmt.Errorf("destination is protected on %s", levelWords(r.levelsOf(u.uid()), held))
}

// refuseRoute ends a registered route that sent nothing, as if guardPhase had refused it. It leaves no waiter and no own
// key, and nothing that a late answer or an External follow can find.
func (a *App) refuseRoute(r *runtime, t *routeRun, held heldError) {
	a.mu.Lock()
	t.w.withdraw()
	a.mu.Unlock()
	a.finish(t.c, t.res, t.e, heldErr(r, t.w.u, held))
}

type routeRun struct {
	c   *caller
	res *routeResult
	w   *waiter
	e   *logstore.Entry
}

// prepare returns nil when the route is over (bad request or protected dst), already
// answered and recorded. ext is the tracker of router u that the take's check started on (checkRoutes).
func (a *App) prepare(r *runtime, u *routerUnit, c *caller, req routeReq, ext *extTracker) *routeRun {
	res := &routeResult{T: "takeResult", ID: req.ID}
	w, e, err := a.planPhase(r, u, c, req)
	if err != nil {
		res.Err = err.Error()
		c.result(*res)
		return nil
	}
	w.ext = ext
	for _, l := range w.levels {
		l.native, l.unread = req.Stage[l.wire], req.Unread[l.wire]
	}
	if protected := a.guardPhase(w, e); len(protected) > 0 {
		a.finish(c, res, e, heldErr(r, u, protected))
		return nil
	}
	if req.PutBack {
		if why := a.putBackHeld(r, w, e, req); why != "" {
			e.Failed = slices.Sorted(slices.Values(e.Levels))
			e.Unsent = slices.Clone(e.Failed)
			a.finish(c, res, e, errors.New(why))
			return nil
		}
	}
	a.registerPhase(w, e)
	return &routeRun{c: c, res: res, w: w, e: e}
}

func (a *App) complete(r *runtime, t *routeRun, sendErr error) {
	w, e, res, c := t.w, t.e, t.res, t.c
	missing := a.awaitRoute(r, w)

	err := a.outcomePhase(r, w, e, missing, sendErr)
	if len(e.Already) > 0 {
		res.Already = e.Already
	}
	a.finish(c, res, e, err)
	// Entry recorded but still registered: an answer before unregister is seen but not yet
	// in the entry.
	if a.gapHook != nil {
		a.gapHook()
	}
	w.unregister(&a.mu, e.ID)
	a.gapPhase(w, e)
}

func (a *App) gapPhase(w *waiter, e *logstore.Entry) {
	a.mu.Lock()
	gap := w.filter(func(l *routeLevel) bool { return l.confirmed() && slices.Contains(e.Failed, l.ui) })
	a.mu.Unlock()
	if len(gap) > 0 {
		a.lateConfirm(w.u, e.ID, uis(gap))
	}
}

// whyMissing fills Failed and Now for unconfirmed levels. On its previous src = ignored;
// on another src = someone else's route; no answer = unknown. Caller holds mu.
func (a *App) whyMissing(e *logstore.Entry, missing []*routeLevel) {
	slices.SortFunc(missing, func(x, y *routeLevel) int { return x.ui - y.ui })
	for _, l := range missing {
		e.Failed = append(e.Failed, l.ui)
		if l.seen && !e.Cut {
			e.Now = append(e.Now, [2]int{l.ui, l.now})
		}
	}
}

// nowNames copies only the names entryErr can read: the sources in e.Now. A whole copy of a large
// router's names on every take makes too much garbage. Caller holds mu.
func nowNames(u *routerUnit, e *logstore.Entry) map[int]string {
	if len(e.Now) == 0 {
		return nil
	}
	names := make(map[int]string, len(e.Now))
	for _, p := range e.Now {
		if n, ok := u.router.srcNames[p[1]]; ok {
			names[p[1]] = n
		}
	}
	return names
}

// entryErr renders the level part of the error from e's fields; "" when nothing fails.
func entryErr(r *runtime, names map[int]string, e *logstore.Entry) string {
	src := func(n int) string {
		switch {
		case n < 0:
			return "nothing"
		case names[n] != "":
			return names[n]
		}
		return fmt.Sprintf("source %d", n+r.routerOf(e.Router).NumberOffset)
	}
	now := map[int]int{}
	for _, p := range e.Now {
		now[p[0]] = p[1]
	}
	var parts []string
	for _, ui := range e.Failed {
		if slices.Contains(e.Unsent, ui) {
			continue
		}
		label := "level " + r.levelsOf(e.Router).label(ui)
		switch n, seen := now[ui]; {
		case e.Cut:
			parts = append(parts, label+" no answer before the router changed")
		case !seen:
			parts = append(parts, label+" no answer")
		case slices.Contains(e.Prev, [2]int{ui, n}):
			parts = append(parts, fmt.Sprintf("%s still on %s", label, src(n)))
		default:
			parts = append(parts, fmt.Sprintf("%s on %s", label, src(n)))
		}
	}
	var out []string
	if len(parts) > 0 {
		out = append(out, "no confirmation from router: "+strings.Join(parts, "; "))
	}
	if e.SendErr != "" {
		out = append(out, fmt.Sprintf("%s not sent: %s", levelWords(r.levelsOf(e.Router), slices.Clone(e.Unsent)), e.SendErr))
	}
	return strings.Join(out, "; ")
}

func planRoute(r *runtime, u *routerUnit, req routeReq) (*waiter, error) {
	if req.Src < 0 || req.Src > 0xFFFE || req.Dst < 0 || req.Dst > 0xFFFE || len(req.Levels) == 0 {
		return nil, errors.New("bad request")
	}
	w := &waiter{u: u, dst: req.Dst, src: req.Src, done: make(chan struct{}), cause: &cause{src: req.Src, dst: req.Dst, id: -1, group: req.Group}}
	// The typed levels are levels of the destination's router.
	lv := r.levelsOf(u.uid())
	uis, err := lv.typed(req.Levels)
	if err != nil {
		return nil, err
	}
	for _, ui := range uis {
		l := lv.byUI[ui]
		w.levels = append(w.levels, &routeLevel{ui: ui, wire: l.Wire, connect: swp08.ExtConnect(lv.rc.Matrix, l.Wire, req.Dst, req.Src)})
	}
	return w, nil
}

// sendRoute: if the queue refuses partway, queued levels still switch, so the rest are
// marked unsent. Levels already on src are interrogated after the connects; native levels
// only interrogated. A heldError means that nothing was sent.
func (a *App) sendRoute(r *runtime, w *waiter) error {
	var sendErr error
	var last <-chan struct{}
	connects := w.filter(func(l *routeLevel) bool { return !l.native })
	for i, l := range connects {
		done, err := a.sendFor(w, l.connect)
		if err != nil {
			if held := (heldError)(nil); errors.As(err, &held) {
				return err
			}
			sendErr = err
			a.mu.Lock()
			for _, u := range connects[i:] {
				u.unsent = true
			}
			w.finishIfDone()
			a.mu.Unlock()
			break
		}
		last = done
	}
	// Only this goroutine sets same, native and unsent (fire.go sets native before any
	// take is sent).
	if done, _ := a.interrogate(r, w, w.filter(func(l *routeLevel) bool { return (l.same || l.native) && !l.unsent }), swp08.ReasonConfirm); done != nil {
		last = done
	}
	// Confirm wait and own keys start after our messages have gone out.
	w.u.leftQueue(last)
	a.mu.Lock()
	w.cause.sent = time.Now()
	until := w.cause.sent.Add(ownFor)
	if w.u.ext == w.ext { // else the keys were never made in this tracker
		for _, l := range w.levels {
			k := ownKey{w.dst, l.wire, w.src}
			if _, ok := w.ext.own[k]; ok {
				w.ext.own[k] = until
			}
		}
	}
	a.mu.Unlock()
	return sendErr
}

// sendTracked sends on router u. It refuses after the router changed: a commit swaps u.ext under mu before
// retargeting, so an earlier send would land in the old session's queue. Holding mu across Send is fine (Send and
// onTx never block or lock it).
func (a *App) sendTracked(u *routerUnit, ext *extTracker, m []byte, why swp08.Why) (<-chan struct{}, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return sendTrackedMu(u, ext, m, why)
}

// sendFor sends a connect or a stage of route w. Before the first one it looks again for a Protect, in the same hold
// of mu as the send. A route can wait long after its guard, for the fire lock or for the other routes of a big take.
// After its first byte a route goes on, since a stop would leave its levels on two sources.
func (a *App) sendFor(w *waiter, m []byte) (<-chan struct{}, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !w.begun && w.u.ext == w.ext {
		if held := w.u.heldMu(w.dst, uis(w.levels)); len(held) > 0 {
			return nil, heldError(held)
		}
	}
	done, err := sendTrackedMu(w.u, w.ext, m, w.why)
	w.begun = w.begun || err == nil
	return done, err
}

// Caller holds mu.
func sendTrackedMu(u *routerUnit, ext *extTracker, m []byte, why swp08.Why) (<-chan struct{}, error) {
	why.Done = make(chan struct{})
	if u.ext != ext {
		return nil, errRouterChanged
	}
	if err := u.sendMsg(m, why); err != nil {
		return nil, err
	}
	return why.Done, nil
}

// leftQueue waits until done closes, or for the queueMax of router u.
func (u *routerUnit) leftQueue(done <-chan struct{}) {
	if done == nil {
		return
	}
	select {
	case <-done:
	case <-time.After(u.queueMax):
	}
}

func (a *App) interrogate(r *runtime, w *waiter, ls []*routeLevel, reason swp08.Reason) (<-chan struct{}, error) {
	why := swp08.Why{Reason: reason, By: w.why.By, Note: w.why.Note, Assistant: w.why.Assistant}
	var last <-chan struct{}
	for _, l := range ls {
		done, err := a.sendTracked(w.u, w.ext, swp08.ExtInterrogate(r.routerOf(w.u.uid()).Matrix, l.wire, w.dst), why)
		if err != nil {
			return last, err
		}
		last = done
	}
	return last, nil
}

func (a *App) awaitRoute(r *runtime, w *waiter) []*routeLevel {
	if len(w.filter(func(l *routeLevel) bool { return !l.unsent })) == 0 {
		return nil
	}
	outstanding := func() []*routeLevel {
		a.mu.Lock()
		defer a.mu.Unlock()
		return w.filter(wanted)
	}
	select {
	case <-w.done: // all confirmed, or the take was cut and these are the unanswered
		return outstanding()
	case <-time.After(w.u.routeTimeout):
	}
	// Last chance: interrogate what is still unconfirmed (stale cache, lost Connected);
	// not for a cut take.
	a.mu.Lock()
	cut := w.cut
	a.mu.Unlock()
	if !cut {
		done, _ := a.interrogate(r, w, outstanding(), swp08.ReasonConfirm)
		w.u.leftQueue(done)
	}
	select {
	case <-w.done:
	case <-time.After(w.u.routeGrace):
	}
	return outstanding()
}

// finish records e and sends res. Caller does not hold mu.
func (a *App) finish(c *caller, res *routeResult, e *logstore.Entry, err error) {
	e.OK = err == nil
	res.OK = e.OK
	if err != nil {
		e.Err = err.Error()
		res.Err = e.Err
	}
	a.record(e)
	id := e.ID      // a copy: the result is kept while the entry can still change
	res.Entry = &id // the browser's banner follows this entry
	c.result(*res)
}
