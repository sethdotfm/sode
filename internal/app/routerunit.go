package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// routerUnit is everything Sode keeps for one router: its state, Router link, sender, take timers, External tracking,
// waiters, checks, caches, Protect waits, uptime and status. App holds one for each router by UID (App.routers).
// App.first is the first router's unit; every caller names the unit it acts on. The fields from router down are
// guarded by App.mu.
type routerUnit struct {
	// id is the router's UID. Only the first router's unit changes it, when a commit changes the first router's UID
	// (renameFirstMu). Link callbacks read it off mu, so it is atomic.
	id atomic.Pointer[string]

	sw      *swp08.Client
	sendMsg func([]byte, swp08.Why) error // sw.Send; tests answer as the router would
	up      *logstore.Uptime

	router   *routerState // replaced as a whole on a router change (a commit with reconnect)
	ext      *extTracker
	status   statusMsg
	waiters  map[*waiter]struct{}
	checks   map[*tallyCheck]struct{}
	linkSeen string
	linkErr  string
	linkAt   time.Time // since when the link is up, or not up. Guarded by App.mu.
	// protAt: when the link last went down from up, the time of the last known Protect rows. Guarded by App.mu.
	protAt time.Time
	fire   *fireState

	// Take timers; only tests shorten them (shortTimers).
	checkTimeout, routeTimeout, routeGrace, queueMax time.Duration

	nameReqAt time.Time
	nameRxAt  time.Time
	namesDirt bool
	dumpAt    time.Time

	tallyCache tallyBody // apireads.go
	namesCache namesBody // apireads.go

	protWaits map[*protWait]struct{}

	fireMu sync.Mutex // one native salvo at a time: the router's staged list is shared (fire.go)
	// fireHolder: what holds fireMu now, for the wait in the next fire's lock row. Guarded by App.mu.
	fireHolder string
	// stop ends the link and the uptime loop that startUnitMu began; nil before.
	stop func()
}

// The uptime is in memory until SetUptime gives the file.
func newRouterUnit(r config.Router) *routerUnit {
	up, _ := logstore.OpenUptime("")
	u := &routerUnit{
		up:           up,
		router:       newRouterState(),
		ext:          newExtTracker(),
		status:       statusMsg{T: "status", Router: string(swp08.StateConnecting), Addr: r.Address, Never: true},
		linkAt:       time.Now(),
		waiters:      map[*waiter]struct{}{},
		checks:       map[*tallyCheck]struct{}{},
		checkTimeout: defaultCheckTimeout,
		routeTimeout: defaultRouteTimeout,
		routeGrace:   defaultRouteGrace,
		queueMax:     defaultQueueMax,
		protWaits:    map[*protWait]struct{}{},
	}
	u.id.Store(&r.UID)
	return u
}

// uid gives the router UID of the unit.
func (u *routerUnit) uid() string { return *u.id.Load() }

// name is the router of u in log lines (App.routerName), or its UID before link gives it a name.
func (u *routerUnit) name() string {
	if u.sw != nil && u.sw.Name != nil {
		return u.sw.Name()
	}
	return u.uid()
}

// routerName is the router of u in log lines: "B Studio B", or the Router title alone while Sode has one router
// (config.Router.DisplayName). The first router's unit is the first router of the settings, also before
// renameFirstMu gives it a new UID. A unit that a commit took out is "removed router".
func (a *App) routerName(u *routerUnit) string {
	cfg := a.r().cfg
	if u == a.firstUnit() {
		return cfg.RouterName(cfg.DefaultRouter())
	}
	if rc, ok := cfg.RouterByUID(u.uid()); ok {
		return cfg.RouterName(rc)
	}
	return "removed router"
}

// keepaliveRowEvery: Sode checks a quiet link each 2 s. A row for each check would push the others out of the
// Communication Log. It would also count a slow router five times in the uptime graph. A check that was slow or sent
// again has a row of its own time, so one late answer always shows.
const keepaliveRowEvery = 10 * time.Second

