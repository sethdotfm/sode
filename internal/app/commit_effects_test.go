package app

import (
	"encoding/json"

	"os"
	"reflect"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

func countKind(msgs []map[string]any, kind string) int {
	n := 0
	for _, m := range msgs {
		if m["t"] == kind {
			n++
		}
	}
	return n
}

// watcher: a Guest page that every broadcast reaches.
func watcher(a *App, ip string) func() []map[string]any {
	return registerAll(a, &client{ip: ip})
}

// listKinds are the messages of the lists saved apart.
var listKinds = []string{"filterSets", "presets", "bookmarks", "presetKeys", "tieLines"}

func countLists(msgs []map[string]any) int {
	n := 0
	for _, k := range listKinds {
		n += countKind(msgs, k)
	}
	return n
}

// settingsPart is App.helloSettings under cfgMu, as commit reads it.
func settingsPart(a *App) string {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	return string(a.helloSettings(a.r()))
}

// helloPart is what commit compares to decide on a hello: the settings part and the users part.
func helloPart(a *App) string {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	return string(a.helloSettings(a.r())) + string(usersPart(a.r().cfg))
}

// liveRouterKeys are the keys of a hello router that the settings do not make.
var liveRouterKeys = []string{"srcs", "dsts", "at", "savedAt", "tally", "status", "via", "protected", "protectBy", "protectAt"}

// stripLive takes the live parts and the four lists out of a decoded hello.
func stripLive(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "history")
	delete(m, "more")
	cfg, _ := m["cfg"].(map[string]any)
	for _, k := range listKinds {
		delete(cfg, k)
	}
	routers, _ := m["routers"].([]any)
	for _, r := range routers {
		for _, k := range liveRouterKeys {
			delete(r.(map[string]any), k)
		}
	}
	return m
}

