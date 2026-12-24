package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

func artDefaultList(t *testing.T, a *App, key string) []any {
	t.Helper()
	rec := apiDo(a, "GET", "/api/v1/default-artwork", key, nil)
	if rec.Code != 200 {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}
	return apiBody(t, rec)["defaults"].([]any)
}

func TestArtDefaultNeedsATrustedUser(t *testing.T) {
	a := panelsApp(t)
	ana, cy := userKey(t, a, "Ana"), userKey(t, a, "Cy")
	set := `{"kind":"source","n":1,"art":"icon:camera","artB":"2","hideText":true}`

	wantErr(t, apiSend(a, "PUT", "/api/v1/default-artwork", ana, set), 403, "trusted_required")
	if rec := apiSend(a, "PUT", "/api/v1/default-artwork", cy, set); rec.Code != 200 {
		t.Fatalf("Trusted set: %d %s", rec.Code, rec.Body.String())
	}
	got := artDefaultList(t, a, ana)
	if len(got) != 1 {
		t.Fatalf("defaults %v", got)
	}
	if d := got[0].(map[string]any); d["name"] != "CAM 1" || d["art"] != "icon:camera" || d["artB"] != "2" || d["hideText"] != true {
		t.Fatalf("default %v", d)
	}

	clear := `{"kind":"source","n":1}`
	wantErr(t, apiSend(a, "DELETE", "/api/v1/default-artwork", ana, clear), 403, "trusted_required")
	wantErr(t, apiSend(a, "DELETE", "/api/v1/default-artwork", ana, `{"kind":"source","n":1,"pin":"1111"}`), 403, "trusted_required")
	// A PIN in the body opens nothing: only a Role does.
	wantErr(t, apiSend(a, "DELETE", "/api/v1/default-artwork", ana, `{"kind":"source","n":1,"pin":"9999"}`), 403, "trusted_required")
	if rec := apiSend(a, "DELETE", "/api/v1/default-artwork", cy, clear); rec.Code != 204 {
		t.Fatalf("Trusted clear: %d %s", rec.Code, rec.Body.String())
	}
	if got := artDefaultList(t, a, ana); len(got) != 0 {
		t.Fatalf("after clear %v", got)
	}
	wantErr(t, apiSend(a, "DELETE", "/api/v1/default-artwork", cy, clear), 404, "not_found")

	// The config already refuses a client named like a user.
	cfg := a.r().cfg
	cfg.APIClients[0].Scopes = append(cfg.APIClients[0].Scopes, config.ScopePanels, config.ScopePanelsManage)
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	wantErr(t, apiSend(a, "PUT", "/api/v1/default-artwork", botKey(t, a), strings.TrimSuffix(set, "}")+`,"pin":"9999"}`), 403, "user_required")
}

