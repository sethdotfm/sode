package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// mvLineSim names two windows of MV 3. The second has a long name and is held, so a source press on it is refused.
func mvLineSim(t *testing.T) string {
	return startSim(t, simNames(t, "dst 2 MV 3 PIP 1", "dst 4 MV 3 PIP 12 REAR", "src 2 CAM 1", "src 3 CAM 2"), "SIM_PROTECTS=4:1:112")
}

// The text on the held cell is the longest that the editor takes.
const mvLineHeld = "MV 3 bottom right, the long replay strip"

func mvLinePanel(name string, v mvLineView) string {
	return fmt.Sprintf(`{"name":%q,"rows":2,"cols":4,"settings":{"mode":"take","multiview":true,"askInstanceName":%t%s},"pages":[
		{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":2,"page":"cams"},{"r":1,"c":2,"kind":"destination","n":4,"page":"cams","caption":%q},{"r":2,"c":3,"kind":"clear"},{"r":2,"c":4,"kind":"take"}]},
		{"id":"cams","cells":[{"r":1,"c":1,"kind":"source","n":2},{"r":1,"c":2,"kind":"source","n":3},{"r":2,"c":1,"kind":"backToMultiview"},{"r":2,"c":3,"kind":"clear"},{"r":2,"c":4,"kind":"take"}]}]}`, name, v.form, v.set, mvLineHeld)
}

type mvLineView struct {
	name, set, scale string
	w, h             int
	phone, form      bool
}

var mvLineViews = []mvLineView{
	{"desktop", "", "100", 1280, 713, false, false},
	{"kiosk", `,"kiosk":true`, "100", 1280, 713, false, false},
	{"narrow kiosk at Scale 150", `,"kiosk":true`, "150", 820, 700, false, false},
	{"phone", "", "100", 390, 844, true, false},
	{"phone kiosk", `,"kiosk":true`, "100", 390, 844, true, false},
	{"small phone at Scale 150", "", "150", 320, 568, true, false},
	{"small phone kiosk at Scale 150", `,"kiosk":true`, "150", 320, 568, true, false},
	{"desktop with the name form", "", "100", 1280, 713, false, true},
	{"small phone with the name form", "", "150", 320, 568, true, true},
}

const mvLineJS = `(() => {
	// The place of the row, and where the grid starts. On a small phone, two Pages can have rows of different heights.
	window.rowAndGrid = () => {
		const at = (id) => { const r = document.getElementById(id).getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map((n) => Math.round(n * 10) / 10); };
		return at('panel-foot').join(' ') + ' | ' + at('panel-grid').slice(0, 3).join(' ');
	};
	window.listen = () => {
		window.heard = [];
		const says = (l) => window.heard.push(...l.filter((r) => r.type !== 'attributes' || r.target.getAttribute(r.attributeName) !== r.oldValue).map((r) => r.type + ' ' + r.target.textContent));
		new MutationObserver(says).observe(document.getElementById('panel-status'), { attributeFilter: ['hidden', 'role', 'aria-live'], attributeOldValue: true, childList: true, characterData: true, subtree: true });
		return true;
	};
	// The row is over the grid, and its text is inside it and not on the Instance name form. A phone scrolls a text that is too long.
	window.rowFits = () => {
		const at = (id) => document.getElementById(id).getBoundingClientRect(), foot = at('panel-foot'), s = at('panel-status');
		const form = at('panel-device');
		if (getComputedStyle(document.getElementById('panel-device')).visibility === 'visible' && form.width && s.right > form.left + 0.5 && s.left < form.right - 0.5 && s.bottom > form.top + 0.5) return false;
		return foot.top >= 0 && foot.bottom <= at('panel-grid').top + 0.5 && s.top >= foot.top - 0.5 && s.bottom <= foot.bottom + 0.5 && s.left >= 0 && s.right <= innerWidth + 0.5 && document.documentElement.scrollWidth <= innerWidth;
	};
})();`

func mvLineOpen(t *testing.T) (*tab, *App, string, string, func(sub *testing.T, v mvLineView) string) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS + mvLineJS})
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	a := simApp(t, mvLineSim(t), func(c *config.Config) { c.Routers[0].NameLength = 16 })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitRouterRead(t, a, ana, routerUIDs(a)[0], "MV 3 PIP 1")
	signed := false
	return b, a, ana, srv.URL, func(sub *testing.T, v mvLineView) string {
		b.t = sub
		id := makePanel(sub, a, ana, mvLinePanel("Before", v))
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": v.h, "deviceScaleFactor": 1, "mobile": v.phone})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": v.phone, "maxTouchPoints": 5})
		b.open(srv.URL + "/panels/" + id)
		if !signed {
			signInOnPad(b)
			signed = true
		}
		b.waitFor("the page", `document.readyState === 'complete' && !document.documentElement.dataset.sodeLock && innerWidth === `+fmt.Sprint(v.w))
		b.eval(`import('/device.js').then((m) => { m.setPref('scale', '` + v.scale + `'); return true; })`)
		b.waitFor("the windows", `cells('destination')[0]?.textContent.includes('MV 3 PIP 1') && document.fonts.status === 'loaded' && document.documentElement.dataset.scale === '`+v.scale+`' && (document.documentElement.dataset.layout === 'phone') === `+fmt.Sprint(v.phone))
		settle(b)
		return id
	}
}