// helloSettings stays in step with the hello: with the live parts and the lists taken out of both, they are equal.
// A new live field in the hello router fails here until it is in liveRouterKeys and helloRouters sets it apart.
func TestHelloSettingsMatchesHello(t *testing.T) {
	a := userApp(t, false)
	lifeCommit(t, a, func(cfg *config.Config) {
		cfg.Routers = append(cfg.Routers, moreRouter("B", "Second", "127.0.0.1:2", 2))
		cfg.FilterSets = []config.FilterSet{{Name: "Set"}}
		cfg.Bookmarks = []config.Bookmark{{URL: "https://example.com/", Label: "Docs"}}
	})
	a.mu.Lock()
	a.firstUnit().router.srcNames[1] = "CAM 2"
	full := a.hello(a.readHello())
	a.mu.Unlock()
	part := []byte(settingsPart(a))
	if got, want := stripLive(t, part), stripLive(t, full); !reflect.DeepEqual(got, want) {
		gb, _ := json.Marshal(got)
		wb, _ := json.Marshal(want)
		t.Fatalf("settings part\n%s\nhello\n%s", gb, wb)
	}
	var m map[string]any
	if err := json.Unmarshal(part, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range listKinds {
		if v := m["cfg"].(map[string]any)[k]; v != nil {
			t.Errorf("settings part has %s: %v", k, v)
		}
	}
}

// The settings part reads no unit, so new names and tally between two commits with no change send no hello.
func TestCommitWithNoChangeSendsNoHello(t *testing.T) {
	a := userApp(t, false)
	f := newFakeRouter(t, a)
	w := watcher(a, "10.0.0.2")
	w()
	for i := range 2 {
		a.mu.Lock()
		a.firstUnit().router.srcNames[1] = []string{"CAM 2", "CAM TWO"}[i]
		a.mu.Unlock()
		f.seed(3, 1, i+1)
		a.onUnitMsg(a.firstUnit(), swp08.ExtConnected(0, 0, 3, i+1))
		endBurst(a)
		lifeCommit(t, a, func(*config.Config) {})
		got := w()
		if n := countKind(got, "hello") + countLists(got); n != 0 {
			t.Fatalf("commit %d with no change sent %d hello or list messages", i+1, n)
		}
		if n := countKind(got, "lockState"); n != 1 {
			t.Fatalf("commit %d sent %d lockState messages, want 1", i+1, n)
		}
	}
}

// A commit that turns a page lock on tells every open page.
func TestCommitLocksChangeSyncsAccess(t *testing.T) {
	a := userApp(t, false)
	w1, w2 := watcher(a, "10.0.0.2"), watcher(a, "10.0.0.3")
	w1()
	w2()
	lifeCommit(t, a, func(cfg *config.Config) { cfg.Locks.Main = true })
	for i, w := range []func() []map[string]any{w1, w2} {
		if n := countKind(w(), "lockState"); n != 1 {
			t.Fatalf("page %d got %d lockState messages, want 1", i+1, n)
		}
	}
}

// A commit that ticks Never sign out gives the page its token in the same commit.
func TestCommitPromotesTabTokenAndTellsThePage(t *testing.T) {
	a := userApp(t, false)
	c := &client{ip: "10.0.0.1"}
	next := registerAll(a, c)
	if err := a.UserUnlock(c, "1234"); err != nil {
		t.Fatal(err)
	}
	tok := a.issueSessionTab(c, true)
	a.mu.Lock()
	held := c.u.tokenMu()
	a.mu.Unlock()
	if tok == "" || held != tok {
		t.Fatalf("the connection holds %q, not its tab token %q", held, tok)
	}
	next()
	lifeCommit(t, a, func(cfg *config.Config) {
		for i := range cfg.Users {
			if cfg.Users[i].Name == "Ana" {
				cfg.Users[i].Persistent = true
			}
		}
	})
	var sess []map[string]any
	for _, m := range next() {
		if m["t"] == "session" {
			sess = append(sess, m)
		}
	}
	if len(sess) != 1 || sess[0]["token"] != tok {
		t.Fatalf("session messages %v, want one with the promoted token", sess)
	}
	a.mu.Lock()
	pending := len(a.promoted)
	a.mu.Unlock()
	if pending != 0 {
		t.Fatalf("App.promoted holds %d tokens after the commit", pending)
	}
}

// An own PIN change sends a hello only when the PIN length changed; the access sync runs both times.
func TestOwnPinHelloOnlyWhenHelloChanges(t *testing.T) {
	a := userApp(t, true)
	c, nextC := signedIn(t, a, "10.0.0.1", "1234")
	w := watcher(a, "10.0.0.2")
	before := settingsPart(a)
	nextC()
	w()
	if err := a.UserSetPin(c, "1234", "5678"); err != nil {
		t.Fatal(err)
	}
	got := w()
	if n := countKind(got, "hello"); n != 0 {
		t.Fatalf("same-length PIN change sent %d hellos", n)
	}
	if countKind(got, "lockState") != 1 {
		t.Fatal("same-length PIN change sent no lockState")
	}
	if settingsPart(a) != before {
		t.Fatal("the settings part changed with a same-length PIN change")
	}
	if c.userID() == "" {
		t.Fatal("the page that changed its PIN is signed out")
	}
	if err := a.UserSetPin(c, "5678", "123456"); err != nil {
		t.Fatal(err)
	}
	if n := countKind(w(), "hello"); n != 1 {
		t.Fatalf("PIN length change sent %d hellos, want 1", n)
	}
	if settingsPart(a) == before {
		t.Fatal("the settings part did not change with the PIN length")
	}
}

// A profile save sends no hello. The owner gets its profile from the access sync.
func TestProfileSaveLeavesHelloAlone(t *testing.T) {
	a := userApp(t, false)
	c, nextC := signedIn(t, a, "10.0.0.1", "1234") // Ana
	w := watcher(a, "10.0.0.2")
	before := settingsPart(a)
	nextC()
	w()
	if _, err := a.ProfileSave(c, profileReq{Name: "Ana", FilterSets: []config.FilterSet{{Name: "Mine"}}}); err != nil {
		t.Fatal(err)
	}
	if settingsPart(a) != before {
		t.Fatal("a profile save changed the settings part")
	}
	if n := countKind(w(), "hello"); n != 0 {
		t.Fatalf("profile save sent %d hellos to another page", n)
	}
	if n := countKind(nextC(), "profile"); n != 1 {
		t.Fatalf("profile save sent the owner %d profile messages, want 1", n)
	}
}

// API clients are in the users part, so an own client save or delete sends a hello. The settings part stays the same.
func TestOwnClientSaveSendsHello(t *testing.T) {
	a, _, c, _ := ownClientApp(t)
	w := watcher(a, "10.0.0.2")
	before := settingsPart(a)
	w()
	if err := a.SaveOwnClient(c, myClientReq{Name: "Ana desk", Scopes: []string{config.ScopeTake}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.r().cfg.FindAPIClient("Ana desk"); !ok {
		t.Fatal("no client saved")
	}
	got := w()
	if n := countKind(got, "hello"); n != 1 {
		t.Fatalf("own client save sent %d hellos, want 1", n)
	}
	if n := countKind(got, "lockState"); n != 1 {
		t.Fatalf("own client save sent %d lockState messages, want 1", n)
	}
	if err := a.DeleteOwnClient(c, "Ana desk"); err != nil {
		t.Fatal(err)
	}
	if n := countKind(w(), "hello"); n != 1 {
		t.Fatalf("own client delete sent %d hellos, want 1", n)
	}
	if settingsPart(a) != before {
		t.Fatal("the settings part changed with an API client save")
	}
}

// An import that changes only Everyone's presets sends a presets message and no hello.
func TestImportOfPresetsOnlySendsPresets(t *testing.T) {
	a, c, tok := importApp(t)
	lifeCommit(t, a, func(cfg *config.Config) { cfg.Presets = []config.Preset{showPreset(*cfg, "Show", "MON 4")} })
	file := exported(t, a, tok, exportReq{Categories: []string{catPresets}})
	lifeCommit(t, a, func(cfg *config.Config) { cfg.Presets[0].Name = "Show live" })
	grantRecheck(a, c)
	w := watcher(a, "10.0.0.2")
	w()
	applied(t, postApply(t, a, tok, file, importReq{Mode: importAdd}))
	if p := a.r().cfg.Presets; len(p) != 1 || p[0].Name != "Show" {
		t.Fatalf("after import: %+v", p)
	}
	got := w()
	if countKind(got, "hello") != 0 || countKind(got, "presets") != 1 {
		t.Fatalf("import sent %d hellos and %d presets messages; want 0 and 1", countKind(got, "hello"), countKind(got, "presets"))
	}
}

// A Broken check that changes only Everyone's presets sends a presets message and no hello.
func TestBrokenCheckOfPresetsOnlySendsPresets(t *testing.T) {
	a := brokenApp(t)
	w := watcher(a, "10.0.0.2")
	w()
	gone := with(checkSrcs, 2, "")
	readNames(a, gone, checkDsts)
	readNames(a, gone, checkDsts)
	if p := studio(t, a); len(p.Broken) != 1 {
		t.Fatalf("the preset is not Broken: %+v", p)
	}
	got := w()
	if countKind(got, "hello") != 0 || countKind(got, "presets") != 1 {
		t.Fatalf("Broken check sent %d hellos and %d presets messages; want 0 and 1", countKind(got, "hello"), countKind(got, "presets"))
	}
}

// A list save connects no router again and cuts no take.
func TestListSaveCutsNoTake(t *testing.T) {
	a := newTestApp(t)
	f := newFakeRouter(t, a)
	f.seed(5, 1, 0, 1, 2)
	f.ignore[5] = true // the connects go out and nobody answers
	done := runTake(a, routeReq{ID: 1, Src: 7, Dst: 5, Levels: []int{1, 2}})
	waitFor(t, "the take to register", func() bool {
		a.mu.Lock()
		registered := len(a.firstUnit().waiters) == 1
		a.mu.Unlock()
		return registered && f.cmds(swp08.CmdExtConnect) >= 2
	})
	a.mu.Lock()
	state := a.firstUnit().router
	a.mu.Unlock()
	lifeCommit(t, a, func(cfg *config.Config) {
		cfg.FilterSets = []config.FilterSet{{Name: "Set"}}
		cfg.Presets = []config.Preset{{Name: "P", Items: []config.PresetItem{{Src: cfg.SourceRef(1, ""), Dsts: []config.Ref{cfg.DestinationRef(2, "")}}}}}
		cfg.Bookmarks = []config.Bookmark{{URL: "https://example.com/", Label: "Docs"}}
	})
	a.mu.Lock()
	waiting, same := len(a.firstUnit().waiters), a.firstUnit().router == state
	a.mu.Unlock()
	if waiting != 1 || !same {
		t.Fatalf("after a list save: %d waiters, same router state %v", waiting, same)
	}
	select {
	case <-done:
		t.Fatal("the list save ended the take")
	default:
	}
	changeRouter(t, a)
	waitDone(t, done, a.firstUnit().routeTimeout/2)
}

// callerRow is one caller of commit and what a watching Guest page gets from it.
type callerRow struct {
	name                   string
	run                    func(t *testing.T) *App // sets up, registers the watcher as w, then runs the caller
	hello, lists, lockStat int
}

// Each caller of commit and the hello, list and lockState messages that a watching page gets. A hello goes exactly
// when the settings part or the users part changed.
func TestCommitCallers(t *testing.T) {
	var w func() []map[string]any
	var before string
	watch := func(a *App) {
		w = watcher(a, "10.0.0.50")
		before = helloPart(a)
		w()
	}
	ada := func(t *testing.T, a *App) *client {
		c, _ := signedIn(t, a, "10.0.0.9", "2468")
		grantRecheck(a, c)
		return c
	}
	rows := []callerRow{
		{"one Save of a hello field", func(t *testing.T) *App {
			a := userApp(t, false)
			c := ada(t, a)
			watch(a)
			mustSave(t, a, c, map[string]any{"hiddenDsts": "Studio B"})
			return a
		}, 1, 0, 1},
		{"filter sets", func(t *testing.T) *App {
			a := userApp(t, false)
			c := ada(t, a)
			watch(a)
			must(t, a.SaveFilterSets(c, []config.FilterSet{{Name: "Set"}}))
			return a
		}, 0, 1, 1},
		{"presets", func(t *testing.T) *App {
			a := userApp(t, false)
			c := ada(t, a)
			cfg := a.r().cfg
			watch(a)
			must(t, a.SavePresets(c, []config.Preset{{Name: "P", Items: []config.PresetItem{{Src: cfg.SourceRef(1, ""), Dsts: []config.Ref{cfg.DestinationRef(2, "")}}}}}))
			return a
		}, 0, 1, 1},
		{"bookmarks", func(t *testing.T) *App {
			a := userApp(t, false)
			c := ada(t, a)
			watch(a)
			must(t, a.SaveBookmarks(c, []config.Bookmark{{URL: "https://example.com/", Label: "Docs"}}))
			return a
		}, 0, 1, 1},
		{"preset keys", func(t *testing.T) *App {
			a := userApp(t, false)
			c := ada(t, a)
			must(t, a.SavePresets(c, []config.Preset{testPreset("P")}))
			watch(a)
			must(t, a.SavePresetKeys(c, []config.PresetKey{{Key: 5, Preset: "preset:global:" + a.r().cfg.Presets[0].ID}}))
			return a
		}, 0, 1, 1},
		{"tie lines", func(t *testing.T) *App {
			a, _, _, u := twoRouterFiles(t)
			c := adminClient(t, a)
			watch(a)
			tie := config.TieLine{Name: "TIE 3", From: config.Ref{Router: a.firstUnit().uid(), N: 1}, To: config.Ref{Router: u.uid(), N: 1}}
			must(t, a.SaveTieLines(c, []config.TieLine{tie}))
			return a
		}, 0, 1, 1},
		{"profile", func(t *testing.T) *App {
			a := userApp(t, false)
			c, _ := signedIn(t, a, "10.0.0.1", "1234")
			watch(a)
			_, err := a.ProfileSave(c, profileReq{Name: "Ana", FilterSets: []config.FilterSet{{Name: "Mine"}}})
			must(t, err)
			return a
		}, 0, 0, 1},
		{"browser copy", func(t *testing.T) *App {
			a := userApp(t, false)
			c, _ := signedIn(t, a, "10.0.0.1", "1234")
			watch(a)
			must(t, a.BrowserCopy(c, profileReq{FilterSets: []config.FilterSet{{Name: "Mine"}}}))
			return a
		}, 0, 0, 1},
		{"own PIN, same length", func(t *testing.T) *App {
			a := userApp(t, false)
			c, _ := signedIn(t, a, "10.0.0.1", "1234")
			watch(a)
			must(t, a.UserSetPin(c, "1234", "5678"))
			return a
		}, 0, 0, 1},
		{"own PIN, new length", func(t *testing.T) *App {
			a := userApp(t, false)
			c, _ := signedIn(t, a, "10.0.0.1", "1234")
			watch(a)
			must(t, a.UserSetPin(c, "1234", "12345"))
			return a
		}, 1, 0, 1},
		{"own API client", func(t *testing.T) *App {
			a, _, c, _ := ownClientApp(t)
			watch(a)
			must(t, a.SaveOwnClient(c, myClientReq{Name: "Ana desk", Scopes: []string{config.ScopeTake}}))
			return a
		}, 1, 0, 1},
		{"Everyone's presets from a Broken check", func(t *testing.T) *App {
			a := brokenApp(t)
			watch(a)
			gone := with(checkSrcs, 2, "")
			readNames(a, gone, checkDsts)
			readNames(a, gone, checkDsts)
			return a
		}, 0, 1, 1},
		{"setup Router step", func(t *testing.T) *App {
			a := setupApp(t)
			c := &client{ip: "10.0.0.1"}
			registerAll(a, c)
			must(t, a.setupClaim(c, false, ""))
			watch(a)
			must(t, a.setupRouter(c, "127.0.0.1:2"))
			if _, err := os.Stat(a.cfgPath); !os.IsNotExist(err) {
				t.Fatalf("the Router step wrote the file: %v", err)
			}
			return a
		}, 1, 0, 1},
		{"setup drop puts the address back", func(t *testing.T) *App {
			a := setupApp(t)
			c := &client{ip: "10.0.0.1"}
			registerAll(a, c)
			must(t, a.setupClaim(c, false, ""))
			must(t, a.setupRouter(c, "127.0.0.1:2"))
			watch(a)
			a.cfgMu.Lock()
			a.setupDropLocked()
			a.cfgMu.Unlock()
			if got := a.r().cfg.DefaultRouter().Address; got != "127.0.0.1:1" {
				t.Fatalf("the router address is %q after the drop", got)
			}
			return a
		}, 1, 0, 1},
		{"setup Finish", func(t *testing.T) *App {
			a := setupApp(t)
			c := &client{ip: "10.0.0.1"}
			registerAll(a, c)
			must(t, a.setupClaim(c, false, ""))
			watch(a)
			_, err := a.setupFinish(c, setupReq{Name: "Ada", Pin: "2468", Title: "Studio Ultrix",
				Router: "127.0.0.1:2", Levels: 4, LevelNumbering: "0", FireMode: "native", SalvoGroup: 120, Preset: "secured"})
			must(t, err)
			return a
		}, 1, 0, 1},
		{"panel client", func(t *testing.T) *App {
			a := userApp(t, false)
			p, err := a.panels.create(Panel{Name: "Desk", Owner: idOf(a, "Ada"), Acts: panelActsAPI, Slug: "desk", Rows: 1, Cols: 1})
			must(t, err)
			watch(a)
			must(t, a.putPanelClient(sodeActor, p.ID, &config.Rights{}, nil))
			return a
		}, 1, 0, 1},
		{"panel networks", func(t *testing.T) *App {
			a, _, cy, id := keyedPanel(t)
			watch(a)
			if rec := putNetworks(a, cy, id, `["10.1.0.0/16"]`); rec.Code != 200 {
				t.Fatalf("networks: %d %s", rec.Code, rec.Body)
			}
			return a
		}, 1, 0, 1},
		{"own import of own presets", func(t *testing.T) *App {
			a, tok := ownApp(t)
			ownSetup(t, a)
			file := ownExported(t, a, tok, exportReq{Categories: []string{catPresets}})
			setProfile(t, a, "Ana", config.Profile{})
			watch(a)
			ownApplied(t, a, tok, file, importReq{Mode: importAdd})
			if len(profileOf(t, a, "Ana").Presets) == 0 {
				t.Fatal("the own import added no preset")
			}
			return a
		}, 0, 0, 1},
		{"inbox accept", func(t *testing.T) *App {
			a, ana, bo := inboxApp(t)
			show := mePreset("Show", 1, 2)
			setProfile(t, a, "Ana", config.Profile{Presets: []config.Preset{show}})
			k := sendOne(t, a, ana, inboxReq{To: []string{"Bo"}, Presets: []cardPresetReq{{Scope: scopeMe, ID: show.ID}}})
			watch(a)
			_, failed, _, err := a.AcceptCard(bo, k.ID, importReq{})
			if err != nil || failed != nil {
				t.Fatalf("accept: %v %v", err, failed)
			}
			return a
		}, 0, 0, 1},
		{"own swap", func(t *testing.T) *App {
			a := userApp(t, false)
			c, _ := signedIn(t, a, "10.0.0.1", "1234")
			setProfile(t, a, "Ana", config.Profile{Presets: []config.Preset{mePreset("Show", 1, 2)}})
			req := swapReq{Router: a.firstUnit().uid(), Side: config.MissingDestination, From: 2, To: 3, Mine: true}
			items, err := a.swapList(c, req)
			must(t, err)
			for _, it := range items {
				req.Items = append(req.Items, it.ID)
			}
			watch(a)
			if n, err := a.swapMine(c, req); err != nil || n != 1 {
				t.Fatalf("swapMine: %d %v", n, err)
			}
			return a
		}, 0, 0, 1},
		{"import of Everyone's presets", func(t *testing.T) *App {
			a, c, tok := importApp(t)
			lifeCommit(t, a, func(cfg *config.Config) { cfg.Presets = []config.Preset{showPreset(*cfg, "Show", "MON 4")} })
			file := exported(t, a, tok, exportReq{Categories: []string{catPresets}})
			lifeCommit(t, a, func(cfg *config.Config) { cfg.Presets[0].Name = "Show live" })
			grantRecheck(a, c)
			watch(a)
			applied(t, postApply(t, a, tok, file, importReq{Mode: importAdd}))
			return a
		}, 0, 1, 1},
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			a := r.run(t)
			got := w()
			if h, l, k := countKind(got, "hello"), countLists(got), countKind(got, "lockState"); h != r.hello || l != r.lists || k != r.lockStat {
				t.Fatalf("hello %d, lists %d, lockState %d; want %d, %d, %d", h, l, k, r.hello, r.lists, r.lockStat)
			}
			if changed := helloPart(a) != before; changed != (r.hello == 1) {
				t.Fatalf("settings or users part changed %v, hello %d", changed, r.hello)
			}
		})
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// A one Save that changes only the users part sends a hello. The Users editor of each other Administrator reads
// usersList again on a hello, so it does not keep old values. The hello still carries no user record.
func TestUsersPartSaveSendsHello(t *testing.T) {
	for _, tc := range []struct {
		name string
		kv   func(a *App) map[string]any
	}{
		{"user role", func(a *App) map[string]any {
			return map[string]any{"user/" + idOf(a, "Ana") + "/role": config.RoleTrusted}
		}},
		{"user persistent", func(a *App) map[string]any {
			return map[string]any{"user/" + idOf(a, "Ana") + "/persistent": true}
		}},
		{"API client scopes", func(*App) map[string]any {
			return map[string]any{"client/Desk/scopes": []string{config.ScopeNames}}
		}},
		{"Guest rights", func(*App) map[string]any {
			return map[string]any{"guestRights": config.Rights{Dsts: &[]config.Ref{}}}
		}},
		{"Guest API scopes", func(*App) map[string]any {
			return map[string]any{"guestApiScopes": []string{config.ScopeNames}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := userApp(t, false)
			lifeCommit(t, a, func(cfg *config.Config) {
				cfg.APIClients = append(cfg.APIClients, config.APIClient{Name: "Desk", Scopes: []string{config.ScopeTake}})
			})
			c := adminClient(t, a)
			_, other := signedIn(t, a, "10.0.0.8", "2468")
			before := settingsPart(a)
			other()
			mustSave(t, a, c, tc.kv(a))
			if settingsPart(a) != before {
				t.Fatal("the settings part of the hello changed")
			}
			var hellos [][]byte
			for _, m := range other() {
				if m["t"] == "hello" {
					b, _ := json.Marshal(m)
					hellos = append(hellos, b)
				}
			}
			if len(hellos) != 1 {
				t.Fatalf("the other Administrator got %d hellos, want 1", len(hellos))
			}
			var h struct {
				Cfg map[string]any `json:"cfg"`
			}
			if err := json.Unmarshal(hellos[0], &h); err != nil {
				t.Fatal(err)
			}
			if h.Cfg["users"] != nil {
				t.Fatalf("the hello carries users: %v", h.Cfg["users"])
			}
		})
	}
}
