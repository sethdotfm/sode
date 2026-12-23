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
	const parts = ['#home-bar', '.sode__box--src', '.sode__box--levels', '#patch', '#clear-all', '.sode-panels__head', '.sode-log__head', '.sode__history', '.sode-ov__find'];
	window.sodePlaces = {};
	window.sodeWords = [];
	const look = () => {
		for (const s of parts) {
			const n = document.querySelector(s);
			const r = n?.getBoundingClientRect();
			if (!r?.width) continue;
			const at = [r.left, r.top, r.width].map(Math.round).join(' ');
			const had = (window.sodePlaces[s] ||= []);
			if (had.at(-1) !== at) had.push(at);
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
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	late.Store(true)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": drawWatch})

	const bar = `document.querySelector('.sode-bar__tools') && document.querySelector('.sode__state')`
	for _, p := range []struct {
		name, url, ready string
		phone            bool
	}{
		{"the main page", "/", `document.documentElement.dataset.conn === 'up' && document.querySelector('[data-preset-key]')`, false},
		{"the phone main page", "/", `document.documentElement.dataset.conn === 'up'`, true},
		{"/panels", "/panels", bar + ` && document.querySelector('.sode-ov__item')`, false},
		{"the editor", "/panels/editor?panel=" + buttons, bar, false},
		{"/log", "/log", bar, false},
		{"a Buttons panel", "/panels/" + buttons, `document.querySelector('.sode-panel__cell--source .sode-panel__text')?.textContent`, false},
		{"a Grid panel", "/panels/" + grid, `document.querySelector('.sode-gridpanel__xp')`, false},
	} {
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
		// A Grid panel's header moves into the grid's own bar, and only the panel says that it is a Grid.
		if p.name == "a Grid panel" {
			continue
		}
		if moved := b.eval(`JSON.stringify(Object.fromEntries(Object.entries(window.sodePlaces).filter(([, v]) => v.length > 1)))`); moved != "{}" {
			t.Errorf("%s moves its parts (left top width): %v", p.name, moved)
		}
	}
	b.check()
}