// The row says the next step on both kinds of Page. A status and the update banner take its place, and no cell moves.
// A screen reader hears the line one time and not at each tally.
func TestChromeMultiviewSaysWhatToDo(t *testing.T) {
	b, a, ana, _, open := mvLineOpen(t)
	for _, v := range mvLineViews {
		t.Run(v.name, func(sub *testing.T) {
			id := open(sub, v)
			defer func() { b.t = t }()
			b.waitFor("the line of a Multiview Page", `row() === 'Choose a window to change.' && rowFits()`)
			b.shot("window")
			place, cells := b.eval(`rowAndGrid()`), any(nil)
			held := func(when string) {
				sub.Helper()
				laidOut(b)
				if now := b.eval(`rowAndGrid()`); now != place {
					sub.Errorf("%s moved the row or the grid\nwas %v\nnow %v", when, place, now)
				}
				if now := b.eval(panelBoxes); cells != nil && now != cells {
					sub.Errorf("%s moved the cells\nwas %v\nnow %v", when, cells, now)
				}
			}
			b.eval(`press('destination'); true`)
			b.waitFor("the line of a Source Page", `row() === 'Choose a source for MV 3 PIP 1.' && rowFits()`)
			b.shot("source")
			held("the Source Page")
			cells = b.eval(panelBoxes)

			b.eval(`listen()`)
			for i := range 3 {
				if rec := apiSend(a, "POST", "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":%d,"dst":2}]}`, 2+i%2)); rec.Code != 200 {
					sub.Fatalf("take: %d %s", rec.Code, rec.Body.String())
				}
				b.waitFor("the tally shows", fmt.Sprintf(`cells('source')[%d].dataset.s === 'current'`, i%2))
			}
			b.eval(`after(1200)`)
			if got := evalText(b, `heard.join('; ')`); got != "" {
				sub.Errorf("the tallies changed the live region: %s", got)
			}
			if n := b.eval(`document.getElementById('panel-status').getAttribute('role') === 'status' && [...document.querySelectorAll('main *')].filter((n) => !n.children.length && n.textContent.includes('Choose a source')).length`); n != float64(1) {
				sub.Errorf("the line is on the page %v times", n)
			}

			b.eval(`press('backToMultiview'); true`)
			b.waitFor("Back", `row() === 'Choose a window to change.'`)
			b.eval(`press('destination', 1); true`)
			b.waitFor("a long name", `row() === '`+mvLineHeld+` is protected. Choose a different window.' && rowFits()`)
			b.shot("long")
			held("a long name")
			b.eval(`press('source'); true`)
			refused := `row() === 'Changing ` + mvLineHeld + `. ` + mvLineHeld + ` is protected' && rowFits() && (() => { const p = document.getElementById('panel-status'), s = p.getBoundingClientRect(), r = p.lastElementChild.getClientRects()[0]; return r.top >= s.top - 2 && r.bottom <= s.bottom + 2; })()`
			b.waitFor("the refusal takes the place of the line", refused)
			b.shot("refused")
			held("the refusal")
			if b.eval(`after(1500).then(() => `+refused+`)`) != true {
				sub.Errorf("the refusal went with no press: %v", b.eval(`row()`))
			}
			b.eval(`press('clear'); true`)
			b.waitFor("the line again", `row() === '`+mvLineHeld+` is protected. Choose a different window.'`)

			if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, mvLinePanel("After", v)); rec.Code != 200 {
				sub.Fatalf("save: %d %s", rec.Code, rec.Body.String())
			}
			b.waitFor("the banner takes the place of the line, and the name stays", `!document.getElementById('panel-update').hidden && row() === 'Changing `+mvLineHeld+`.' && rowFits()`)
			b.shot("banner")
			held("the banner")
			b.eval(`document.getElementById('panel-apply').click(); true`)
			b.waitFor("the line after the update", `document.getElementById('panel-update').hidden && row() === '`+mvLineHeld+` is protected. Choose a different window.'`)
			held("the update")
		})
	}
	b.check()
}

// No control moves when a text takes the place of the line, or the line comes back.
func TestChromeButtonsStayInPlaceMultiviewLine(t *testing.T) {
	b, _, _, url, open := mvLineOpen(t)
	for _, v := range mvLineViews {
		t.Run(v.name, func(sub *testing.T) {
			open(sub, v)
			defer func() { b.t = t }()
			p := stillPage{tab: b, url: url}
			b.waitFor("the line", `row() === 'Choose a window to change.'`)
			b.eval(`press('destination', 1); true`)
			b.waitFor("the Source Page", `row() === '`+mvLineHeld+` is protected. Choose a different window.'`)
			b.eval(`after(500)`)
			p.pressHoldsStill("a refused source", "main", ".sode-panel__cell--source", `row().endsWith('is protected')`)
			p.pressHoldsStill("Clear", "main", ".sode-panel__cell--clear", `row() === '`+mvLineHeld+` is protected. Choose a different window.'`)
		})
	}
	b.check()
}
