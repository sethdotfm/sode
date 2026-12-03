package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// With three routers, a patch box's text can name a router before a name. "C.remote" and "Truck truck" search that
// router first. The router button shows it until the text goes. Letters that start a router title list that router as
// a hint, and Tab puts its prefix in the box. A press on the router button opens a list of the routers. A slide to a
// router and a release there makes it the box's default router. A click, then a press on a router, does the same.
// router and a release there makes it the box's default router, and a press, then a press on a router, does the same.
func TestChromeBoxRouterPrefixAndList(t *testing.T) {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 11 Truck Cam", "dst 3 Truck Mon"))
	simC := startSim(t, simNames(t, "src 11 Remote Cam", "dst 3 Remote Mon"))
	a := simRoutersApp(t, []string{simA, simB, simC}, func(c *config.Config) {
		c.Routers[0].Title = "Studio"
		c.Routers[1].Title = "Truck"
		c.Routers[2].Title = "Remote"
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[1], "Truck Mon")
	waitRouterRead(t, a, ana, uids[2], "Remote Mon")

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Source box", `!!document.getElementById('src')`)
	typed := func(text string) string {
		return `(() => { const t = document.getElementById('src'); t.focus(); if (t.value !== '` + text + `') { t.value = '` + text + `'; t.dispatchEvent(new Event('input', {bubbles: true})); } return true; })()`
	}
	first := `(document.getElementById('src-opt-0')?.textContent || '').replace(/\s/g, '')`
	button := `document.getElementById('src-router').textContent`

	b.waitFor("the button shows the default router", button+` === 'Router A'`)
	b.waitFor("C.remote searches router C", typed("C.remote")+` && `+first+` === 'C.12RemoteCam' && `+button+` === 'Router C'`)
	b.waitFor("the open list names router C, since it covers the button", `document.querySelector('#src-menu .sode__menu-note')?.textContent === 'Searches router C (Remote) first.'`)
	b.shot("box-router-typed")
	b.waitFor("Truck truck searches router B", typed("Truck truck")+` && `+first+` === 'B.12TruckCam' && `+button+` === 'Router B'`)
	b.eval(typed("rem"))
	b.waitFor("rem lists router C as a hint", `(() => {
		const row = [...document.querySelectorAll('#src-menu [role="option"]')].find((r) => r.textContent.includes('Remote') && r.querySelector('.sode__menu-tag')?.textContent === 'Router');
		return !!row && row.querySelector('.sode__num').textContent === 'C.';
	})()`)
	// The hint comes before the matches, and Enter still picks the first match: one Up reaches the hint.
	b.waitFor("the first match is current, not the hint", `!document.querySelector('#src-menu .active .sode__menu-tag')`)
	b.eval(`document.getElementById('src').dispatchEvent(new KeyboardEvent('keydown', {key: 'ArrowUp', code: 'ArrowUp', bubbles: true, cancelable: true})); true`)
	b.waitFor("the hint row is current", `document.querySelector('#src-menu .active .sode__menu-tag')?.textContent === 'Router'`)
	b.eval(`document.getElementById('src').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
	b.waitFor("Tab puts C. in the box and keeps focus", `document.activeElement.id === 'src' && document.getElementById('src').value === 'C.' && `+button+` === 'Router C'
		&& document.querySelector('#src-menu .sode__menu-note')?.textContent.startsWith('Type a name or number on router C')`)
	b.waitFor("an empty box shows the default router again", typed("")+` && `+button+` === 'Router A'`)

	// Press, slide to router C, release: router C is the default, and focus stays in the box.
	x, y := touchAt(b, `document.getElementById('src-router')`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mousePressed", "x": x, "y": y, "button": "left", "buttons": 1, "clickCount": 1})
	b.waitFor("the list of the routers opens", `(() => { const m = document.querySelector('.sode__router-menu'); return !!m && !m.hidden && m.querySelectorAll('[role="menuitemradio"]').length === 3
		&& m.querySelector('[aria-checked="true"]').textContent.includes('Studio'); })()`)
	cx, cy := touchAt(b, `document.querySelectorAll('.sode__router-menu [role="menuitemradio"]')[2]`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": cx, "y": cy, "button": "left", "buttons": 1})
	b.waitFor("the slide marks router C", `document.querySelectorAll('.sode__router-menu .pb-menu__item')[2].classList.contains('active')`)
	b.shot("box-router-list")
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseReleased", "x": cx, "y": cy, "button": "left", "buttons": 0, "clickCount": 1})
	b.waitFor("router C is the default router", `document.querySelector('.sode__router-menu').hidden && `+button+` === 'Router C'
		&& JSON.parse(localStorage.getItem('sode-box-routers')).src === '`+uids[2]+`' && document.activeElement.id === 'src'`)
	b.waitFor("a bare number is on router C", typed("12")+` && `+first+` === 'C.12RemoteCam'`)

	// Press and release on the button, then press router B: the text's router changes with the default. The open match
	// list covers the button, so the box loses focus first.
	b.eval(`document.getElementById('src').blur(); true`)
	b.waitFor("the match list closes", `document.getElementById('src-menu').hidden`)
	x, y = touchAt(b, `document.getElementById('src-router')`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mousePressed", "x": x, "y": y, "button": "left", "buttons": 1, "clickCount": 1})
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseReleased", "x": x, "y": y, "button": "left", "buttons": 0, "clickCount": 1})
	b.waitFor("the list stays open after a click", `!document.querySelector('.sode__router-menu').hidden`)
	bx, by := touchAt(b, `document.querySelectorAll('.sode__router-menu [role="menuitemradio"]')[1]`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mousePressed", "x": bx, "y": by, "button": "left", "buttons": 1, "clickCount": 1})
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseReleased", "x": bx, "y": by, "button": "left", "buttons": 0, "clickCount": 1})
	b.waitFor("router B is the default", `document.querySelector('.sode__router-menu').hidden && `+button+` === 'Router B' && document.getElementById('src').value === 'B.12'`)
	b.waitFor("the box searches router B", `(() => { document.getElementById('src').focus(); return true; })() && `+first+` === 'B.12TruckCam'`)
	b.check()
}
