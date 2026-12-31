package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// lookJS gives what a cell looks like: its colors and frame, its state, and each of its words. placesJS gives where its
// words stand, but for the word of the state.
const cellStateJS = `(() => {
	window.lookOf = (c) => { const s = getComputedStyle(c); return JSON.stringify([s.backgroundColor, s.color, s.boxShadow, s.outlineStyle, c.dataset.state || '', c.querySelector('.sode-tile__state')?.textContent || '', !!c.querySelector('.sode-panel__mark') && getComputedStyle(c.querySelector('.sode-panel__mark')).opacity]); };
	window.looks = () => [...document.querySelectorAll('.sode-panel__cell--source, .sode-panel__cell--destination')].map(lookOf).join('\n');
	window.places = () => [...document.querySelectorAll('.sode-panel__cell')].map((c) => [c, ...c.querySelectorAll('.sode-panel__text:not(.sode-panel__cell--current *)')].map((n) => { const r = n.getBoundingClientRect(); return [r.x, r.y, r.height]; }));
	window.moved = (was) => { const now = places(), out = []; was.forEach((c, i) => c.forEach((p, k) => p.forEach((v, j) => { if (Math.abs(v - (now[i][k]?.[j] ?? 1e9)) > 0.5) out.push('cell ' + i + ' word ' + k + ': ' + p + ' now ' + now[i][k]); }))); return out.join('; '); };
	window.fill = (c) => getComputedStyle(c).backgroundColor;
	window.strip = (c) => c.querySelector('.sode-tile__state')?.textContent ?? 'no strip';
})(); true`