func TestArtDefaultValidation(t *testing.T) {
	a := panelsApp(t)
	cy := userKey(t, a, "Cy")
	for _, body := range []string{
		`{"kind":"source","art":"icon:camera"}`,
		`{"kind":"robot","n":1,"art":"icon:camera"}`,
		`{"kind":"preset","scope":"elsewhere","name":"X","art":"icon:camera"}`,
		`{"kind":"source","n":1}`,
		`{"kind":"source","n":1,"art":"https://example.com/x.png"}`,
		`{"kind":"source","n":1,"artB":"17"}`,
		`{"kind":"preset","scope":"me","name":"X","art":"icon:camera"}`,
	} {
		wantErr(t, apiSend(a, "PUT", "/api/v1/default-artwork", cy, body), 400, "bad_request")
	}
	wantErr(t, apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"source","n":1,"art":"d-00000000"}`), 404, "not_found")
}

func TestArtDefaultCopiesPanelImage(t *testing.T) {
	a := panelsApp(t)
	ana, cy, bo := userKey(t, a, "Ana"), userKey(t, a, "Cy"), userKey(t, a, "Bo")
	id := makePanel(t, a, ana, `{"name":"Art"}`)
	png := b64(t, tinyPNG)
	art := apiBody(t, apiSendRaw(a, "POST", "/api/v1/panels/"+id+"/artwork", ana, png))["id"].(string)

	wantErr(t, apiSend(a, "PUT", "/api/v1/default-artwork", bo, `{"kind":"destination","n":2,"art":"`+art+`","panel":"`+id+`"}`), 403, "trusted_required")
	rec := apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"destination","n":2,"art":"`+art+`","panel":"`+id+`"}`)
	if rec.Code != 200 {
		t.Fatalf("set: %d %s", rec.Code, rec.Body.String())
	}
	img, _ := apiBody(t, rec)["art"].(string)
	if !artDefaultIDRe.MatchString(img) {
		t.Fatalf("image id %q", img)
	}
	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+id, ana, ``); rec.Code != 204 {
		t.Fatalf("delete panel: %d", rec.Code)
	}
	got := apiDo(a, "GET", "/api/v1/default-artwork/images/"+img, bo, nil)
	if got.Code != 200 || !bytes.Equal(got.Body.Bytes(), png) || got.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("image: %d %q", got.Code, got.Header().Get("Content-Type"))
	}
	if !strings.Contains(got.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("csp %q", got.Header().Get("Content-Security-Policy"))
	}

	again := loadArtDefaults(a.cfgPath)
	if b, _, ok := again.image(img); !ok || !bytes.Equal(b, png) || len(again.list()) != 1 {
		t.Fatalf("reload: %v %d", ok, len(again.list()))
	}

	apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"destination","n":2,"art":"icon:tv"}`)
	if _, err := os.Stat(filepath.Join(filepath.Dir(a.cfgPath), artDefaultsDir, img)); !os.IsNotExist(err) {
		t.Fatalf("old image kept: %v", err)
	}
	wantErr(t, apiDo(a, "GET", "/api/v1/default-artwork/images/"+img, bo, nil), 404, "not_found")
}

func TestArtDefaultStoresTheSniffedType(t *testing.T) {
	a := panelsApp(t)
	ana, cy := userKey(t, a, "Ana"), userKey(t, a, "Cy")
	id := makePanel(t, a, ana, `{"name":"Art"}`)
	if !a.panels.putArtAs(id, PanelArt{ID: "a-0000000c", Type: "text/html"}, b64(t, tinyPNG)) {
		t.Fatal("seed")
	}
	rec := apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"source","n":1,"art":"a-0000000c","panel":"`+id+`"}`)
	if rec.Code != 200 {
		t.Fatalf("set: %d %s", rec.Code, rec.Body.String())
	}
	img := apiBody(t, rec)["art"].(string)
	if got := apiDo(a, "GET", "/api/v1/default-artwork/images/"+img, ana, nil).Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("served as %q", got)
	}
}

func TestArtDefaultLoadDropsBadEntries(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	file := `rev: 3
defaults:
  - {kind: source, router: r1, n: 1, name: CAM 1, art: icon:camera}
  - {kind: source, router: r1, n: 2, name: CAM 2, art: "https://example.com/x.png"}
  - {kind: source, router: r1, n: 3, name: CAM 3, art: icon:tv, artB: "99"}
  - {kind: preset, scope: me, name: Mine, art: icon:tv}
  - {kind: destination, router: r1, n: 1, name: MON, art: d-0000000a}
  - {kind: destination, router: r1, n: 2, name: MON 2, art: lib:0000000b}
images:
  - {id: d-0000000a, type: image/png, size: 4}
  - {id: d-0000000b, type: text/html, size: 4}
`
	if err := os.WriteFile(filepath.Join(dir, artDefaultsFile), []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}
	s := loadArtDefaults(cfgPath)
	var keys []string
	for _, d := range s.list() {
		keys = append(keys, d.key())
	}
	if got := strings.Join(keys, ","); got != "source/r1/1,destination/r1/1,destination/r1/2" {
		t.Fatalf("defaults %s", got)
	}
	if len(s.data.Images) != 1 || s.data.Images[0].ID != "d-0000000a" {
		t.Fatalf("images %v", s.data.Images)
	}
}

func TestArtDefaultHiddenFromHiddenKey(t *testing.T) {
	for _, vis := range []string{config.VisHidden, ""} {
		a, bot := viewApp(t, vis)
		setRole(t, a, "Ana", config.RoleTrusted)
		ana := userKey(t, a, "Ana")
		for _, body := range []string{
			`{"kind":"source","n":1,"art":"icon:camera"}`,
			`{"kind":"source","n":5,"art":"icon:lock"}`,
			`{"kind":"destination","n":7,"artB":"7"}`,
			`{"kind":"preset","scope":"everyone","name":"Secret mix","artB":"S"}`,
			`{"kind":"preset","scope":"everyone","name":"Studio A","artB":"A"}`,
		} {
			if rec := apiSend(a, "PUT", "/api/v1/default-artwork", ana, body); rec.Code != 200 {
				t.Fatalf("set %s: %d %s", body, rec.Code, rec.Body.String())
			}
		}
		cfg := a.r().cfg
		cfg.APIClients[0].Scopes = append(cfg.APIClients[0].Scopes, config.ScopePanels)
		if err := a.ApplyConfig(cfg); err != nil {
			t.Fatal(err)
		}
		want := 5
		if vis == config.VisHidden {
			want = 2
		}
		if got := artDefaultList(t, a, bot); len(got) != want {
			t.Errorf("%q: list %v", vis, got)
		}

		dst := 7
		if _, err := a.artDefaults.set(ArtDefault{Kind: artKindDst, Router: cfg.Routers[0].UID, N: &dst, Name: "SECRET DST"}, &artImage{b64(t, tinyPNG), "image/png"}); err != nil {
			t.Fatal(err)
		}
		img := a.artDefaults.list()[2].Art
		code := 200
		if vis == config.VisHidden {
			code = 404
		}
		if rec := apiDo(a, "GET", "/api/v1/default-artwork/images/"+img, bot, nil); rec.Code != code {
			t.Errorf("%q: image %d", vis, rec.Code)
		}
		id := makePanel(t, a, ana, `{"name":"Wall","share":{"mode":"everyone"},"cells":[{"kind":"source","n":1},{"kind":"destination","n":7}]}`)
		want = 2
		if vis == config.VisHidden {
			want = 1
		}
		if got := apiBody(t, apiDo(a, "GET", "/api/v1/panels/"+id, bot, nil))["artDefaults"].([]any); len(got) != want {
			t.Errorf("%q: panel read %v", vis, got)
		}
	}
}

