package app

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// Protects that Sode sets (GLOSSARY.md Protect, ADR 0012). Sode sets and frees a Protect on every level of a
// destination with its one device number for the router. The router knows only that number, so Sode keeps its own
// record of who set each one (protects.json beside the config).

// protHold is one Protected level as the router reports it: the device that set it and the kind.
type protHold struct{ dev, kind int }

func (h protHold) sodes(dev int) bool { return h.kind == swp08.KindProtect && dev > 0 && h.dev == dev }

// sodesHold: the one rule for a Protect that is Sode's. dev is Sode's device number now; recDev is the device in
// Sode's record (0 with no record), for a Protect set before the number changed. Keep in step with holdsOn in
// web/protectrules.js.
func sodesHold(h protHold, dev, recDev int) bool { return h.sodes(dev) || h.sodes(recDev) }

// protectErr is a refusal. Code and status are for /api/v1; the text is for the page and the Log row.
type protectErr struct {
	status int
	code   string
	msg    string
	// admin: the Protect is another Sode user's, so an Administrator or an Approval frees it.
	admin bool
}

func (e protectErr) Error() string { return e.msg }

func refusal(status int, code, format string, args ...any) protectErr {
	return protectErr{status: status, code: code, msg: fmt.Sprintf(format, args...)}
}

// protectOutcome: a refusal (Err with no Entry), or the History entry of what Sode did.
type protectOutcome struct {
	Entry *logstore.Entry
	Err   error
}

// protWait waits for the router to report each level in the state that the messages ask for.
// done closes when no level is left, or when a router change cuts the wait (cutRoutes) with levels left.
type protWait struct {
	dst, dev int
	set      bool
	left     map[int]bool // UI level → still waiting
	done     chan struct{}
}

// Caller holds mu.
func (w *protWait) see(ui int, h protHold, held bool) {
	if !w.left[ui] {
		return
	}
	if (w.set && held && h.kind == swp08.KindProtect && h.dev == w.dev) || (!w.set && !held) {
		delete(w.left, ui)
		if len(w.left) == 0 {
			close(w.done)
		}
	}
}

// protectSend sends one 0x8C or 0x8E for each level to router u and waits for its 0x8D or 0x8F. It returns the
// levels the router confirmed and the ones it did not. ext is the tracker of u from when the caller read the holds.
// After a router change it sends nothing (sendTracked), since the holds are of the old router.
func (a *App) protectSend(r *runtime, u *routerUnit, ext *extTracker, dst int, devOf func(ui int) int, set bool, levels []int, why swp08.Why) (ok, failed []int) {
	if len(levels) == 0 {
		return nil, nil
	}
	waits := map[int]*protWait{}
	a.mu.Lock()
	for _, ui := range levels {
		dev := devOf(ui)
		w := waits[dev]
		if w == nil {
			w = &protWait{dst: dst, dev: dev, set: set, left: map[int]bool{}, done: make(chan struct{})}
			waits[dev] = w
			u.protWaits[w] = struct{}{}
		}
		w.left[ui] = true
	}
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		for _, w := range waits {
			delete(u.protWaits, w)
		}
		a.mu.Unlock()
	}()
	var last <-chan struct{}
	unsent := map[int]bool{}
	lv := r.levelsOf(u.uid())
	for _, ui := range levels {
		l, found := lv.byUI[ui]
		if !found {
			unsent[ui] = true
			continue
		}
		msg := swp08.ExtProtectDisconnect(lv.rc.Matrix, l.Wire, dst, devOf(ui))
		if set {
			msg = swp08.ExtProtectConnect(lv.rc.Matrix, l.Wire, dst, devOf(ui))
		}
		done, err := a.sendTracked(u, ext, msg, why)
		if err != nil {
			unsent[ui] = true
			continue
		}
		last = done
	}
	if last == nil {
		return nil, slices.Clone(levels)
	}
	u.leftQueue(last)
	// One timeout for every wait.
	timeout := time.NewTimer(u.routeTimeout)
	defer timeout.Stop()
