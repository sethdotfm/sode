package app

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

func readDirectory(a *App, peer string) *httptest.ResponseRecorder {
	return apiDoFrom(a, peer, "GET", "/api/v1/public-panels", "", nil)
}

func directoryOf(t *testing.T, a *App, peer string) []map[string]any {
	t.Helper()
	rec := readDirectory(a, peer)
	if rec.Code != 200 {
		t.Fatalf("directory: %d %s", rec.Code, rec.Body.String())
	}
	body := apiBody(t, rec)
	if len(body) != 1 {
		t.Errorf("the answer has more than the list: %s", rec.Body.String())
	}
	out := []map[string]any{}
	for _, p := range body["panels"].([]any) {
		out = append(out, p.(map[string]any))
	}
	return out
}

func directoryIDs(t *testing.T, a *App, peer string) []string {
	t.Helper()
	ids := []string{}
	for _, p := range directoryOf(t, a, peer) {
		ids = append(ids, p["id"].(string))
	}
	slices.Sort(ids)
	return ids
}

func sortedIDs(ids ...string) []string {
	slices.Sort(ids)
	return ids
}

func TestDirectoryListsOnlyPublicPanels(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	one := makePanel(t, a, cy, publicPanel+`}`)
	two := makePanel(t, a, cy, `{"name":"Grid","type":"grid","acts":"public"}`)
	for _, body := range []string{`{"name":"S","share":{"mode":"everyone"}}`, apiPanel + `}`, `{"name":"B","acts":"both"}`} {
		makePanel(t, a, cy, body)
	}
	if got := directoryIDs(t, a, apiPeer); !slices.Equal(got, sortedIDs(one, two)) {
		t.Fatalf("listed %v, want %v", got, sortedIDs(one, two))
	}
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+one, cy, `{"name":"Lobby"}`); rec.Code != 200 {
		t.Fatalf("leave Public: %d %s", rec.Code, rec.Body.String())
	}
	if got := directoryIDs(t, a, apiPeer); !slices.Equal(got, []string{two}) {
		t.Fatalf("after leaving Public: %v", got)
	}
}

// An address that a panel would refuse gets the answer of a Sode with no such panel.
func TestDirectoryLeavesOutWhatTheCallerCannotOpen(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	none := readDirectory(a, apiPeer).Body.String()
	id := makePanel(t, a, cy, publicPanel+`}`)
	if rec := putNetworks(a, cy, id, `["10.0.0.0/8"]`); rec.Code != 200 {
		t.Fatalf("networks: %d %s", rec.Code, rec.Body.String())
	}
	if got := readDirectory(a, apiPeer).Body.String(); got != none {
		t.Errorf("outside the networks: %s, want %s", got, none)
	}
	if got := directoryIDs(t, a, "10.1.2.3:5000"); !slices.Equal(got, []string{id}) {
		t.Errorf("inside the networks: %v", got)
	}

	setPublicPanels(t, a, false)
	if got := readDirectory(a, "10.1.2.3:5000").Body.String(); got != none {
		t.Errorf("with Public panels allowed off: %s", got)
	}
	setPublicPanels(t, a, true)

	cfg := a.r().cfg
	cfg.APIClients = slices.DeleteFunc(slices.Clone(cfg.APIClients), func(c config.APIClient) bool { return c.Panel == id })
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if got := readDirectory(a, "10.1.2.3:5000").Body.String(); got != none {
		t.Errorf("with no client: %s", got)
	}
}

func TestHiddenPanelLeavesTheDirectoryAndStillOpens(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	none := readDirectory(a, apiPeer).Body.String()
	id := makePanel(t, a, cy, publicPanel+`,"slug":"lobby","hideFromDirectory":true}`)
	if got := readDirectory(a, apiPeer).Body.String(); got != none {
		t.Fatalf("a hidden panel shows: %s", got)
	}
	for _, ref := range []string{id, "lobby"} {
		if rec := askPublic(a, apiPeer, ref); rec.Code != 201 {
			t.Errorf("open %s: %d %s", ref, rec.Code, rec.Body.String())
		}
	}
	// A client that does not know the setting saves the panel: it stays hidden.
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, cy, publicPanel+`}`); rec.Code != 200 || apiBody(t, rec)["hideFromDirectory"] != true {
		t.Fatalf("a save without the setting: %d %s", rec.Code, rec.Body.String())
	}
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, cy, publicPanel+`,"hideFromDirectory":false}`); rec.Code != 200 || apiBody(t, rec)["hideFromDirectory"] != false {
		t.Fatalf("show it: %d %s", rec.Code, rec.Body.String())
	}
	if got := directoryIDs(t, a, apiPeer); !slices.Equal(got, []string{id}) {
		t.Fatalf("shown again: %v", got)
	}
}

