package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

var errInsecureSave = errors.New("to turn on Require HTTPS, save from a request that came over HTTPS through a trusted proxy. This stops a lock-out. Open Sode through your HTTPS address and save again")

// A set keeps its id through a rename, so bookmarks keep their key and only the stored label follows.
func (a *App) SaveFilterSets(c *client, sets []config.FilterSet) error {
	return a.saveList(c, func(cur *config.Config) error {
		was := cur.FilterSets
		cur.FilterSets = config.WithFilterSetExtras(sets, cur.FilterSets)
		cur.Bookmarks = config.RenamedSetBookmarks(cur.Bookmarks, "global", was, cur.FilterSets)
		return nil
	})
}

// nextRuntime: mutate edits a copy, then Normalize, Validate, build a runtime and, if write, write it.
// Stores nothing; commit swaps the runtime under mu (swapMu), then runs settleTokens. Caller holds cfgMu.
func (a *App) nextRuntime(mutate func(*config.Config) error, write bool) (old, nw *runtime, err error) {
	old = a.r()
	cfg := old.cfg.Clone()
	if err := mutate(&cfg); err != nil {
		return nil, nil, err
	}
	if err := requestRouters(&cfg); err != nil {
		return nil, nil, err
	}
	dropOwnerless(&cfg)
	a.nameRights(&cfg, old.cfg)
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, nil, err
	}
	if err := keepsAdministrator(old.cfg, cfg); err != nil {
		return nil, nil, err
	}
	nw, err = newRuntime(cfg)
	if err != nil {
		return nil, nil, err
	}
	if a.cfgPath != "" && write {
		if err := config.Save(a.cfgPath, cfg); err != nil {
			return nil, nil, fmt.Errorf("saving %s: %w", a.cfgPath, err)
		}
	}
	// Key creates check and insert under cfgMu, so no ask that read the old config can add a key after this.
	a.pruneKeys(old.cfg, cfg)
	return old, nw, nil
}

// swapMu stores nr. When the change ticks Never sign out, the tab tokens that open pages hold
// become ordinary tokens in the same step. Thus no request reads the new config while such a
// token is still a tab token. Memory only: settleTokens writes the file. True when a token changed.
// Caller holds mu.
func (a *App) swapMu(old, nr *runtime) bool {
	a.rt.Store(nr)
	a.promoted = a.tokens.promoteTabs(old.cfg, nr.cfg, a.openTokensMu())
	return len(a.promoted) > 0
}

// settleTokens runs after swapMu. A sign-in that read the old config before the swap can
// write a token for the old user record. Thus the prune comes after the swap. Revocation is
// durable: prune deletes the tokens that are not valid, so an undo of the change cannot
// revive them. Session keys are judged after the promote, so a promoted token keeps its keys.
// Never with mu held (writes the files).
func (a *App) settleTokens(now config.Config, promoted bool) {
	if promoted {
		a.tokens.save()
	}
	a.tokens.prune(now)
	a.endSessionKeysAt(now)
}

// commitOpts: what only the caller of commit knows. Add a named option when a caller needs an effect that commit
// cannot work out from the old and new config. There is no free hook: a hook is how callers came to copy effects.
type commitOpts struct {
	noWrite bool    // setup wizard: swap the runtime, do not write config.yaml
	actor   *client // stays signed in when the change is to its own user record
}

