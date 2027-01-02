package app

import (
	"bytes"
	"encoding/json"
	"log"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// helloPage is the History page of a hello, read outside mu. gen is App.histGen from before the read.
type helloPage struct {
	recent []logstore.Entry
	more   bool
	gen    int64
	narrow bool // for a page that is not an Administrator's
}

func (a *App) readHello() helloPage {
	gen := a.histGen.Load()
	recent, err := a.hist.Page(-1, historyPage)
	if err != nil {
		log.Printf("history: %v", err)
	}
	return helloPage{recent: recent, more: a.morePages(recent), gen: gen}
}

// The hello's routers list carries the settings, names, tally, levels, link and Protects of every router. Caller
// holds mu.
//
// A hello replaces the History of a page. So when History changed after the read of p, p is read again here. An old p
// takes the change away from the pages that got it, and a page that opens never gets it. History keeps its newest 64
// entries in memory, also after a start. So this read under mu waits for the disk only for a Group that is longer.
func (a *App) hello(p helloPage) []byte {
	return a.helloBytes(a.freshHello(p))
}

// hellosMu gives the hello of each page: one form for an Administrator's, one for the others (historyaddr.go). Caller
// holds mu until it has them all.
func (a *App) hellosMu(p helloPage) func(*client) []byte {
	p = a.freshHello(p)
	narrow := p
	var split bool
	narrow.recent, split = pageEntries(p.recent)
	r := a.r()
	for _, u := range a.unitsInOrder(r) {
		_, had := pageProtects(a.protectByListOf(r, r.levelsOf(u.uid()).rc.UID))
		split = split || had
	}
	narrow.narrow = true
	var forms [2][]byte
	return func(c *client) []byte {
		c.histFull = a.roleMu(c) == config.RoleAdministrator
		i, page := 0, p
		if split && !c.histFull {
			i, page = 1, narrow
		}
		if forms[i] == nil {
			forms[i] = a.helloBytes(page)
		}
		return forms[i]
	}
}

func (a *App) freshHello(p helloPage) helloPage {
	if p.gen != a.histGen.Load() {
		p = a.readHello()
	}
	return p
}

func (a *App) helloBytes(p helloPage) []byte {
	r := a.r()
	m := a.helloOf(r)
	m.Recent, m.More, m.Routers = p.recent, p.more, a.helloRouters(r)
	if p.narrow {
		for i := range m.Routers {
			m.Routers[i].ProtectBy, _ = pageProtects(m.Routers[i].ProtectBy)
		}
	}
	if a.unsaved.N > 0 {
		m.HistoryUnsaved = &a.unsaved
	}
	if a.logUnsaved.Err != "" {
		m.LogUnsaved = &a.logUnsaved
	}
	m.BackupFailed = a.backupFailedMu(r.cfg)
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
		ConfigPath: a.cfgPath, Version: BuildLabel(),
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
	m.Cfg.FilterSets, m.Cfg.Presets, m.Cfg.TieLines = nil, nil, nil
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