// Each field of a tile is named here, so a new field in the answer needs a decision.
func TestDirectorySaysOnlyWhatATileNeeds(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	makePanel(t, a, cy, `{"name":"Lobby","acts":"public","slug":"front","share":{"mode":"named","users":["Bo"]},"rows":2,"cols":3,"future":"zebra",
		"settings":{"kiosk":true,"wake":true,"fullscreen":false,"mode":"instant","fixedDests":[{"n":2}],"note":"zebra"},
		"pages":[{"name":"zebra","enabled":true,"cells":[
			{"r":1,"c":1,"kind":"source","n":1,"caption":"zebra"},
			{"r":1,"c":2,"cs":2,"kind":"take","caption":"zebra"},
			{"r":2,"c":1,"kind":"preset","scope":"everyone","name":"zebra"},
			{"r":2,"c":2,"kind":"preset"},
			{"r":2,"c":3,"kind":"zebra"}]}]}`)
	raw := readDirectory(a, apiPeer).Body.String()
	for _, word := range []string{"zebra", "Cy", "Bo", "front", "Panel p-", "owner", "share", "client", "fixedDests", "caption", "hide"} {
		if strings.Contains(raw, word) {
			t.Errorf("the answer has %q: %s", word, raw)
		}
	}
	keys := func(m map[string]any) []string {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		return sortedIDs(ks...)
	}
	p := directoryOf(t, a, apiPeer)[0]
	if got := keys(p); !slices.Equal(got, []string{"cols", "id", "name", "picture", "rows", "settings", "type"}) {
		t.Errorf("fields %v", got)
	}
	if got := keys(p["settings"].(map[string]any)); !slices.Equal(got, []string{"cellShape", "kiosk", "mode", "wake"}) {
		t.Errorf("settings %v", got)
	}
	pic := p["picture"].([]any)
	if len(pic) != 3 {
		t.Fatalf("picture %v, want the 3 cells that a page draws", pic)
	}
	if got := keys(pic[1].(map[string]any)); !slices.Equal(got, []string{"c", "cs", "kind", "r"}) {
		t.Errorf("cell fields %v", got)
	}
}

func TestDirectoryGridTileHasCountsOnly(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	makePanel(t, a, cy, `{"name":"Grid","type":"grid","acts":"public","sources":{"members":[{"n":1},{"n":2}]},"destinations":{"members":"all"}}`)
	p := directoryOf(t, a, apiPeer)[0]
	src, dst := p["sources"].(map[string]any), p["destinations"].(map[string]any)
	if len(src) != 1 || src["count"] != 2.0 || len(dst) != 0 {
		t.Errorf("edges %v and %v", src, dst)
	}
}

