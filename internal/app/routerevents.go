package app

import (
	"log"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

func (a *App) onUnitUp(u *routerUnit) {
	if a.gone(u) {
		return
	}
	a.refreshNames(u)
	a.requestDumps(u)
	go a.clearStaleSalvo(u)
}

func (a *App) requestDumps(u *routerUnit) {
	r := a.r()
	a.mu.Lock()
	u.dumpAt = time.Now()
	a.mu.Unlock()
	lv := r.levelsOf(u.uid())
	for _, l := range lv.levels {
		u.send(swp08.ExtTallyDumpReq(lv.rc.Matrix, l.Wire), swp08.ReasonResync)
		u.send(swp08.ExtProtectDumpReq(lv.rc.Matrix, l.Wire, 0), swp08.ReasonResync)
	}
}

// send is for the background reads: a refusal is only logged.
func (u *routerUnit) send(m []byte, reason swp08.Reason) {
	if err := u.sendMsg(m, swp08.Why{Reason: reason}); err != nil {
		log.Printf("send: %s: cmd 0x%02X: %v", u.name(), m[0], err)
	}
}

func (a *App) onUnitState(u *routerUnit, s swp08.State, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.gone(u) {
		return
	}
	if s != swp08.StateConnecting { // a try is no state: the last one holds until the try ends
		u.up.State(s == swp08.StateUp)
	}
	a.logLink(u, s, err)
	if (s == swp08.StateUp) != (u.status.Router == string(swp08.StateUp)) {
		a.viaTouchRouter(u, a.r())
		u.linkAt = time.Now()
	}
	if s == swp08.StateDown {
		u.endWaits()
		// The router can change while the link is down, so the check before take reads each route again.
		clear(u.router.seenAt)
	}
	if s != swp08.StateUp && u.status.Router == string(swp08.StateUp) {
		u.protAt = time.Now()
	}
	u.status.Router = string(s)
	u.status.Addr = a.r().routerOf(u.uid()).Address
	if s == swp08.StateUp {
		u.status.Never = false
	}
	// A retry keeps the last error, so a browser that loads during it sees the router as lost. Up clears it.
	if s != swp08.StateConnecting {
		u.status.Err = ""
	}
	if err != nil {
		u.status.Err = err.Error()
	}
	a.broadcast(u.statusOut())
}

// A retry is logged only when the error changes. Caller holds mu.
func (a *App) logLink(u *routerUnit, s swp08.State, err error) {
	why := ""
	if err != nil {
		why = err.Error()
	}
	switch {
	case s == swp08.StateUp && u.linkSeen != logstore.StateUp:
		u.linkSeen, u.linkErr = logstore.StateUp, ""
	case s == swp08.StateDown && (u.linkSeen != logstore.StateDown || u.linkErr != why):
		u.linkSeen, u.linkErr = logstore.StateDown, why
	default:
		return
	}
	e := event(kindLink, "", "", u.linkSeen)
	e.Err, e.Note, e.Router = u.linkErr, a.r().routerOf(u.uid()).Address, u.uid()
	a.logEvent(e)
}

func (a *App) onUnitMsg(u *routerUnit, msg []byte) {
	ev, err := swp08.Parse(msg)
	if err != nil {
		log.Printf("parse: %s: %v (% X)", a.routerName(u), err, msg)
	}
	r := a.r()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.gone(u) {
		return
	}
	for _, xp := range ev.Crosspoints {
		a.applyUnitTally(u, r, xp)
	}
	for _, p := range ev.Protects {
		a.applyProtect(u, r, p, ev.Cmd != swp08.CmdExtProtectTally && ev.Cmd != swp08.CmdExtProtectDump)
	}
	if nb := ev.Names; nb != nil && nb.Matrix == namesMatrix(ev.Cmd, r.levelsOf(u.uid()).rc.Matrix) {
		u.applyNames(nb)
	}
	if ev.Salvo != nil {
		u.onSalvoAck(*ev.Salvo)
	}
}

// namesMatrix is the matrix a names answer carries for this router: the standard form has 4 bits for it, as in
// swp08.NamesReq.
func namesMatrix(cmd byte, matrix int) int {
	if cmd == swp08.CmdSrcNames || cmd == swp08.CmdDstNames {
		return matrix & 0x0f
	}
	return matrix
}

// Caller holds mu.
func (a *App) applyUnitTally(u *routerUnit, r *runtime, xp swp08.Crosspoint) {
	lv := r.levelsOf(u.uid())
	if xp.Matrix != lv.rc.Matrix {
		return
	}
	l, ok := lv.byWire[xp.Level]
	if !ok {
		return
	}
	if xp.Src == 0xFFFF { // router's "nothing routed"
		xp.Src = -1
	}
	u.router.seenAt[[2]int{xp.Dst, l.UI}] = time.Now()
	t := u.router.tally[xp.Dst]
	if t == nil {
		t = map[int]int{}
		u.router.tally[xp.Dst] = t
	}
	if old, known := t[l.UI]; !known || old != xp.Src {
		t[l.UI] = xp.Src
		u.router.tallyGen++
		u.router.pend = append(u.router.pend, routeChange{xp.Dst, l.UI, xp.Src})
		a.viaTouch(u, r, xp.Dst)
		if known { // the first read of a level is a baseline, not a change
			a.stampTieLines(u, r, xp.Dst, !xp.Changed())
		}
		// A dump or an interrogate shows a route change that the router did not announce. Sode notes it too, unless
		// it is Sode's own.
		switch u.classify(xp, l.UI, known) {
		case verdictExt:
			u.ext.add(extChange{xp: xp, ui: l.UI, old: old, known: known, found: !xp.Changed(), at: time.Now()})
		case verdictOurs:
			u.sawOwn(xp)
		}
	} else if xp.Changed() && u.ext.ownAnswer(ownKey{xp.Dst, xp.Level, xp.Src}, time.Now()) {
		// A tally already cached Sode's own route: the Connected of a native salvo came after the interrogate answer
		// (fire.go).
		// This uses up its key.
		u.sawOwn(xp)
	}
	for w := range u.waiters {
		w.leftSrc(xp)
		if w.see(xp) && xp.Changed() {
			w.cause.saw(time.Now())
		}
	}
	for c := range u.checks {
		c.see(xp)
	}
}

// announced: a 0x8D or 0x8F, not an answer to a re-read. Caller holds mu.
func (a *App) applyProtect(u *routerUnit, r *runtime, p swp08.Protect, announced bool) {
	lv := r.levelsOf(u.uid())
	if p.Matrix != lv.rc.Matrix {
		return
	}
	l, ok := lv.byWire[p.Level]
	if !ok {
		return
	}
	h := protHold{dev: p.Device, kind: p.Kind}
	for w := range u.protWaits {
		if w.dst == p.Dst {
			w.see(l.UI, h, p.Protected)
		}
	}
	t := u.router.protect[p.Dst]
	old, had := t[l.UI]
	k := [2]int{p.Dst, l.UI}
	known := u.router.protSeen[k]
	u.router.protSeen[k] = true
	if !p.Protected {
		if !had {
			return
		}
		delete(t, l.UI)
		u.router.pendProt = append(u.router.pendProt, protChange{p.Dst, l.UI, -1, 0})
		a.noteProtect(r, u, p.Dst, l.UI, old, false, known, announced)
		return
	}
	if had && old == h {
		return
	}
	if had {
		a.noteProtect(r, u, p.Dst, l.UI, old, false, known, announced)
	}
	a.noteProtect(r, u, p.Dst, l.UI, h, true, known, announced)
	if t == nil {
		t = map[int]protHold{}
		u.router.protect[p.Dst] = t
	}
	t[l.UI] = h
	u.router.pendProt = append(u.router.pendProt, protChange{p.Dst, l.UI, h.dev, h.kind})
}
