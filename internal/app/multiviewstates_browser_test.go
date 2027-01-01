package app

import (
	"fmt"
	"strings"
	"testing"
)

// mvStatesJS: words() gives the place of each button and of each word in it but the state. ink() names each text of a
// button with a contrast under 4.5 to 1, and each frame under 3 to 1. held fetches keep a take on its way.
const mvStatesJS = sightJS + `(() => {
	const real = window.fetch;
	window.fetch = (u, i) => (window.hang && i?.method === 'POST' && String(u).endsWith('api/v1/takes') ? new Promise(() => {}) : real(u, i));
	window.words = () => [...document.querySelectorAll('.sode-panel__cell, .sode-tile__name, .sode-tile__cut')].map((n) => {
		const r = n.getBoundingClientRect();
		return n.closest('.sode-panel__cell').className.match(/__cell--(\w+)/)[1] + ' ' + (n.className.match(/sode-tile__\w+/) || '') + ' ' + [r.x, r.y, r.width, r.height].map((v) => v.toFixed(1)).join(' ');
	}).join('\n');
	window.still = async () => {
		for (let same = 0, was = ''; same < 10; ) {
			await new Promise((ok) => requestAnimationFrame(ok));
			// The kit changes the theme in a view transition, which takes the presses while it runs.
			const turns = document.getAnimations().some((x) => x.effect?.pseudoElement?.startsWith('::view-transition'));
			same = !turns && words() === was ? same + 1 : 0;
			was = words();
		}
		return words();
	};
	window.stateOf = (kind, i) => { const n = cells(kind)[i]; return (n?.dataset.state || '-') + ' ' + (n?.querySelector('.sode-tile__state').textContent || ''); };
	const c = document.createElement('canvas').getContext('2d', { willReadFrequently: true });
	const light = (color) => {
		c.fillStyle = '#000'; c.fillRect(0, 0, 1, 1); c.fillStyle = color; c.fillRect(0, 0, 1, 1);
		const [r, g, b] = [...c.getImageData(0, 0, 1, 1).data].map((v) => v / 255).map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
		return 0.2126 * r + 0.7152 * g + 0.0722 * b;
	};
	const ratio = (a, b) => { const [x, y] = [light(a), light(b)].sort((p, q) => q - p); return (x + 0.05) / (y + 0.05); };
	const fill = (n) => { const v = getComputedStyle(n).backgroundColor; return /^rgba.*, 0\)$|\/ 0\)$|transparent/.test(v) ? fill(n.parentElement) : v; };
	window.ink = () => {
		const bad = [];
		for (const b of document.querySelectorAll('.sode-tile:not(:disabled)')) {
			for (const n of b.querySelectorAll('.sode-tile__name, .sode-tile__cut, .sode-tile__say')) {
				const v = ratio(getComputedStyle(n).color, fill(n));
				if (v < 4.5) bad.push(n.textContent + ' ' + v.toFixed(2));
			}
			if (['here', 'failed'].includes(b.dataset.state)) {
				const v = ratio(getComputedStyle(b).borderTopColor, fill(b));
				if (v < 3) bad.push('frame of ' + b.textContent + ' ' + v.toFixed(2));
			}
		}
		return bad.join('; ');
	};
})();`

