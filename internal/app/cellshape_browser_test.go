package app

import (
	"fmt"
	"math"
	"testing"
)

// shapeCells is a merged cell of 2 by 2 squares, two single cells with long words and artwork, and a Take cell.
var shapeCells = fmt.Sprintf(`[{"r":1,"c":1,"rs":2,"cs":2,"kind":"destination","n":%d},
	{"r":1,"c":3,"kind":"source","n":%d,"caption":"A very long source name that needs many lines in a cell"},
	{"r":2,"c":3,"kind":"destination","n":5,"art":"icon:camera","caption":"Long name with artwork"},{"r":2,"c":4,"kind":"take"}]`, simDst, simSrc)

// holdsShape measures one cell and one merged cell. The gaps are equal in both directions, so a cell is a little wider
// than its shape: 6% allows that and no more.
func holdsShape(b *tab, what, one, merged string, want float64) {
	b.t.Helper()
	b.waitFor(what+": drawn", fmt.Sprintf(`!!document.querySelector(%q) && !!document.querySelector(%q)`, one, merged))
	boxes := b.stillBoxes(one, merged)
	for i, name := range []string{"a cell", "a merged cell of 2 by 2"} {
		w, h := boxes[i].Right-boxes[i].Left, boxes[i].Bottom-boxes[i].Top
		if got := w / h; math.Abs(got/want-1) > 0.06 {
			b.t.Errorf("%s: %s is %.0f by %.0f, %.3f to 1, want %.3f", what, name, w, h, got, want)
		}
	}
}

