package app

import (
	"math"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The Protect state under Destination at 1920x1080. A Router lock and a Sode Protect have one layout. The badge is
// beside its level strip, with its top on the strip's top. When its words do not fit there, it is over the strip on
// its left edge. The badge is never cut. Protect and Free are text buttons, and Free sits under the badge of the
// Protect it frees, on its left edge.
func TestChromeProtectUnderDestination(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Routers[0].ProtectDevice = 126
	})
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Settings button", `!!document.getElementById('settings-open')`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	b.eval(`document.getElementById('settings-exit').click(); true`)
	b.waitFor("main page", `document.documentElement.dataset.view !== 'settings'`)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	dst := func(text string) {
		b.eval(`(() => { const c = document.getElementById('clear-all'); if (!c.disabled) c.click(); return true; })()`)
		b.waitFor(text+" typed", `(() => { const t = document.getElementById('dst'); t.focus(); t.value = '`+text+`'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('dst-opt-0'); })()`)
		b.eval(`document.getElementById('dst').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
	}
	oneLine := func(what string) {
		t.Helper()
		xs := b.boxes(`#dst-under .sode__hold > .sode__bar`, `#dst-under .sode__hold .bl-badge[data-owner]`)
		beside := len(xs) == 2 && xs[1].Left > xs[0].Right && math.Abs(xs[1].Top-xs[0].Top) <= layoutTol
		over := len(xs) == 2 && xs[1].Bottom <= xs[0].Top && math.Abs(xs[1].Left-xs[0].Left) <= layoutTol
		if !beside && !over {
			t.Errorf("%s: strip and badge at %v, want the badge beside the strip with tops on one line, or over it on its left edge", what, xs)
		}
		b.noClip(what+" badge", `#dst-under .sode__hold .bl-badge[data-owner]`)
	}

	// The simulator holds a Router lock on Rec B (0-based 12).
	dst("Rec B")
	b.waitFor("the Router lock", `[...document.querySelectorAll('#dst-under .bl-badge[data-owner]')].some((n) => n.textContent.startsWith('Router lock'))`)
	b.shot("router-lock")
	oneLine("Router lock")

	dst("DSM1")
	b.waitFor("Protect offered as text", `document.querySelector('#dst-under [data-protect="set"]')?.textContent.trim() === 'Protect'`)
	b.eval(`document.querySelector('#dst-under [data-protect="set"]').click(); true`)
	b.waitFor("Confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	b.waitFor("Free offered as text", `document.querySelector('#dst-under [data-protect="clear"]')?.textContent.trim() === 'Free'`)
	b.eval(`document.querySelector('#result .sode__banner-x').click(); true`)
	b.waitFor("the result goes", `!document.querySelector('#result .sode__banner')`)
	b.shot("sode-protect")
	oneLine("Sode Protect")
	b.sameLeft("Free under its badge", `#dst-under .bl-badge[data-owner="you"]`, `#dst-under [data-protect="clear"]`)
	b.gapY("Free under its badge", "--bl-space-2", `#dst-under .bl-badge[data-owner="you"]`, `#dst-under [data-protect="clear"]`)
	b.noClip("Free", `#dst-under [data-protect="clear"]`)
	b.check()
}

// The Protect picker at 1920x1080 with every destination listed. The list shows whole rows, so its last row is not
// cut in half over the key hint line.
func TestChromeProtectPickerWholeRows(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Routers[0].ProtectDevice = 126
	})
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Settings button", `!!document.getElementById('settings-open')`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	b.eval(`document.getElementById('settings-exit').click(); true`)
	b.waitFor("main page", `document.documentElement.dataset.view !== 'settings'`)
	b.eval(`document.activeElement.blur(); true`)
	b.eval(ctrlShiftP)
	b.waitFor("the Palette", paletteShown)
	paletteFind(b, "Protect", "action:protect")
	paletteKey(b, "Enter", false)
	b.waitFor("the picker with every destination", `!document.getElementById('protpick').hidden && document.querySelectorAll('#protpick-list [role=option]').length === 120`)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	b.shot("picker")
	if got := b.eval(`(() => {
		const l = document.getElementById('protpick-list');
		const rows = [...l.querySelectorAll('[role=option]')];
		const h = rows[0].getBoundingClientRect().height;
		const odd = rows.filter((r) => Math.abs(r.getBoundingClientRect().height - h) > 0.5).length;
		const n = l.clientHeight / h;
		return (odd === 0 && Math.abs(n - Math.round(n)) * h <= 0.5) || [odd, l.clientHeight, h].join(' ');
	})()`); got != true {
		t.Errorf("the list holds part of a row (odd rows, list height, row height): %v", got)
	}
	b.check()
}