// link makes the unit's Router link. Its callbacks name the unit, so a message changes only this router's state.
func (a *App) link(u *routerUnit, r *runtime, debug bool) {
	rc := r.routerOf(u.uid())
	u.sw = swp08.NewClient(rc.Address, probe(rc))
	u.sw.Debug = debug
	u.sw.Name = func() string { return a.routerName(u) }
	u.sw.OnUp = func() { a.onUnitUp(u) }
	u.sw.OnMsg = func(m []byte) { a.onUnitMsg(u, m) }
	u.sw.OnState = func(s swp08.State, err error) { a.onUnitState(u, s, err) }
	// Every row the link logs names this router. Only the link's writer calls OnTx, so logged needs no lock.
	var logged, loggedLate time.Time
	u.sw.OnTx = func(e swp08.TxEvent) {
		if e.Why.Reason == swp08.ReasonKeepalive && e.Result == swp08.TxAck {
			last := &logged
			if e.Tries > 1 || e.Ack > logstore.SlowAckMs*time.Millisecond {
				last = &loggedLate
			}
			if e.At.Sub(*last) < keepaliveRowEvery {
				return
			}
			*last = e.At
		}
		e.Why.Router = u.uid()
		a.onTx(e)
	}
	u.sendMsg = func(m []byte, why swp08.Why) error {
		why.Router = u.uid()
		err := u.sw.Send(m, why)
		// Only a take's refusals are logged; refused re-reads while down would flood the log.
		if err != nil && !background[why.Reason] {
			a.onTx(swp08.TxEvent{Msg: m, Why: why, At: time.Now(), Result: "unsent", Err: err.Error()})
		}
		return err
	}
}

// The refusals of routerUIDOf.
var (
	// errRouterNeeded: no router UID while Sode has two or more routers.
	errRouterNeeded = errors.New("no router given, and Sode has two or more routers: reload the page")
	// errNoSuchRouter: a UID that the settings do not have.
	errNoSuchRouter = errors.New("no such router: reload the page")
)

// bodyRouterNeeded is the API's router_needed message for a request body with no router (fillBlankRouters).
const bodyRouterNeeded = "Sode has two or more routers. Give each item its router, with a uid from GET " + apiBase + "/routers"

// routerUIDOf is the one resolver of a router UID from a request or a stored record. A UID of cfg gives itself. A
// blank UID gives the one router when Sode has exactly one router, else errRouterNeeded. A blank UID is never the
// default router of two or more routers. An unknown UID gives errNoSuchRouter, never another router. Each entry point (the
// WebSocket and API decode, the load of a store) calls it one time; the code after it takes an explicit UID.
func routerUIDOf(cfg config.Config, uid string) (string, error) {
	if uid == "" {
		if len(cfg.Routers) == 1 {
			return cfg.Routers[0].UID, nil
		}
		return "", errRouterNeeded
	}
	for _, r := range cfg.Routers {
		if r.UID == uid {
			return uid, nil
		}
	}
	return "", errNoSuchRouter
}

// requestRouters names the router of each source, destination and Rights level list of c that has none. Only a
// request leaves it out, since a file must name it (config's noRouterProblem), so a blank here came from the request
// that changed c. routerUIDOf resolves it: the one router, or errRouterNeeded with two or more. nextRuntime and
// setField call it before Normalize, so Normalize never fills a request's blank.
func requestRouters(c *config.Config) error {
	lists := []*[]config.Preset{&c.Presets}
	for i := range c.Users {
		lists = append(lists, &c.Users[i].Profile.Presets)
	}
	return fillBlankRouters(*c, everyRights(c), lists)
}

// fillBlankRouters is requestRouters for these Rights and preset lists of a request, against the routers of cfg. It
// changes nothing when none is blank, so a request that names each router works with any count of routers.
func fillBlankRouters(cfg config.Config, rights []*config.Rights, lists []*[]config.Preset) error {
	blank := false
	seen := config.RefWalk{Fn: func(_ string, r config.Ref) []config.Ref { blank = blank || r.Router == ""; return nil }}
	for _, r := range rights {
		x := r.Clone()
		seen.Rights(&x)
		_, lv := r.Levels[""]
		blank = blank || lv
	}
	for _, l := range lists {
		for _, p := range *l {
			seen.Preset(&p)
		}
	}
	if !blank {
		return nil
	}
	uid, err := routerUIDOf(cfg, "")
	if err != nil {
		return err
	}
	for _, r := range rights {
		*r = r.WithRouter(uid)
	}
	fill := config.RefWalk{Fn: func(_ string, r config.Ref) []config.Ref {
		if r.Router != "" {
			return nil
		}
		r.Router = uid
		return []config.Ref{r}
	}}
	for _, l := range lists {
		*l = config.ClonePresets(*l)
		for i := range *l {
			fill.Preset(&(*l)[i])
		}
	}
	return nil
}

