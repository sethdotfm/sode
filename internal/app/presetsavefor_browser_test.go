package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// A new preset and a preset copy start on Me for a signed-in user, on This browser for a Guest. A saved preset keeps
// its scope, and a new filter set copy starts on This browser.
func TestChromePresetSaveFor(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(cfg *config.Config) {
		cfg.Presets = []config.Preset{{ID: "p1", Name: "All", Items: []config.PresetItem{{Src: config.Ref{N: simSrc}, Dsts: []config.Ref{{N: simDst}}, Levels: []int{1}}}}}
	})
	b.open(seamServer(t, a).URL + "/")

	saveFor := `[...document.querySelectorAll('select[aria-label="Save for"]')].find((x) => x.offsetParent)?.value`
	copyFor := `[...document.querySelectorAll('select[aria-label="Save the copy for"]')].find((x) => x.offsetParent)?.value`
	click := func(text string) {
		b.eval(`[...document.querySelectorAll('button')].find((x) => x.offsetParent && x.textContent === '` + text + `').click(); true`)
	}
	openEditor := func(args string) {
		b.eval(`import('/presets.js').then((m) => (m.openPresets(` + args + `), true))`)
	}
	cancelEditor := func() { click("Cancel") }

	b.waitFor("Sign in offered", `!document.getElementById('account-login').hidden`)
	openEditor("")
	b.waitFor("a Guest's new preset is for This browser", saveFor+` === 'local'`)
	cancelEditor()

	b.eval(`document.getElementById('settings-open').click(); document.getElementById('account-login').click(); true`)
	signInAs(b, "Ana", "1234")
	b.eval(`document.getElementById('settings-back').click(); true`)
	b.waitFor("Home", `document.documentElement.dataset.view !== 'settings'`)
	openEditor("")
	b.waitFor("a new preset is for Me", saveFor+` === 'user'`)
	click("Save as…")
	b.waitFor("a preset copy is for Me", copyFor+` === 'user'`)
	cancelEditor()
	openEditor("'global', 'All'")
	b.waitFor("a saved preset keeps Everyone", saveFor+` === 'global'`)
	cancelEditor()

	// The filter set copy keeps its own start.
	b.eval(`document.querySelector('[data-filters]').click(); true`)
	b.waitFor("Save as… of the filter sets", `!!document.getElementById('flt-set-saveas').offsetParent && !document.getElementById('flt-set-saveas').disabled`)
	b.eval(`document.getElementById('flt-set-saveas').click(); true`)
	b.waitFor("a filter set copy is for This browser", `document.getElementById('flt-set-scope').offsetParent && document.getElementById('flt-set-scope').value === 'local'`)
	b.check()
}