// Each state of a window and a source has its own words, and none moves a button or a word on it. Showing here is only
// on the source that the router confirms. Staged is yellow only while the route waits for Take.
func TestChromeButtonsStayInPlaceMultiviewStates(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": mvStatesJS})
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	a := simApp(t, startSim(t, "SIM_PROTECTS=3:1:112", "SIM_IGNORE_DSTS=4"))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	take := func(src, dst int) {
		t.Helper()
		if rec := apiSend(a, "POST", "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":%d,"dst":%d}]}`, src, dst)); rec.Code != 200 {
			t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
		}
	}
	signed := false
	for _, v := range []struct {
		name, shape string
		kiosk       bool
		w, h        int
	}{
		{"desktop", "16:9", false, 1440, 900},
		{"kiosk", "4:3", true, 1180, 820},
		{"square", "square", false, 1440, 900},
		{"phone", "16:9", false, 390, 844},
	} {
		t.Run(v.name, func(sub *testing.T) {
			b.t = sub
			defer func() { b.t = t }()
			take(2, 2)
			waitRouted(sub, a, ana, 2, 2)
			id := makePanel(sub, a, ana, fmt.Sprintf(`{"name":"Producer","rows":3,"cols":4,"settings":{"mode":"take","multiview":true,"askInstanceName":false,"cellShape":%q,"kiosk":%t},"pages":[
				{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":2,"page":"cams","caption":"Window 1"},{"r":1,"c":2,"kind":"destination","n":3,"page":"cams"},{"r":1,"c":3,"kind":"destination","n":4,"page":"cams"},{"r":2,"c":1,"kind":"destination","n":5},{"r":2,"c":2,"kind":"goToPage","page":"cams"},{"r":3,"c":3,"kind":"clear"},{"r":3,"c":4,"kind":"take"}]},
				{"id":"cams","cells":[{"r":1,"c":1,"kind":"source","n":2},{"r":1,"c":2,"kind":"source","n":3},{"r":1,"c":3,"kind":"source","n":8},{"r":3,"c":1,"kind":"backToMultiview"},{"r":3,"c":3,"kind":"clear"},{"r":3,"c":4,"kind":"take"}]}]}`, v.shape, v.kiosk))
			if v.w < 500 {
				b.phoneSize(v.w, v.h)
			} else {
				sizeTo(b, v.w, v.h)
			}
			url := srv.URL + "/panels/" + id
			b.open(url)
			if !signed {
				signInOnPad(b)
				signed = true
			}
			p := stillPage{tab: b, url: url}
			b.waitFor("the windows", `document.readyState === 'complete' && document.fonts.status === 'loaded' && !document.documentElement.dataset.sodeLock && cells('destination')[0]?.textContent.includes('Window 1')`)
			b.waitFor("Protected, with no other state", `[0, 1, 2, 3].map((i) => stateOf('destination', i)).join() === '- ,held Protected,- ,- '`)
			name := func(n int) string {
				return evalText(b, fmt.Sprintf(`cells('source')[%d].querySelector('.sode-tile__cut').textContent`, n))
			}
			wall := evalText(b, `still()`)
			same := func(what, was string) {
				sub.Helper()
				b.shot(strings.ReplaceAll(what, " ", "-"))
				if now := evalText(b, `still()`); now != was {
					sub.Errorf("%s moved a button or a word:\n%s\nwas\n%s", what, now, was)
				}
				for _, th := range []string{"light", "dark"} {
					b.eval(fmt.Sprintf(`import('/device.js').then((m) => { m.setPref('theme', %q); return still(); })`, th))
					if bad := evalText(b, `ink()`); bad != "" {
						sub.Errorf("%s in %s, contrast: %s", what, th, bad)
					}
				}
			}
			same("the idle windows", wall)

			b.eval(`press('destination'); true`)
			b.waitFor("the source that the router has", `stateOf('source', 0) === 'here Showing here'`)
			cams := evalText(b, `still()`)
			second := name(1)
			p.pressHoldsStill("a source", "main", ".sode-panel__cell--source:nth-of-type(2)", `stateOf('source', 1) === 'next Staged' && stateOf('source', 0) === 'here Showing here'`)
			same("Staged on a source", cams)
			b.eval(`press('source', 1); true`)
			b.waitFor("a second press ends Staged", `stateOf('source', 1) === '- '`)
			same("no Staged", cams)
			b.eval(`press('source', 1); true`)
			p.pressHoldsStill("Back", "", ".sode-panel__cell--backToMultiview", `stateOf('destination', 0) === 'next Staged: `+second+`'`)
			same("Staged on a window", wall)
			b.eval(`after(450).then(() => { press('destination', 3); press('goToPage'); return true; })`)
			b.waitFor("the Source Page for a plain Destination cell", `cells('source').length === 3`)
			b.eval(`after(450).then(() => { press('source', 1); press('backToMultiview'); return true; })`)
			b.waitFor("Staged and the source", `stateOf('destination', 3) === 'next Staged: `+second+`'`)

			b.eval(`window.hang = true; press('take'); true`)
			b.waitFor("on its way", `stateOf('destination', 0) === 'sending Sending: `+second+`' && !document.querySelector('[data-state="next"]')`)
			same("Sending", wall)
			b.reload()
			b.waitFor("the windows again", `document.readyState === 'complete' && document.fonts.status === 'loaded' && !document.documentElement.dataset.sodeLock && stateOf('destination', 1) === 'held Protected'`)
			b.eval(`still()`)

			b.eval(`press('destination'); true`)
			b.waitFor("the Source Page", `cells('source').length === 3`)
			b.eval(`after(450).then(() => { press('source', 1); press('take'); return true; })`)
			b.waitFor("Showing here goes to the source that the router confirms", `stateOf('source', 1) === 'here Showing here' && stateOf('source', 0) === '- '`)
			same("Showing here", cams)
			b.eval(`press('backToMultiview'); true`)
			b.waitFor("the result goes after five seconds", `cells('destination').length === 4 && stateOf('destination', 0) === '- '`)
			// The window has a different source now, so its name has a different width.
			wall = evalText(b, `still()`)

			b.eval(`after(450).then(() => { press('destination', 2); return true; })`)
			b.waitFor("the Source Page", `cells('source').length === 3`)
			b.eval(`after(450).then(() => { press('source', 2); press('take'); return true; })`)
			b.waitFor("no source shows here before the router confirms it", `stateOf('source', 2) === 'sending Sending'`)
			b.eval(`press('backToMultiview'); true`)
			b.waitFor("the failure", `stateOf('destination', 2).startsWith('failed Failed') && !!cells('destination')[2].querySelector('.sode-tile__state .bl-icon')`)
			same("Failed", wall)
		})
	}
	b.check()
}

// After Back, a Source Page with no window refuses a source, and no button moves.
func TestChromeButtonsStayInPlaceMultiviewBack(t *testing.T) {
	b, _, _, url, open := mvLineOpen(t)
	open(t, mvLineViews[0])
	p := stillPage{tab: b, url: url}
	b.waitFor("the line", `row() === 'Choose a window to change.'`)
	b.eval(`press('destination'); true`)
	b.waitFor("the Source Page", `row().startsWith('Choose a source for')`)
	b.eval(`after(500)`)
	p.pressHoldsStill("Back", "", ".sode-panel__cell--backToMultiview", `row() === 'Choose a window to change.'`)
	b.check()
}
