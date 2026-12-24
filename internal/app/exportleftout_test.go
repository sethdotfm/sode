package app

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An export with an image that Sode cannot read says so, and the rest of the panel still imports.
func TestExportSaysWhatItLeavesOut(t *testing.T) {
	a, tok := exportApp(t)
	defer startLog(t, a)()
	p := panelWithArt(t, a, "Desk", bigPNG(100), bigPNG(200))
	good, lost := p.Art[0].ID, p.Art[1].ID
	p.Pages[0].Cells = []map[string]any{{"id": "c-1", "row": 0, "col": 0, "label": "One", "art": lost, "artB": good}}
	if _, err := a.panels.replace(p); err != nil {
		t.Fatal(err)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)
	ic, err := a.icons.add("Étoile", svg, "image/svg+xml")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{filepath.Join(a.panels.Dir(), p.ID+".art", lost), filepath.Join(a.icons.dir(), ic.fileName())} {
		if err := os.Remove(f); err != nil {
			t.Fatal(err)
		}
	}
	rec := postExport(t, a, tok, exportReq{Categories: []string{catPanels, catArtwork}})
	got, err := url.PathUnescape(rec.Header().Get(leftOutHeader))
	if rec.Code != 200 || err != nil || got != "2 images are not in the file, since Sode cannot read them: panel Desk, icon Étoile" {
		t.Fatalf("%d, header %q (%v)", rec.Code, got, err)
	}
	if e := lastRow(t, a, "export"); e.Result != "ok" || !strings.HasSuffix(e.Note, ", 2 images Sode cannot read left out") {
		t.Errorf("row %+v", e)
	}

	b, btok := exportApp(t)
	res := postImport(t, b, btok, rec.Body.Bytes())
	var check importCheck
	if err := json.Unmarshal(res.Body.Bytes(), &check); err != nil || res.Code != 200 {
		t.Fatalf("%d %s", res.Code, res.Body)
	}
	it := check.Plan.Categories[catPanels].Items[0]
	if it.Refused != "" || it.Note != "1 artwork image is not in the file, so the panel comes without it" {
		t.Fatalf("panel item %+v", it)
	}
	applied(t, postApply(t, b, btok, rec.Body.Bytes(), importReq{Mode: importAdd, Categories: []string{catPanels}}))
	q, ok := b.panels.Get(p.ID)
	if !ok || len(q.Art) != 1 || q.Art[0].ID != good {
		t.Fatalf("panel after the import: %v %+v", ok, q)
	}
	if c := q.Pages[0].Cells[0]; c["art"] != nil || c["artB"] != good || c["label"] != "One" {
		t.Errorf("cell %v", c)
	}
}

func TestLeftOutTextNamesAFew(t *testing.T) {
	p := exportPlan{leftOut: []string{"panel A", "panel A", "panel B", "panel C", "panel D", "panel E", "panel F", "panel G"}}
	if got := p.leftOutText(); got != "8 images are not in the file, since Sode cannot read them: panel A, panel B, panel C and 4 more" {
		t.Error(got)
	}
}
