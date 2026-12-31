package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

type client struct {
	ip   string
	send chan []byte

	viaProxy bool // proxyAddr of the upgrade request

	// secure: the upgrade request came through a trusted proxy marked HTTPS (ADR 0005).
	secure bool

	// sent: a /log page that gets Communication Log rows. Guarded by App.mu.
	sent bool

	hist histPace // History paging (App.history)
	// histFull: the page has the addresses of browsers in History and the Protects (syncAddrsMu). Guarded by App.mu.
	histFull bool

	u connUser // page type, signed-in user, session token (users.go)

	try tryHold // the Address field's try of Settings > Routers (routertry.go)

	// setupProved: this connection sent the setup code (setup.go). Under App.cfgMu.
	setupProved bool
}

// wsReadLimit: see TestMessageSizes (largest are a Settings save and a presets save).
const wsReadLimit = 64 << 10

// A page sends one message per action. Past this a socket is closed, since each refusal writes a log row.
const wsMsgsPerSec = 100

func (a *App) Handler(static fs.FS) http.Handler {
	mux := http.NewServeMux()
	files := http.FileServerFS(static)
	cached := &staticFiles{fsys: static}
	notFound := notFoundPage(cached)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		// A trailing slash makes the name invalid for fs, so look the path up without it.
		if probe := strings.TrimSuffix(name, "/"); static != nil && r.URL.Path != "/" && fs.ValidPath(probe) {
			if _, err := fs.Stat(static, probe); errors.Is(err, fs.ErrNotExist) {
				notFound(w, r)
				return
			}
		}
		// FileServer keeps its redirects (/index.html to /) and folder answers.
		if r.URL.Path == "/index.html" || !fs.ValidPath(name) || !cached.serve(w, r, name, cacheAsk) {
			w.Header().Set("Cache-Control", "no-cache")
			files.ServeHTTP(w, r)
		}
	})
	page := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !cached.serve(w, r, name, cacheAsk) {
				notFound(w, r)
			}
		}
	}
	mux.HandleFunc("GET /"+buildPath+"{build}/{name...}", cached.serveBuild)
	mux.HandleFunc("/log", page("log.html"))
	// {id} is any segment; the editor's pattern is more specific, so it wins.
	mux.HandleFunc("/panels", page("panels.html"))
	mux.HandleFunc("/panels/{$}", page("panels.html"))
	mux.HandleFunc("/panels/editor", page("paneleditor.html"))
	mux.HandleFunc("/panels/"+panelDirectoryPage, page("panelpublic.html"))
	// Only a segment that could be an id or a short name reaches the page. Whether one exists is
	// the panel read route's answer, which needs a key, so this route says nothing about panels.
	panelPage := page("panel.html")
	mux.HandleFunc("/panels/{id}", func(w http.ResponseWriter, r *http.Request) {
		if id := r.PathValue("id"); !validPanelID(id) && !validPanelSlug(id) {
			notFound(w, r)
			return
		}
		panelPage(w, r)
	})
	// The Docs need no sign-in and say nothing about this install (docs/agents/web-layout.md, The Docs).
	mux.HandleFunc("/docs/{$}", page("docs/index.html"))
	mux.HandleFunc("/manual", oldHelpAddress)
	mux.HandleFunc("/manual/{rest...}", oldHelpAddress)
	worker := &shellWorker{fsys: static}
	mux.HandleFunc("GET /sw.js", worker.serve)
	mux.HandleFunc("/icon.png", serveIcon)
	mux.HandleFunc("/manifest.webmanifest", a.serveManifest)
	mux.HandleFunc("/ws", a.serveWS)
	// healthz says only that Sode answers (the container health check). The links are in /api/health.
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"server":"up"}` + "\n"))
	})
	mux.HandleFunc("/api/health", a.serveHealth)
	mux.HandleFunc("POST /api/log/download", a.serveLogDownload)
	mux.HandleFunc("POST /api/export", a.serveExport)
	mux.HandleFunc("POST /api/export/size", a.serveExportSize)
	mux.HandleFunc("GET /api/export/items", a.serveExportItems)
	mux.HandleFunc("GET /api/backups", a.serveBackups)
	mux.HandleFunc("GET /api/backups/{name}", a.serveBackup)
	mux.HandleFunc("POST /api/import", a.serveImportCheck)
	mux.HandleFunc("POST /api/import/apply", a.serveImportApply)
	mux.HandleFunc("POST /api/own/export", a.serveOwnExport)
	mux.HandleFunc("POST /api/own/export/size", a.serveOwnExportSize)
	mux.HandleFunc("GET /api/own/export/items", a.serveOwnExportItems)
	mux.HandleFunc("POST /api/own/import", a.serveOwnImportCheck)
	mux.HandleFunc("POST /api/own/import/apply", a.serveOwnImportApply)
	mux.HandleFunc("POST /api/setup/restore", a.serveSetupRestore)
	a.mountAPI(mux)
	return a.hostGate(a.httpsGate(secureHeaders(mux)))
}

// oldHelpAddress sends /manual/... to the same place under /docs/. The browser keeps the anchor. The address is relative
// and set by hand, since http.Redirect makes it absolute and loses a proxy's path prefix.
func oldHelpAddress(w http.ResponseWriter, r *http.Request) {
	rest, below := strings.CutPrefix(r.URL.EscapedPath(), "/manual/")
	to := "docs/"
	if below {
		to = strings.Repeat("../", strings.Count(rest, "/")+1) + "docs/" + rest
	}
	if r.URL.RawQuery != "" {
		to += "?" + r.URL.RawQuery
	}
	w.Header().Set("Location", to)
	w.WriteHeader(http.StatusMovedPermanently)
}

// notFoundPage answers a page path that does not exist with web/notfound.html, which links back to Sode. Its base
// goes up one step for each segment of the path, so the link works behind a proxy path too. API paths and callers that
// do not ask for HTML (scripts, curl) keep the plain reply.
func notFoundPage(files *staticFiles) http.HandlerFunc {
	if files.fsys == nil {
		return http.NotFound
	}
	body, err := fs.ReadFile(files.fsys, "notfound.html")
	const base = `<base href="./">`
	if err != nil || !bytes.Contains(body, []byte(base)) {
		return http.NotFound
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || (r.Method != http.MethodGet && r.Method != http.MethodHead) ||
			!strings.Contains(r.Header.Get("Accept"), "text/html") {
			http.NotFound(w, r)
			return
		}
		up := "./"
		if n := strings.Count(r.URL.EscapedPath(), "/") - 1; n > 0 {
			up = strings.Repeat("../", n)
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusNotFound)
		if r.Method == http.MethodGet {
			w.Write(bytes.Replace(files.versioned(body, "."), []byte(base), []byte(`<base href="`+up+`">`), 1))
		}
	}
}

// csp: same-origin scripts only (no inline bodies or on*= handlers; a test keeps it so);
// 'unsafe-inline' for styles only.
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:;connect-src 'self' ws: wss:; font-src 'self'; object-src 'none'; " +
	"base-uri 'self'; frame-ancestors 'none'"

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// clientIP: a hop that is not an address ends the search at the peer. Sode does not trust what lies beyond it.
func clientIP(r *http.Request, trusted []netip.Prefix) string {
	host, ok := trustedPeer(r, trusted)
	if !ok {
		return host
	}
	parse := func(s string) (netip.Addr, bool) {
		a, err := netip.ParseAddr(strings.TrimSpace(s))
		return a.Unmap(), err == nil
	}
	lines := r.Header.Values("X-Forwarded-For")
	if len(lines) == 0 {
		lines = r.Header.Values("X-Real-IP") // nginx's usual recipe
	}
	for _, h := range slices.Backward(strings.Split(strings.Join(lines, ","), ",")) {
		if strings.TrimSpace(h) == "" {
			continue
		}
		a, ok := parse(h)
		if !ok {
			return host
		}
		if !inPrefixes(a, trusted) {
			return a.String()
		}
	}
	return host
}

// proxyAddr: ip, from clientIP, is the address of a proxy and not of the browser. The request has the headers of a
// proxy, and still ip is the peer. Mostly trustedProxies does not name that proxy. A browser can send these headers too,
// so this is a remark and never a check. A proxy that sends none of them shows as a browser.
func proxyAddr(r *http.Request, trusted []netip.Prefix, ip string) bool {
	host, _ := trustedPeer(r, trusted)
	return ip == host && slices.ContainsFunc([]string{"X-Forwarded-For", "X-Real-IP", "Forwarded", "X-Forwarded-Proto", "X-Forwarded-Host", "Via"},
		func(h string) bool { return r.Header.Get(h) != "" })
}

// wsHeartbeat: browsers cannot see ping frames, so a silently dropped socket would stay
// OPEN on the page. A var so tests can shorten it.
var wsHeartbeat = 5 * time.Second

var pingMsg = []byte(`{"t":"ping"}`)

// A socket costs memory and a hello before any sign-in. The caps are generous: a studio behind one proxy
// that is not in trustedProxies shows as one address.
const (
	wsPerAddrMax = 256
	wsTotalMax   = 4096
)

// wsAdmit counts a new socket from ip, or answers false at a cap. wsLeave gives the place back.
func (a *App) wsAdmit(ip string) bool {
	a.wsMu.Lock()
	defer a.wsMu.Unlock()
	if a.wsOpen[ip] >= a.wsPerAddr || a.wsTotal >= a.wsMax {
		return false
	}
	a.wsOpen[ip]++
	a.wsTotal++
	return true
}

func (a *App) wsLeave(ip string) {
	a.wsMu.Lock()
	defer a.wsMu.Unlock()
	if a.wsOpen[ip]--; a.wsOpen[ip] <= 0 {
		delete(a.wsOpen, ip)
	}
	a.wsTotal--
}

func (a *App) serveWS(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, a.r().proxies)
	if !a.wsAdmit(ip) {
		a.wsFullWarn.Do(func() { log.Printf("ws %s: too many open sockets; refused (one note only)", ip) })
		w.Header().Set("Retry-After", "10")
		http.Error(w, "too many open connections; try again later", http.StatusServiceUnavailable)
		return
	}
	defer a.wsLeave(ip)
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(wsReadLimit)

	c := &client{ip: ip, viaProxy: proxyAddr(r, a.r().proxies, ip), secure: secureRequest(r, a.r().proxies), send: make(chan []byte, 256)}
	if r.Header.Get("X-Forwarded-For") != "" && len(a.r().proxies) == 0 {
		a.xffWarn.Do(func() {
			log.Printf("ws: behind a proxy but trustedProxies is empty; set it to the proxy's address so history shows real client IPs")
		})
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// Register and queue the snapshot under one lock so no delta arrives ahead of it.
	page := a.readHello()
	a.mu.Lock()
	a.clients[c] = struct{}{}
	c.send <- a.hellosMu(page)(c)
	a.mu.Unlock()
	log.Printf("ws %s: connected", c.ip)
	connected := time.Now()
	a.logEvent(event(kindBrowser, "connect", c.ip, "connected"))

	var gone error
	defer func() {
		a.mu.Lock()
		if _, ok := a.clients[c]; ok {
			delete(a.clients, c)
			close(c.send)
		}
		if c.u.step != nil {
			a.stepOutRowMu(c, "closed")
		}
		a.cardsSyncMu() // a page close cancels its request
		a.mu.Unlock()
		a.setupLeft(c)
		c.try.stop()
		log.Printf("ws %s: disconnected", c.ip)
		e := event(kindBrowser, "disconnect", c.ip, "disconnected")
		e.Note = "connected " + time.Since(connected).Round(time.Second).String()
		switch websocket.CloseStatus(gone) {
		case websocket.StatusNormalClosure, websocket.StatusGoingAway:
		default:
			if gone != nil && !errors.Is(gone, context.Canceled) {
				e.Err = gone.Error()
			}
		}
		a.logEvent(e)
	}()

	go func() {
		defer cancel()
		ping := time.NewTicker(20 * time.Second)
		defer ping.Stop()
		beat := time.NewTicker(wsHeartbeat)
		defer beat.Stop()
		write := func(b []byte) error {
			wctx, wcancel := context.WithTimeout(ctx, 5*time.Second)
			defer wcancel()
			return conn.Write(wctx, websocket.MessageText, b)
		}
		for {
			select {
			case <-ctx.Done():
				return
			case b, ok := <-c.send:
				if !ok {
					conn.Close(websocket.StatusPolicyViolation, "too slow")
					return
				}
				if write(b) != nil {
					return
				}
			case <-beat.C:
				if write(pingMsg) != nil {
					return
				}
			case <-ping.C:
				pctx, pcancel := context.WithTimeout(ctx, 10*time.Second)
				err := conn.Ping(pctx)
				pcancel()
				if err != nil {
					return
				}
			}
		}
	}()

	var win time.Time
	n := 0
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			gone = err
			return
		}
		if now := time.Now(); now.Sub(win) >= time.Second {
			win, n = now, 0
		}
		if n++; n > wsMsgsPerSec {
			conn.Close(websocket.StatusPolicyViolation, "too many messages")
			return
		}
		var m inMsg
		if err := json.Unmarshal(data, &m); err != nil {
			continue
		}
		rl, known := policy[m.T]
		if !known {
			continue // closed: an unlisted type is never dispatched
		}
		// In line, like stepIn: the approver's PIN is checked before this message is admitted.
		if m.Approval != nil {
			if err := a.approve(c, rl, &m); err != nil {
				a.refuse(c, m.T, rl.forMsg(&m), &m, err)
				continue
			}
		}
		rl = rl.forMsg(&m)
		if err := a.admit(c, rl); err != nil {
			a.refuse(c, m.T, rl, &m, err)
			continue
		}
		if rl.write {
			done, ok := a.writes.start(m.T)
			if !ok {
				a.refuse(c, m.T, rl, &m, errShuttingDown)
				continue
			}
			m.done = done
		}
		rl.handle(a, c, &m)
	}
}

func (a *App) serveTake(c *client, m *inMsg) {
	if len(m.Items) > 0 {
		n := len(m.Items)
		a.command(c, takeWhy(m.Items), "sent", fmt.Sprintf("%d %s", n, plural(n, "take", "takes")), nil)
	}
	name, id := cleanPresetName(m.Preset), cleanPresetName(m.PresetID)
	if name != "" || id != "" {
		for i := range m.Items {
			m.Items[i].Preset, m.Items[i].PresetID = name, id
		}
	}
	go func() {
		defer m.finish()
		a.take(c, m.Items)
	}()
}

func outcome(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, errPageLocked):
		return "locked"
	}
	return "error"
}

// inMsg: every type read here must be in policy.go.
type inMsg struct {
	T      string               `json:"t"`
	done   func()               // ends the shutdown count for a write (rule.write); see finish
	Before int                  `json:"before"`
	N      int                  `json:"n"`    // history page size; 0 = the default
	From   int64                `json:"from"` // uptime range, unix ms
	To     int64                `json:"to"`
	Slot   int64                `json:"slot"`   // ...and its slot length, ms
	Fields map[string]fieldEdit `json:"fields"` // settingsSave, settingsReview: changed fields only
	// AccessPreset: settingsSave, the Access preset staged into it, for the Settings saves row.
	AccessPreset string                    `json:"accessPreset"`
	Pin          string                    `json:"pin"`
	User         string                    `json:"user"` // userSignIn: the user's name (name and PIN mode)
	ID           int                       `json:"id"`   // echoed by save replies
	Items        []routeReq                `json:"items"`
	Routes       json.RawMessage           `json:"routes"`   // tieTake: the routes of POST /takes
	Entries      []int                     `json:"entries"`  // tieUndo: the History ids whose Undo the page checks
	Preset       string                    `json:"preset"`   // take: the preset that was fired, if any
	PresetID     string                    `json:"presetId"` // ...and its hidden id
	Sets         []config.FilterSet        `json:"sets"`
	Prefs        map[string]string         `json:"prefs"`
	FilterSets   []config.FilterSet        `json:"filterSets"`
	Presets      []config.Preset           `json:"presets"`
	PresetOrder  []config.PresetOrderEntry `json:"presetOrder"`  // profileSave: the strip order
	TieLines     []config.TieLine          `json:"tieLines"`     // tieLines: the whole list
	PalettePicks []string                  `json:"palettePicks"` // profileSave: the Palette's last picks
	PalettePins  []string                  `json:"palettePins"`  // profileSave: the Palette pins in Me
	Page         string                    `json:"page"`         // hi: main | log
	Token        string                    `json:"token"`        // hi: session token of a persistent user or a tab sign-in
	Tab          bool                      `json:"tab"`          // userSignIn: no lock on, wants a tab session token
	Name         string                    `json:"name"`         // userSignOutAll, profileSave, profileGet
	Old          string                    `json:"old"`
	New          string                    `json:"new"`
	Remove       bool                      `json:"remove"`    // userSetPin: remove my PIN
	KeyName      string                    `json:"keyName"`   // keyCreate, keyCreateFor
	Assistant    *assistantReq             `json:"assistant"` // keyCreate: make an assistant key
	KeyID        string                    `json:"keyId"`     // keyRevoke, keyRevokeAny
	Expires      int64                     `json:"expires"`   // key expiry, unix ms; 0 = never
	Owner        *keyOwner                 `json:"owner"`     // keyCreateFor, keyRevokeAll
	Panel        string                    `json:"panel"`     // panelAlarm: the panel id
	Action       string                    `json:"action"`    // panelAlarm: clear | stop
	Instance     string                    `json:"instance"`  // panelAlarm: the watched device, empty for a whole panel
	MyClient     *myClientReq              `json:"client"`    // myClientSave
	Approval     *approvalReq              `json:"approval"`  // an Approval in person for this one message
	approver     *config.User              // approve sets it after it checks the Approval's PIN
	Router       string                    `json:"router"`  // setupRouter: the address typed; routerUses and uptime: the router UID
	Routers      []string                  `json:"routers"` // protectClearAll: the router UIDs to act on; none is every router
	Setup        *setupReq                 `json:"setup"`   // setupFinish
	TakeOver     bool                      `json:"take"`    // setupClaim: Take control from the browser that runs setup
	SetupCode    string                    `json:"code"`    // setupClaim: the setup code, when Sode has one (setup.go)
	For          *inMsg                    `json:"for"`     // approvalAsk: the action to approve
	Request      string                    `json:"request"` // approvalAnswer
	Approve      bool                      `json:"approve"` // approvalAnswer: false denies
	On           bool                      `json:"on"`      // approvalCards
	asRole       string                    // Request approval: the requester's Role when sent (approvalrequest.go)
	Inbox        *inboxReq                 `json:"inbox"`   // the inbox messages (inboxsend.go)
	Swap         *swapReq                  `json:"swap"`    // swapList, swapMine (swap.go)
	Mine         bool                      `json:"mine"`    // brokenCount: only the user's own items
	Protect      *protectReq               `json:"protect"` // protectSet, protectClear
	Try          *routerTryReq             `json:"try"`     // routerTry (routertry.go)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// A range with no end runs to now; no start, a week back. router is the router UID, resolved by routerUIDOf. A UID
// that it refuses gets a range with nothing recorded, and the reply echoes it.
func (a *App) uptimeReply(id int, router string, from, to, slot int64) uptimeMsg {
	now := time.Now().UnixMilli()
	if to <= 0 || to > now {
		to = now
	}
	if from <= 0 {
		from = to - 7*24*3600_000
	}
	// Cut here too so slots count from the start the reply says.
	if oldest := time.UnixMilli(now).Add(-logstore.KeepAge).UnixMilli(); from < oldest {
		from = oldest
	}
	var r logstore.UptimeRange
	cfg := a.r().cfg
	uid, err := routerUIDOf(cfg, router)
	u, ok := a.unitOfRouter(cfg, uid)
	if ok && err == nil {
		r = u.up.Range(from, to, slot)
		router = u.uid()
	}
	m := uptimeMsg{T: "uptimeResult", ID: id, Router: router, From: from, To: to, Slot: max(slot, 60_000), Now: now, Start: r.Start, Trans: r.Trans, Counts: r.Counts}
	if m.Trans == nil {
		m.Trans = []logstore.UptimeTrans{}
	}
	if m.Counts == nil {
		m.Counts = []logstore.UptimeSlot{}
	}
	return m
}

// KeepAliveListener probes an idle connection after 2 s, every 1 s, and drops it after 3 misses. So a
// peer that vanished without a FIN (power cut, lost Wi-Fi) ends its stream in about 5 s. The kernel
// default is 2 hours. A proxy in front only gets this on its own leg of the connection.
func KeepAliveListener(ln net.Listener) net.Listener { return keepAliveLn{ln} }

type keepAliveLn struct{ net.Listener }

func (l keepAliveLn) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if tc, ok := c.(*net.TCPConn); ok && err == nil {
		_ = tc.SetKeepAliveConfig(net.KeepAliveConfig{Enable: true, Idle: 2 * time.Second, Interval: time.Second, Count: 3})
	}
	return c, err
}
