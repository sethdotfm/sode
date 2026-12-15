// Package app holds router state and serves it to browsers over WebSocket.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
	"github.com/sethdotfm/sode/internal/tieplan"
)

// lv holds every router's levels, by router UID (levelsOf).
type runtime struct {
	cfg     config.Config
	lv      map[string]*routerLevels
	proxies []netip.Prefix
}

// routerLevels is the level map of one router (docs/tielines-design.md, Levels), with its settings and the length
// code of its name requests.
type routerLevels struct {
	rc      config.Router
	levels  []config.Level
	byWire  map[int]config.Level
	byUI    map[int]config.Level
	lenCode byte
}

func newRouterLevels(c config.Config, rc config.Router) (*routerLevels, error) {
	code, err := swp08.NameLenCode(rc.NameLength)
	if err != nil {
		return nil, err
	}
	l := &routerLevels{rc: rc, levels: c.LevelMapOf(rc), byWire: map[int]config.Level{}, byUI: map[int]config.Level{}, lenCode: code}
	for _, x := range l.levels {
		l.byWire[x.Wire] = x
		l.byUI[x.UI] = x
	}
	return l, nil
}

// levelsOf gives the levels of the router with this UID. A UID that the settings do not have, blank too, gets no
// levels. Then typed refuses every level, and nothing goes to the default router in its place.
func (r *runtime) levelsOf(uid string) *routerLevels {
	if l, ok := r.lv[uid]; ok {
		return l
	}
	return &routerLevels{rc: r.routerOf(uid), byWire: map[int]config.Level{}, byUI: map[int]config.Level{}}
}

// label is the level's label in the router's Level numbering.
func (l *routerLevels) label(ui int) string { return l.rc.LevelLabel(ui) }

// typed maps the levels typed for a route to this router's levels. A router with one level cannot break away: any
// typed level means its one level, the whole signal. A router with more levels refuses a level past its count.
func (l *routerLevels) typed(uis []int) ([]int, error) {
	var out []int
	for _, ui := range uis {
		if ui < 1 {
			return nil, errors.New("unknown level " + l.label(ui))
		}
		if len(l.levels) == 1 {
			ui = 1
		}
		if _, ok := l.byUI[ui]; !ok {
			return nil, errors.New("unknown level " + l.label(ui))
		}
		if !slices.Contains(out, ui) {
			out = append(out, ui)
		}
	}
	return out, nil
}

