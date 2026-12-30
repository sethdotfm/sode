package app

import "testing"

// A pip's target is stored with Multiview on or off, and the cell kind goes through a save, a read and the directory.
func TestMultiviewSettingsAreStored(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	for _, on := range []string{"true", "false"} {
		id := makePanel(t, a, ana, `{"name":"Producer","settings":{"multiview":`+on+`},"pages":[
			{"id":"mv","cells":[{"r":1,"c":1,"kind":"destination","n":1,"page":"cams"},{"r":1,"c":2,"kind":"destination","n":2,"page":"gone"}]},
			{"id":"cams","cells":[{"r":1,"c":1,"kind":"backToMultiview","caption":"Return"}]}]}`)
		got := readPanel(t, a, ana, id)
		if v := got["settings"].(map[string]any)["multiview"]; v != (on == "true") {
			t.Errorf("multiview %s came back as %v", on, v)
		}
		pages := pagesOf(t, got)
		pips := pages[0]["cells"].([]any)
		for i, want := range []string{"cams", "gone"} {
			if c := pips[i].(map[string]any); c["page"] != want {
				t.Errorf("multiview %s: pip %d opens %v, want %q", on, i, c["page"], want)
			}
		}
		if c := pages[1]["cells"].([]any)[0].(map[string]any); c["kind"] != "backToMultiview" || c["caption"] != "Return" {
			t.Errorf("Back to Multiview cell: %v", c)
		}
	}
}

func TestMultiviewRefusesAMalformedPip(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Producer"}`)
	for _, target := range []string{`7`, `true`, `"has space"`, `"seventeen-chars-x"`, `{"id":"one"}`} {
		body := `{"name":"Producer","pages":[{"id":"one","cells":[{"r":1,"c":1,"kind":"destination","n":1,"page":` + target + `}]}]}`
		wantErr(t, apiSend(a, "PUT", "/api/v1/panels/"+id, ana, body), 400, "bad_request")
	}
	for _, v := range []string{`"on"`, `1`, `null`} {
		wantErr(t, apiSend(a, "PUT", "/api/v1/panels/"+id, ana, `{"name":"Producer","settings":{"multiview":`+v+`}}`), 400, "bad_request")
	}
	// A Push can leave a panel with both settings, so a save takes them.
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, `{"name":"Producer","settings":{"multiview":true,"fixedDests":[{"n":1}]}}`); rec.Code != 200 {
		t.Fatalf("both settings: %d %s", rec.Code, rec.Body)
	}
}

func TestDirectoryTileHasBackToMultiview(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	makePanel(t, a, cy, `{"name":"Producer","acts":"public","settings":{"multiview":true},"cells":[{"r":1,"c":2,"cs":2,"kind":"backToMultiview"}]}`)
	pic := directoryOf(t, a, apiPeer)[0]["picture"].([]any)
	if len(pic) != 1 || pic[0].(map[string]any)["kind"] != "backToMultiview" {
		t.Errorf("picture %v, want the Back to Multiview cell", pic)
	}
}
