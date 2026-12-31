package app

import (
	"reflect"
	"testing"
)

const headingCell = `{"r":1,"c":1,"rs":1,"cs":1,"kind":"info","show":["heading"],"caption":"Cameras"}`

func wantHeading(t *testing.T, where string, cell any) {
	t.Helper()
	c := mapOf(cell)
	if c["kind"] != "info" || c["caption"] != "Cameras" || !reflect.DeepEqual(c["show"], []any{"heading"}) {
		t.Errorf("%s: %v", where, c)
	}
}

func TestPanelHeadingSurvivesPushCopyAndTemplate(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	src := makePanel(t, a, ana, `{"name":"From","cells":[`+headingCell+`]}`)
	dst := makePanel(t, a, ana, `{"name":"To"}`)
	wantHeading(t, "stored", page1Cells(readPanel(t, a, ana, src))[0])
	if rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/push", ana, `{"targets":["`+dst+`"]}`); rec.Code != 200 {
		t.Fatalf("push: %d %s", rec.Code, rec.Body)
	}
	wantHeading(t, "pushed", page1Cells(readPanel(t, a, ana, dst))[0])
	rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/copy", ana, `{}`)
	if rec.Code != 201 {
		t.Fatalf("copy: %d %s", rec.Code, rec.Body)
	}
	wantHeading(t, "copied", page1Cells(apiBody(t, rec))[0])
	// The text is the heading itself, so a template with no Sources and no Destinations keeps it.
	rec = apiSend(a, "POST", "/api/v1/panel-templates", ana, `{"name":"Picker","scope":"me","cells":[`+headingCell+`,{"r":1,"c":2,"kind":"info","caption":"Here"}]}`)
	if rec.Code != 201 {
		t.Fatalf("template: %d %s", rec.Code, rec.Body)
	}
	cells := page1Cells(apiBody(t, rec))
	wantHeading(t, "template", cells[0])
	if c := mapOf(cells[1]); c["caption"] != nil {
		t.Errorf("the text of an Info cell with no heading stays: %v", c)
	}
}

func TestPanelHeadingSurvivesExportAndImport(t *testing.T) {
	a, _, tok := importApp(t)
	if _, err := a.panels.create(Panel{Name: "Wall", Owner: userID(t, a, "Ana"), Rows: 1, Cols: 1, Pages: []PanelPage{{ID: "pg-1", Enabled: true,
		Cells: []map[string]any{{"r": 1, "c": 1, "kind": "info", "show": []any{"heading"}, "caption": "Cameras"}}}}}); err != nil {
		t.Fatal(err)
	}
	file := exported(t, a, tok, exportReq{Categories: []string{catPanels}})
	b, _, tok2 := importApp(t)
	applied(t, postApply(t, b, tok2, file, importReq{Mode: importAdd}))
	ps := b.panels.list()
	if len(ps) != 1 {
		t.Fatalf("imported panels: %+v", ps)
	}
	wantHeading(t, "imported", ps[0].Pages[0].Cells[0])
}

func TestMCPHeading(t *testing.T) {
	a, _, _ := mcpTwoRouters(t, nil)
	key := assistantKey(t, a, "Cy", nil)
	at := map[string]any{"r": 1, "c": 1, "kind": "info", "show": []any{"heading"}, "caption": "Cameras"}
	got := mcpDo(t, a, key, "sode_create_panel", map[string]any{"panel": map[string]any{"name": "Picker", "pages": []any{map[string]any{"cells": []any{at}}}}})
	wantHeading(t, "answer", dig(got, "cells", 0))
	props := mapOf(cellSchema(nil)["properties"])
	if props["show"] == nil {
		t.Error("the schema of a cell does not name show")
	}
}