// routerOf gives the settings of the router with this UID. A UID that the settings do not have, blank too, gives a
// router with that UID only, never the default router's settings.
func (r *runtime) routerOf(uid string) config.Router {
	if rc, ok := r.cfg.RouterByUID(uid); ok {
		return rc
	}
	return config.Router{UID: uid}
}

// unit gives the router unit for a router UID.
func (a *App) unit(uid string) (*routerUnit, bool) {
	u, ok := a.units()[uid]
	return u, ok
}

// startUnitMu runs the link and the uptime loop of u on the links' context. Caller holds mu.
func (a *App) startUnitMu(u *routerUnit) {
	ctx, cancel := context.WithCancel(a.linkCtx)
	u.stop = cancel
	go u.sw.Run(ctx)
	a.unitRuns.Add(1)
	go func() { defer a.unitRuns.Done(); u.up.Run(ctx) }()
}

// syncUnitsMu makes a unit for each router that the settings add, and starts its link while Run runs. It takes the
// unit of each router that they remove out of the list, and cuts its takes. Then it points first at the unit of the
// first router of the settings. A reorder, or a removal of the first router, only moves first: each unit that stays
// keeps its link, names, tally and uptime. A restore can give the first router a UID that no unit has, while the old
// first router left the settings. Then the old first unit takes the new UID (renameFirstMu). The caller
// ends the gone units' links (endUnit) after it releases mu. ups has the uptime of each new router (newUptimes).
// Caller holds mu.
func (a *App) syncUnitsMu(r *runtime, ups map[string]*logstore.Uptime) (added, gone []*routerUnit) {
	old := a.units()
	first := a.firstUnit()
	want := r.cfg.DefaultRouter().UID
	if a.firstRenamed(r) {
		old = a.renameFirstMu(old, want)
	}
	next := map[string]*routerUnit{}
	changed := false
	for _, rc := range r.cfg.Routers {
		if u, ok := old[rc.UID]; ok {
			next[rc.UID] = u
			continue
		}
		u := newRouterUnit(rc)
		if up := ups[rc.UID]; up != nil {
			u.up = up
		}
		a.link(u, r, a.debug)
		if a.linkCtx != nil {
			a.startUnitMu(u)
		}
		next[u.uid()] = u
		added = append(added, u)
		changed = true
	}
	for uid, u := range old {
		if _, ok := next[uid]; !ok {
			u.cutRoutes()
			gone = append(gone, u)
			changed = true
		}
	}
	if changed {
		a.routers.Store(&next)
	}
	if u := next[want]; u != nil && u != first {
		a.first.Store(u)
	}
	return added, gone
}

// firstRenamed: r gives the first unit a new UID (renameFirstMu).
func (a *App) firstRenamed(r *runtime) bool {
	want, first := r.cfg.DefaultRouter().UID, a.firstUnit()
	if _, have := a.unit(want); want == "" || have || first == nil {
		return false
	}
	_, stays := r.cfg.RouterByUID(first.uid())
	return !stays
}

// newUptimes opens the uptime of each router that r adds. It works on files, so commit calls it before mu. Caller
// holds cfgMu, so no other commit changes the units.
func (a *App) newUptimes(r *runtime) map[string]*logstore.Uptime {
	ups := map[string]*logstore.Uptime{}
	for i, rc := range r.cfg.Routers {
		if _, ok := a.unit(rc.UID); !ok && !(i == 0 && a.firstRenamed(r)) {
			ups[rc.UID] = a.openUptime(rc.UID)
		}
	}
	return ups
}

// renameFirstMu gives the first router's unit the settings UID of the first router (a setup restore puts the file's
// UID there). Thus the hello, the uptime, the Communication Log rows and the units map all name one UID, and no unit
// carries an older UID. commit renames the uptime file after mu. It gives old with the unit under its new key only; a router after the first that has the old
// UID gets a new unit. Caller holds mu.
func (a *App) renameFirstMu(old map[string]*routerUnit, uid string) map[string]*routerUnit {
	first := a.firstUnit()
	m := make(map[string]*routerUnit, len(old))
	for k, u := range old {
		if u != first && k != uid {
			m[k] = u
		}
	}
	first.id.Store(&uid)
	m[uid] = first
	a.routers.Store(&m)
	return m
}

