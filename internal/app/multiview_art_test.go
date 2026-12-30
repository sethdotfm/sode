package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// A pip shows the artwork of any source that is on it, so the panel read has the Default artwork of every source.
func TestMultiviewReadHasEverySourceDefault(t *testing.T) {
	a := panelsApp(t)
	ana, cy := userKey(t, a, "Ana"), userKey(t, a, "Cy")
	for _, d := range []string{`{"kind":"source","n":9,"art":"icon:mic"}`, `{"kind":"destination","n":3,"art":"icon:tv"}`} {
		if rec := apiSend(a, "PUT", "/api/v1/default-artwork", cy, d); rec.Code != 200 {
			t.Fatalf("set %s: %d %s", d, rec.Code, rec.Body.String())
		}
	}
	for _, c := range []struct {
		name, settings, page string
		want                 int
	}{
		{"a pip", `"multiview":true`, `,"page":"cams"`, 1},
		{"Multiview off", `"multiview":false`, `,"page":"cams"`, 0},
		{"a Fixed destination", `"multiview":true,"fixedDests":[{"n":1}]`, `,"page":"cams"`, 0},
		{"no pip", `"multiview":true`, ``, 0},
		{"a pip whose Page is deleted", `"multiview":true`, `,"page":"gone"`, 0},
		{"a pip whose Page is disabled", `"multiview":true`, `,"page":"off"`, 0},
	} {
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Wall","settings":{%s},"pages":[
			{"id":"wall","cells":[{"kind":"destination","n":1,"r":1,"c":1%s}]},{"id":"cams","cells":[]},{"id":"off","enabled":false,"cells":[]}]}`, c.settings, c.page))
		ds := apiBody(t, apiDo(a, "GET", "/api/v1/panels/"+id, ana, nil))["artDefaults"].([]any)
		if len(ds) != c.want {
			got, _ := json.Marshal(ds)
			t.Errorf("%s: %s", c.name, got)
		} else if c.want == 1 && ds[0].(map[string]any)["art"] != "icon:mic" {
			t.Errorf("%s: %v", c.name, ds[0])
		}
	}
}

// A pip gives a Public panel's key no source that its names read does not give. That is for the panel, the list of
// defaults, their images and the Icon library.
func TestMultiviewDefaultsKeepToTheNamesOfAPublicKey(t *testing.T) {
	a := panelsApp(t)
	cy := userKey(t, a, "Cy")
	icon := apiBody(t, apiSend(a, "POST", "/api/v1/icon-library", cy, iconUpload("Far", b64(t, tinyPNG), "")))["id"].(string)
	uid := a.r().cfg.DefaultRouter().UID
	a.mu.Lock()
	a.firstUnit().router.srcNames[5], a.firstUnit().router.srcNames[6] = "FAR 5", "FAR 6"
	a.mu.Unlock()
	set := func(n int, art string, img *artImage) string {
		d, err := a.artDefaults.set(ArtDefault{Kind: artKindSource, Router: uid, N: &n, Name: fmt.Sprintf("SRC %d", n), Art: art}, img)
		if err != nil {
			t.Fatal(err)
		}
		return d.Art
	}
	set(1, "icon:mic", nil)
	set(5, "lib:"+icon, nil)
	image := set(6, "", &artImage{b64(t, tinyPNG), "image/png"})
	id := makePanel(t, a, cy, `{"name":"Wall","acts":"public","settings":{"multiview":true},"pages":[
		{"id":"wall","cells":[{"kind":"destination","n":2,"r":1,"c":1,"page":"cams"}]},{"id":"cams","cells":[]}]}`)
	all := []string{config.ScopePanels, config.ScopeTally, config.ScopeNames}
	for _, c := range []struct {
		name, visibility string
		scopes           []string
		want             []int
	}{
		{"narrow Rights, hidden", config.VisHidden, all, []int{1}},
		{"narrow Rights, the rest greyed", "", all, []int{1, 5, 6}},
		{"no names scope", "", all[:2], nil},
	} {
		cfg := a.r().cfg.Clone()
		for i := range cfg.APIClients {
			if cfg.APIClients[i].Panel == id {
				cfg.APIClients[i].Rights, cfg.APIClients[i].Scopes = viewRights(c.visibility), c.scopes
			}
		}
		if err := a.ApplyConfig(cfg); err != nil {
			t.Fatal(err)
		}
		key := publicKeyOf(t, a, id)
		var named []int
		if rec := apiSend(a, "GET", "/api/v1/names", key, ""); rec.Code == 200 {
			for _, s := range apiBody(t, rec)["sources"].([]any) {
				named = append(named, int(dig(s, "n").(float64)))
			}
		} else if slices.Contains(c.scopes, config.ScopeNames) {
			t.Fatalf("%s: names %d", c.name, rec.Code)
		}
		for what, list := range map[string][]any{
			"the panel read":     fullPanel(t, a, key, id)["artDefaults"].([]any),
			"the defaults route": artDefaultList(t, a, key),
		} {
			var got []int
			for _, d := range list {
				n := int(dig(d, "n").(float64))
				got = append(got, n)
				if !slices.Contains(named, n) {
					t.Errorf("%s: %s has source %d, %v, and the names read does not", c.name, what, n, d)
				}
			}
			if slices.Sort(got); !slices.Equal(got, c.want) {
				t.Errorf("%s: %s has %v, want %v", c.name, what, got, c.want)
			}
		}
		for n, at := range map[int]string{5: "/api/v1/icon-library/" + icon, 6: "/api/v1/default-artwork/images/" + image} {
			want := 404
			if slices.Contains(c.want, n) {
				want = 200
			}
			if rec := apiSend(a, "GET", at, key, ""); rec.Code != want {
				t.Errorf("%s: %s is %d, want %d", c.name, at, rec.Code, want)
			}
		}
	}
}