func TestChromeCellShape(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	b.leave.Store(true)
	const wide, tv = 16.0 / 9, 4.0 / 3
	const one, merged = ".sode-panel__cell--source", ".sode-panel__cell--destination"
	noScroll := `document.documentElement.scrollHeight <= innerHeight && document.documentElement.scrollWidth <= innerWidth`

	ids := map[string]string{}
	for i, c := range []struct {
		name, settings string
		want           float64
	}{
		{"wide", `{"cellShape":"16:9"}`, wide},
		{"tv", `{"cellShape":"4:3"}`, tv},
		{"square", `{"cellShape":"square"}`, 1},
		{"old", `{}`, 1},
		{"multiview", `{"multiview":true}`, wide},
		{"multiview off", `{"multiview":false}`, 1},
	} {
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Shape %s","rows":4,"cols":4,"acts":"public","cells":%s}`, c.name, shapeCells))
		ids[c.name] = id
		// A save, since a create gives a panel with no shape 16:9.
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, fmt.Sprintf(`{"name":"Shape %s","rows":4,"cols":4,"acts":"public","settings":%s,"cells":%s}`, c.name, c.settings, shapeCells)); rec.Code != 200 {
			t.Fatalf("%s: %d %s", c.name, rec.Code, rec.Body)
		}
		for _, s := range [][2]int{{1440, 900}, {1920, 600}, {900, 1300}} {
			sizeTo(b, s[0], s[1])
			b.open(srv.URL + "/panels/" + id + "?instance=Desk")
			what := fmt.Sprintf("%s at %dx%d", c.name, s[0], s[1])
			holdsShape(b, what, one, merged, c.want)
			b.waitFor(what+": the page does not scroll", noScroll)
			if i < 3 {
				b.shot(fmt.Sprintf("panel-%s-%dx%d", c.name, s[0], s[1]))
			}
		}
	}

	sizeTo(b, 1440, 900)
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+ids["multiview off"], ana, fmt.Sprintf(`{"name":"Shape multiview off","rows":4,"cols":4,"acts":"public","settings":{"cellShape":"4:3"},"cells":%s}`, shapeCells)); rec.Code != 200 {
		t.Fatalf("live change: %d %s", rec.Code, rec.Body)
	}
	b.open(srv.URL + "/panels/" + ids["multiview off"] + "?instance=Desk")
	holdsShape(b, "after a change", one, merged, tv)

	// A long name fits its narrow square cell (namefit.js), so the squares keep their shape with Multiview off too.
	sizeTo(b, 700, 900)
	for _, settings := range []string{`{"cellShape":"square"}`, `{"cellShape":"square","multiview":true}`} {
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Narrow","rows":4,"cols":8,"acts":"public","settings":%s,"cells":[
			{"r":1,"c":1,"kind":"destination","n":5,"caption":"A long name of many words that goes on"}]}`, settings))
		b.open(srv.URL + "/panels/" + id + "?instance=Desk")
		b.waitFor("the narrow panel, with the start and the end of the name", `(() => { const x = document.querySelector('.sode-panel__cell--destination')?.innerText.replace(/\s+/g, ' ') || ''; return /^A l/.test(x) && /goes on/.test(x); })()`)
		box := b.stillBoxes(".sode-panel__grid")[0]
		if (box.Bottom-box.Top)/(box.Right-box.Left) > 0.55 {
			t.Errorf("%s: the grid is %.0f by %.0f, so its cells are not square", settings, box.Right-box.Left, box.Bottom-box.Top)
		}
	}
	sizeTo(b, 1440, 900)

	// The gaps are large beside the squares of a small picture, so the whole 4 by 4 picture is measured.
	thumbs := func(where, row string) {
		t.Helper()
		for name, want := range map[string]float64{"wide": wide, "tv": tv, "square": 1, "old": 1, "multiview": wide} {
			sel := fmt.Sprintf(row, ids[name])
			b.waitFor(where+": "+name, fmt.Sprintf(`!!document.querySelector(%q)`, sel+" .sode-ov__thumb"))
			box := b.stillBoxes(sel + " .sode-ov__thumb")[0]
			got := (box.Right - box.Left) / (box.Bottom - box.Top)
			if math.Abs(got/want-1) > 0.03 {
				t.Errorf("%s: the picture of %s is %.3f to 1, want %.3f", where, name, got, want)
			}
		}
	}
	b.open(srv.URL + "/panels/public")
	thumbs("the public directory", `a[href*="%s"]`)
	b.shot("public")
	b.open(srv.URL + "/panels")
	b.waitFor("the page is ready", `!!document.querySelector('.sode-lock.is-on') || !!document.querySelector('.sode-ov__item')`)
	if b.eval(`!!document.querySelector('.sode-lock.is-on')`) == true {
		signInOnPad(b)
	}
	thumbs("the panels page", `.sode-ov__item[data-id="%s"]`)
	b.shot("panels")
	b.check()
}

// The editor's grid and the Live Editor follow the choice, a new panel starts at 16:9, and no press moves a control.
func TestChromeButtonsStayInPlaceCellShape(t *testing.T) {
	b, a, ana, id := editorTab(t, fmt.Sprintf(`{"name":"Producer","rows":4,"cols":4,"settings":{"cellShape":"square"},"cells":%s}`, shapeCells))
	b.leave.Store(true)
	waitNamesAndTally(t, a, ana)
	b.waitFor("the loaded panel", `document.getElementById('ed-state').textContent === 'Saved' && document.fonts.status === 'loaded'`)
	const one, merged = "#ed-grid .sode-ed__sq--source", "#ed-grid .sode-ed__sq--destination"
	for _, w := range []int{1440, 1000, 740} {
		sizeTo(b, w, 900)
		b.eval(`document.getElementById('tab-ed-panel').click(); new Promise((r) => setTimeout(() => r(true), 300))`)
		for _, s := range []struct {
			value string
			want  float64
		}{{"16:9", 16.0 / 9}, {"4:3", 4.0 / 3}, {"square", 1}} {
			what := fmt.Sprintf("%d wide, %s", w, s.value)
			radio := "ed-set-shape-" + s.value
			b.pressHoldsStill(what, "main", fmt.Sprintf(`label[for="%s"]`, radio), fmt.Sprintf(`document.getElementById(%q).checked`, radio))
			holdsShape(b, what, one, merged, s.want)
			b.shot(fmt.Sprintf("editor-%d-%s", w, map[string]string{"16:9": "wide", "4:3": "tv", "square": "square"}[s.value]))
		}
	}

	sizeTo(b, 1440, 900)
	b.eval(`document.querySelector('label[for="ed-set-shape-16:9"]').click(); document.getElementById('ed-save').click(); true`)
	b.waitSaved("the shape saves")
	if got := shapeOf(readPanel(t, a, ana, id)); got != "16:9" {
		t.Errorf("saved the shape %v", got)
	}
	b.eval(`document.getElementById('ed-live').click(); true`)
	holdsShape(b, "the Live Editor", "#ed-live-view .sode-panel__cell--source", "#ed-live-view .sode-panel__cell--destination", 16.0/9)
	b.shot("live")

	b.eval(`location.href = '/panels/editor?new'; true`)
	b.waitFor("a new panel is 16:9 and not changed", `document.getElementById('ed-name')?.value === 'New panel' && document.getElementById('ed-set-shape-16:9')?.checked`)
	b.eval(`document.getElementById('ed-set-kiosk').click(); true`)
	b.waitFor("another setting keeps the shape", `document.getElementById('ed-set-kiosk').checked && document.getElementById('ed-set-shape-16:9').checked`)
	b.check()
}

// With no stored shape, Multiview changes the shape, and the switch stays under the pointer.
func TestChromeButtonsStayInPlaceMultiviewShape(t *testing.T) {
	b, a, ana, id := editorTab(t, fmt.Sprintf(`{"name":"Producer","rows":4,"cols":4,"cells":%s}`, shapeCells))
	b.leave.Store(true)
	waitNamesAndTally(t, a, ana)
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, fmt.Sprintf(`{"name":"Producer","rows":4,"cols":4,"settings":{},"cells":%s}`, shapeCells)); rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	b.reload()
	b.waitFor("the loaded panel", `document.getElementById('ed-state')?.textContent === 'Saved' && document.fonts.status === 'loaded' && document.getElementById('ed-set-shape-square').checked`)
	for _, w := range []int{1440, 1000} {
		sizeTo(b, w, 900)
		b.eval(`document.getElementById('tab-ed-panel').click(); new Promise((r) => setTimeout(() => r(true), 300))`)
		for _, shape := range []string{"16:9", "square"} {
			b.pressHoldsStill(fmt.Sprintf("%d wide, Multiview to %s", w, shape), "main", "label:has(> #ed-set-multiview)", fmt.Sprintf(`document.getElementById('ed-set-shape-%s').checked`, shape))
		}
	}
	b.check()
}
