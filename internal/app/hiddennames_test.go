package app

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// hiddenPanelApp: Ana has hidden Rights to source 1 and destination 2. Source 5 and destination 7 have names that she
// must not get, and so has the preset Secret mix.
func hiddenPanelApp(t *testing.T) (a *App, key, uid, mix string) {
	t.Helper()
	a = panelsApp(t)
	cfg := a.r().cfg.Clone()
	cfg.Presets = []config.Preset{
		{ID: "studio-a", Name: "Studio A", Items: []config.PresetItem{presetItem(1, nil, 2)}},
		{ID: "secret-mix", Name: "SECRET MIX", Items: []config.PresetItem{presetItem(5, nil, 7)}},
	}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	r := a.firstUnit().router
	r.srcNames[1], r.srcNames[5], r.dstNames[2], r.dstNames[7] = "CAM 1", "SECRET SRC", "MON 2", "SECRET DST"
	a.mu.Unlock()
	setRights(t, a, "Ana", viewRights(config.VisHidden))
	return a, userKey(t, a, "Ana"), a.r().cfg.DefaultRouter().UID, "secret-mix"
}

const hiddenCells = `"rows":2,"cols":4,"settings":{"fixedDests":[{"n":2},{"n":7}]},"cells":[
 {"r":1,"c":1,"rs":1,"cs":1,"kind":"source","n":1},{"r":1,"c":2,"rs":1,"cs":1,"kind":"source","n":5},
 {"r":1,"c":3,"rs":1,"cs":1,"kind":"destination","n":7},
 {"r":1,"c":4,"rs":1,"cs":1,"kind":"preset","scope":"everyone","id":"secret-mix","name":"x"},
 {"r":2,"c":1,"rs":1,"cs":1,"kind":"preset","scope":"everyone","id":"studio-a","name":"x"}]`

func wantNoSecrets(t *testing.T, what string, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code/100 != 2 {
		t.Fatalf("%s: %d %s", what, rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "SECRET") {
		t.Errorf("%s gives a hidden name: %s", what, rec.Body)
	}
}

func TestPanelAnswersKeepHiddenNames(t *testing.T) {
	a, key, _, _ := hiddenPanelApp(t)
	made := apiSend(a, "POST", "/api/v1/panels", key, `{"name":"Mine",`+hiddenCells+`}`)
	wantNoSecrets(t, "create", made)
	for _, name := range []string{"CAM 1", "MON 2", "Studio A"} {
		if !strings.Contains(made.Body.String(), name) {
			t.Errorf("create leaves out %q, which the caller can see: %s", name, made.Body)
		}
	}
	id := apiBody(t, made)["id"].(string)
	path := "/api/v1/panels/" + id
	read := apiSend(a, "GET", path, key, "")
	wantNoSecrets(t, "read", read)
	wantNoSecrets(t, "list", apiSend(a, "GET", "/api/v1/panels", key, ""))
	wantNoSecrets(t, "save", apiSend(a, "PUT", path, key, `{"name":"Mine",`+hiddenCells+`}`))
	wantNoSecrets(t, "copy", apiSend(a, "POST", path+"/copy", key, ""))
	wantNoSecrets(t, "template", apiSend(a, "POST", "/api/v1/panel-templates", key, `{"name":"T","scope":"me","sources":true,"dests":true,`+hiddenCells+`}`))
	wantNoSecrets(t, "templates", apiSend(a, "GET", "/api/v1/panel-templates", key, ""))
	wantNoSecrets(t, "grid", apiSend(a, "POST", "/api/v1/panels", key, `{"name":"G","type":"grid","sources":{"members":"all","hide":[{"n":5}],"items":[{"n":5}]},"destinations":{"members":[{"n":7}]}}`))

	// A Trusted user or an Administrator sees them all.
	if rec := apiSend(a, "GET", path, userKey(t, a, "Ada"), ""); strings.Count(rec.Body.String(), "SECRET") < 4 {
		t.Errorf("the names are not stored: %s", rec.Body)
	}
}

// A save that sends back the blank names keeps the stored ones, also of an item that the router no longer names.
func TestPanelSaveKeepsTheNamesItHid(t *testing.T) {
	a, key, _, mix := hiddenPanelApp(t)
	made := apiBody(t, apiSend(a, "POST", "/api/v1/panels", key, `{"name":"Mine",`+hiddenCells+`}`))
	id := made["id"].(string)
	a.mu.Lock()
	delete(a.firstUnit().router.srcNames, 5)
	delete(a.firstUnit().router.dstNames, 7)
	a.mu.Unlock()
	cfg := a.r().cfg.Clone()
	cfg.Presets = cfg.Presets[:len(cfg.Presets)-1]
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	body := apiSend(a, "GET", "/api/v1/panels/"+id, key, "").Body.String()
	wantNoSecrets(t, "save", apiSend(a, "PUT", "/api/v1/panels/"+id, key, body))
	p, _ := a.panels.Get(id)
	names := map[string]bool{}
	for c := range allCells(p.Pages) {
		n, _ := c["name"].(string)
		names[n] = true
		if c["id"] == mix && n != "SECRET MIX" {
			t.Errorf("the preset cell has %q", n)
		}
	}
	list, _ := fixedList(p.Settings[panelFixedKey])
	if !names["SECRET SRC"] || !names["SECRET DST"] || len(list) != 2 || list[1].Name != "SECRET DST" {
		t.Errorf("stored names lost: %v %v", names, list)
	}
}

// The Rights of a panel's client come back with blank names, and that is no change of the Rights.
func TestPanelClientRightsKeepHiddenNames(t *testing.T) {
	a, key, _, _ := hiddenPanelApp(t)
	made := apiBody(t, apiSend(a, "POST", "/api/v1/panels", key, `{"name":"Mine","acts":"api","rows":1,"cols":1}`))
	id := made["id"].(string)
	cfg := a.r().cfg.Clone()
	for i := range cfg.APIClients {
		if cfg.APIClients[i].Panel == id {
			cfg.APIClients[i].Rights.Sources = nums(1, 5)
		}
	}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	read := apiSend(a, "GET", "/api/v1/panels/"+id, key, "")
	wantNoSecrets(t, "read", read)
	wantNoSecrets(t, "save", apiSend(a, "PUT", "/api/v1/panels/"+id, key, read.Body.String()))
}
