package app

import (
	"testing"
)

// The focus never falls to the page body when a dialog or the Lock goes away.
func TestChromeFocusAfterDialogs(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	click := func(sel string) {
		t.Helper()
		b.waitFor(sel, `!!document.querySelector('`+sel+`')?.offsetParent && !document.querySelector('`+sel+`').disabled`)
		b.eval(`(() => { const n = document.querySelector('` + sel + `'); n.focus(); n.click(); return true; })()`)
	}
	// The place holds: the focus settles after the closing code.
	at := func(what, expr string) {
		t.Helper()
		b.waitFor(what, `new Promise((r) => setTimeout(() => r(`+expr+`), 60))`)
	}
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.querySelectorAll('#lvl-pick > button').length === 17`)

	// Sign in from the header.
	b.eval(`document.activeElement.blur(); import('./core.js').then((m) => { m.emit('login'); return true; })`)
	signInOnPad(b)
	b.waitFor("the Lock is gone", `!document.documentElement.dataset.sodeLock`)
	at("after sign-in the focus is in Source", `document.activeElement.id === 'src'`)

	// A take, then its Undo from the History row, and Esc.
	popTyped(b, "src", "CAM 3")
	popTyped(b, "dst", "DSM1")
	b.eval(`document.getElementById('patch').click(); true`)
	gridConfirm(b)
	undo := `#history .sode__hist-actions button[aria-label^="Undo"]`
	click(undo)
	b.waitFor("the Undo Confirm", `!document.getElementById('confirm').hidden`)
	b.key("Escape", "Escape", 27, "")
	at("Esc in the Undo Confirm goes back to the row's Undo", `document.activeElement.matches('`+undo+`')`)

	// Presets: Save turns off while it has the focus, and draws a new More.
	click("#patch-view .sode__presets-all")
	b.waitFor("the Presets dialog", `!!document.getElementById('presets-name')?.offsetParent || !!document.getElementById('presets-list')?.offsetParent`)
	b.eval(`(() => { const d = document.getElementById('presets-list').closest('[role=dialog]'); window.dlg = d; const x = document.createElement('button'); x.id = 'probe'; x.textContent = 'x'; d.append(x); x.focus(); x.disabled = true; return true; })()`)
	at("a focused button that turns off gives the focus to its dialog", `document.activeElement === dlg`)
	b.eval(`document.getElementById('probe').remove(); import('./presetstrip.js').then((m) => { m.renderStrips(); return true; })`)
	b.key("Escape", "Escape", 27, "")
	at("the closed dialog gives the focus to the new More", `document.activeElement.matches('#patch-view .sode__presets-all')`)

	// A Grid take turns its own Take off.
	id := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","settings":{"mode":"take"}}`)
	b.open(srv.URL + "/panels/" + id)
	b.waitFor("the grid draws", `!!document.querySelector('.sode-gridpanel__xp:not([hidden])')`)
	gridShow(b, 9, 9)
	b.eval(gridXp(9, 9) + `.click()`)
	click("#panel-take")
	gridConfirm(b)
	tallyHas(t, a, ana, 9, 9)
	at("after a Grid take the focus is on the grid", `document.activeElement.matches('.sode-gridpanel__scroll')`)
	b.check()
}