// Hard rules 5, 7 and 8 (AGENTS.md) on a panel with no Multiview: a state is a word in a strip. The strip always has its
// room, so no word moves. A cell keeps its role fill, and 5 seconds after a good take only the current source looks different.
func TestChromePanelStateWords(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	simA, _ := startSimStoppable(t, simNames(t, "src 2 CAM 1", "src 3 CAM 2", "src 4 STUDIO A HANDH 3", "dst 1 PGM", "dst 2 MULTIVIEW LEFT 1", "dst 4 AUX", "dst 7 RECORD"), "SIM_PROTECTS=7:1:112", "SIM_IGNORE_DSTS=4")
	simB, stopB := startSimStoppable(t, simNames(t, "src 2 VAN CAM", "dst 1 VAN RETURN"))
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) {
		for i := range c.Routers {
			c.Routers[i].NameLength = 16
		}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uid := routerUIDs(a)
	waitRouterRead(t, a, ana, uid[0], "RECORD")
	waitRouterRead(t, a, ana, uid[1], "VAN CAM")
	first := true
	for _, v := range []struct {
		shape string
		w, h  int
		phone bool
	}{{"16:9", 1440, 900, false}, {"square", 1024, 768, false}, {"16:9", 390, 844, true}} {
		what := fmt.Sprintf("%s at %d", v.shape, v.w)
		for d := 1; d <= 2; d++ {
			if rec := apiSend(a, "POST", "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":{"router":%q,"n":2},"dst":{"router":%q,"n":%d}}]}`, uid[0], uid[0], d)); rec.Code != 200 {
				t.Fatalf("%s: %d %s", what, rec.Code, rec.Body)
			}
		}
		// Destinations 0 PGM, 1 MULTIVIEW, 2 the one that never changes, 3 Protected, 4 on router B. Sources 0 to 2, and 3 on router B.
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"States","rows":3,"cols":5,"settings":{"mode":"take","askInstanceName":false,"cellShape":%[1]q},"cells":[
			{"r":1,"c":1,"kind":"destination","router":%[2]q,"n":1},{"r":1,"c":2,"kind":"destination","router":%[2]q,"n":2,"showId":true},{"r":1,"c":3,"kind":"destination","router":%[2]q,"n":4},
			{"r":1,"c":4,"kind":"destination","router":%[2]q,"n":7},{"r":1,"c":5,"kind":"destination","router":%[3]q,"n":1},
			{"r":2,"c":1,"kind":"source","router":%[2]q,"n":2},{"r":2,"c":2,"kind":"source","router":%[2]q,"n":3},{"r":2,"c":3,"kind":"source","router":%[2]q,"n":4},{"r":2,"c":4,"kind":"source","router":%[3]q,"n":2},
			{"r":3,"c":1,"kind":"undo"},{"r":3,"c":2,"kind":"clear"},{"r":3,"c":3,"kind":"current"},{"r":3,"c":5,"kind":"take"}]}`, v.shape, uid[0], uid[1]))
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": v.h, "deviceScaleFactor": 1, "mobile": v.phone})
		b.open(srv.URL + "/panels/" + id)
		if first {
			signInOnPad(b)
		}
		b.waitFor(what+": the names", `!document.documentElement.dataset.sodeLock && cells('destination')[0]?.textContent.includes('CAM 1')`)
		b.eval(cellStateJS)
		// A route to a router that is up when it is staged and down before Take.
		if first {
			b.eval(`press('destination', 4); press('source', 3); true`)
			b.waitFor("the route of router B", `!cells('take')[0].disabled && strip(cells('destination')[4]) === 'Staged: VAN CAM'`)
			stopB()
			b.waitFor("Take is off, and says why", `cells('take')[0].disabled && cells('take')[0].dataset.sodeTip === 'The router of the staged destination is down.'`)
			b.eval(`press('clear'); true`)
			first = false
		}
		b.waitFor(what+": the cells of router B look down", `strip(cells('destination')[4]) === 'Router down' && strip(cells('source')[3]) === 'Router down'`)
		settle(b)
		b.eval(`window.at0 = places(); window.idle = cells('destination').map(fill); window.idleSrc = cells('source').map(fill); window.before = looks(); true`)
		still := func(state string) {
			t.Helper()
			settle(b)
			b.shot(fmt.Sprintf("%s-%d-%s", map[bool]string{true: "square", false: "wide"}[v.shape == "square"], v.w, state))
			if got := evalText(b, `moved(at0)`); got != "" {
				t.Errorf("%s, %s: a word moved: %s", what, state, got)
			}
			if b.eval(`JSON.stringify(cells('destination').map(fill)) === JSON.stringify(idle)`) != true {
				t.Errorf("%s, %s: a destination lost its role fill", what, state)
			}
		}
		b.waitFor(what+": Protected and the source that it has", `strip(cells('destination')[3]) === 'Protected' && cells('destination')[3].querySelector('small').textContent !== ''`)

		b.eval(`press('destination', 1); true`)
		b.waitFor(what+": viewed is a dashed ring", `cells('destination')[1].dataset.v === '1' && getComputedStyle(cells('destination')[1], '::after').outlineStyle === 'dashed'`)
		still("viewed")
		b.eval(`press('source', 2); true`)
		b.waitFor(what+": staged is a word", `strip(cells('destination')[1]) === 'Staged: STUDIO A HANDH 3' && strip(cells('source')[2]) === 'Staged' && fill(cells('source')[2]) === idleSrc[2]`)
		still("staged")
		b.eval(`press('take'); true`)
		b.waitFor(what+": the take is good", `cells('destination')[1].dataset.result === 'connected' && cells('source')[2].dataset.s === 'current'`)
		b.eval(`press('clear'); true`)
		b.waitFor(what+": 5 seconds later each cell looks as before", `looks() === before`)
		b.waitFor(what+": the new source has its name", `cells('destination')[1].querySelector(":scope > small").textContent === 'STUDIO A HANDH 3'`)

		b.eval(`press('destination', 2); press('source', 1); true`)
		b.waitFor(what+": staged", `!cells('take')[0].disabled`)
		b.eval(`press('take'); true`)
		b.waitFor(what+": failed", `strip(cells('destination')[2]).startsWith('Failed')`)
		if got := evalText(b, `(() => { const c = cells('destination')[2], a = getComputedStyle(c.querySelector('.sode-tile__state')).backgroundColor; const others = [...document.querySelectorAll('.sode-tile__state')].filter((n) => n.parentElement !== c && getComputedStyle(n).backgroundColor === a); return others.map((n) => n.textContent).join(); })()`); got != "" {
			t.Errorf("%s: the red of a failure is on %s", what, got)
		}
		b.eval(`press('clear'); true`)
	}
	b.check()
}
