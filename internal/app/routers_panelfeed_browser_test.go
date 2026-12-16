package app

import (
	"fmt"
	"testing"
)

// feedProbe records each fetch of the page and the first time a crosspoint shows as routed on level 1. It runs before
// the page's scripts.
const feedProbe = `(() => {
	window.__reads = [];
	window.__seen = {};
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

// Proof for the first router split (the tallyRows event in web/core.js). A Grid panel page with items on two routers
// gets router A's tally from the WebSocket frames, with no REST read. It gets router B's tally only from its poll of GET
// /tally?router=B, which runs every POLL_MS (web/panelrun.js). Each change is an External from a second SW-P-08 client,
// so no take answer of the page asks for a poll. The test records the delay of each router; it does not fail on it.
func TestChromeGridPanelOtherRouterTallyComesByPoll(t *testing.T) {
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
	b.waitFor("router B's tally names its own source", fmt.Sprintf(`((n) => n && [...n.childNodes].filter((c) => !c.classList?.contains('sode-gridpanel__num')).map((c) => c.textContent).join(''))(document.querySelector('.sode-gridpanel__dst[data-dst="%d"]')) === 'Stage MonCG1 Key'`, bDst))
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

	// Router B: no frame reaches the panel; the crosspoint changes only after a poll reads router B's tally.
	b.eval(fmt.Sprintf(`window.__watch('b', %q); window.__mark = performance.now(); true`, fmt.Sprintf(`.sode-gridpanel__xp[data-src="%d"][data-dst="%d"]:not([hidden])`, bSrc, bDst)))
	simConnect(t, simB, 3, 11, 0)
	b.waitFor("router B's External reaches the crosspoint", `window.__seen.b !== undefined`)
	if n := reads("b", uids[1]); n < 1 {
		t.Errorf("router B's change came with no read of its tally after the External, so a frame carried it")
	}
	t.Logf("router B: %.0f ms from the External to the crosspoint (poll)", delay("b"))
	b.check()
}