// commit is the one config change. mutate edits a copy of the live config; an error from it writes nothing and
// sends nothing. commit then writes the file and swaps the runtime. It works out each effect from the old and new
// config: the router units, and a hello when the settings part of the hello changed. Without a hello, it sends a
// message for each list saved apart that changed. Then the access sync and the session catch-up run. Caller holds
// cfgMu and has done its own guard check.
func (a *App) commit(mutate func(*config.Config) error, o commitOpts) error {
	old, nr, err := a.nextRuntime(mutate, !o.noWrite)
	if err != nil {
		return err
	}
	// The History read stays outside mu, so the hello is decided before mu.
	var page *helloPage
	if a.helloDue(old, nr) {
		p := a.readHello()
		page = &p
	}
	if a.swapHook != nil {
		a.swapHook()
	}
	type target struct {
		u  *routerUnit
		rc config.Router
	}
	var moved []target
	a.mu.Lock()
	promoted := a.swapMu(old, nr)
	a.stepOutsOnSaveMu(old.cfg, nr.cfg)
	a.endDeadHeldMu()
	a.renameSignedInMu()
	a.refreshStreams(nr.cfg)
	a.forgetMovedTieLines(old, nr)
	if o.actor != nil {
		if nu, ok := nr.cfg.FindUserByID(o.actor.userID()); ok {
			o.actor.u.user.Store(&nu)
		}
	}
	added, gone := a.syncUnitsMu(nr)
	a.endRouterStreamsMu(gone)
	// Each router that changed starts again; takes in flight on the others go on.
	for _, u := range a.unitsInOrder(nr) {
		if slices.Contains(added, u) {
			continue
		}
		rc := nr.routerOf(u.uid())
		if config.RouterReconnectChanged(old.routerOf(u.uid()), rc) {
			a.reconnectMu(u, rc.Address)
			moved = append(moved, target{u, rc})
		}
	}
	if page != nil {
		hello := a.hello(*page)
		for cl := range a.clients {
			a.deliver(cl, hello)
		}
	} else {
		a.commitListsMu(old.cfg, nr.cfg)
	}
	a.syncAccessAllMu() // it is possible that locks, users, rights or PINs changed
	// Open pages hold typed text and stored items with the old prefix, so each one starts again.
	if prefixMoved(old.cfg, nr.cfg) {
		reload, _ := json.Marshal(simpleMsg{T: "reload"})
		for cl := range a.clients {
			a.deliver(cl, reload)
		}
	}
	a.mu.Unlock()
	a.settleTokens(nr.cfg, promoted)
	// After the swap, so an ask that read the old config cannot leave a key behind (endStreams locks mu).
	if old.cfg.PublicPanels && !nr.cfg.PublicPanels {
		a.endEveryPublicKey()
	}
	if !old.cfg.PublicPanels && nr.cfg.PublicPanels {
		a.publicAgain()
	}
	if !old.cfg.Locks.Panel && nr.cfg.Locks.Panel {
		a.endNoPinSessionKeys()
	}
	a.catchUpSessions() // it is possible that this change ticked Never sign out or changed a PIN
	for _, u := range gone {
		endUnit(u)
	}
	var again []string
	for _, m := range moved {
		m.u.sw.SetTarget(m.rc.Address, probe(m.rc))
		again = append(again, a.routerName(m.u))
	}
	switch {
	case len(again) > 0:
		log.Printf("config: applied; connecting again to %s", strings.Join(again, ", "))
	case page != nil:
		log.Printf("config: applied")
	}
	return nil
}

// commitListsMu sends a message for each list saved apart that changed, when no hello went. A filter set or preset
// rename moves the label of Everyone's bookmarks on it. Thus those two messages carry the bookmarks. A bookmarks
// message goes only when neither of them went. The presets message carries Everyone's preset keys, and a presetKeys
// message goes when the keys changed without the presets. Caller holds mu.
func (a *App) commitListsMu(old, nw config.Config) {
	changed := func(x, y any) bool {
		bx, _ := json.Marshal(x)
		by, _ := json.Marshal(y)
		return !bytes.Equal(bx, by)
	}
	marks := false
	if changed(old.FilterSets, nw.FilterSets) {
		a.broadcast(filterSetsMsg{T: "filterSets", Sets: nw.FilterSets, Bookmarks: nw.Bookmarks})
		marks = true
	}
	if changed(old.Presets, nw.Presets) {
		a.broadcast(presetsMsg{T: "presets", Presets: nw.Presets, Bookmarks: nw.Bookmarks, PresetKeys: nw.PresetKeys})
		marks = true
	} else if changed(old.PresetKeys, nw.PresetKeys) {
		a.broadcast(presetKeysMsg{T: "presetKeys", PresetKeys: nw.PresetKeys})
	}
	if !marks && changed(old.Bookmarks, nw.Bookmarks) {
		a.broadcast(bookmarksMsg{T: "bookmarks", Bookmarks: nw.Bookmarks})
	}
	if changed(old.TieLines, nw.TieLines) {
		a.broadcast(tieLinesMsg{T: "tieLines", TieLines: nw.TieLines})
	}
}

// prefixMoved: a router that both settings have has a new prefix.
func prefixMoved(old, next config.Config) bool {
	for _, r := range old.Routers {
		if n, ok := next.RouterByUID(r.UID); ok && n.Prefix != r.Prefix {
			return true
		}
	}
	return old.DefaultRouter().Prefix != next.DefaultRouter().Prefix
}

// syncAccessAllMu: every connection gets its lock state again. Caller holds mu.
func (a *App) syncAccessAllMu() {
	for cl := range a.clients {
		a.syncAccessMu(cl)
	}
}

// cutRoutes: the router's waits stop at once, each take fails as cut. Their sends are already refused
// (u.ext changed). Caller holds mu.
func (u *routerUnit) cutRoutes() {
	for w := range u.waiters {
		w.cut = true
		w.finish()
	}
	clear(u.waiters)
	for c := range u.checks {
		c.finish()
	}
	clear(u.checks)
}

// reconnectMu starts the unit again for a router change to addr: new state and External tracking, takes cut, status
// "connecting". SetTarget does not report down, so this tells the link log and uptime; the next up is logged again.
// Caller holds mu.
func (a *App) reconnectMu(u *routerUnit, addr string) {
	u.router = newRouterState()
	u.ext = newExtTracker()
	u.cutRoutes()
	u.status.Router = string(swp08.StateConnecting)
	u.status.Addr = addr
	a.viaTouchRouter(u, a.r())
	u.status.Err = ""
	u.status.Never = true
	u.up.State(false)
	u.linkSeen, u.linkErr = "", ""
	ch := event(kindLink, "", "", "changed")
	ch.Note = addr
	a.logEvent(ch)
}
