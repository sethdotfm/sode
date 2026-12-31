package app

import "testing"

// A control that is off says why to a finger and to the keyboard, and a press on it does nothing else.
func TestChromeOffControlSaysWhy(t *testing.T) {
	b, a, url := phoneApp(t)
	says := func(sel, words string) string {
		return `(() => { const t = document.querySelector('body > .sode__tip'); return !t.hidden && t.textContent === '` + words + `' && ` + tipShows(sel) + `; })()`
	}
	b.phoneOpen(phoneViews[3], url)
	b.waitFor("the phone's Undo is off", `!!document.getElementById('m-undo')?.offsetParent && document.getElementById('m-undo').getAttribute('aria-disabled') === 'true'`)
	b.phoneTap("#m-undo")
	b.waitFor("a tap says why", says("#m-undo", "Nothing of yours to undo"))
	b.shot("off-phone-undo")
	if b.eval(`document.getElementById('m-sheet').hidden`) != true {
		t.Error("a tap on the Undo that is off opened the sheet")
	}
	b.waitFor("the reason stays about four seconds", `new Promise((r) => setTimeout(() => r(!document.querySelector('body > .sode__tip').hidden), 2500))`)
	b.waitFor("and then goes", `document.querySelector('body > .sode__tip').hidden`)

	// A disabled button with its reason, as Save in a dialog. It gets no click.
	b.eval(`import('./core.js').then((m) => { const n = m.el('button', { id: 'plain', type: 'button', class: 'bl-btn', style: 'position:fixed;left:8rem;top:12rem;z-index:9' }, 'Off'); n.disabled = true; m.whyTip(n, 'No changes to save.'); document.body.append(n); return true; })`)
	b.phoneTap("#plain")
	b.waitFor("a tap on a disabled button says why", says("#plain", "No changes to save."))
	b.check()

	k := startBrowser(t, mouseFlags...)
	k.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	makePanel(t, a, userKey(t, a, "Ana"), `{"name":"Plain","rows":1,"cols":2,"cells":[]}`)
	k.open(url + "/panels")
	k.signInAna()
	chip := `#panels-chips [aria-disabled="true"]`
	k.waitFor("a filter that no panel has", `!!document.querySelector('`+chip+`')?.offsetParent && !document.documentElement.dataset.sodeLock`)
	k.eval(`(() => { const c = document.querySelector('` + chip + `'), n = document.createElement('button'); n.id = 'before'; c.before(n); n.focus(); return true; })()`)
	k.key("Tab", "Tab", 9, "")
	k.waitFor("the keyboard gets to it and reads why", says(chip, "No panel here has this")+` && document.activeElement.matches('`+chip+`') && document.activeElement.getAttribute('aria-description') === 'No panel here has this'`)
	k.key("Enter", "Enter", 13, "\r")
	k.waitFor("Enter filters nothing and the reason stays", `document.activeElement.getAttribute('aria-pressed') === 'false' && `+says(chip, "No panel here has this"))

	k.check()
}