// endUnit stops the link and the uptime of a unit that syncUnitsMu took out.
func endUnit(u *routerUnit) {
	if u.stop != nil {
		u.stop()
	}
	u.up.Stop()
	u.up.Remove()
}

// gone: u is no longer a router of Sode, so its link's late callbacks change nothing.
func (a *App) gone(u *routerUnit) bool {
	_, ok := a.units()[u.uid()]
	return !ok
}

// units gives every router unit by router UID. The map is never changed: syncUnitsMu swaps in a new one.
func (a *App) units() map[string]*routerUnit { return *a.routers.Load() }

// firstUnit gives the unit of the first router of the settings, the default router. A reorder or a removal of the
// first router changes it (syncUnitsMu).
func (a *App) firstUnit() *routerUnit { return a.first.Load() }

// unitOf gives the unit for a router UID, or nil. The default router's UID in the settings is the first unit, also
// before renameFirstMu. A UID with no unit gives nil, never the first router: a page that sent a UID before a restore
// changed it gets "no such router: reload the page". A take to the wrong router is worse than a refused take.
func (a *App) unitOf(uid string) *routerUnit {
	u, _ := a.unitOfRouter(a.r().cfg, uid)
	return u
}

// unitOfRouter gives the unit of a router in cfg. A commit can give the default router a UID that no unit has yet
// (renameFirstMu). Until then, that default router of cfg is the first unit. This is the one place that maps the
// default router's UID to the first unit.
func (a *App) unitOfRouter(cfg config.Config, uid string) (*routerUnit, bool) {
	if u, ok := a.unit(uid); ok {
		return u, true
	}
	if f := a.firstUnit(); f != nil && len(cfg.Routers) > 0 && uid == cfg.Routers[0].UID {
		return f, true
	}
	return nil, false
}

// apiUnit gives the unit of the router parameter of an API call, resolved by routerUIDOf, or nil. routerOK has
// refused an unknown one, but a removal can come between the two.
func (a *App) apiUnit(r *http.Request) *routerUnit {
	cfg := a.r().cfg
	uid, err := routerUIDOf(cfg, r.URL.Query().Get("router"))
	if err != nil {
		return nil
	}
	u, _ := a.unitOfRouter(cfg, uid)
	return u
}

// apiReadUnit is apiUnit for a read about one router. With two or more routers, a read with no router parameter
// gets 400 router_needed. Thus a client made for one router never reads the wrong one.
func (a *App) apiReadUnit(w http.ResponseWriter, r *http.Request) (*routerUnit, bool) {
	cfg := a.r().cfg
	uid, err := routerUIDOf(cfg, r.URL.Query().Get("router"))
	if errors.Is(err, errRouterNeeded) {
		apiFail(w, http.StatusBadRequest, "router_needed", routerNeeded(len(cfg.Routers)))
		return nil, false
	}
	u, _ := a.unitOfRouter(cfg, uid)
	if err != nil || u == nil {
		apiUnknownRouter(w, r.URL.Query().Get("router"))
		return nil, false
	}
	return u, true
}

func routerNeeded(n int) string {
	return fmt.Sprintf("Sode has %d routers: add ?router= with a uid from GET %s/routers", n, apiBase)
}

// statusOut is the unit's link status as it goes to browsers and API streams. Caller holds mu.
func (u *routerUnit) statusOut() statusMsg {
	s := u.status
	s.from, s.RouterUID = u, u.uid()
	return s
}

// unitsInOrder gives the unit of each router in the order of the settings. The first router comes first, also when
// the settings no longer name its unit's UID.
func (a *App) unitsInOrder(r *runtime) []*routerUnit {
	var out []*routerUnit
	add := func(u *routerUnit, ok bool) {
		if ok && !slices.Contains(out, u) {
			out = append(out, u)
		}
	}
	add(a.firstUnit(), a.firstUnit() != nil)
	for _, rc := range r.cfg.Routers {
		add(a.unit(rc.UID))
	}
	return out
}
