// Package app holds router state and serves it to browsers over WebSocket.
package app

import (
	"context"
	"fmt"
	"log"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
	"github.com/sethdotfm/sode/internal/tieplan"
)

// App is all server state. A router change (a commit with reconnect) starts that router's unit again
// (reconnectMu): new router and ext, waiters and checks fail (cutRoutes), status "connecting". All other state
// stays; clients get a new hello, since the address is in it.
// Fields from mu down to sessionsAt are guarded by mu, as are the fields of each router unit.
//
// Lock order, outermost first. A lock in one line is never taken while a lock in a later line is held.
//   - the tie locks of a take (tielock.go)
//   - cfgMu (one save at a time), protMu (one Protect at a time) or the fireMu of a router unit (one salvo at a time);
//     no code holds two of them
//   - mu
//   - the locks inside a store or swp08.Client. They call nothing that takes mu while they hold one. A store with a
//     fileMu takes it before its own mu.
//
// Nothing writes a file, waits for the router or calls a caller's result while it holds mu.
type App struct {
	followUps *followUps // guarded by cfgMu
	damaged   []string   // the store files that New found damaged, for the start row
	// mcpMux: the /api/v1 routes that MCP tools call (mcp.go apiMux).
	mcpOnce sync.Once
	mcpMux  http.Handler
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

	hist    *logstore.History
	sent    *logstore.SentLog
	txq     chan swp08.TxEvent
	evq     chan logstore.Sent
	txLost  atomic.Int64 // rows dropped because txq or evq was full, or not saved: the log page's count
	txFull  atomic.Int64 // the part of txLost that a full queue dropped, for tellDrops
	saves   *logstore.SaveLog
	cfgPath string
	rt      atomic.Pointer[runtime]

	mu       sync.Mutex
	started  time.Time
	clients  map[*client]struct{}
	pendSent []logstore.Sent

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
	setupSeen  string // earlierInstall at the start, when config.yaml has no users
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

	uptime *logstore.Uptime // the SODE_UPTIME file; nil before SetUptime. Fixed after that.

	disk    config.WriteQueue // the saves of flush
	unsaved historyUnsaved    // what the pages know of tellUnsaved. Guarded by App.mu.
	// logUnsaved: what the pages know of logWriter.tell. Guarded by App.mu.
	logUnsaved logUnsaved
	logRetry   time.Duration // tests shorten it
	backup     backupState   // schedbackup.go

	histGen atomic.Int64 // counts the changes in History that the pages were told of (hello)

	histBurst, histRate int // History entries a connection pages at once, and a second after (historyPaced); tests lower them

	allowedHosts []string // SetAllowedHosts; set before Handler serves, read only after

	apiS apiState // apiauth.go

	ownImports ownImportSlots             // ownimport.go
	stageSlot  chan struct{}              // stagelimits.go; one import or restore of Settings at a time
	restoring  atomic.Pointer[uploadHold] // stagelimits.go; the newest upload of a restore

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

func New(cfg config.Config, cfgPath string, hist *logstore.History, sent *logstore.SentLog, debug bool) (*App, error) {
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
		sent, _ = logstore.OpenSentLog("", 0)
	}
	first := newRouterUnit(cfg.DefaultRouter())
	a := &App{
		hist:       hist,
		sent:       sent,
		txq:        make(chan swp08.TxEvent, 1024),
		evq:        make(chan logstore.Sent, 256),
		cfgPath:    cfgPath,
		clients:    map[*client]struct{}{},
		started:    time.Now(),
		drainLimit: defaultDrainLimit,
		now:        time.Now,
		idleEvery:  defaultIdleEvery,
		logRetry:   defaultLogRetry,
		backup:     backupState{free: freeSpace},
	}
	a.stageSlot = make(chan struct{}, 1)
	a.userPins, a.pinFirstWait, a.recheckFor = map[string]*pinPool{}, pinFirstWait, recheckFor
	a.addrPins, a.ownPins = map[string]*pinPool{}, map[string]*pinPool{}
	a.wsOpen, a.wsPerAddr, a.wsMax = map[string]int{}, wsPerAddrMax, wsTotalMax
	a.histBurst, a.histRate = historyBurst, historyRate
	a.setupCodes = &pinPool{what: "setup code", forget: pinMaxWait, wait: func(n int) time.Duration { return doubling(a.pinFirstWait, pinMaxWait, n) }}
	a.asks, a.approvalWait = map[*client]*approvalRequest{}, defaultApprovalWait
	a.tokens = loadTokens(cfgPath) // read here, so no request reads the file under mu
	a.keys = loadKeys(cfgPath)
	a.panels = panels
	a.templates = loadTemplates(cfgPath)
	a.artDefaults = loadArtDefaults(cfgPath)
	a.icons = loadIconLib(cfgPath)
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
	var followed damagedFiles
	a.followUps, followed = loadFollowUps(cfgPath)
	for _, d := range []damagedFiles{a.tokens.damaged, a.keys.damaged, a.panels.sets.damaged, a.artDefaults.damaged,
		a.icons.damaged, a.mon.damaged, a.protects.damaged, a.tieChanges.damaged, followed} {
		if d.stop != nil {
			return nil, d.stop
		}
		a.damaged = append(a.damaged, d.probs...)
	}
	a.damaged = append(a.damaged, sent.Damaged()...)
	a.damaged = append(a.damaged, hist.Damaged()...)
	if a.setupPendingCfg(cfg) {
		a.setupSeen = earlierInstall(cfgPath, hist)
	}
	// From here on Sode can write the stores.
	a.tokens.prune(cfg)
	if !a.setupPendingCfg(cfg) { // before setup is done, the first save makes them
		a.tokens.makeMarks()
		a.keys.makeMarks()
	}
	a.rescanIcons(sodeActor)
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
	a.saves, _ = logstore.OpenSaveLog("")
	a.rt.Store(r)
	a.debug = debug
	// An entry from before entries named their router: the one resolver gives its router at each read.
	a.hist.SetOldRouter(func() string { uid, _ := routerUIDOf(a.r().cfg, ""); return uid })
	a.hist.OnDrop(a.historyDropped)
	for _, u := range a.units() {
		a.link(u, r, debug)
	}
	a.completeFollowUps()
	return a, nil
}

