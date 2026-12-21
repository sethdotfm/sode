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
