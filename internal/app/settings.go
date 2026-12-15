package app

import (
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
	}, func(cfg config.Config) any {
		return filterSetsMsg{T: "filterSets", Sets: cfg.FilterSets, Bookmarks: cfg.Bookmarks}
	})
}

// updateWith: mutate edits a copy, then Normalize, Validate, build a runtime and, if save, write it.
// Stores nothing; the caller swaps the runtime under mu (swapMu), then runs settleTokens. Caller holds cfgMu.
func (a *App) updateWith(mutate func(*config.Config) error, save bool) (old, nw *runtime, err error) {
	old = a.r()
	cfg := old.cfg.Clone()
	if err := mutate(&cfg); err != nil {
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
	if a.cfgPath != "" && save {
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

// commit: update, then swap the runtime under mu and run after (nil: nothing) while still
// holding it. The one config commit; side effects that must not see a half-swapped state
// go in after. Caller holds cfgMu and has done its own guard check.
func (a *App) commit(mutate func(*config.Config) error, after func(old, nr *runtime)) error {
	return a.commitWith(mutate, after, true)
}

func (a *App) commitWith(mutate func(*config.Config) error, after func(old, nr *runtime), save bool) error {
	old, nr, err := a.updateWith(mutate, save)
	if err != nil {
		return err
	}
	if a.swapHook != nil {
		a.swapHook()
	}
	a.mu.Lock()
	promoted := a.swapMu(old, nr)
	a.stepOutsOnSaveMu(old.cfg, nr.cfg)
	a.endDeadHeldMu()
	a.renameSignedInMu()
	a.refreshStreams(nr.cfg)
	a.forgetMovedTieLines(old, nr)
	if after != nil {
		after(old, nr)
	}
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
	return nil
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

func (a *App) applyConfig(mutate func(*config.Config) error) error {
	return a.applyConfigWith(mutate, true)
}

func (a *App) applyConfigWith(mutate func(*config.Config) error, save bool) error {
	page := a.readHello() // history read stays outside mu
	type target struct {
		u  *routerUnit
		rc config.Router
	}
	var moved []target
	var gone []*routerUnit
	err := a.commitWith(mutate, func(oldRt, nr *runtime) {
		var added []*routerUnit
		added, gone = a.syncUnitsMu(nr)
		a.endRouterStreamsMu(gone)
		// Each router that changed starts again; takes in flight on the others go on.
		for _, u := range a.unitsInOrder(nr) {
			if slices.Contains(added, u) {
				continue
			}
			rc := nr.routerOf(u.uid())
			if config.RouterReconnectChanged(oldRt.routerOf(u.uid()), rc) {
				a.reconnectMu(u, rc.Address)
				moved = append(moved, target{u, rc})
			}
		}
		hello := a.hello(page)
		for cl := range a.clients {
			a.deliver(cl, hello)
		}
		a.syncAccessAllMu() // it is possible that locks or users changed
	}, save)
	if err != nil {
		return err
	}
	a.catchUpSessions() // it is possible that this save ticked Never sign out
	for _, u := range gone {
		endUnit(u)
	}
	var again []string
	for _, m := range moved {
		m.u.sw.SetTarget(m.rc.Address, probe(m.rc))
		again = append(again, a.routerName(m.u))
	}
	if len(again) == 0 {
		log.Printf("config: applied")
	} else {
		log.Printf("config: applied; connecting again to %s", strings.Join(again, ", "))
	}
	return nil
}
