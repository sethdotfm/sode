package app

import (
	"strings"
	"testing"
)

func TestPanelCellColorIsKept(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall","pages":[{"id":"one","cells":[
	 {"r":1,"c":1,"kind":"info","color":"#3a7bd5"},{"r":1,"c":2,"kind":"current","color":"#FFCC00","tone":"solid"},
	 {"r":1,"c":3,"kind":"panelName"}]}]}`)
	cells := pagesOf(t, readPanel(t, a, ana, id))[0]["cells"].([]any)
	first, second, third := cells[0].(map[string]any), cells[1].(map[string]any), cells[2].(map[string]any)
	if first["color"] != "#3a7bd5" || first["tone"] != nil {
		t.Fatalf("a muted color is stored as sent, with no tone: %v", first)
	}
	if second["color"] != "#ffcc00" || second["tone"] != "solid" {
		t.Fatalf("a solid color is stored in lowercase with its tone: %v", second)
	}
	if _, has := third["color"]; has {
		t.Fatalf("a cell with no color gained one: %v", third)
	}
}

func TestPanelCellBadColorIsRefused(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	for _, c := range []string{
		`{"r":1,"c":1,"kind":"info","color":"blue"}`,
		`{"r":1,"c":1,"kind":"info","color":"#abc"}`,
		`{"r":1,"c":1,"kind":"info","color":7}`,
		`{"r":1,"c":1,"kind":"info","color":"#3a7bd5","tone":"bright"}`,
		`{"r":1,"c":1,"kind":"info","color":"#3a7bd5","tone":1}`,
		`{"r":1,"c":1,"kind":"info","tone":"solid"}`,
		`{"r":1,"c":1,"kind":"source","n":1,"color":"#3a7bd5"}`,
	} {
		rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, `{"name":"Wall","pages":[{"id":"one","cells":[`+c+`]}]}`)
		wantErr(t, rec, 400, "bad_request")
		if !strings.Contains(rec.Body.String(), "color") && !strings.Contains(rec.Body.String(), "tone") {
			t.Fatalf("%s: the refusal names the field: %s", c, rec.Body)
		}
	}
}

func TestPanelCellColorSurvivesPushAndCopy(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	src := makePanel(t, a, ana, `{"name":"From","cells":[{"kind":"info","r":1,"c":1,"color":"#3a7bd5","tone":"solid"}]}`)
	dst := makePanel(t, a, ana, `{"name":"To"}`)
	if rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/push", ana, `{"targets":["`+dst+`"]}`); rec.Code != 200 {
		t.Fatalf("push: %d %s", rec.Code, rec.Body)
	}
	got, _ := a.panels.Get(dst)
	if c := got.Pages[0].Cells[0]; c["color"] != "#3a7bd5" || c["tone"] != "solid" {
		t.Errorf("pushed cell %v", c)
	}
	rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/copy", ana, `{}`)
	if rec.Code != 201 {
		t.Fatalf("copy: %d %s", rec.Code, rec.Body)
	}
	if c := page1Cells(apiBody(t, rec))[0].(map[string]any); c["color"] != "#3a7bd5" || c["tone"] != "solid" {
		t.Errorf("copied cell %v", c)
	}
}

// Export and import (Server > Export & Import) keep a display cell's color and tone.
func TestPanelCellColorSurvivesExportAndImport(t *testing.T) {
	a, _, tok := importApp(t)
	if _, err := a.panels.create(Panel{Name: "Wall", Owner: userID(t, a, "Ana"), Rows: 1, Cols: 2, Pages: []PanelPage{{ID: "pg-1", Enabled: true,
		Cells: []map[string]any{
			{"r": 1, "c": 1, "kind": "info", "color": "#3a7bd5", "tone": "solid"},
			{"r": 1, "c": 2, "kind": "pageName", "color": "#ffe680"},
		}}}}); err != nil {
		t.Fatal(err)
	}
	file := exported(t, a, tok, exportReq{Categories: []string{catPanels}})
	b, _, tok2 := importApp(t)
	applied(t, postApply(t, b, tok2, file, importReq{Mode: importAdd}))
	ps := b.panels.list()
	if len(ps) != 1 || len(ps[0].Pages) != 1 || len(ps[0].Pages[0].Cells) != 2 {
		t.Fatalf("imported panels: %+v", ps)
	}
	cells := ps[0].Pages[0].Cells
	if c := cells[0]; c["color"] != "#3a7bd5" || c["tone"] != "solid" {
		t.Errorf("a Saturated cell after import: %v", c)
	}
	if c := cells[1]; c["color"] != "#ffe680" || c["tone"] != nil {
		t.Errorf("a Muted cell after import: %v", c)
	}
}
