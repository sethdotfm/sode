package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The preset of these checks routes 12 destinations. The first is not a pip.
func mvLookPreset(c *config.Config) {
	c.Presets = append(c.Presets, config.Preset{ID: "look", Name: "Look", Items: []config.PresetItem{presetItem(4, []int{1}, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31)}})
}

const mvCellJS = `window.cell = (r, c) => [...document.querySelectorAll('.sode-panel__cell')].find((x) => x.style.gridRowStart === String(r) && x.style.gridColumnStart === String(c)); true`

// Clear, a Preset and an Undo on a Source Page keep the pip, and one Take sends the pips of two Source Pages.
func TestChromeMultiviewKeepsThePip(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), mvLookPreset)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Producer","rows":2,"cols":4,"settings":{"mode":"take","multiview":true},"pages":[
		{"id":"wall","name":"Wall","cells":[
			{"r":1,"c":1,"kind":"destination","n":%d,"page":"cams"},{"r":1,"c":2,"kind":"destination","n":5,"page":"gfx"},{"r":2,"c":4,"kind":"take"}]},
		{"id":"cams","name":"Cams","cells":[
			{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":3,"kind":"backToMultiview"},{"r":1,"c":4,"kind":"take"},
			{"r":2,"c":1,"kind":"clear"},{"r":2,"c":2,"kind":"preset","scope":"everyone","id":"look","name":"Look"},{"r":2,"c":3,"kind":"undo"}]},
		{"id":"gfx","name":"Graphics","cells":[
			{"r":1,"c":1,"kind":"source","n":3},{"r":1,"c":3,"kind":"backToMultiview"},{"r":1,"c":4,"kind":"take"}]}]}`, simDst, simSrc))
	waitNamesAndTally(t, a, ana)
	b.open(srv.URL + "/panels/" + id + "?instance=Desk")
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.querySelector('.sode-lock.is-on')`)
	b.eval(mvCellJS)
	press := func(r, c int) { b.eval(fmt.Sprintf(`cell(%d, %d).click(); true`, r, c)) }
	b.waitFor("the names", `!!cell(1, 1) && cell(1, 1).textContent.includes('DSM1')`)

	press(1, 2)
	press(1, 1)
	press(1, 4)
	waitRouted(t, a, ana, 5, 3)
	press(1, 3)
	press(1, 1)
	pip := `/(Choose a source for|is staged for|to|Changing) DSM1\./.test(document.getElementById('panel-status').textContent)`
	onThePip := func(after string) {
		t.Helper()
		b.waitFor(after+" keeps the pip", pip)
		press(1, 1)
		b.waitFor("a source press after "+after+" goes to the pip", pip+` && cell(1, 1).dataset.state === 'next'`)
	}
	b.waitFor("Undo is ready", pip+` && !cell(2, 3).disabled && cell(1, 4).textContent === 'Take'`)
	press(2, 3)
	b.waitFor("the undo is staged", `cell(2, 3).dataset.s === 'pending'`)
	onThePip("Undo")
	press(2, 1)
	b.waitFor("Clear drops the plan", `cell(1, 4).disabled && cell(1, 1).dataset.s === 'idle'`)
	onThePip("Clear")
	press(2, 1)
	press(2, 2)
	b.waitFor("the preset is staged", `cell(1, 4).textContent === 'Take 12'`)
	onThePip("a Preset")
	b.waitFor("the count has the pip too", `cell(1, 4).textContent === 'Take 13'`)
	b.waitFor("the lock screen is gone", `!document.querySelector('.sode-lock')?.getClientRects().length`)
	b.shot("preset-and-pip")

	press(2, 1)
	press(1, 1)
	b.waitFor("one route has no count", `cell(1, 4).textContent === 'Take'`)
	press(1, 3)
	// Source 3 is on this pip since the first take, so another client moves it first.
	if rec := apiSend(a, "POST", "/api/v1/takes", ana, `{"routes":[{"src":6,"dst":5,"levels":[1]}]}`); rec.Code != 200 {
		t.Fatalf("the other take: %d %s", rec.Code, rec.Body.String())
	}
	waitRouted(t, a, ana, 5, 6)
	press(1, 2)
	b.waitFor("the other Source Page has the new source", `cell(1, 1).dataset.s === 'idle'`)
	press(1, 1)
	b.waitFor("the count on the other Source Page", `cell(1, 4).textContent === 'Take 2'`)
	press(1, 3)
	b.waitFor("both pips are staged", `cell(1, 1).dataset.s === 'staged' && cell(1, 2).dataset.s === 'staged' && cell(2, 4).textContent === 'Take 2'`)
	press(2, 4)
	waitRouted(t, a, ana, simDst, simSrc)
	waitRouted(t, a, ana, 5, 3)
	b.waitFor("no count after the take", `cell(2, 4).textContent === 'Take' && cell(2, 4).disabled`)
	b.check()
}

