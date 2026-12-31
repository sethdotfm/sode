package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// headingPanel stores the headings last, so the page must put them before their rows. The heading at 3, 1 covers two
// rows, the one at 1, 6 is long and the one at 2, 6 has no text yet.
const headingPanel = `{"name":"Picker","rows":4,"cols":6,"settings":{"askInstanceName":false,"cellShape":%q%s},"cells":[
	{"r":1,"c":2,"kind":"source","n":2,"caption":"CAM 1"},{"r":1,"c":3,"kind":"source","n":3,"caption":"CAM 2"},{"r":2,"c":2,"kind":"source","n":4,"caption":"CAM 3"},
	{"r":3,"c":2,"kind":"source","n":5,"caption":"REPLAY A"},{"r":4,"c":2,"kind":"source","n":6,"caption":"REPLAY B"},
	{"r":4,"c":5,"kind":"info","caption":"Here"},{"r":4,"c":6,"kind":"take"},
	{"r":1,"c":1,"kind":"info","show":["heading"],"caption":"Cameras","color":"#3a7bd5"},
	{"r":3,"c":1,"rs":2,"kind":"info","show":["heading"],"caption":"Replay"},
	{"r":1,"c":6,"kind":"info","show":["heading"],"caption":"Graphics and stills of the evening shows"},
	{"r":2,"c":6,"kind":"info","show":["heading"]}]}`

// headingFaults gives what is wrong with the look of the headings that sel matches.
const headingFaults = `((sel, text) => [...document.querySelectorAll(sel)].flatMap((n) => {
	const s = getComputedStyle(n), c = n.getBoundingClientRect(), bad = [];
	const clear = (v) => /, 0\)$|\/ 0\)$|transparent/.test(v);
	if ((parseFloat(s.borderTopWidth) && !clear(s.borderTopColor)) || s.boxShadow !== 'none' || s.backgroundImage !== 'none' || !clear(s.backgroundColor)) bad.push('a box');
	for (const t of n.querySelectorAll(text)) {
		const r = document.createRange(); r.selectNodeContents(t);
		const probe = document.body.appendChild(document.createElement('i')); probe.style.color = 'var(--bl-text-muted)';
		if (getComputedStyle(t).color !== getComputedStyle(probe).color) bad.push('the color ' + getComputedStyle(t).color);
		probe.remove();
		const lines = [...r.getClientRects()].filter((x) => x.width), end = c.right - parseFloat(s.paddingRight) - parseFloat(s.borderRightWidth);
		if (!lines.length) bad.push('no text');
		if (Math.abs(Math.max(...lines.map((x) => x.right)) - end) > 1) bad.push('its text ends ' + (end - Math.max(...lines.map((x) => x.right))) + ' px before the cell does');
		if (lines.some((x) => x.top < c.top - 0.5 || x.bottom > c.bottom + 0.5 || x.left < c.left - 0.5)) bad.push('text out of the cell');
		const mid = (Math.min(...lines.map((x) => x.top)) + Math.max(...lines.map((x) => x.bottom))) / 2;
		if (text === '[role=heading]' && Math.abs(mid - (c.top + c.bottom) / 2) > 1.5) bad.push('text not in the middle');
	}
	return bad.map((x) => n.textContent + ': ' + x);
}).join('; '))`

// A Heading names a group of cells: words with no box, and a heading for a screen reader.
func TestChromePanelHeading(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleTrusted })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	signed := false
	for _, v := range []struct {
		name, shape, more, scale, theme, density string
		w, h                                     int
		phone                                    bool
	}{
		{"1440-dark", "16:9", "", "100", "dark", "2", 1440, 900, false},
		{"1440-light", "16:9", "", "100", "light", "2", 1440, 900, false},
		{"3840-dark", "16:9", "", "100", "dark", "2", 3840, 2160, false},
		{"1180-touch-kiosk", "16:9", `,"kiosk":true`, "100", "dark", "2", 1180, 820, false},
		{"390-phone-dark", "16:9", "", "100", "dark", "2", 390, 844, true},
		{"1440-scale130", "16:9", "", "130", "dark", "2", 1440, 900, false},
		{"1440-density1", "4:3", "", "100", "dark", "1", 1440, 900, false},
		{"1440-density3", "16:9", "", "100", "light", "3", 1440, 900, false},
		{"1440-square", "square", "", "100", "dark", "2", 1440, 900, false},
	} {
		t.Run(v.name, func(sub *testing.T) {
			b.t = sub
			defer func() { b.t = t }()
			id := makePanel(sub, a, ana, fmt.Sprintf(headingPanel, v.shape, v.more))
			b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": v.h, "deviceScaleFactor": 1, "mobile": v.phone})
			b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": v.phone || v.w == 1180, "maxTouchPoints": 5})
			b.open(srv.URL + "/panels/" + id)
			if !signed {
				signInOnPad(b)
				signed = true
			}
			b.waitFor("the page", `document.readyState === 'complete' && !document.documentElement.dataset.sodeLock`)
			b.eval(`import('/device.js').then((m) => { m.setPref('scale', '` + v.scale + `'); m.setPref('theme', '` + v.theme + `'); m.setPref('density', '` + v.density + `'); return true; })`)
			b.waitFor("the headings", `document.querySelectorAll('#panel-grid [role=heading]').length === 3 && document.documentElement.dataset.theme === '`+v.theme+`' && document.fonts.status === 'loaded' && `+settledJS)
			b.stillBoxes("#panel-grid .sode-heading")
			b.shot("page")
			const read = `(() => { const at = [...document.querySelectorAll('#panel-grid > .sode-panel__cell')]; const i = (t) => at.findIndex((n) => n.textContent === t);
				return JSON.stringify([[...document.querySelectorAll('#panel-grid [role=heading]')].map((h) => h.ariaLevel + h.textContent), i('Cameras') + 1 === i('CAM 1'), i('Replay') + 1 === i('REPLAY A'),
					at.filter((n) => n.matches('.sode-heading')).some((n) => n.matches('button, [tabindex], [data-tone]')), at.filter((n) => n.matches('.sode-heading.bl-panel')).length, document.querySelectorAll('#panel-grid > .bl-panel').length]); })()`
			if got, want := b.eval(read), `[["2Cameras","2Graphics and stills of the evening shows","2Replay"],true,true,false,0,1]`; got != want {
				sub.Errorf("the headings read %v, want %s", got, want)
			}
			if bad := b.eval(headingFaults + `('#panel-grid .sode-heading', '[role=heading]')`); bad != "" {
				sub.Error(bad)
			}
			b.eval(`document.querySelector('.sode-heading').click(); true`)
		})
	}
	b.check()
}