func TestArtDefaultRidesPanelRead(t *testing.T) {
	a := panelsApp(t)
	ana, cy := userKey(t, a, "Ana"), userKey(t, a, "Cy")
	id := makePanel(t, a, ana, `{"name":"Wall","cells":[{"kind":"source","n":1,"r":1,"c":1},{"kind":"preset","scope":"everyone","name":"Studio A","r":1,"c":2}]}`)
	apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"source","n":1,"art":"icon:camera"}`)
	apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"source","n":9,"art":"icon:mic"}`)
	p := apiBody(t, apiDo(a, "GET", "/api/v1/panels/"+id, ana, nil))
	ds := p["artDefaults"].([]any)
	if len(ds) != 1 || ds[0].(map[string]any)["art"] != "icon:camera" {
		t.Fatalf("artDefaults %v", ds)
	}
	// A stored cell never holds the default: a save of the read leaves the cell bare.
	if c := page1Cells(p)[0].(map[string]any); c["art"] != nil {
		t.Fatalf("cell froze the default: %v", c)
	}
	back, _ := json.Marshal(p)
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, string(back)); rec.Code != 200 {
		t.Fatalf("save the read back: %d %s", rec.Code, rec.Body.String())
	}
	got, _ := a.panels.Get(id)
	if _, ok := got.Extra["artDefaults"]; ok || got.Pages[0].Cells[0]["art"] != nil {
		t.Fatalf("stored %+v", got)
	}
}

