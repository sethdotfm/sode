package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// sizeTo sets a desktop window of w by h CSS px with a device scale of 1, a big screen with no OS scale.
func sizeTo(b *tab, w, h int) {
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": false})
}

// rootIs waits until the root font size is px, within 0.05 px.
func rootIs(b *tab, what string, px float64) {
	b.t.Helper()
	b.waitFor(fmt.Sprintf("%s: the root is %.2f px", what, px), fmt.Sprintf(`Math.abs(parseFloat(getComputedStyle(document.documentElement).fontSize) - %g) < 0.05`, px))
}

// Sode's layered prefs drive the kit's prefs.js (ADR 0014). Everyone's default Scale 130 applies on a fresh browser,
// and the window size does not change it. Ana's profile Density 3 wins over Everyone's Density 1. The theme key writes
// the Sode pref, and the page follows. The phone layout keeps the kit's values.
func TestChromeKitPrefs(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.DeviceDefaults.Scale, c.DeviceDefaults.Density = "130", "1"
		c.Users[0].Persistent = true
		c.Users[0].Profile.Prefs = map[string]string{"density": "3"}
	})
	srv := seamServer(t, a)
	const root = `document.documentElement`
	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/")
	b.waitFor("the hello", root+`.dataset.conn === 'up'`)
	rootIs(b, "Everyone's Scale 130 on a fresh browser", 16*1.3)
	b.waitFor("Everyone's Density 1", root+`.dataset.density === '1' && getComputedStyle(`+root+`).getPropertyValue('--bl-control-h').trim() === '1.875rem'`)
	sizeTo(b, 3840, 2160)
	rootIs(b, "no growth on a big screen", 16*1.3)
	b.shot("scale-130-3840")
	sizeTo(b, 1920, 1080)

	b.eval(`location.hash = 'settings'; true`)
	b.waitFor("Settings open", root+`.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("Ana's profile Density 3 wins over Everyone's", root+`.dataset.density === '3' && getComputedStyle(`+root+`).getPropertyValue('--bl-control-h').trim() === '2.75rem'`)
	rootIs(b, "Scale stays Everyone's", 16*1.3)
	b.waitFor("Settings shows Scale and Density rows", `!!document.getElementById('cfg-scale') && !!document.getElementById('gcfg-density')`)
	b.eval(`const s = document.getElementById('cfg-scale'); s.value = '150'; s.dispatchEvent(new Event('change', { bubbles: true })); true`)
	rootIs(b, "This browser's Scale 150 wins", 24)

	// A reload paints the cached values before the modules run.
	b.eval(`location.reload(); true`)
	b.waitFor("the reload paints them", root+`.dataset.density === '3' && Math.abs(parseFloat(getComputedStyle(`+root+`).fontSize) - 24) < 0.05`)

	isDark := `(` + root + `.dataset.theme ? ` + root + `.dataset.theme === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches)`
	b.waitFor("the page is up", root+`.dataset.conn === 'up'`)
	b.eval(`window.was = ` + isDark + `; true`)
	realKeyMods(b, "T", "KeyT", 84, modAlt|modShift)
	b.waitFor("the theme key writes the Sode pref and the page follows", `(() => {
		const t = localStorage.getItem('sode-theme');
		return (t === 'dark' || t === 'light') && `+root+`.dataset.theme === t && `+isDark+` !== window.was;
	})()`)

	b.eval(`location.hash = 'settings'; true`)
	b.waitFor("Settings open", root+`.dataset.view === 'settings'`)
	b.eval(`const l = document.getElementById('cfg-layout'); l.value = 'phone'; l.dispatchEvent(new Event('change', { bubbles: true })); true`)
	b.waitFor("the phone layout keeps the kit's values", root+`.dataset.blLayout === 'phone' && `+root+`.dataset.density === '3' && Math.abs(parseFloat(getComputedStyle(`+root+`).fontSize) - 24) < 0.05`)
	b.check()
}