// The count on Take changes no control, also in the phone's bar, which grows with its text.
func TestChromeButtonsStayInPlaceTakeCount(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), mvLookPreset)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	p := stillPage{tab: b, url: srv.URL}
	signed := false
	// The pulse of a staged cell never ends, so the page would never hold still.
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	for _, c := range []struct{ name, guard, take, count string }{
		{"plain", "none", ``, ``},
		{"caption", "none", `,"caption":"Send all of it to air"`, `Send all of it to air`},
		{"hold", "hold", ``, `Hold to take`},
		{"double", "double", ``, ``},
		{"artwork", "none", `,"art":"icon:zap","hideText":true`, `Take`},
	} {
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Count %s","rows":4,"cols":8,"settings":{"mode":"take","multiview":true,"guard":%q,"askInstanceName":false},"pages":[
			{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":%d,"page":"cams"},{"r":1,"c":2,"kind":"destination","n":5,"page":"cams"}]},
			{"id":"cams","cells":[{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":2,"kind":"backToMultiview"},{"r":2,"c":1,"kind":"preset","scope":"everyone","id":"look","name":"Look"},
				{"r":4,"c":7,"kind":"clear"},{"r":4,"c":8,"kind":"take"%s}]}]}`, c.name, c.guard, simDst, simSrc, c.take))
		for _, s := range []struct {
			w, h  int
			phone bool
			scale string
		}{{1440, 900, false, "100"}, {375, 812, true, "100"}, {320, 640, true, "150"}} {
			t.Run(fmt.Sprintf("%s %d", c.name, s.w), func(sub *testing.T) {
				b.t = sub
				defer func() { b.t = t }()
				p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": s.w, "height": s.h, "deviceScaleFactor": 1, "mobile": s.phone})
				p.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": s.phone, "maxTouchPoints": 5})
				if signed {
					p.eval(`import('/device.js').then((m) => { m.setPref('scale', '` + s.scale + `'); return true; })`)
					p.eval(`localStorage.removeItem('sode-panel-page-` + id + `'); true`)
				}
				p.open(p.url + "/panels/" + id)
				if !signed {
					signInOnPad(b)
					signed = true
				}
				p.waitFor("the panel", `document.querySelector('.sode-panel__cell--destination')?.textContent.includes('DSM1') && !document.querySelector('.sode-lock.is-on') && document.fonts.status === 'loaded'`)
				p.waitFor("the layout", fmt.Sprintf(`(document.documentElement.dataset.layout === 'phone') === %v`, s.phone))
				source, pips := `.sode-panel__cell--source`, `document.querySelectorAll('.sode-panel__cell--destination')`
				take := `document.querySelector('.sode-panel__take')`
				p.eval(pips + `[0].click(); document.querySelector('` + source + `').click(); document.querySelector('.sode-panel__cell--backToMultiview').click(); ` + pips + `[1].click(); true`)
				says := func(n string) string {
					if c.count == "" {
						return take + `.textContent === 'Take ` + n + `'`
					}
					// A caption with no room is cut in the middle, and its whole text is the name of the button (namefit.js).
					return `((w) => w.getAttribute('aria-label') || w.textContent)(` + take + `.querySelector('.sode-panel__text')) + ` + take + `.lastElementChild.textContent === '` + c.count + `(` + n + `)' && ` + take + `.lastElementChild.getClientRects().length > 0`
				}
				p.waitFor("one route to a pip that this Page does not name", `!`+take+`.disabled && `+says("1"))
				p.pressHoldsStill("the second route", "main", source, says("2"))
				p.pressHoldsStill("a preset", "main", ".sode-panel__cell--preset", says("14"))
				if c.guard == "double" {
					p.pressHoldsStill("the first press of a double press", "main", ".sode-panel__take", take+`.textContent === 'Press again(14)'`)
				}
				if c.count != "" && !strings.Contains(c.take, "hideText") {
					if p.eval(`(() => { const [w, n] = `+take+`.querySelectorAll('.sode-panel__text, .sode-panel__count'); const a = w.getBoundingClientRect(), z = n.getBoundingClientRect(), t = `+take+`.getBoundingClientRect();
						return (z.top >= a.bottom - 1 || z.left >= a.right - 1) && z.right <= t.right && z.bottom <= t.bottom; })()`) != true {
						sub.Error("the count covers the words, or Take cuts it")
					}
				}
			})
		}
	}
	b.check()
}
