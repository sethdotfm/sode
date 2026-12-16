package app

import (
	"fmt"
	"testing"
)

// The phone uses Scale (WCAG 1.4.4). At Scale 150 on a 320 px screen with a status word, the header wraps and each
// button stays on the screen (WCAG 1.4.10). At Scale 100 with healthy links it is one row.
func TestChromePhoneHeaderScale(t *testing.T) {
	b := startBrowser(t)
	sim, stopSim := startSimStoppable(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))

	phone := func(w, h int) {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": true})
	}
	scale := func(s string) {
		b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); return true; })`, s))
	}
	// Each shown part of the header is inside the screen, and a tap at the centre of each button hits that button. A
	// mobile page wider than the screen makes innerWidth grow to fit it, so the check also wants innerWidth at the
	// screen's width.
	reachable := func(w int) string {
		return fmt.Sprintf(`innerWidth === %d && `, w) + `(() => {
		const head = document.querySelector('.sode-m__head');
		const parts = [...head.querySelectorAll(':scope > :not(.sode-statusinfo), .sode-m__head-actions > *')]
			.filter((n) => n.getClientRects().length && n.getBoundingClientRect().width > 0);
		const inside = parts.every((n) => { const r = n.getBoundingClientRect(); return r.left >= -0.5 && r.right <= innerWidth + 0.5; });
		const hit = ['m-grid', 'm-settings'].every((id) => {
			const r = document.getElementById(id).getBoundingClientRect();
			return document.getElementById(id).contains(document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2));
		});
		return inside && hit && head.scrollWidth <= head.clientWidth + 0.5;
	})()`
	}
	const oneRow = `(() => {
		const m = document.querySelector('.sode-m__mark').getBoundingClientRect(), s = document.getElementById('m-settings').getBoundingClientRect();
		return s.top < m.bottom && m.top < s.bottom;
	})()`

	phone(375, 812)
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/")
	b.waitFor("the phone layout, links healthy", `document.documentElement.dataset.blLayout === 'phone' && document.querySelector('#m-ws-dot').dataset.state === 'ok'`)
	scale("100")
	b.waitFor("Scale 100, healthy: one row, every button reachable", oneRow+` && `+reachable(375))

	stopSim()
	b.waitFor("the Router link is down and its word shows", `[...document.querySelectorAll('#m-routers .sode__state')].some((n) => n.dataset.state && n.dataset.state !== 'ok')`)
	for _, sz := range [][2]int{{375, 812}, {320, 700}} {
		phone(sz[0], sz[1])
		scale("150")
		b.waitFor(fmt.Sprintf("Scale 150 at %d px with a status word: every button reachable", sz[0]), `getComputedStyle(document.documentElement).fontSize === '24px' && `+reachable(sz[0]))
		b.shot(fmt.Sprintf("phone-head-150-%d", sz[0]))
	}
	scale("")
	b.check()
}
