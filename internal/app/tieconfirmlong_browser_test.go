package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// A Confirm of 24 routes shows its route table at each window size: some rows at once, and each row after a scroll.
// The table is in a column that scrolls, so it must not give its height to the parts under it.
func TestChromeTieConfirmLongPlan(t *testing.T) {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t)
	a := simRoutersApp(t, []string{simA, simB})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "DSM1")
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{{ID: "aaaaaaaaaaaaaaa1", Name: "TIE 1", From: config.Ref{Router: uids[0], N: 50}, To: config.Ref{Router: uids[1], N: 11}}}
	})
	const routes = 24
	fill := func(src string) {
		b.open(srv.URL + "/")
		b.waitFor("Source box", `!!document.getElementById('src')`)
		b.waitFor("a match for "+src, `(() => { const t = document.getElementById('src'); t.focus(); t.value = '`+src+`'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('src-opt-0'); })()`)
		b.eval(`document.getElementById('src').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
		for i := range routes {
			b.waitFor("a match for a destination", fmt.Sprintf(`(() => { const t = document.getElementById('dst'); t.focus(); t.value = 'B%d'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('dst-opt-0'); })()`, i+1))
			b.eval(`document.getElementById('dst-add').click(); true`)
			b.waitFor("the destination is added", fmt.Sprintf(`document.querySelectorAll('#dst-chips .sode__dst-chip').length === %d`, i+1))
		}
		b.eval(`document.getElementById('patch').click(); true`)
	}
	look := func(what, root string, least int) {
		t.Helper()
		for _, v := range []struct{ w, h, scale int }{{1440, 900, 100}, {1280, 713, 100}, {1440, 900, 150}, {1280, 713, 150}} {
			name := fmt.Sprintf("%s-%dx%d-%d", what, v.w, v.h, v.scale)
			b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": v.h, "deviceScaleFactor": 1, "mobile": false})
			b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%d'); return new Promise((r) => setTimeout(() => r(true), 300)); })`, v.scale))
			b.eval(`(() => { for (const n of document.querySelectorAll('` + root + ` *')) n.scrollTop = 0; return true; })()`)
			b.shot(name)
			// seen: the rows in view with no scroll. lost: the rows that no scroll shows.
			got := evalText(b, `(() => {
				const rows = [...document.querySelectorAll('`+root+` .sode-preview__table > tbody > tr')];
				const seen = (r) => { const c = r.cells[0].getBoundingClientRect(); return document.elementFromPoint(c.left + 12, (c.top + c.bottom) / 2)?.closest('tr') === r; };
				const first = rows.filter(seen).length;
				const lost = rows.filter((r) => { r.scrollIntoView({ block: 'center' }); return !seen(r); }).length;
				const bad = [];
				if (rows.length !== `+fmt.Sprint(routes)+`) bad.push(rows.length + ' rows in the table');
				if (first < `+fmt.Sprint(least)+`) bad.push(first + ' rows in view before a scroll');
				if (lost) bad.push(lost + ' rows that no scroll shows');
				return bad.join(', ');
			})()`)
			if got != "" {
				t.Errorf("%s: %s", name, got)
			}
		}
	}

	fill("A12")
	b.waitFor("the picker", `document.getElementById('tiepick')?.hidden === false && !document.getElementById('tiepick-take').disabled`)
	b.eval(`document.getElementById('tiepick-take').click(); true`)
	b.waitFor("the tie confirm", `document.getElementById('tieconfirm')?.hidden === false`)
	look("tie", "#tieconfirm", 2)

	fill("B12")
	b.waitFor("the take Confirm", `document.getElementById('confirm')?.hidden === false`)
	look("plain", "#confirm", 1)
	b.check()
}
