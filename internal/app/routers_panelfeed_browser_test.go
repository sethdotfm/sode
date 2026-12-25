package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// feedProbe keeps the page's socket, records each fetch of the page and the first time a crosspoint shows as routed on level 1. It runs before
// the page's scripts.
const feedProbe = `(() => {
	window.__reads = [];
	window.__seen = {};
	window.WebSocket = class extends WebSocket {
		constructor(...a) {
			super(...a);
			window.__ws = this;
		}
	};
	const f = window.fetch;
	window.fetch = (p, i) => {
		window.__reads.push({ u: String(p), t: performance.now() });
		return f(p, i);
	};
	window.__watch = (key, sel) => {
		const look = () => {
			if (window.__seen[key] === undefined && document.querySelector(sel)?.dataset.on?.startsWith('1')) window.__seen[key] = performance.now();
		};
		new MutationObserver(look).observe(document.documentElement, { subtree: true, childList: true, attributes: true });
		look();
	};
})()`

// A Grid panel page with items on two routers gets the tally of each router from the WebSocket frames, with no REST read.
// Each change is an External from a second SW-P-08 client, so no take answer of the page asks for a poll.
func TestChromeGridPanelTallyComesByFramesForEveryRouter(t *testing.T) {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 11 Stage Cam", "dst 3 Stage Mon"))
	a := simRoutersApp(t, []string{simA, simB}, twoLevelRouterB)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Two routers","type":"grid","settings":{"mode":"take","levels":{%[1]q:[1,2,3]}},
		"sources":{"members":[{"router":%[1]q,"n":10},{"router":%[2]q,"n":11}]},
		"destinations":{"members":[{"router":%[1]q,"n":2},{"router":%[2]q,"n":3}]}}`, uids[0], uids[1]))
	bSrc, bDst := itemSpan+11, itemSpan+3

	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": feedProbe})
	b.open(srv.URL + "/panels/" + id + "?instance=Desk")
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.querySelector('.sode-lock.is-on')`)
	b.waitFor("router B's tally names its own source", fmt.Sprintf(`((n) => n && [...n.querySelectorAll(':scope > :not(.sode-gridpanel__num)')].map((c) => c.textContent).join(''))(document.querySelector('.sode-gridpanel__dst[data-dst="%d"]')) === 'Stage MonCG1 Key'`, bDst))
	if on := b.eval(fmt.Sprintf(`!!%s?.dataset.on?.startsWith('1') || !!%s?.dataset.on?.startsWith('1')`, gridXp(10, 2), gridXp(bSrc, bDst))); on != false {
		t.Fatal("a crosspoint shows as routed before the External")
	}

	// reads gives the number of GET /tally reads of router uid that started after the mark and before the crosspoint
	// showed the change.
	reads := func(key, uid string) float64 {
		return b.eval(fmt.Sprintf(`window.__reads.filter((r) => r.u.includes('api/v1/tally?router=%s') && r.t > window.__mark && r.t <= window.__seen[%q]).length`, uid, key)).(float64)
	}
	delay := func(key string) float64 {
		return b.eval(fmt.Sprintf(`window.__seen[%q] - window.__mark`, key)).(float64)
	}

	// Router A: the frame changes the crosspoint before any read of router A's tally.
	b.eval(fmt.Sprintf(`window.__watch('a', %q); window.__mark = performance.now(); true`, `.sode-gridpanel__xp[data-src="10"][data-dst="2"]:not([hidden])`))
	simConnect(t, simA, 2, 10, 0)
	b.waitFor("router A's External reaches the crosspoint", `window.__seen.a !== undefined`)
	if n := reads("a", uids[0]); n != 0 {
		t.Errorf("router A's change came after %v reads of its tally, want 0 (the WebSocket frame)", n)
	}
	t.Logf("router A: %.0f ms from the External to the crosspoint (WebSocket frame)", delay("a"))

	// Router B: the same.
	b.eval(fmt.Sprintf(`window.__watch('b', %q); window.__mark = performance.now(); true`, fmt.Sprintf(`.sode-gridpanel__xp[data-src="%d"][data-dst="%d"]:not([hidden])`, bSrc, bDst)))
	simConnect(t, simB, 3, 11, 0)
	b.waitFor("router B's External reaches the crosspoint", `window.__seen.b !== undefined`)
	if n := reads("b", uids[1]); n != 0 {
		t.Errorf("router B's change came after %v reads of its tally, want 0 (the WebSocket frame)", n)
	}
	t.Logf("router B: %.0f ms from the External to the crosspoint (WebSocket frame)", delay("b"))
	b.check()
}

