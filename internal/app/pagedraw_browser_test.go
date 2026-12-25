package app

import (
	"net/http"
	"path"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// drawWatch keeps each place that a part had, from its first frame on. A page's scripts come late (drawSlow), so its
// first frames show the HTML alone.
const drawWatch = `(() => {
	const parts = ['#home-bar', '.sode-m__head', '.sode__box--src', '.sode__box--levels', '#patch', '#clear-all', '.sode-panels__head', '.sode-log__head', '.sode__history', '.sode-ov__find', '.sode-pub__top', '#panel-title', '#panel-grid'];
	window.sodePlaces = {};
	window.sodeWords = [];
	// The observer gives the places that the frame paints, after the page's own ResizeObservers.
	const seen = (es, io) => {
		io.disconnect();
		for (const { target, boundingClientRect: r } of es) {
			if (!r.width) continue;
			const s = parts.find((p) => target.matches(p));
			const at = [r.left, r.top, r.width, ...(target.matches('header') ? [r.height] : [])].map(Math.round).join(' ');
			const had = (window.sodePlaces[s] ||= []);
			if (had.at(-1) !== at) had.push(at);
		}
	};
	const look = () => {
		const io = new IntersectionObserver(seen);
		for (const s of parts) {
			const n = document.querySelector(s);
			// A part that does not show, or a grid with nothing in it, has no place yet.
			if (n && getComputedStyle(n).visibility === 'visible' && (s !== '#panel-grid' || n.childElementCount)) io.observe(n);
		}
		const t = document.body?.innerText || '';
		for (const w of ['History is empty', 'No presets yet', 'Source 10', 'Source 11']) if (t.includes(w) && !window.sodeWords.includes(w)) window.sodeWords.push(w);
		requestAnimationFrame(look);
	};
	requestAnimationFrame(look);
})()`

// drawSlow, while late is on, holds each script but the ones in <head>, and each API answer.
func drawSlow(h http.Handler, late *atomic.Bool) http.Handler {
	head := map[string]bool{"prefs.js": true, "prepaint.js": true, "early.js": true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f := path.Base(r.URL.Path); late.Load() && (strings.HasPrefix(r.URL.Path, "/api/") || strings.HasSuffix(f, ".js") && !head[f]) {
			time.Sleep(60 * time.Millisecond)
		}
		h.ServeHTTP(w, r)
	})
}

// A page draws each part one time, in its place, and shows no word that the real data then replaces.
func TestChromePagesDrawInPlace(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Presets = []config.Preset{{ID: "p1", Name: "Studio", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}}}
	})
	srv := seamServer(t, a)
	var late atomic.Bool
	srv.Config.Handler = drawSlow(srv.Config.Handler, &late)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons := makePanel(t, a, ana, `{"name":"Wall","rows":1,"cols":3,"cells":[{"r":1,"c":1,"kind":"source","n":10},{"r":1,"c":2,"kind":"take"}]}`)
	grid := makePanel(t, a, ana, `{"name":"Grid","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"}}`)
	makePanel(t, a, ana, `{"name":"Lobby","rows":1,"cols":1,"cells":[{"r":1,"c":1,"kind":"take"}],"acts":"public"}`)
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	late.Store(true)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": drawWatch})

	const bar = `document.querySelector('.sode-bar__tools') && document.querySelector('.sode__state')`
	for _, p := range []struct {
		name, url, ready string
		phone, signedOut bool
	}{
		{"the main page", "/", `document.documentElement.dataset.conn === 'up' && document.querySelector('[data-preset-key]')`, false, false},
		{"the phone main page", "/", `document.documentElement.dataset.conn === 'up'`, true, false},
		{"/panels", "/panels", bar + ` && document.querySelector('.sode-ov__item')`, false, false},
		{"the phone /panels", "/panels", bar + ` && document.querySelector('.sode-ov__item')`, true, false},
		{"the editor", "/panels/editor?panel=" + buttons, bar, false, false},
		{"/log", "/log", bar, false, false},
		{"a Buttons panel", "/panels/" + buttons, `document.querySelector('.sode-panel__cell--source .sode-panel__text')?.textContent`, false, false},
		{"a Grid panel", "/panels/" + grid, `document.querySelector('.sode-gridpanel__xp')`, false, false},
		{"the phone Grid panel", "/panels/" + grid, `document.querySelector('.sode-gridpanel__xp')`, true, false},
		{"/panels/public", "/panels/public", bar + ` && document.querySelector('.sode-pub__tile')`, false, false},
		{"the phone /panels/public", "/panels/public", bar + ` && document.querySelector('.sode-pub__tile')`, true, false},
		{"/panels/public signed out", "/panels/public", bar + ` && document.querySelector('.sode-pub__tile')`, false, true},
		{"the phone /panels/public signed out", "/panels/public", bar + ` && document.querySelector('.sode-pub__tile')`, true, true},
	} {
		if p.signedOut {
			b.call("Storage.clearDataForOrigin", map[string]any{"origin": srv.URL, "storageTypes": "cookies,local_storage"})
			b.eval(`sessionStorage.clear(); true`)
		}
		w, h := 1440, 900
		if p.phone {
			w, h = 375, 812
		}
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": p.phone})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": p.phone, "maxTouchPoints": 5})
		b.open(srv.URL + p.url)
		b.waitFor(p.name+" is ready", `location.href.startsWith('`+srv.URL+p.url+`') && document.readyState === 'complete' && !document.documentElement.hasAttribute('data-sode-lock') && !!(`+p.ready+`)`)
		b.eval(`new Promise((ok) => setTimeout(ok, 400))`)
		if words := b.eval(`window.sodeWords.filter((w) => !document.body.innerText.includes(w)).join(', ')`); words != "" {
			t.Errorf("%s shows for a moment: %v", p.name, words)
		}
		b.shot(strings.ReplaceAll(p.name, "/", "_"))
		if b.eval(`Object.keys(window.sodePlaces).length`) == 0.0 {
			t.Errorf("%s: the check saw none of its parts", p.name)
		}
		if moved := b.eval(`JSON.stringify(Object.fromEntries(Object.entries(window.sodePlaces).filter(([, v]) => v.length > 1)))`); moved != "{}" {
			t.Errorf("%s moves its parts (left top width, and height of a header): %v", p.name, moved)
		}
	}

	b.check()

	// A panel page that cannot open its panel says why under its header. The refused key logs a 401, so no check after it.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("the main page again", `document.documentElement.dataset.conn === 'up'`)
	b.open(srv.URL + "/panels/lobby-gone#key=sode_gone")
	b.waitFor("the refusal under the header", `document.getElementById('panels-note')?.textContent && getComputedStyle(document.querySelector('.sode-panels__head')).visibility === 'visible'`)
}