func newRuntime(c config.Config) (*runtime, error) {
	proxies, err := c.Proxies()
	if err != nil {
		return nil, err
	}
	r := &runtime{cfg: c, lv: map[string]*routerLevels{}, proxies: proxies}
	for _, rc := range c.Routers {
		if r.lv[rc.UID], err = newRouterLevels(c, rc); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// probe is the keepalive message of router rc: an interrogate of its first level.
func probe(rc config.Router) []byte {
	return swp08.ExtInterrogate(rc.Matrix, 1+rc.LevelWireOffset, 0)
}

// App is all server state. A router change (a commit with reconnect) starts that router's unit again
// (reconnectMu): new router and ext, waiters and checks fail (cutRoutes), status "connecting". All other state
// stays; clients get a new hello, since the address is in it.
// Fields from mu down to sessionsAt are guarded by mu, as are the fields of each router unit.
type App struct {
	// first: the unit of the first router of the settings, the default router (routerunit.go firstUnit). A reorder, or a
	// removal of the first router, points it at the unit of the new first router (syncUnitsMu). A restore can give the
	// first router a new UID; then that unit takes the UID (renameFirstMu). routers: every router unit
	// by router UID. A save that adds or removes a router swaps in a new map (syncUnitsMu), so a reader needs no lock.
	first   atomic.Pointer[routerUnit]
	routers atomic.Pointer[map[string]*routerUnit]
	// linkCtx: the context of the router links while Run runs, so a router added later starts its link on it.
	// Guarded by mu. unitRuns counts the uptime loops of the units, which Run waits for at the end.
	linkCtx  context.Context
	unitRuns sync.WaitGroup
	debug    bool // SODE_DEBUG, for the link of a router added later

	// profMemo: the marshalled profile per user for one config snapshot. Guarded by mu.
	profMemoRT *runtime
	profMemo   map[string]string

	hist    *History
	sent    *SentLog
	txq     chan swp08.TxEvent
	evq     chan Sent
	txLost  atomic.Int64 // events dropped because txq or evq was full, or not saved
	saves   *SaveLog
	cfgPath string
	rt      atomic.Pointer[runtime]

	mu       sync.Mutex
	started  time.Time
	clients  map[*client]struct{}
	pendSent []Sent

	// Run waits up to drainLimit for them (shutdown.go).
	writes     inflight
	checkMu    sync.Mutex  // one Broken check at a time
	tieLocks   tieLocks    // tielock.go
	oneOffs    oneOffStore // tieoneoff.go
	drainLimit time.Duration

	// idle.go; tests change both (lock_idle_test.go).
	now       func() time.Time
	idleEvery time.Duration
	idleAt    time.Time

	lateQ chan lateJob // to lateWorker; nil = amend in line (tests). Set by Run before the router link starts, then fixed.

	sessionsAt time.Time

	userPins map[string]*pinPool // by user id; "" for names that match no user
	addrPins map[string]*pinPool // by address and user id (addrPoolMu)
	ownPins  map[string]*pinPool // by user id: tries from connections signed in as that user (pinPoolsMu)
	// pinFirstWait: the first wait after wrong user PINs; tests shorten it.
	pinFirstWait time.Duration
	recheckFor   time.Duration // how long a PIN recheck holds; tests shorten it
	// approvalrequest.go: pending requests by requester, under mu. Tests shorten the wait.
	asks         map[*client]*approvalRequest
	askSeq       int
	approvalWait time.Duration
	tokens       *tokenStore
	keys         *keyStore
	public       publicKeys
	panels       *panelStore
	templates    *templateStore
	artDefaults  *artDefaultStore
	icons        *iconLib
	mon          *panelMon
	cfgMu        sync.Mutex
	// promoted: token keys the last commit turned from tab to ordinary. catchUpSessions gives them to their pages.
	// Under mu.
	promoted map[string]bool
	setup    setupHold // the browser that runs setup (setup.go). Under cfgMu.
	// setupCode: with it set, a browser runs setup only after it sends it (SetSetupCode). setupCodes counts wrong ones.
	setupCode  string
	setupCodes *pinPool

	gapHook  func() // test seam: runs between a take's finish and unregister
	swapHook func() // test seam: runs in a commit after the file write and before the runtime swap
	// issueHook: test seam, runs in issueTokenFor between its first config read and the token write.
	issueHook func()

	xffWarn sync.Once // X-Forwarded-For seen with no trustedProxies

	wsMu       sync.Mutex
	wsOpen     map[string]int // open sockets by client address
	wsTotal    int
	wsPerAddr  int // caps on open sockets (wsAdmit); tests lower them
	wsMax      int
	wsFullWarn sync.Once

	histBurst, histRate int // History entries a connection pages at once, and a second after (historyPaced); tests lower them

	allowedHosts []string // SetAllowedHosts; set before Handler serves, read only after

	apiS apiState // apiauth.go

	streams map[*apiStream]struct{} // apistream.go, guarded by mu

	names *namesStore // namestable.go
	// tieChanges: the last change of each tie line (tiechanges.go).
	tieChanges *tieChanges
	// viaPend: upstream ends of tie lines whose Via changed since the last flush (tievia.go). viaGen is bumped with
	// it and keys App.tallyCache, as a tally body carries the Via of other routers. Guarded by App.mu.
	viaPend map[tieplan.End]bool
	viaGen  int
	// pageVia: the Via rows last sent to the pages (pagevia.go). Guarded by App.mu.
	pageVia pageViaState

	inbox *inboxStore // inbox.go

	protects *protectStore // protect.go: Sode's record of the Protects it set
	protMu   sync.Mutex    // one Protect set or clear at a time
	// inboxTTL: how long a card waits before it expires; tests shorten it. inboxAt: the last sweep.
	inboxTTL time.Duration
	inboxAt  time.Time
}

// Replaced as a whole on a router change. Guarded by App.mu.
type routerState struct {
	srcNames map[int]string
	dstNames map[int]string
	tally    map[int]map[int]int           // dst → UI level → src (-1 = nothing routed)
	protect  map[int]map[int]protHold      // dst → UI level → the device and kind (protect.go)
	protSeen map[[2]int]bool               // dst, UI level → the router has reported its Protect state (protext.go)
	protExt  map[protExtKey]*protExtLevels // Protect changes another system made, until the burst ends (protext.go)
	protAt   [2]time.Time                  // the protExt burst's first and last change
	seenAt   map[[2]int]time.Time          // dst, UI level → when the router last reported its route
	tallyGen int                           // bumped on every tally change; keys App.tallyCache
	namesGen int                           // bumped on every change to the names or namesAt; keys App.namesCache
	pend     []routeChange
	pendProt []protChange

	// Replies to a name read fill new maps that Sode swaps in when they stop, so deleted names go.
	newSrc, newDst map[int]string
	namesAt        time.Time
	// savedAt: the names came from the saved names table at start and no read has finished yet.
	savedAt time.Time
	// lastPoll: the last full read the Broken check counted (brokencheck.go); at start the saved names table.
	lastPoll  *namePoll
	faultSeen bool // the last full read was ignored as a router fault; logged one time per run
	// renamedTo: per side (0 sources, 1 destinations), an old name in lower case to the name at its number.
	// A Broken exact filter term names it (Missing.Now).
	renamedTo [2]map[string]string
}

func (rs *routerState) name(dst bool, n int) string {
	if dst {
		return rs.dstNames[n]
	}
	return rs.srcNames[n]
}

func newRouterState() *routerState {
	return &routerState{
		srcNames: map[int]string{},
		dstNames: map[int]string{},
		tally:    map[int]map[int]int{},
		protect:  map[int]map[int]protHold{},
		protSeen: map[[2]int]bool{},
		protExt:  map[protExtKey]*protExtLevels{},
		seenAt:   map[[2]int]time.Time{},
	}
}

type statusMsg struct {
	T      string `json:"t"`
	Router string `json:"router"` // the link state
	Addr   string `json:"addr"`
	Err    string `json:"err,omitempty"`
	// Never: the link was not up one time since the start or since the last change of the address. The page then
	// says "Never connected" in place of "Down", since the cause is most likely a wrong address.
	Never bool `json:"never,omitempty"`
	// RouterUID: as on deltaMsg; statusOut sets it.
	RouterUID string      `json:"routerUid,omitempty"`
	from      *routerUnit // as on deltaMsg; statusOut sets it
}

func New(cfg config.Config, cfgPath string, hist *History, sent *SentLog, debug bool) (*App, error) {
	cfg = cfg.Clone()
	cfg.Normalize() // every user has an id from here on; the caller saved any it filled
	panels := loadPanels(cfgPath)
	dropOrphanPanelClients(&cfg, panels)
	dropOwnerless(&cfg)
	r, err := newRuntime(cfg)
	if err != nil {
		return nil, err
	}
	if sent == nil {
		sent, _ = OpenSentLog("", 0)
	}
	first := newRouterUnit(cfg.DefaultRouter())
	a := &App{
		hist:       hist,
		sent:       sent,
		txq:        make(chan swp08.TxEvent, 1024),
		evq:        make(chan Sent, 256),
		cfgPath:    cfgPath,
		clients:    map[*client]struct{}{},
		started:    time.Now(),
		drainLimit: defaultDrainLimit,
		now:        time.Now,
		idleEvery:  defaultIdleEvery,
	}
	a.userPins, a.pinFirstWait, a.recheckFor = map[string]*pinPool{}, pinFirstWait, recheckFor
	a.addrPins, a.ownPins = map[string]*pinPool{}, map[string]*pinPool{}
	a.wsOpen, a.wsPerAddr, a.wsMax = map[string]int{}, wsPerAddrMax, wsTotalMax
	a.histBurst, a.histRate = historyBurst, historyRate
	a.setupCodes = &pinPool{what: "setup code", forget: pinMaxWait, wait: func(n int) time.Duration { return doubling(a.pinFirstWait, pinMaxWait, n) }}
	a.asks, a.approvalWait = map[*client]*approvalRequest{}, defaultApprovalWait
	a.tokens = loadTokens(cfgPath) // read here, so no request reads the file under mu
	a.tokens.prune(cfg)
	a.keys = loadKeys(cfgPath)
	a.panels = panels
	a.templates = loadTemplates(cfgPath)
	a.artDefaults = loadArtDefaults(cfgPath)
	a.icons = loadIconLib(cfgPath)
	a.rescanIcons(sodeActor)
	a.mon = loadPanelMon(cfgPath)
	a.inbox, a.inboxTTL = loadInbox(cfgPath), inboxTTL
	a.protects = loadProtects(cfgPath)
	a.first.Store(first)
	units := map[string]*routerUnit{first.uid(): first}
	for _, rc := range cfg.Routers[1:] {
		u := newRouterUnit(rc)
		units[u.uid()] = u
	}
	a.routers.Store(&units)
	a.names = newNamesStore(cfgPath)
	a.tieChanges = loadTieChanges(cfgPath)
	a.sweepStages()
	for _, u := range a.units() {
		if t, ok := a.names.load(u.uid()); ok {
			rs := u.router
			rs.srcNames, rs.dstNames = tableMap(t.Sources), tableMap(t.Destinations)
			rs.savedAt = t.At
			rs.lastPoll = &namePoll{maps.Clone(rs.srcNames), maps.Clone(rs.dstNames)}
		}
	}
	for _, k := range a.keys.reconcile(cfg) {
		a.apiEvent(sodeActor, "keyEnded", "ok", fmt.Sprintf("key %q of %s ended at startup: its owner was removed or its user's PIN changed while Sode was down", k.Name, k.Owner.Name), nil)
	}
	a.saves, _ = OpenSaveLog("")
	a.rt.Store(r)
	a.debug = debug
	// An entry from before entries named their router: the one resolver gives its router at each read.
	a.hist.setOldRouter(func() string { uid, _ := routerUIDOf(a.r().cfg, ""); return uid })
	for _, u := range a.units() {
		a.link(u, r, debug)
	}
	return a, nil
}

var background = map[swp08.Reason]bool{swp08.ReasonResync: true, swp08.ReasonNames: true, swp08.ReasonKeepalive: true}

func (a *App) r() *runtime { return a.rt.Load() }

// The router link, logSent and uptime run on their own context, so the writes in flight at the end can still use them.
func (a *App) Run(ctx context.Context) {
	start := event(kindServer, "", "", "start")
	start.Err = a.r().cfg.UnknownKeysProblem() // Err files it under Problems
	a.logEvent(start)
	link, cut := context.WithCancel(context.WithoutCancel(ctx))
	a.lateQ = make(chan lateJob, 64)
	var wg sync.WaitGroup
	a.mu.Lock()
	a.linkCtx = link
	for _, u := range a.units() {
		a.startUnitMu(u)
	}
	a.mu.Unlock()
	wg.Add(1)
	go func() { defer wg.Done(); a.logSent(link) }()
	defer func() {
		cut()
		wg.Wait()
		a.unitRuns.Wait()
		for _, u := range a.units() {
			u.up.Stop()
		}
	}()
	go a.lateWorker(link)
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	stopping := ctx.Done()
	var drained <-chan struct{}
	var limit <-chan time.Time
	for {
		select {
		case <-stopping:
			stopping = nil
			drained = a.writes.close()
			lt := time.NewTimer(a.drainLimit)
			defer lt.Stop()
			limit = lt.C
		case <-drained:
			return
		case <-limit:
			log.Printf("shutdown: stopped after %v with writes still running: %s", a.drainLimit, a.writes.left())
			return
		case <-t.C:
			a.flush()
			a.flushExt()
			a.flushProtExt()
			a.periodic()
		}
	}
}

func (a *App) periodic() {
	r := a.r()
	a.mu.Lock()
	sessions := time.Since(a.sessionsAt) > time.Hour
	if sessions {
		a.sessionsAt = time.Now()
	}
	// The re-reads that are due, for each router that is up.
	var names, dumps []*routerUnit
	for _, u := range a.unitsInOrder(r) {
		if u.status.Router != string(swp08.StateUp) {
			continue
		}
		rc := r.routerOf(u.uid())
		if rc.NameRefreshSeconds > 0 && time.Since(u.nameReqAt) > time.Duration(rc.NameRefreshSeconds)*time.Second {
			names = append(names, u)
		}
		if rc.TallyResyncSeconds > 0 && time.Since(u.dumpAt) > time.Duration(rc.TallyResyncSeconds)*time.Second {
			dumps = append(dumps, u)
		}
	}
	idle := a.now().Sub(a.idleAt) >= a.idleEvery
	if idle {
		a.idleAt = a.now()
	}
	inbox := a.now().Sub(a.inboxAt) >= inboxSweepEvery
	if inbox {
		a.inboxAt = a.now()
	}
	a.mu.Unlock()
	if sessions {
		a.touchSessions()
	}
	if inbox {
		a.inboxSweep()
	}
	if idle {
		a.idleSweep()
	}
	a.expireKeys(time.Now())
	a.monSweep()
	a.flushAuthFails(time.Now())
	a.apiS.idemSweep(time.Now())
	for _, u := range names {
		a.refreshNames(u)
	}
	for _, u := range dumps {
		a.requestDumps(u)
	}
}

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

// SetUptime gives the uptime file (SODE_UPTIME) to the router it was written for: the UID in <path>.router. A file
// with no UID (an older release) is the first router's. A file of a router that Sode no longer has starts empty. It
// goes to the first router, so no router shows the history of another. A reorder does not move the file while Sode
// runs: it stays with its router. The uptime of a new first router is in memory until the next start. Call it before Run.
func (a *App) SetUptime(up *Uptime) {
	u := a.firstUnit()
	if up.path != "" {
		b, _ := os.ReadFile(uptimeRouterPath(up.path))
		if uid := strings.TrimSpace(string(b)); uid != "" {
			if v, ok := a.units()[uid]; ok {
				u = v
			} else {
				up.clear()
			}
		}
		writeUptimeRouter(up.path, u.uid())
	}
	u.up = up
}

func (a *App) SetSettingsSaves(l *SaveLog) {
	l.Reanchor(a.sent.Next(), a.sent.Oldest())
	a.saves = l
}

func (a *App) onUnitState(u *routerUnit, s swp08.State, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.gone(u) {
		return
	}
	u.up.State(s == swp08.StateUp)
	a.logLink(u, s, err)
	if (s == swp08.StateUp) != (u.status.Router == string(swp08.StateUp)) {
		a.viaTouchRouter(u, a.r())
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
	case s == swp08.StateUp && u.linkSeen != upUp:
		u.linkSeen, u.linkErr = upUp, ""
	case s == swp08.StateDown && (u.linkSeen != upDown || u.linkErr != why):
		u.linkSeen, u.linkErr = upDown, why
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

func (a *App) flush() {
	var save, check []func()
	defer func() { // runs after mu is released: no disk work under mu
		for _, s := range save {
			s()
		}
		if len(check) == 0 {
			return
		}
		// Off the tick: the check waits for cfgMu, which a save holds across a PBKDF2 hash.
		run := func() {
			a.checkMu.Lock()
			defer a.checkMu.Unlock()
			for _, c := range check {
				c()
			}
		}
		if done, ok := a.writes.start("brokenCheck"); ok {
			go func() { defer done(); run() }()
		} else {
			run()
		}
	}()
	a.mu.Lock()
	defer a.mu.Unlock()
	tallied := false
	for _, u := range a.unitsInOrder(a.r()) {
		if len(u.router.pend) > 0 {
			a.broadcast(deltaMsg{T: "tally", U: u.router.pend, RouterUID: u.uid(), from: u})
			u.router.pend = nil
			tallied = true
		}
	}
	a.flushVia()
	a.flushPageVia(tallied)
	// Each router's protected message has Sode's record of that router; the message of a router after the first has
	// its UID.
	for _, u := range a.unitsInOrder(a.r()) {
		if len(u.router.pendProt) == 0 {
			continue
		}
		a.broadcast(a.protectMsgOf(u, u.router.pendProt))
		u.router.pendProt = nil
	}
	if len(a.pendSent) > 0 {
		a.broadcastSent(a.pendSent)
		a.pendSent = nil
	}
	save, check = a.namesTickMu()
	if ties := a.r().cfg.TieLines; a.tieChanges.dirtyNow() {
		save = append(save, func() { a.tieChanges.write(ties) })
	}
}

// [[dst, level, value], ...]. A hello on a 2500 by 750 router holds 12750 of them.
// One marshal call for each cost more than all other parts of the hello.
func routeTriples(m map[int]map[int]int) json.RawMessage {
	b := make([]byte, 0, 2+16*len(m))
	b = append(b, '[')
	for d, t := range m {
		for l, v := range t {
			if len(b) > 1 {
				b = append(b, ',')
			}
			b = append(b, '[')
			b = strconv.AppendInt(b, int64(d), 10)
			b = append(b, ',')
			b = strconv.AppendInt(b, int64(l), 10)
			b = append(b, ',')
			b = strconv.AppendInt(b, int64(v), 10)
			b = append(b, ']')
		}
	}
	return append(b, ']')
}

type helloPage struct {
	recent []Entry
	more   bool
}

func (a *App) readHello() helloPage {
	recent, err := a.hist.Page(-1, historyPage)
	if err != nil {
		log.Printf("history: %v", err)
	}
	return helloPage{recent, morePages(recent)}
}

// The hello's routers list carries the settings, names, tally, levels, link and Protects of every router. Caller
// holds mu.
func (a *App) hello(p helloPage) []byte {
	r := a.r()
	m := a.helloOf(r)
	m.Recent, m.More, m.Routers = p.recent, p.more, a.helloRouters(r)
	b, err := json.Marshal(m)
	if err != nil {
		log.Printf("marshal hello: %v", err)
	}
	return b
}

// helloOf is the hello of r with no History page and no routers. It reads only r, the config path, the build label
// and the setup hold, so it needs cfgMu and not mu.
func (a *App) helloOf(r *runtime) helloMsg {
	// A hello reaches pages under a lock: no users in it (AGENTS.md).
	cfg := r.cfg
	users := make([]helloUser, 0, len(cfg.Users))
	for _, u := range cfg.Users {
		users = append(users, helloUser{u.Name, u.Len})
	}
	cfg.Users = nil
	return helloMsg{
		T:             "hello",
		LevelDefaults: config.DefaultLevelColors, Cfg: cfg, Versions: fieldVersions(r.cfg), Users: users,
		ConfigPath: a.cfgPath, Version: BuildLabel(), BrandColors: config.BrandColors,
		InstallUID: r.cfg.InstallUID, NoAdministrator: noAdministrator(r.cfg),
		NotSaved: a.cfgPath == "", Setup: a.setupHelloFor(r.cfg),
	}
}

// helloSettings is the part of the hello that only the settings make. It is helloOf without the four lists saved
// apart. Each router has no names, tally, link, Via or Protects. A commit sends a hello only when this part changed.
// The lists have their own messages (commitLists), so a list save does not reset History. Keep it in step with
// helloRouters: a live field that is not taken out here sends a hello on each commit. Caller holds cfgMu.
func (a *App) helloSettings(r *runtime) []byte {
	m := a.helloOf(r)
	m.Cfg.FilterSets, m.Cfg.Presets, m.Cfg.Bookmarks, m.Cfg.TieLines = nil, nil, nil, nil
	seen := map[string]bool{}
	for _, rc := range append([]config.Router{r.cfg.DefaultRouter()}, r.cfg.Routers...) {
		if !seen[rc.UID] {
			seen[rc.UID] = true
			m.Routers = append(m.Routers, helloRouterSettings(rc.UID, r.levelsOf(rc.UID)))
		}
	}
	b, err := json.Marshal(m)
	if err != nil {
		log.Printf("marshal hello: %v", err)
	}
	return b
}

// helloDue: a commit from old to nr sends a hello. That is when the settings part of the hello changed, or when
// the users part changed. Caller holds cfgMu.
func (a *App) helloDue(old, nr *runtime) bool {
	return !bytes.Equal(a.helloSettings(old), a.helloSettings(nr)) || !bytes.Equal(usersPart(old.cfg), usersPart(nr.cfg))
}

// usersPart is what the Users editor shows from the config. It has each user with no PIN and no profile, the API
// clients with their owners, and the Guest rights and API scopes. The hello does not carry it, since a hello reaches locked
// pages. But the Users editor of each Administrator reads usersList again on each hello (web/users.js). Thus a
// change here sends a hello, and other open editors do not keep old values. A PIN change of the same length and a
// profile save change nothing here.
func usersPart(cfg config.Config) []byte {
	type clientPart struct {
		config.APIClient
		Owner string `json:"owner"`
	}
	clients := make([]clientPart, 0, len(cfg.APIClients))
	for _, c := range cfg.APIClients {
		clients = append(clients, clientPart{c, c.Owner})
	}
	b, err := json.Marshal(struct {
		Users       []config.User `json:"users"`
		APIClients  []clientPart  `json:"apiClients"`
		GuestRights config.Rights `json:"guestRights"`
		GuestScopes []string      `json:"guestScopes"`
	}{cfg.Users, clients, cfg.GuestRights, cfg.GuestAPIScopes})
	if err != nil {
		log.Printf("marshal users part: %v", err)
	}
	return b
}

// helloRouterSettings is the part of a hello router that only the settings make.
func helloRouterSettings(uid string, lv *routerLevels) helloRouter {
	rc := lv.rc
	return helloRouter{
		UID: uid, Prefix: rc.Prefix, Title: rc.Title, Address: rc.Address, Matrix: rc.Matrix,
		NumberOffset: rc.NumberOffset, Levels: lv.levels, LevelWireOffset: rc.LevelWireOffset,
		LevelNumbering: rc.LevelNumbering, DefaultLevels: rc.DefaultLevels,
		NameRereadSeconds: rc.NameRefreshSeconds, NameLength: rc.NameLength, NameRequests: rc.NameRequests,
		TallyResyncSeconds: rc.TallyResyncSeconds, FireMode: rc.FireMode, SalvoGroup: rc.SalvoGroup,
		ProtectDevice: rc.ProtectDevice,
	}
}

// helloRouters gives each router of the hello, in the order of the settings. Caller holds mu.
func (a *App) helloRouters(r *runtime) []helloRouter {
	var out []helloRouter
	x := a.newViaTrace(r)
	for _, u := range a.unitsInOrder(r) {
		lv := r.levelsOf(u.uid())
		n := u.namesMsg()
		h := helloRouterSettings(u.uid(), lv)
		h.Srcs, h.Dsts, h.At, h.SavedAt, h.Tally = n.Srcs, n.Dsts, n.At, u.router.savedAt, routeTriples(u.router.tally)
		h.Status = u.statusOut()
		h.Via = a.pageViaRows(u, x)
		if u.status.Router != string(swp08.StateUp) {
			h.ProtectAt = u.protAt
		}
		h.Protected = protectRows(u.router.protect)
		h.ProtectBy = a.protectByListOf(r, lv.rc.UID)
		out = append(out, h)
	}
	return out
}

// Caller holds mu.
func (a *App) broadcast(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		log.Printf("marshal: %v", err)
		return
	}
	for c := range a.clients {
		a.deliver(c, b)
	}
	a.streamFan(v)
}

// Drops b if the browser cannot keep up. Caller holds mu.
func (a *App) deliver(c *client, b []byte) {
	if _, ok := a.clients[c]; !ok {
		return
	}
	select {
	case c.send <- b:
	default:
		log.Printf("ws %s: too slow, dropping", c.ip)
		delete(a.clients, c)
		close(c.send)
	}
}

func (a *App) reply(c *client, v any) {
	b, _ := json.Marshal(v)
	a.mu.Lock()
	a.deliver(c, b)
	a.mu.Unlock()
}

// record writes e. Every caller names the router of e in Router, from the unit of the entry. This is so for a take, a
// Protect, an External change and a found change. record never gives a blank Router the default router. An entry
// of a router that a save removed keeps its UID, so a Redo of it cannot go to the first router.
func (a *App) record(e *Entry) {
	r := a.r()
	rc := r.routerOf(e.Router)
	e.Router, e.RouterTitle = rc.UID, rc.Title
	if err := a.hist.Append(e); err != nil {
		log.Printf("history: %v", err)
	}
	name := r.cfg.RouterName(rc)
	if _, ok := r.cfg.RouterByUID(rc.UID); !ok && rc.UID != "" {
		name = "removed router"
	}
	log.Printf("%s: %s", name, e.logLine(rc.NumberOffset))
	a.mu.Lock()
	a.broadcast(recentMsg{T: "entry", E: e})
	a.mu.Unlock()
}

const historyPage = 10

func (a *App) ClearHistory(who string) {
	if err := a.hist.Clear(); err != nil {
		log.Printf("history: clear: %v", err)
		return
	}
	log.Printf("history: cleared by %s", who)
	a.mu.Lock()
	for _, u := range a.units() {
		u.ext.lateRoute, u.ext.lateHits = map[ownKey][]lateRoute{}, nil // their entries are gone
	}
	a.broadcast(simpleMsg{T: "historyCleared"})
	a.mu.Unlock()
}

const historyMax = 500

// A search on the page asks up to 40 pages of 500 at once (web/history.js SEARCH_PAGES), so the burst covers one.
const (
	historyBurst = 20000
	historyRate  = 5000 // entries a second
)

// histPace: owned by the one history call that holds busy.
type histPace struct {
	busy   atomic.Bool
	tokens float64
	at     time.Time
}

// historyPaced: the wait before a page of n entries. It charges n now, so a wait also slows the next page.
func (a *App) historyPaced(p *histPace, n int, now time.Time) time.Duration {
	if p.at.IsZero() {
		p.tokens = float64(a.histBurst)
	} else {
		p.tokens = min(float64(a.histBurst), p.tokens+now.Sub(p.at).Seconds()*float64(a.histRate))
	}
	p.at = now
	p.tokens -= float64(n)
	if p.tokens >= 0 {
		return 0
	}
	return time.Duration(-p.tokens / float64(a.histRate) * float64(time.Second))
}

// history is open on a locked page. So one connection gets one page at a time, and a page asked during another is
// dropped: the page itself never asks two (histLoading).
func (a *App) history(c *client, before, n int) {
	if !c.hist.busy.CompareAndSwap(false, true) {
		return
	}
	defer c.hist.busy.Store(false)
	if n <= 0 {
		n = historyPage
	}
	n = min(n, historyMax)
	if d := a.historyPaced(&c.hist, n, time.Now()); d > 0 {
		time.Sleep(d)
	}
	entries, err := a.hist.Page(before, n)
	if err != nil {
		log.Printf("history: %v", err)
	}
	a.reply(c, historyMsg{T: "history", Before: before, Entries: entries, More: morePages(entries)})
}

func morePages(page []Entry) bool { return len(page) > 0 && page[len(page)-1].ID > 0 }