func TestArtDefaultNotFrozenByPushOrTemplate(t *testing.T) {
	a := panelsApp(t)
	ana, cy := userKey(t, a, "Ana"), userKey(t, a, "Cy")
	cells := `[{"kind":"source","n":1,"r":1,"c":1},{"kind":"source","n":2,"r":1,"c":2,"art":"icon:mic"}]`
	src := makePanel(t, a, ana, `{"name":"From","cells":`+cells+`}`)
	dst := makePanel(t, a, ana, `{"name":"To"}`)
	apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"source","n":1,"art":"icon:camera","hideText":true}`)

	if rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/push", ana, `{"targets":["`+dst+`"]}`); rec.Code != 200 {
		t.Fatalf("push: %d %s", rec.Code, rec.Body.String())
	}
	got, _ := a.panels.Get(dst)
	if len(got.Pages[0].Cells) != 2 || got.Pages[0].Cells[0]["art"] != nil || got.Pages[0].Cells[0]["hideText"] != nil || got.Pages[0].Cells[1]["art"] != "icon:mic" {
		t.Fatalf("pushed cells %v", got.Pages[0].Cells)
	}

	rec := apiSend(a, "POST", "/api/v1/panel-templates", ana, `{"name":"T","scope":"me","sources":true,"cells":`+cells+`}`)
	if rec.Code != 201 {
		t.Fatalf("template: %d %s", rec.Code, rec.Body.String())
	}
	tc := page1Cells(apiBody(t, rec))
	if tc[0].(map[string]any)["art"] != nil || tc[1].(map[string]any)["art"] != "icon:mic" {
		t.Fatalf("template cells %v", tc)
	}
}

// After a Push and after a Copy, an instance key of the panel reads the Icon library icon and the Default artwork, each
// with its Icon B. So a panel page on that key can draw them.
func TestInstanceKeyReadsArtworkAfterPushAndCopy(t *testing.T) {
	a := panelsApp(t)
	cy := userKey(t, a, "Cy")
	ref := "lib:" + libIcon(t, a, cy, "Logo")
	src := makePanel(t, a, cy, `{"name":"From"}`)
	img := apiBody(t, apiSendRaw(a, "POST", "/api/v1/panels/"+src+"/artwork", cy, imgBytes("png", 64, 64)))["id"].(string)
	if rec := apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"source","n":2,"art":"`+img+`","artB":"A","panel":"`+src+`"}`); rec.Code != 200 {
		t.Fatalf("default: %d %s", rec.Code, rec.Body.String())
	}
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+src, cy, `{"name":"From","acts":"api","cells":[{"r":1,"c":1,"kind":"source","n":1,"art":"`+ref+`","artB":"2"},{"r":1,"c":2,"kind":"source","n":2}]}`); rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	dst := makePanel(t, a, cy, `{"name":"To","acts":"api"}`)
	if code, body := pushTo(a, cy, src, dst); code != 200 {
		t.Fatalf("push: %d %v", code, body)
	}
	copied := apiBody(t, apiSend(a, "POST", "/api/v1/panels/"+src+"/copy", cy, ""))
	for what, id := range map[string]string{"push": dst, "copy": copied["id"].(string)} {
		key := instanceKey(t, a, id, cy, "Wall")
		p := apiBody(t, apiDo(a, "GET", "/api/v1/panels/"+id, key, nil))
		if c := page1Cells(p)[0].(map[string]any); c["art"] != ref || c["artB"] != "2" {
			t.Errorf("%s: library cell %v", what, c)
		}
		ds, _ := p["artDefaults"].([]any)
		if len(ds) != 1 || ds[0].(map[string]any)["artB"] != "A" {
			t.Fatalf("%s: artDefaults %v", what, ds)
		}
		// The paths of artUrlPath (panellook.js), which the page fetches with its key.
		for _, path := range []string{"icon-library/" + strings.TrimPrefix(ref, "lib:"), "default-artwork/images/" + ds[0].(map[string]any)["art"].(string)} {
			if rec := apiDo(a, "GET", "/api/v1/"+path, key, nil); rec.Code != 200 || rec.Body.Len() == 0 {
				t.Errorf("%s: %s: %d, %d bytes", what, path, rec.Code, rec.Body.Len())
			}
		}
	}
}

// A Source default on router A and one for the same number on router B are two defaults. The key with no router (a
// one-router Sode's key) names the first router's.
func TestArtDefaultKeyNamesTheRouter(t *testing.T) {
	s := &artDefaultStore{}
	n := 5
	a := ArtDefault{Kind: artKindSource, Router: "ra", N: &n, Name: "CAM 5", Art: "icon:camera"}
	b := ArtDefault{Kind: artKindSource, Router: "rb", N: &n, Name: "B CAM", Art: "icon:tv"}
	for _, d := range []ArtDefault{a, b} {
		if _, err := s.set(d, nil); err != nil {
			t.Fatal(err)
		}
	}
	if got := s.list(); len(got) != 2 || got[0].key() != "source/ra/5" || got[1].key() != "source/rb/5" {
		t.Fatalf("defaults %+v", got)
	}
	if ok, err := s.clear(b); !ok || err != nil || len(s.list()) != 1 || s.list()[0].Router != "ra" {
		t.Fatalf("clear B: %v %v, left %+v", ok, err, s.list())
	}
	if !a.keyed("source/5", "ra") || b.keyed("source/5", "ra") || !b.keyed("source/rb/5", "ra") {
		t.Error("the old key names only the first router's default")
	}
	pick := map[string][]string{catArtwork: {"source/5"}}
	if !pickedDefault(pick, a, "ra") || pickedDefault(pick, b, "ra") {
		t.Error("an export pick by the old key takes only the first router's default")
	}
}

// With two routers, a Source default with no router is 400 router_needed: it is never the default router's. With one
// router it is that router's.
func TestArtDefaultWithNoRouter(t *testing.T) {
	a := panelsApp(t)
	cy := userKey(t, a, "Cy")
	if rec := apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"source","n":1,"art":"icon:camera"}`); rec.Code != 200 {
		t.Fatalf("one router: %d %s", rec.Code, rec.Body)
	}
	if got := a.artDefaults.list(); len(got) != 1 || got[0].Router != a.r().cfg.Routers[0].UID {
		t.Fatalf("one router: defaults %+v", got)
	}
	cfg := a.r().cfg.Clone()
	cfg.Routers = append(cfg.Routers, moreRouter("B", "Second", "10.0.0.8:8910", 3))
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	wantErr(t, apiSend(a, "PUT", "/api/v1/default-artwork", cy, `{"kind":"source","n":2,"art":"icon:camera"}`), 400, "router_needed")
}