// Rights hold for the frames of each router. Ana's visibility is Hidden and her Rights leave out router B's source 11.
// The page's own socket carries the frame of an External that puts source 11 on B.3. The page never shows it: the frame
// only asks for a read, and that answer leaves the route out.
func TestChromeGridPanelFramesKeepRightsOnEveryRouter(t *testing.T) {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 11 Stage Cam", "src 12 Wide Cam", "dst 3 Stage Mon"))
	a := simRoutersApp(t, []string{simA, simB}, twoLevelRouterB)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Two routers","type":"grid","settings":{"mode":"take","levels":{%[1]q:[1,2,3]}},
		"sources":{"members":[{"router":%[1]q,"n":10},{"router":%[2]q,"n":11},{"router":%[2]q,"n":12}]},
		"destinations":{"members":[{"router":%[1]q,"n":2},{"router":%[2]q,"n":3}]}}`, uids[0], uids[1]))
	lifeCommit(t, a, func(c *config.Config) {
		c.Users[0].Rights = config.Rights{
			Sources:    &[]config.Ref{{Router: uids[0], N: 10}, {Router: uids[1], N: 12}},
			Dsts:       &[]config.Ref{{Router: uids[0], N: 2}, {Router: uids[1], N: 3}},
			Visibility: config.VisHidden,
		}
	})
	bDst := itemSpan + 3

	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": feedProbe})
	b.open(srv.URL + "/panels/" + id + "?instance=Desk")
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.querySelector('.sode-lock.is-on')`)
	b.waitFor("router B's destination", fmt.Sprintf(`!!document.querySelector('.sode-gridpanel__dst[data-dst="%d"]')`, bDst))
	b.eval(fmt.Sprintf(`(() => {
		window.__leaks = [];
		window.__frames = 0;
		window.__ws.addEventListener('message', (e) => {
			const m = JSON.parse(e.data);
			if (m.t === 'tally' && m.routerUid === %q && m.u.some(([d, , s]) => d === 3 && s === 11)) window.__frames++;
		});
		const look = () => {
			const row = [...document.querySelectorAll('.sode-gridpanel__xp[data-src="%d"]')].filter((n) => n.dataset.on);
			const text = document.querySelector('.sode-gridpanel__dst[data-dst="%d"]')?.textContent || '';
			if (row.length || /Stage Cam/.test(text)) window.__leaks.push(text || 'crosspoint');
		};
		new MutationObserver(look).observe(document.documentElement, { subtree: true, childList: true, attributes: true, characterData: true });
		window.__mark = performance.now();
		return true;
	})()`, uids[1], itemSpan+11, bDst))
	simConnect(t, simB, 3, 11, 0)
	b.waitFor("the socket carried the frame", `window.__frames > 0`)
	b.waitFor("the frame asked for a read of router B", fmt.Sprintf(`window.__reads.some((r) => r.u.includes('api/v1/tally?router=%s') && r.t > window.__mark)`, uids[1]))
	// A source inside the Rights shows, so the page did draw after the frame of source 11.
	b.eval(fmt.Sprintf(`window.__watch('in', %q); true`, fmt.Sprintf(`.sode-gridpanel__xp[data-src="%d"][data-dst="%d"]:not([hidden])`, itemSpan+12, bDst)))
	simConnect(t, simB, 3, 12, 0)
	b.waitFor("a route inside the Rights shows", `window.__seen.in !== undefined`)
	if leaks := b.eval(`JSON.stringify(window.__leaks)`); leaks != "[]" {
		t.Errorf("the page showed a source outside the Rights: %v", leaks)
	}
	b.check()
}