wait:
	for _, w := range waits {
		select {
		case <-w.done:
		case <-timeout.C:
			break wait
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, ui := range levels {
		if w := waits[devOf(ui)]; w.left[ui] || unsent[ui] {
			failed = append(failed, ui)
		} else {
			ok = append(ok, ui)
		}
	}
	return ok, failed
}

func (a *App) extOf(u *routerUnit) *extTracker {
	a.mu.Lock()
	defer a.mu.Unlock()
	return u.ext
}

// sodeHoldsProtLocked: Sode's record of dst on router u (nil when it has none), then dst's holds as protectLevelsMu
// splits them. Caller holds protMu. It takes mu itself after it reads the record, since the lock order is protMu,
// then mu.
func (a *App) sodeHoldsProtLocked(r *runtime, u *routerUnit, dst int) (rec *protectRec, own []int, others map[int]protHold) {
	if got, ok := a.protects.get(r.routerOf(u.uid()).UID, dst); ok {
		rec = &got
	}
	a.mu.Lock()
	own, others = protectLevelsMu(r, u, dst, rec)
	a.mu.Unlock()
	return rec, own, others
}

// protectLevelsMu: the holds on dst of router u, split into Sode's own levels (by its device or the record's) and
// the others. Caller holds mu.
func protectLevelsMu(r *runtime, u *routerUnit, dst int, rec *protectRec) (own []int, others map[int]protHold) {
	others = map[int]protHold{}
	recDev := 0
	if rec != nil {
		recDev = rec.Device
	}
	dev := r.routerOf(u.uid()).ProtectDevice
	for _, l := range r.levelsOf(u.uid()).levels {
		h, held := u.router.protect[dst][l.UI]
		switch {
		case !held:
		case sodesHold(h, dev, recDev):
			own = append(own, l.UI)
		default:
			others[l.UI] = h
		}
	}
	return own, others
}

// holderWords names a hold that is not Sode's. Keep in step with holdLabel in web/protectrules.js.
func holderWords(h protHold) string {
	if h.kind == swp08.KindRouterLock {
		return fmt.Sprintf("Router lock by another system (device %d)", h.dev)
	}
	return fmt.Sprintf("Protected by another system (device %d)", h.dev)
}

func holdText(lv *routerLevels, hs map[int]protHold) string {
	byKind := map[string][]int{}
	for ui, h := range hs {
		k := holderWords(h)
		byKind[k] = append(byKind[k], ui)
	}
	var parts []string
	for _, k := range sortedKeys(byKind) {
		ls := byKind[k]
		sort.Ints(ls)
		parts = append(parts, fmt.Sprintf("%s on %s", k, levelWords(lv, ls)))
	}
	return strings.Join(parts, "; ")
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// protectRights: nil when rt has the Protect right and dst on router uid (rightsUID). Every level must be in rt, since a Protect
// covers them all.
func protectRights(r *runtime, rt config.Rights, uid string, dst int) error {
	off := r.routerOf(uid).NumberOffset
	switch {
	case !rt.AllowsProtect():
		return refusal(403, "outside_rights", "Protect is outside your Rights")
	case !rt.AllowsDst(config.Ref{Router: uid, N: dst}):
		if rt.Hidden() {
			return refusal(403, "outside_rights", "destination is outside your rights")
		}
		return refusal(403, "outside_rights", "destination %d is outside your rights", dst+off)
	}
	lv := r.levelsOf(uid)
	for _, l := range lv.levels {
		if !rt.AllowsLevel(uid, l.UI) {
			return refusal(403, "outside_rights", "a Protect covers every level, and level %s is outside your rights", lv.label(l.UI))
		}
	}
	return nil
}

// protectReady: the checks on router u before anything is sent.
func (a *App) protectReady(r *runtime, u *routerUnit, dst int) error {
	a.mu.Lock()
	up := u.status.Router == string(swp08.StateUp)
	_, named := u.router.dstNames[dst]
	a.mu.Unlock()
	switch {
	case r.routerOf(u.uid()).ProtectDevice <= 0:
		return refusal(409, "conflict", "set Sode's device number in Settings > Routers > Protects first")
	case dst < 0 || (!named && dst > 0xFFFF):
		return refusal(400, "bad_request", "no such destination")
	case !up:
		return refusal(503, "router_down", "Sode is not connected to the router")
	}
	return nil
}

func (a *App) protectEntry(u *routerUnit, c *caller, set bool, dst int, levels []int, undo *int) *logstore.Entry {
	e := &logstore.Entry{Time: time.Now(), Client: c.who(), Src: -1, Dst: dst, Levels: levels, Prev: [][2]int{}, Undo: undo,
		Protect: "clear", Router: u.uid()}
	if set {
		e.Protect = "set"
	}
	a.mu.Lock()
	e.DstName = u.router.dstNames[dst]
	// The routes on dst when it ran, so History can show what the Protect holds there.
	for _, ui := range levels {
		if s, ok := u.router.tally[dst][ui]; ok {
			e.Prev = append(e.Prev, [2]int{ui, s})
		}
	}
	a.mu.Unlock()
	e.BrowserOf = a.stepInOf(c)
	// The Protect of a page's tie take (tiepage.go) is the page's, as its take is.
	if c.apiCaller() {
		setActor(e, c.apiCl.Actor)
		// No PanelID: a panel's Undo cell undoes takes only (panelundo.go).
		e.Panel, e.Instance = a.panelNames(c.apiCl.Actor)
	}
	return e
}

// routerRefusal is the Protect refusal of a routerUIDOf error: 400 router_needed, as the API reads with no router
// get, or 404 not_found.
func routerRefusal(err error) protectErr {
	if errors.Is(err, errRouterNeeded) {
		return refusal(400, "router_needed", "%s", err)
	}
	return refusal(404, "not_found", "no such router")
}

// undoOf checks that an undo names an entry of the other kind on the same destination of router uid.
func (a *App) undoOf(undo *int, uid string, dst int, want string) error {
	if undo == nil {
		return nil
	}
	e, ok := a.hist.Get(*undo)
	if !ok || e.Ext || e.Protect != want || e.Dst != dst || e.Router != uid {
		return refusal(400, "bad_request", "that History entry is not a Protect to undo on this destination")
	}
	return nil
}

// protGroup is the History Group of one Protect or Free Protect on many destinations, as a take's Group is
// (docs/agents/history.md). The zero value is no Group. n counts only the entries the action writes, since the page
// waits for that many.
type protGroup struct {
	id string
	n  int
}

// The "p" keeps it apart from a take's Group and from the ext "x" and "f" Groups made in the same nanosecond.
func newProtGroup(n int) protGroup {
	if n < 2 {
		return protGroup{}
	}
	return protGroup{id: "p" + strconv.FormatInt(time.Now().UnixNano(), 36), n: n}
}

func (g protGroup) mark(e *logstore.Entry) { e.Group, e.GroupN = g.id, g.n }

// protectSet sets a Protect on every level of dst. A level the router does not confirm rolls back the levels that
// were set. What the rollback cannot free stays in Sode's record and in the entry's Still.
func (a *App) protectSet(c *client, dst int, undo *int) protectOutcome {
	return a.protectMany(a.pageCaller(c), []protectDst{{Dst: dst, Undo: undo}}, true, nil)[0]
}

// protectClear frees Sode's Protect on dst. Another Sode user's Protect, or one with no record, needs an
// Administrator: the caller's Role or the approver's.
func (a *App) protectClear(c *client, dst int, undo *int, approver *config.User) protectOutcome {
	return a.protectMany(a.pageCaller(c), []protectDst{{Dst: dst, Undo: undo}}, false, approver)[0]
}

// protRun is one destination of protectMany that passed every check, with its router and what the checks read.
type protRun struct {
	i         int
	u         *routerUnit
	ext       *extTracker
	rec       *protectRec
	own, todo []int
}

// protectMany sets (set) or frees each destination of reqs, one outcome for each in order. Each destination is on
// the router that its Router names. It checks them all under protMu before it sends anything, so the ones that run
// share one Group of the right size.
func (a *App) protectMany(c *caller, reqs []protectDst, set bool, approver *config.User) []protectOutcome {
	return a.protectManyIn(c, reqs, set, approver, protOpts{})
}

// protOpts changes protectMany for the Protect of a tie take (tieprotect.go). group: the History Group of the take,
// in place of a Group of its own. hop: the destination is the upstream destination of a saved tie line. Such hops
// need no Rights (docs/tielines-design.md, Rights), so only the Protect right counts.
type protOpts struct {
	group *protGroup
	hop   bool
}

func (a *App) protectManyIn(c *caller, reqs []protectDst, set bool, approver *config.User, o protOpts) []protectOutcome {
	r := a.r()
	outs := make([]protectOutcome, len(reqs))
	units := make([]*routerUnit, len(reqs))
	exts := make([]*extTracker, len(reqs))
	act := a.actingOf(c)
	admin := !set && protectAdmin(r.cfg, act, approver)
	want := "set" // the kind an Undo names
	if set {
		want = "clear"
	}
	for i, q := range reqs {
		uid, err := routerUIDOf(r.cfg, q.Router)
		if err != nil {
			outs[i].Err = routerRefusal(err)
			continue
		}
		u, ok := a.unitOfRouter(r.cfg, uid)
		if !ok {
			outs[i].Err = refusal(404, "not_found", "no such router")
			continue
		}
		units[i], exts[i] = u, a.extOf(u)
		if err := a.protectReady(r, u, q.Dst); err != nil {
			outs[i].Err = err
			continue
		}
		if o.hop && !act.rights.AllowsProtect() {
			outs[i].Err = refusal(403, "outside_rights", "Protect is outside your Rights")
			continue
		}
		if err := protectRights(r, act.rights, a.rightsUID(r, u.uid()), q.Dst); err != nil && !admin && !o.hop {
			outs[i].Err = err
			continue
		}
		outs[i].Err = a.undoOf(q.Undo, r.routerOf(u.uid()).UID, q.Dst, want)
	}
	a.protMu.Lock()
	defer a.protMu.Unlock()
	var runs []protRun
	for i, q := range reqs {
		if outs[i].Err != nil {
			continue
		}
		u := units[i]
		rec, own, others := a.sodeHoldsProtLocked(r, u, q.Dst)
		var err error
		var todo []int
		if set {
			todo, err = setCheck(r.levelsOf(u.uid()), rec, own, others)
		} else {
			err = clearCheck(r, act.Actor, rec, own, admin)
		}
		if err != nil {
			outs[i].Err = err
			continue
		}
		runs = append(runs, protRun{i: i, u: u, ext: exts[i], rec: rec, own: own, todo: todo})
	}
	g := newProtGroup(len(runs))
	if o.group != nil {
		g = *o.group
	}
	for _, p := range runs {
		q := reqs[p.i]
		if set {
			outs[p.i].Entry = a.setOne(r, p.u, p.ext, c, act.Actor, q.Dst, p.rec, p.own, p.todo, q.Undo, g)
		} else {
			outs[p.i].Entry = a.clearOne(r, p.u, p.ext, c, q.Dst, p.rec, p.own, q.Undo, approver, g)
		}
	}
	return outs
}

// setCheck: the levels a Protect sets on a destination of the router with levels lv, or why it refuses.
func setCheck(lv *routerLevels, rec *protectRec, own []int, others map[int]protHold) ([]int, error) {
	dev := lv.rc.ProtectDevice
	if len(others) > 0 {
		return nil, refusal(409, "protected", "%s", holdText(lv, others))
	}
	if len(own) == len(lv.levels) {
		return nil, refusal(409, "conflict", "Sode has a Protect on this destination already")
	}
	if rec != nil && rec.Device != dev {
		return nil, refusal(409, "protected", "Sode holds some levels with device %d; free them first", rec.Device)
	}
	var todo []int
	for _, l := range lv.levels {
		if !slices.Contains(own, l.UI) {
			todo = append(todo, l.UI)
		}
	}
	return todo, nil
}

// clearCheck: why a Free Protect refuses, or nil.
func clearCheck(r *runtime, act Actor, rec *protectRec, own []int, admin bool) error {
	if rec == nil && len(own) == 0 {
		return refusal(404, "not_found", "Sode has no Protect on this destination")
	}
	user, client := recOwner(r.cfg, act)
	if !rec.ownedBy(user, client, act) && !admin {
		who := "a Sode user"
		if rec != nil {
			// Only a caller who is not an Administrator gets this.
			who = hideAddrs(rec.By)
		}
		pe := refusal(403, "administrator_only", "%s set this Protect: freeing it needs an Administrator", who)
		pe.admin = true
		return pe
	}
	return nil
}

// setOne sets the todo levels of dst on router u after setCheck. Caller holds protMu.
func (a *App) setOne(r *runtime, u *routerUnit, ext *extTracker, c *caller, act Actor, dst int, rec *protectRec, own, todo []int, undo *int, g protGroup) *logstore.Entry {
	reason := swp08.Reason("protect")
	if undo != nil {
		reason = "protectUndo"
	}
	dev := r.routerOf(u.uid()).ProtectDevice
	devOf := func(int) int { return dev }
	e := a.protectEntry(u, c, true, dst, uiLevels(r.levelsOf(u.uid())), undo)
	g.mark(e)
	user, client := recOwner(r.cfg, act)
	setOK, failed := a.protectSend(r, u, ext, dst, devOf, true, todo, a.whyOf(c, reason))
	held := append(slices.Clone(own), setOK...)
	if len(failed) > 0 {
		e.Failed = failed
		_, stuck := a.protectSend(r, u, ext, dst, devOf, false, setOK, a.whyOf(c, "protectRollback"))
		held = append(slices.Clone(own), stuck...)
		e.Still = slices.Clone(held)
		sort.Ints(e.Still)
		if len(e.Still) == 0 {
			e.Err = fmt.Sprintf("the router did not confirm %s; Sode freed the other levels again", levelWords(r.levelsOf(u.uid()), failed))
		} else {
			e.Err = fmt.Sprintf("the router did not confirm %s, and %s %s still Protected", levelWords(r.levelsOf(u.uid()), failed), levelWords(r.levelsOf(u.uid()), e.Still), plural(len(e.Still), "is", "are"))
		}
	}
	e.OK = len(failed) == 0
	next := protectRec{Router: r.routerOf(u.uid()).UID, Dst: dst, DstName: e.DstName, Device: dev, Levels: held, By: c.who(), User: user, Client: client, At: e.Time}
	if rec != nil && len(failed) > 0 {
		next.By, next.User, next.Client, next.At = rec.By, rec.User, rec.Client, rec.At
	}
	a.protectDone(c, next, e)
	return e
}

// protectAdmin: the caller or the approver is an Administrator. An API caller has no Role.
func protectAdmin(cfg config.Config, act acting, approver *config.User) bool {
	if approver != nil {
		return approverRole(cfg, approver) == config.RoleAdministrator
	}
	return act.role == config.RoleAdministrator
}

// clearOne frees the levels Sode holds on dst of router u, each with the device that holds it. Caller holds protMu.
func (a *App) clearOne(r *runtime, u *routerUnit, ext *extTracker, c *caller, dst int, rec *protectRec, own []int, undo *int, approver *config.User, g protGroup) *logstore.Entry {
	devs := map[int]int{}
	a.mu.Lock()
	for _, ui := range own {
		devs[ui] = u.router.protect[dst][ui].dev
	}
	a.mu.Unlock()
	levels := slices.Clone(own)
	if rec != nil {
		for _, ui := range rec.Levels {
			if _, ok := devs[ui]; !ok {
				devs[ui] = rec.Device
				levels = append(levels, ui)
			}
		}
	}
	sort.Ints(levels)
	reason := swp08.Reason("protectClear")
	if undo != nil {
		reason = "protectUndo"
	}
	why := a.whyOf(c, reason)
	why.Note = approvedNote(approver, why.Note)
	e := a.protectEntry(u, c, false, dst, uiLevels(r.levelsOf(u.uid())), undo)
	g.mark(e)
	_, failed := a.protectSend(r, u, ext, dst, func(ui int) int { return devs[ui] }, false, levels, why)
	e.OK = len(failed) == 0
	if !e.OK {
		e.Failed, e.Still = failed, failed
		e.Err = fmt.Sprintf("the router did not confirm %s; %s still Protected", levelWords(r.levelsOf(u.uid()), failed), plural(len(failed), "it is", "they are"))
	}
	next := protectRec{Router: r.routerOf(u.uid()).UID, Dst: dst, DstName: e.DstName, Device: r.routerOf(u.uid()).ProtectDevice, By: c.who(), At: e.Time}
	if rec != nil {
		next = *rec
	}
	next.Levels = failed
	a.protectDone(c, next, e)
	return e
}

// protectClearRouter: what Free Sode's Protects did on one router. Err says why it did not act there (the router is
// down, or the page named no such router), or what is still Protected.
type protectClearRouter struct {
	Router  string `json:"router"`
	Cleared int    `json:"cleared"`
	Still   int    `json:"still,omitempty"`
	Err     string `json:"err,omitempty"`
}

// clearSodeProtects acts on every router that is up, or only on the routers that only names (router UIDs; none is
// every router). It frees every Protect that the router reports with its Sode device number, and every one in Sode's
// record, with or without the other. One History entry for each destination, all in one Group. It refuses only when
// no router that it can act on is up. per has one row for each router it was to act on, in router order.
func (a *App) clearSodeProtects(c *caller, only []string) (cleared int, still []int, per []protectClearRouter, err error) {
	r := a.r()
	want := map[string]bool{}
	for _, uid := range only {
		want[uid] = true
	}
	var ups []*routerUnit
	for _, u := range a.unitsInOrder(r) {
		if len(only) > 0 && !want[u.uid()] {
			continue
		}
		delete(want, u.uid())
		row := protectClearRouter{Router: u.uid()}
		if err = a.protectReady(r, u, 0); err != nil {
			var pe protectErr
			if errors.As(err, &pe) && pe.code == "router_down" {
				row.Err = "the router is down"
				per = append(per, row)
				continue
			}
		}
		per = append(per, row)
		ups = append(ups, u)
	}
	for _, uid := range slices.Sorted(maps.Keys(want)) {
		per = append(per, protectClearRouter{Router: uid, Err: "no such router"})
	}
	if len(ups) == 0 {
		if err == nil {
			err = errors.New("no such router")
		}
		return 0, nil, per, err
	}
	a.protMu.Lock()
	defer a.protMu.Unlock()
	type routerDst struct {
		u   *routerUnit
		ext *extTracker
		dst int
	}
	var order []routerDst
	for _, u := range ups {
		dev := r.routerOf(u.uid()).ProtectDevice
		dsts := map[int]bool{}
		for _, rec := range a.protects.list(r.routerOf(u.uid()).UID) {
			dsts[rec.Dst] = true
		}
		a.mu.Lock()
		ext := u.ext
		for d, t := range u.router.protect {
			for _, h := range t {
				if h.sodes(dev) {
					dsts[d] = true
				}
			}
		}
		a.mu.Unlock()
		for _, d := range slices.Sorted(maps.Keys(dsts)) {
			order = append(order, routerDst{u, ext, d})
		}
	}
	rows := map[*routerUnit]*protectClearRouter{}
	for _, u := range ups {
		for i := range per {
			if per[i].Router == u.uid() {
				rows[u] = &per[i]
			}
		}
	}
	g := newProtGroup(len(order))
	for _, o := range order {
		rec, own, _ := a.sodeHoldsProtLocked(r, o.u, o.dst)
		e := a.clearOne(r, o.u, o.ext, c, o.dst, rec, own, nil, nil, g)
		if e.OK {
			cleared++
			rows[o.u].Cleared++
		} else {
			still = append(still, o.dst)
			rows[o.u].Still++
		}
	}
	for i := range per {
		if per[i].Still > 0 {
			per[i].Err = fmt.Sprintf("%d %s still Protected", per[i].Still, plural(per[i].Still, "destination is", "destinations are"))
		}
	}
	return cleared, still, per, nil
}

// What a failed write of protects.json means after a restart, for a Protect and for a Free Protect.
const (
	protectNotSaved = "Sode could not save its record of this Protect on disk. After a restart, Sode does not know who set it"
	freeNotSaved    = "Sode could not save on disk that this Protect is free. After a restart, its old record is back"
)

// protectDone writes Sode's record, tells the pages, then writes the History entry. The pages get the new state
// first, so the entry's row draws with its Undo right. A failed write of the record leaves OK as it is, since the
// router did what was asked. The entry's Err and a Communication Log row say that the record is not on disk.
func (a *App) protectDone(c *caller, rec protectRec, e *logstore.Entry) {
	if err := a.protects.put(rec); err != nil {
		r := a.r()
		log.Printf("protects: %s: %v", r.cfg.RouterName(r.routerOf(rec.Router)), err)
		why, msg := "protect", protectNotSaved
		if e.Protect == "clear" {
			why, msg = "protectClear", freeNotSaved
		}
		if e.Err != "" {
			e.Err += "; "
		}
		e.Err += msg
		note := "destination " + a.dstLabelsOn(e.Router, e.Dst)[0]
		if c.page == nil {
			a.apiEvent(a.actingOf(c).Actor, why, "failed", note, errors.New(msg))
		} else {
			a.command(c.page, why, "failed", note, errors.New(msg))
		}
	}
	a.mu.Lock()
	a.broadcastProtectsMu(rec.Router)
	a.mu.Unlock()
	a.record(e)
}

func uiLevels(lv *routerLevels) []int {
	out := make([]int, 0, len(lv.levels))
	for _, l := range lv.levels {
		out = append(out, l.UI)
	}
	return out
}