// Find makes a Heading, the Cell tab gives it its text, and the square looks as the panel will.
func TestChromeEditorHeading(t *testing.T) {
	b, a, key, id := editorTab(t, `{"name":"Picker","rows":3,"cols":4,"settings":{"cellShape":"16:9"},"cells":[{"r":1,"c":2,"kind":"source","n":2},{"r":2,"c":1,"kind":"info","caption":"Replay","color":"#3a7bd5"}]}`)
	sizeTo(b, 1440, 900)
	release := func() { b.eval(`document.dispatchEvent(new PointerEvent('pointerup', { bubbles: true })); true`) }
	pressSquare(b, 1, 1, false)
	release()
	b.eval(`document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'h', bubbles: true })); true`)
	b.waitFor("Find has focus", `document.activeElement?.closest('.sode-find')`)
	b.eval(`(() => { const f = document.activeElement; f.value = 'heading'; f.dispatchEvent(new Event('input', { bubbles: true })); })(); true`)
	b.waitFor("one entry, Heading", `document.querySelectorAll('.sode-find__row').length === 1 && document.querySelector('.sode-find__name').textContent === 'Heading'`)
	b.eval(`document.querySelector('.sode-find__row').click(); true`)
	sq := `document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"]')`
	b.waitFor("the square asks for its text", sq+`.textContent === 'Add heading text'`)
	b.eval(`document.activeElement.blur(); true`) // a real press on the grid closes Find
	pressSquare(b, 1, 1, false)
	release()
	b.waitFor("the Cell tab", `document.getElementById('ed-cell-kind').textContent === 'Info, row 1, column 1' && document.querySelector('#ed-cell-show [data-part=heading]').checked && document.getElementById('ed-cell-caption').placeholder === 'Heading text'`)
	b.waitFor("a heading has no color", `document.getElementById('ed-cell-color').disabled && document.getElementById('ed-cell-tone').disabled && document.querySelector('label[for=ed-cell-color]').textContent === 'Color, not for a heading'`)
	b.eval(`(() => { const f = document.getElementById('ed-cell-caption'); f.value = 'Cameras'; f.dispatchEvent(new Event('input', { bubbles: true })); })(); true`)
	b.waitFor("the square has the text", sq+`.textContent === 'Cameras'`)
	b.shot("cell")

	// An Info cell with a text becomes a Heading, and no control moves.
	pressSquare(b, 2, 1, false)
	release()
	b.waitFor("the second cell", `document.getElementById('ed-cell-kind').textContent === 'Info, row 2, column 1'`)
	two := `document.querySelector('.sode-ed__sq[data-r="2"][data-c="1"]')`
	b.pressHoldsStill("Heading in Show", "#ed-side", "label:has(> [data-part=heading])", two+`.matches('.sode-heading:not([data-tone])') && document.getElementById('ed-cell-color').disabled`)
	b.eval(`for (const p of ['panel', 'page', 'instance']) document.querySelector('#ed-cell-show [data-part=' + p + ']').click(); true`)
	b.waitFor("only the heading is left", two+`.textContent === 'Replay'`)
	b.shot("selected")
	pressSquare(b, 3, 3, false) // a selected square has a ring
	release()
	b.waitFor("an empty square", two+`.getAttribute('aria-selected') === 'false'`)
	b.shot("grid")
	if bad := b.eval(headingFaults + `('.sode-ed__sq.sode-heading', '.sode-ed__text')`); bad != "" {
		t.Error(bad)
	}
	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitFor("saved", `document.getElementById('ed-state').textContent === 'Saved'`)
	texts := []string{}
	for _, c := range page1Cells(readPanel(t, a, key, id)) {
		if m := mapOf(c); m["kind"] == "info" {
			texts = append(texts, fmt.Sprint(m["caption"], m["show"], m["n"]))
		}
	}
	if got := strings.Join(texts, "; "); got != "Cameras[heading] <nil>; Replay[heading] <nil>" {
		t.Errorf("stored: %s", got)
	}
	b.check()
}
