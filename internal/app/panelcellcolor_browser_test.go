package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// A display cell's own color (editor Cell tab > Color). The panel page and the editor draw a light and a dark color in
// both tones, the same way. The words read at 4.5:1 or more in light and dark. A cell with no color keeps the kit
// look. The Cell tab shows Color only for display cells, sets a color and a tone, and No color clears both. Each Role
// color is set, and a cell's own color still wins: no Role color applies to a display cell.
func TestChromePanelCellColor(t *testing.T) {
	const (
		light = "#ffe680"
		dark  = "#1a2b4c"
	)
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.SourceColor, c.DestinationColor, c.PresetColor, c.TakeColor = "#1e3a8a", "#7ae85a", "#d946ef", "#2d1b69"
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Colors","rows":1,"cols":6,"cells":[
		{"r":1,"c":1,"kind":"info","color":%[1]q},{"r":1,"c":2,"kind":"info","color":%[1]q,"tone":"solid"},
		{"r":1,"c":3,"kind":"current","color":%[2]q},{"r":1,"c":4,"kind":"pageName","color":%[2]q,"tone":"solid"},
		{"r":1,"c":5,"kind":"panelName"},{"r":1,"c":6,"kind":"source","n":1}]}`, light, dark))
	colored := []int{1, 2, 3, 4}
	rgbOf := func(sel string) string {
		return fmt.Sprint(b.eval(`(() => { const n = document.querySelector(` + fmt.Sprintf("%q", sel) + `); return n ? ` + roleRGB + `(getComputedStyle(n).backgroundColor) : 'none'; })()`))
	}
	setTheme := func(theme string) {
		b.eval(`document.documentElement.dataset.theme = '` + theme + `'; true`)
		b.waitFor("colors settled", `document.getAnimations().every((a) => a.playState !== 'running')`)
	}
	// fills[theme][column] on the panel page, for the editor to match.
	fills := map[string]map[int]string{}
	look := func(where string, sel func(int) string) {
		t.Helper()
		for _, theme := range []string{"light", "dark"} {
			setTheme(theme)
			if fills[theme] == nil {
				fills[theme] = map[int]string{}
			}
			for _, c := range colored {
				if r, _ := b.eval(contrastJS + `('` + sel(c) + `')`).(float64); r < 4.5 {
					t.Errorf("%s, %s theme, column %d: contrast %.2f:1, want at least 4.5:1", where, theme, c, r)
				}
				got := rgbOf(sel(c))
				if want, seen := fills[theme][c]; seen && got != want {
					t.Errorf("%s, %s theme, column %d: fill %s, want %s as on the panel page", where, theme, c, got, want)
				}
				fills[theme][c] = got
			}
			if got, want := rgbOf(sel(2)), hexRGB(t, light); got != want {
				t.Errorf("%s, %s theme: a solid light cell fills with %s, want %s", where, theme, got, want)
			}
			if got, want := rgbOf(sel(4)), hexRGB(t, dark); got != want {
				t.Errorf("%s, %s theme: a solid dark cell fills with %s, want %s", where, theme, got, want)
			}
			if rgbOf(sel(1)) == hexRGB(t, light) || rgbOf(sel(3)) == hexRGB(t, dark) {
				t.Errorf("%s, %s theme: a muted cell fills with its full color", where, theme)
			}
		}
	}

	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	cell := func(c int) string { return fmt.Sprintf("#panel-grid > .sode-panel__cell:nth-child(%d)", c) }
	b.waitFor("the panel is drawn", `!document.documentElement.dataset.sodeLock && document.querySelectorAll('#panel-grid > .sode-panel__cell').length === 6`)
	b.waitFor("the Role colors are set", `['source', 'destination', 'preset', 'take'].every((k) => document.documentElement.hasAttribute('data-sode-' + k))`)
	look("panel page", cell)
	if v := b.eval(`document.querySelector('` + cell(5) + `').hasAttribute('data-tone')`); v != false {
		t.Error("a Panel Name cell with no color has a tone mark")
	}
	b.shot("page")

	// The panel pages share one page lock, so the editor is open already.
	b.open(srv.URL + "/panels/editor?panel=" + id)
	b.waitFor("the panel loads", `!document.documentElement.dataset.sodeLock && document.getElementById('ed-name').value === 'Colors' && !!document.querySelector('.sode-ed__sq[data-r="1"][data-c="6"]')`)
	sq := func(c int) string { return fmt.Sprintf(`.sode-ed__sq[data-r="1"][data-c="%d"]`, c) }
	look("editor", sq)
	setTheme("light")

	field := `document.getElementById('ed-cell-color-field')`
	pressSquare(b, 1, 6, false)
	b.waitFor("a Source cell has no Color", `document.getElementById('ed-cell-kind').textContent.startsWith('Source') && `+field+`.hidden`)
	pressSquare(b, 1, 5, false)
	b.waitFor("a Panel Name cell has Color, with no color and the tone off", `!`+field+`.hidden && document.getElementById('ed-cell-color').value === '' && document.getElementById('ed-cell-tone').disabled`)
	// A color that looks like a status gives a warning that names it (hard rule 6), and nothing moves.
	stillPage{tab: b, url: srv.URL}.stillAct("the warning of a Cell color", "#ed-cell-color-field", `(() => { const f = document.getElementById('ed-cell-color'); f.value = '#ffcc00'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`, `document.querySelector('#ed-cell-color-field .sode__colornote').textContent === 'This color looks like Take, and what waits for it.' && document.querySelector('`+sq(5)+`').dataset.tone === 'muted'`)
	b.shot("editor-warning")
	b.eval(`const f = document.getElementById('ed-cell-color'); f.value = '#3A7BD5'; f.dispatchEvent(new Event('input', { bubbles: true })); true`)
	b.waitFor("the square is muted in the color", `document.querySelector('`+sq(5)+`').dataset.tone === 'muted' && !document.getElementById('ed-cell-tone').disabled`)
	b.eval(`document.getElementById('ed-cell-tone').click(); true`)
	b.waitFor("the square is solid and the switch is on", `document.querySelector('`+sq(5)+`').dataset.tone === 'solid' && document.getElementById('ed-cell-tone').checked`)
	if got, want := rgbOf(sq(5)), hexRGB(t, "#3a7bd5"); got != want {
		t.Errorf("a solid square fills with %s, want %s", got, want)
	}
	b.shot("editor")
	pressSquare(b, 1, 1, false)
	b.waitFor("the Info cell shows its color", `document.getElementById('ed-cell-color').value === '`+light+`'`)
	b.eval(`document.getElementById('ed-cell-color-clear').click(); true`)
	b.waitFor("No color gives the kit look back", `!document.querySelector('`+sq(1)+`').hasAttribute('data-tone')`)
	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitFor("saved", `document.getElementById('ed-state').textContent === 'Saved'`)
	cells := page1Cells(readPanel(t, a, ana, id))
	first, fifth := cells[0].(map[string]any), cells[4].(map[string]any)
	if _, has := first["color"]; has || first["tone"] != nil {
		t.Errorf("a cleared cell keeps %v", first)
	}
	if fifth["color"] != "#3a7bd5" || fifth["tone"] != "solid" {
		t.Errorf("the new color is stored as %v, want #3a7bd5 solid", fifth)
	}
	b.check()
}
