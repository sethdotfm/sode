package app

import (
	"testing"
	"time"
)

// A panel that stores its own theme keeps it when the OS theme changes. The kit's prefs.js then writes the viewer's
// theme on <html> again. The viewer's own Theme pref stays as it was.
func TestChromePanelStoredThemeHolds(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	dark := makePanel(t, a, ana, `{"name":"Dark wall","share":{"mode":"everyone"},"cells":[{"kind":"source","n":1}],"settings":{"theme":"dark"}}`)
	auto := makePanel(t, a, ana, `{"name":"Auto wall","share":{"mode":"everyone"},"cells":[{"kind":"source","n":1}]}`)

	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "dark"}}})
	b.open(srv.URL + "/panels/" + dark)
	b.waitFor("the panel runs in its stored theme", `document.title === 'Dark wall' && document.documentElement.dataset.theme === 'dark'`)
	pref := b.eval(`localStorage.getItem('sode-theme')`)
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "light"}}})
	time.Sleep(500 * time.Millisecond)
	if got := b.eval(`document.documentElement.dataset.theme + ' ' + getComputedStyle(document.body).colorScheme`); got != "dark dark" {
		t.Errorf("after an OS theme change the panel shows %v, want its stored dark", got)
	}
	if got := b.eval(`localStorage.getItem('sode-theme')`); got != pref {
		t.Errorf("the viewer's Theme pref changed from %v to %v", pref, got)
	}

	// The Palette's Theme row refuses with words, as the theme key does nothing: the panel holds its theme.
	b.eval(ctrlShiftP)
	b.waitFor("the Palette opens on the panel", paletteShown)
	paletteFind(b, "theme", "action:theme")
	paletteKey(b, "Enter", false)
	b.waitFor("the Palette says the panel keeps its theme", `document.querySelector('.sode-palette__note')?.textContent.includes('this panel has its own theme')`)
	if got := b.eval(`document.documentElement.dataset.theme`); got != "dark" {
		t.Errorf("after the Palette's Theme row the panel shows %v, want its stored dark", got)
	}
	if got := b.eval(`localStorage.getItem('sode-theme')`); got != pref {
		t.Errorf("the Palette's Theme row changed the viewer's Theme pref from %v to %v", pref, got)
	}

	// An Auto panel follows the viewer: the stored theme's hold ends with it.
	b.open(srv.URL + "/panels/" + auto)
	b.waitFor("the Auto panel shows", `document.title === 'Auto wall' && !document.documentElement.hasAttribute('data-sode-panel-theme')`)
	b.waitFor("the Auto panel takes the viewer's theme, light with the OS", `!document.documentElement.dataset.theme && getComputedStyle(document.body).colorScheme !== 'dark'`)
	b.check()
}
