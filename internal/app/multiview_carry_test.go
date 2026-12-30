package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const mvPages = `"pages":[
	{"id":"wall","name":"Wall","cells":[
		{"r":1,"c":1,"kind":"destination","n":1,"page":"cams"},
		{"r":1,"c":2,"kind":"destination","n":2,"page":"gfx"},
		{"r":1,"c":3,"kind":"destination","n":3}]},
	{"id":"cams","name":"Cams","cells":[{"r":1,"c":1,"kind":"source","n":1},{"r":1,"c":2,"kind":"backToMultiview"}]},
	{"id":"gfx","name":"Graphics","cells":[{"r":1,"c":1,"kind":"backToMultiview"}]}]`

const mvCarried = "multiview=true wall[destination>cams destination>gfx destination] cams[source backToMultiview] gfx[backToMultiview]"

// mvSum is what Multiview needs of a layout, as one line: the setting, and each Page with its cell kinds and targets.
func mvSum(t *testing.T, layout any) string {
	t.Helper()
	b, err := json.Marshal(layout)
	if err != nil {
		t.Fatal(err)
	}
	p := map[string]any{}
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	out := fmt.Sprintf("multiview=%v", dig(p, "settings", "multiview"))
	for _, g := range pagesOf(t, p) {
		var cells []string
		for _, c := range cellMaps(g) {
			s := textOf(c["kind"])
			if to := textOf(c["page"]); to != "" {
				s += ">" + to
			}
			cells = append(cells, s)
		}
		out += " " + textOf(g["id"]) + "[" + strings.Join(cells, " ") + "]"
	}
	return out
}

func TestMultiviewTravelsWithCopyPushCheckpointAndSet(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	src := makePanel(t, a, ana, `{"name":"Producer 1","settings":{"multiview":true},`+mvPages+`}`)
	dst := makePanel(t, a, ana, `{"name":"Producer 2"}`)
	post := func(path, body string) map[string]any {
		t.Helper()
		rec := apiSend(a, "POST", "/api/v1"+path, ana, body)
		if rec.Code != 200 && rec.Code != 201 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
		return apiBody(t, rec)
	}
	check := func(what string, got any) {
		t.Helper()
		if s := mvSum(t, got); s != mvCarried {
			t.Errorf("%s:\n got %s\nwant %s", what, s, mvCarried)
		}
	}
	check("copy", readPanel(t, a, ana, textOf(post("/panels/"+src+"/copy", `{}`)["id"])))

	if code, body := pushTo(a, ana, src, dst); code != 200 {
		t.Fatalf("push: %d %v", code, body)
	}
	check("push", readPanel(t, a, ana, dst))

	set := textOf(post("/panel-sets", setBody("Show", "me", src))["id"])
	plain := makePanel(t, a, ana, `{"name":"Plain","cells":[{"r":1,"c":1,"kind":"take"}]}`)
	if code, body := pushTo(a, ana, plain, src, dst); code != 200 {
		t.Fatalf("push over it: %d %v", code, body)
	}
	if s := mvSum(t, readPanel(t, a, ana, src)); strings.Contains(s, "true") {
		t.Fatalf("the push left Multiview: %s", s)
	}
	post("/panel-sets/"+set+"/push", `{}`)
	check("Checkpoint set", readPanel(t, a, ana, src))

	cps := checkpointsOf(t, a, ana, dst)
	restored := 0
	for _, cp := range cps {
		if cp["pages"] == 3.0 {
			post("/panels/"+dst+"/checkpoints/"+textOf(cp["id"])+"/restore", ``)
			restored++
			break
		}
	}
	if restored != 1 {
		t.Fatalf("no checkpoint of the Multiview layout: %v", cps)
	}
	check("checkpoint", readPanel(t, a, ana, dst))
}

