package app

import (
	"os"
	"path/filepath"
	"testing"
)

func shapeOf(p any) any { return dig(p, "settings", "cellShape") }

func TestCellShapeIsStoredAndChecked(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	for _, s := range []string{"16:9", "4:3", "square"} {
		id := makePanel(t, a, ana, `{"name":"Wall","settings":{"cellShape":"`+s+`"}}`)
		if got := shapeOf(readPanel(t, a, ana, id)); got != s {
			t.Errorf("sent %q, read %v", s, got)
		}
	}
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	for _, v := range []string{`"21:9"`, `""`, `1`, `null`, `true`} {
		body := `{"name":"Wall","settings":{"cellShape":` + v + `}}`
		wantErr(t, apiSend(a, "PUT", "/api/v1/panels/"+id, ana, body), 400, "bad_request")
		wantErr(t, apiSend(a, "POST", "/api/v1/panels", ana, body), 400, "bad_request")
		wantErr(t, apiSend(a, "POST", "/api/v1/panel-templates", ana, `{"name":"T","scope":"me","rows":1,"cols":1,"settings":{"cellShape":`+v+`}}`), 400, "bad_request")
	}
}

// A REST client that creates a panel and later puts the same body must not reshape it, so no call adds a shape.
func TestNoRESTCallAddsACellShape(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall","settings":{"theme":"dark"}}`)
	if p := readPanel(t, a, ana, id); shapeOf(p) != nil || dig(p, "settings", "theme") != "dark" {
		t.Errorf("a new panel has %v", p["settings"])
	}
	grid := makePanel(t, a, ana, `{"name":"Field","type":"grid"}`)
	if got := shapeOf(readPanel(t, a, ana, grid)); got != nil {
		t.Errorf("a new Grid panel has the shape %v", got)
	}

	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, `{"name":"Wall","settings":{}}`); rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	if got := shapeOf(readPanel(t, a, ana, id)); got != nil {
		t.Errorf("a save added the shape %v", got)
	}
	rec := apiSend(a, "POST", "/api/v1/panels/"+id+"/copy", ana, `{}`)
	if rec.Code != 201 {
		t.Fatalf("copy: %d %s", rec.Code, rec.Body)
	}
	if got := shapeOf(readPanel(t, a, ana, textOf(apiBody(t, rec)["id"]))); got != nil {
		t.Errorf("a copy added the shape %v", got)
	}
	to := makePanel(t, a, ana, `{"name":"Other"}`)
	if code, body := pushTo(a, ana, id, to); code != 200 {
		t.Fatalf("push: %d %v", code, body)
	}
	if got := shapeOf(readPanel(t, a, ana, to)); got != nil {
		t.Errorf("a Push of a panel with no shape left %v", got)
	}
}

func TestCellShapeTravels(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	src := makePanel(t, a, ana, `{"name":"Src","settings":{"cellShape":"4:3"}}`)
	dst := makePanel(t, a, ana, `{"name":"Dst","settings":{"cellShape":"square"}}`)
	check := func(what string, id, want any) {
		t.Helper()
		if got := shapeOf(readPanel(t, a, ana, textOf(id))); got != want {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/copy", ana, `{}`)
	check("copy", apiBody(t, rec)["id"], "4:3")
	if code, body := pushTo(a, ana, src, dst); code != 200 {
		t.Fatalf("push: %d %v", code, body)
	}
	check("push", dst, "4:3")
	cp := textOf(checkpointsOf(t, a, ana, dst)[0]["id"])
	if rec := apiSend(a, "POST", "/api/v1/panels/"+dst+"/checkpoints/"+cp+"/restore", ana, ``); rec.Code != 200 {
		t.Fatalf("restore: %d %s", rec.Code, rec.Body)
	}
	check("checkpoint", dst, "square")
	rec = apiSend(a, "POST", "/api/v1/panel-templates", ana, `{"name":"T","scope":"me","rows":1,"cols":1,"settings":{"cellShape":"4:3"}}`)
	if rec.Code != 201 || shapeOf(apiBody(t, rec)) != "4:3" {
		t.Errorf("template: %d %s", rec.Code, rec.Body)
	}
}

// A value from a newer Sode, or one written by hand, loads as written. The page reads it as none.
func TestStoredUnknownCellShapeLoads(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, panelsDir), 0o700); err != nil {
		t.Fatal(err)
	}
	body := "id: p-0123abcd\nname: Old\nowner: Ana\nacts: session\nshare: {mode: me}\nrows: 1\ncols: 1\nsettings: {cellShape: '21:9'}\npages: [{id: a, enabled: true, cells: []}]\n"
	if err := os.WriteFile(filepath.Join(dir, panelsDir, "p-0123abcd.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	s := loadPanels(filepath.Join(dir, "config.yaml"))
	p, ok := s.Get("p-0123abcd")
	if !ok || p.Settings["cellShape"] != "21:9" {
		t.Fatalf("loaded %v %v, problems %v", ok, p.Settings, s.probs)
	}
	if got := directorySettings(p.Settings); got["cellShape"] != nil {
		t.Errorf("the public directory gives the unknown shape %v", got)
	}
}

func TestDirectoryTileKnowsItsCellShape(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	for _, c := range []struct {
		settings  string
		shape, mv any
	}{
		{`{"cellShape":"4:3"}`, "4:3", nil},
		{`{"cellShape":"square","multiview":true}`, "square", true},
		{`{"cellShape":"square","multiview":true,"fixedDests":[{"n":1}]}`, "square", nil},
	} {
		id := makePanel(t, a, cy, `{"name":"Wall","acts":"public","settings":`+c.settings+`}`)
		for _, p := range directoryOf(t, a, apiPeer) {
			if p["id"] == id && (shapeOf(p) != c.shape || dig(p, "settings", "multiview") != c.mv) {
				t.Errorf("%s: the tile has %v", c.settings, p["settings"])
			}
		}
	}
}

func TestMCPCellShape(t *testing.T) {
	a := panelsApp(t)
	owner, key := userKey(t, a, "Cy"), assistantKey(t, a, "Cy", nil)
	got := mcpDo(t, a, key, "sode_create_panel", map[string]any{"panel": map[string]any{"name": "New"}})
	if got["cellShape"] != "16:9" {
		t.Errorf("a new panel answers %v", got)
	}
	grid := mcpDo(t, a, key, "sode_create_panel", map[string]any{"panel": map[string]any{"name": "Field", "type": "grid"}})
	if got := shapeOf(fullPanel(t, a, owner, textOf(grid["panel"]))); got != nil {
		t.Errorf("a new Grid panel has the shape %v", got)
	}
	id := textOf(got["panel"])
	set := func(v any) map[string]any {
		return map[string]any{"panel": id, "set": map[string]any{"settings": map[string]any{"cellShape": v}}}
	}
	mcpDo(t, a, key, "sode_update_panel", set("4:3"))
	if got := mcpDo(t, a, key, "sode_get_panel", map[string]any{"panel": id}); got["cellShape"] != "4:3" {
		t.Errorf("after a change the panel answers %v", got)
	}
	mcpDo(t, a, key, "sode_update_panel", set(nil))
	if got := shapeOf(fullPanel(t, a, owner, id)); got != nil {
		t.Errorf("null left the shape %v", got)
	}
	mcpRefused(t, a, key, "sode_update_panel", "bad_request", set("21:9"))
}