// A page that shows the directory must not use up the asks that open a panel, and the other way round.
func TestDirectoryHasItsOwnLimit(t *testing.T) {
	a, _ := clientApp(t)
	cfg := a.r().cfg
	cfg.API.RateLimit = 0
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, publicPanel+`}`)
	for i := range directoryMax {
		if rec := readDirectory(a, apiPeer); rec.Code != 200 {
			t.Fatalf("read %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	over := readDirectory(a, apiPeer)
	wantErr(t, over, 429, "rate_limited")
	if over.Header().Get("Retry-After") == "" {
		t.Error("no Retry-After")
	}
	for i := range publicAskMax {
		if rec := askPublic(a, apiPeer, id); rec.Code != 201 {
			t.Fatalf("ask %d after the directory's limit: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	wantErr(t, askPublic(a, apiPeer, id), 429, "rate_limited")
	if rec := readDirectory(a, "10.9.9.9:5000"); rec.Code != 200 {
		t.Errorf("another address: %d", rec.Code)
	}
}

func TestDirectoryFollowsALowerAPIRateLimit(t *testing.T) {
	a, _ := clientApp(t)
	cfg := a.r().cfg
	cfg.API.RateLimit = 10
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		if rec := readDirectory(a, apiPeer); rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
	}
	wantErr(t, readDirectory(a, apiPeer), 429, "rate_limited")
}

// No key, no file and no log row, however often anyone reads it.
func TestDirectoryLeavesNoTrace(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, publicPanel+`}`)
	a.keys.save()
	files := func() string {
		var out strings.Builder
		filepath.WalkDir(filepath.Dir(a.keys.path), func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				b, _ := os.ReadFile(p)
				out.WriteString(p + "\n" + string(b) + "\n")
			}
			return nil
		})
		return out.String()
	}
	before, keys := files(), len(a.keys.list())
	for range 5 {
		readDirectory(a, apiPeer)
	}
	if files() != before {
		t.Error("a read changed a file")
	}
	if n := len(a.keys.list()); n != keys {
		t.Errorf("%d keys, want %d", n, keys)
	}
	if len(a.public.recs) != 0 {
		t.Errorf("a read made a Public key for %s", id)
	}
}

func TestHideFromDirectoryGoesWithThePanelNotItsLayout(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	hiddenID := makePanel(t, a, cy, publicPanel+`,"hideFromDirectory":true}`)
	shownID := makePanel(t, a, cy, publicPanel+`}`)

	rec := apiSend(a, "POST", "/api/v1/panels/"+hiddenID+"/copy", cy, "")
	if rec.Code != 201 || apiBody(t, rec)["hideFromDirectory"] != true {
		t.Errorf("a copy of a hidden panel: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range []struct {
		from, to string
		hidden   bool
	}{{shownID, hiddenID, true}, {hiddenID, shownID, false}} {
		if rec := apiSend(a, "POST", "/api/v1/panels/"+c.from+"/push", cy, `{"targets":["`+c.to+`"]}`); rec.Code != 200 {
			t.Fatalf("push: %d %s", rec.Code, rec.Body.String())
		}
		if p, _ := a.panels.Get(c.to); p.hidden() != c.hidden {
			t.Errorf("after a Push hidden is %v, want %v", p.hidden(), c.hidden)
		}
		if _, planted := layoutOf(mustPanel(t, a, c.to)).Extra["hideFromDirectory"]; planted {
			t.Error("a layout carries the setting")
		}
	}
}

func mustPanel(t *testing.T, a *App, id string) Panel {
	t.Helper()
	p, ok := a.panels.Get(id)
	if !ok {
		t.Fatalf("no panel %s", id)
	}
	return p
}

func TestHideFromDirectoryExportAndImport(t *testing.T) {
	a, c, tok := importApp(t)
	yes := true
	p, err := a.panels.create(Panel{Name: "Desk", Owner: userID(t, a, "Ana"), Rows: 1, Cols: 1, HideFromDirectory: &yes})
	if err != nil {
		t.Fatal(err)
	}
	file := exported(t, a, tok, exportReq{Categories: []string{catPanels}})
	p.HideFromDirectory, p.Cols = nil, 2
	if _, err := a.panels.replace(p); err != nil {
		t.Fatal(err)
	}
	grantRecheck(a, c)
	applied(t, postApply(t, a, tok, file, importReq{Mode: importAdd}))
	if got := mustPanel(t, a, p.ID); got.Cols != 1 || got.hidden() {
		t.Errorf("Use new changed the live panel's setting: %+v", got)
	}
	if _, err := a.panels.delete(p.ID); err != nil {
		t.Fatal(err)
	}
	applied(t, postApply(t, a, tok, file, importReq{Mode: importAdd}))
	if got := mustPanel(t, a, p.ID); !got.hidden() {
		t.Error("a panel that the import adds lost the setting")
	}
}

// `public` was a valid short name before /panels/public was a page.
func TestStoredPublicShortNameIsDroppedAndThePanelLoads(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	if err := os.Mkdir(filepath.Join(dir, "panels"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "panels", "p-0123abcd.yaml"), []byte("id: p-0123abcd\nname: Lobby\nslug: public\nacts: public\nrows: 1\ncols: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := loadPanels(cfg)
	p, ok := s.Get("p-0123abcd")
	if !ok || p.Slug != "" || p.Name != "Lobby" || p.Acts != panelActsPublic || p.hidden() {
		t.Fatalf("loaded %v %+v", ok, p)
	}
	if text := strings.Join(s.problems(), "\n"); !strings.Contains(text, "/panels/p-0123abcd") {
		t.Errorf("the problems do not give the link that works: %q", text)
	}
}

func TestImportDropsThePublicShortName(t *testing.T) {
	a, _, tok := importApp(t)
	p, err := a.panels.create(Panel{Name: "Desk", Owner: userID(t, a, "Ana"), Slug: "publix", Rows: 1, Cols: 1})
	if err != nil {
		t.Fatal(err)
	}
	file := exported(t, a, tok, exportReq{Categories: []string{catPanels}})
	files := map[string]string{}
	for name, b := range unzipAll(t, file) {
		files[name] = strings.ReplaceAll(string(b), "slug: publix", "slug: public")
	}
	if _, err := a.panels.delete(p.ID); err != nil {
		t.Fatal(err)
	}
	res := applied(t, postApply(t, a, tok, zipOf(t, files), importReq{Mode: importAdd}))
	if got, ok := a.panels.Get(p.ID); len(res.Failed) != 0 || !ok || got.Slug != "" {
		t.Fatalf("failed %v, panel %v %+v", res.Failed, ok, got)
	}
}