// A target is layout, so a template with no contents keeps it on a Destination cell that has no destination.
func TestMultiviewTemplateKeepsTheTargets(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	for _, contents := range []string{"false", "true"} {
		rec := apiSend(a, "POST", "/api/v1/panel-templates", ana, `{"name":"Producer `+contents+`","scope":"me","sources":`+contents+`,"dests":`+contents+`,"settings":{"multiview":true},`+mvPages+`}`)
		if rec.Code != 201 {
			t.Fatalf("template: %d %s", rec.Code, rec.Body)
		}
		id := textOf(apiBody(t, rec)["id"])
		got := apiBody(t, apiDo(a, "GET", "/api/v1/panel-templates/"+id, ana, nil))
		if s := mvSum(t, got); s != mvCarried {
			t.Errorf("contents %s:\n got %s\nwant %s", contents, s, mvCarried)
		}
		if has := mapOf(page1Cells(got)[0])["n"] != nil; has != (contents == "true") {
			t.Errorf("contents %s: the pip has a destination: %v", contents, has)
		}
	}
}

func TestMultiviewTravelsWithExportAndImport(t *testing.T) {
	a, _, tok := importApp(t)
	key := userKey(t, a, "Ana")
	id := makePanel(t, a, key, `{"name":"Producer","settings":{"multiview":true,"cellShape":"4:3"},`+mvPages+`}`)
	twin := makePanel(t, a, key, `{"name":"Twin","settings":{"multiview":true,"cellShape":"4:3"},`+mvPages+`}`)
	if code, body := pushTo(a, key, twin, id); code != 200 {
		t.Fatalf("push: %d %v", code, body)
	}
	if rec := apiSend(a, "POST", "/api/v1/panel-sets", key, setBody("Show", "me", id)); rec.Code != 201 {
		t.Fatalf("Checkpoint set: %d %s", rec.Code, rec.Body)
	}
	if rec := apiSend(a, "POST", "/api/v1/panel-templates", key, `{"name":"Producer","scope":"me","settings":{"multiview":true,"cellShape":"4:3"},`+mvPages+`}`); rec.Code != 201 {
		t.Fatalf("template: %d %s", rec.Code, rec.Body)
	}
	file := exported(t, a, tok, exportReq{Categories: []string{catPanels}})

	b, _, tok2 := importApp(t)
	applied(t, postApply(t, b, tok2, file, importReq{Mode: importAdd}))
	got := map[string]any{}
	for _, q := range b.panels.list() {
		got["panel"] = q
		if cps, err := b.panels.checkpoints(q.ID); err == nil && len(cps) == 1 {
			got["checkpoint"] = cps[0].Layout
		}
	}
	for _, s := range b.panels.sets.Sorted(nil) {
		got["Checkpoint set"] = s.Entries[0].panelLayout
	}
	for _, v := range b.templates.list() {
		got["template"] = v
	}
	for _, what := range []string{"panel", "checkpoint", "Checkpoint set", "template"} {
		if got[what] == nil {
			t.Errorf("no %s came in", what)
		} else if s := mvSum(t, got[what]); s != mvCarried {
			t.Errorf("%s:\n got %s\nwant %s", what, s, mvCarried)
		} else if p := jsonBack(t, got[what]); shapeOf(p) != "4:3" {
			t.Errorf("%s came in with the Cell shape %v, want 4:3", what, shapeOf(p))
		}
	}
}

// A Push keeps the target's Fixed destination, so a panel can have both settings. It loads and saves as it is.
func TestMultiviewPushedOntoAFixedDestination(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	src := makePanel(t, a, ana, `{"name":"Producer","settings":{"multiview":true},`+mvPages+`}`)
	dst := makePanel(t, a, ana, `{"name":"Wall","settings":{"fixedDests":[{"n":3}]}}`)
	if code, body := pushTo(a, ana, src, dst); code != 200 {
		t.Fatalf("push: %d %v", code, body)
	}
	for _, when := range []string{"after the Push", "after a save"} {
		got := readPanel(t, a, ana, dst)
		if s := mvSum(t, got); s != mvCarried || fmt.Sprint(fixedOf(got)) != "[3]" {
			t.Fatalf("%s: %s, fixed %v", when, s, fixedOf(got))
		}
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+dst, ana, jsonText(t, got)); rec.Code != 200 {
			t.Fatalf("save: %d %s", rec.Code, rec.Body)
		}
	}
}

// jsonBack is v as a client reads it.
func jsonBack(t *testing.T, v any) any {
	t.Helper()
	var out any
	if err := json.Unmarshal([]byte(jsonText(t, v)), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func jsonText(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