var background = map[swp08.Reason]bool{swp08.ReasonResync: true, swp08.ReasonNames: true, swp08.ReasonKeepalive: true}

func (a *App) r() *runtime { return a.rt.Load() }

// The router link, logSent and uptime run on their own context, so the writes in flight at the end can still use them.
func (a *App) Run(ctx context.Context) {
	start := event(kindServer, "", "", "start")
	start.Note = "Sode " + BuildLabel() // which release made the rows after it
	probs := slices.Clone(a.damaged)
	if p := a.r().cfg.UnknownKeysProblem(); p != "" {
		probs = append(probs, p)
	}
	if p := a.setupSeenProblem(); p != "" {
		log.Printf("setup: %s", p)
		probs = append(probs, p)
	}
	start.Err = strings.Join(probs, "; ") // Err files it under Problems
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
	wg.Add(1)
	go func() { defer wg.Done(); a.tellDrops(link, time.Second, time.Minute) }()
	late := make(chan struct{})
	var stopAt time.Time
	defer func() {
		cut()
		wg.Wait()
		a.unitRuns.Wait()
		// What the drain left of drainLimit, and a second at least: half for the last entries, the rest for the disk.
		// main waits a little longer than both.
		end := time.Now().Add(max(a.drainLimit-time.Since(stopAt), time.Second))
		a.lastWrites(late, time.Until(end)/2)
		a.hist.Flush(time.Until(end))
		for _, u := range a.units() {
			u.up.Stop()
		}
	}()
	go func() { defer close(late); a.lateWorker(link) }()
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	stopping := ctx.Done()
	var drained <-chan struct{}
	var limit <-chan time.Time
	for {
		select {
		case <-stopping:
			stopping = nil
			stopAt = time.Now()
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
	a.tellUnsaved()
	a.backupTick()
	for _, u := range names {
		a.refreshNames(u)
	}
	for _, u := range dumps {
		a.requestDumps(u)
	}
}

// SetUptime gives the uptime file (SODE_UPTIME) to the router it was written for: the UID in <path>.router. A file
// with no UID (an older release) is the first router's. A file of a router that Sode no longer has goes
// to the first router with the record of that router, or empty. So no router shows the history of another. Each other
// router has its own file beside it (openUptime). A reorder moves no file. Call it before Run.
func (a *App) SetUptime(up *logstore.Uptime) {
	u := a.firstUnit()
	if uid := up.Router(); uid != "" {
		if v, ok := a.units()[uid]; ok {
			u = v
		} else {
			up.TakeOver(u.uid())
		}
	}
	up.SetRouter(u.uid())
	u.up, a.uptime = up, up
	a.damaged = append(a.damaged, up.Damaged()...)
	for _, v := range a.units() {
		if v != u {
			v.up = a.openUptime(v.uid())
			a.damaged = append(a.damaged, v.up.Damaged()...)
		}
	}
}

// openUptime opens the uptime of router uid in its own file beside SODE_UPTIME, or in memory when there is none. It
// reads and writes that file, so never call it with mu held.
func (a *App) openUptime(uid string) *logstore.Uptime {
	if a.uptime != nil {
		up, err := a.uptime.OpenFor(uid)
		if err == nil {
			return up
		}
		log.Printf("uptime: %s: %v", uid, err)
	}
	up, _ := logstore.OpenUptime("")
	return up
}

func (a *App) SetSettingsSaves(l *logstore.SaveLog) {
	l.Reanchor(a.sent.Next(), a.sent.Oldest())
	a.saves = l
	a.damaged = append(a.damaged, l.Damaged()...)
}
