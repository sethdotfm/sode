package app

import (
	"strings"
	"testing"
)

// The place of a cell's label and its Show ID are kept by a save, Push, Save a copy and a template.
func TestPanelCellLookIsKept(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	look := func(what string, cells []any) {
		t.Helper()
		var got []string
		for _, x := range cells {
			c := x.(map[string]any)
			v, _ := c["labelPos"].(string)
			if c["showId"] == true {
				v += "+id"
			}
			got = append(got, v)
		}
		if s := strings.Join(got, " "); s != "top middle+id bottom " {
			t.Errorf("%s: %q", what, s)
		}
	}
	const cells = `[{"kind":"take","r":1,"c":1,"art":"icon:tv","labelPos":"top"},{"kind":"source","n":1,"r":1,"c":2,"labelPos":"middle","showId":true},
		{"kind":"clear","r":1,"c":3,"labelPos":"bottom"},{"kind":"undo","r":1,"c":4}]`
	src := makePanel(t, a, ana, `{"name":"From","cells":`+cells+`}`)
	look("save", page1Cells(readPanel(t, a, ana, src)))
	dst := makePanel(t, a, ana, `{"name":"To"}`)
	if rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/push", ana, `{"targets":["`+dst+`"]}`); rec.Code != 200 {
		t.Fatalf("push: %d %s", rec.Code, rec.Body)
	}
	look("push", page1Cells(readPanel(t, a, ana, dst)))
	rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/copy", ana, `{}`)
	if rec.Code != 201 {
		t.Fatalf("copy: %d %s", rec.Code, rec.Body)
	}
	look("copy", page1Cells(apiBody(t, rec)))
	rec = apiSend(a, "POST", "/api/v1/panel-templates", ana, `{"name":"Look","scope":"me","rows":4,"cols":8,"pages":[{"id":"one","cells":`+cells+`}]}`)
	if rec.Code != 201 {
		t.Fatalf("template: %d %s", rec.Code, rec.Body)
	}
	look("template", page1Cells(apiBody(t, rec)))
}

func TestPanelCellBadLookIsRefused(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	for field, bad := range map[string][]string{"labelPos": {`"left"`, `""`, `1`, `null`, `true`}, "showId": {`"yes"`, `1`, `null`}} {
		for _, v := range bad {
			rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, `{"name":"Wall","pages":[{"id":"one","cells":[{"r":1,"c":1,"kind":"source","n":1,"`+field+`":`+v+`}]}]}`)
			wantErr(t, rec, 400, "bad_request")
			if !strings.Contains(rec.Body.String(), field) {
				t.Errorf("%s %s: the refusal names the field: %s", field, v, rec.Body)
			}
		}
	}
}
