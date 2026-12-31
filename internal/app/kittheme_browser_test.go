package app

import "testing"

// The kit's prefs.js keeps its own stored copy (`belay-ui-prefs`) and applies a theme change inside a view transition.
// When that copy is not Sode's theme, the first paint must still show Sode's theme, not the copy and then a crossfade.
// A held theme does not go into the copy. Quick theme changes, which skip view transitions, give no console error.
func TestChromeKitThemeFirstPaint(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	const root = `document.documentElement`
	// The theme on <html> at the first frame. With ?seed, the kit's stored copy says light and Sode's theme is dark.
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `
		if (location.search.includes('seed')) {
			localStorage.setItem('sode-theme', 'dark');
			localStorage.setItem('belay-ui-prefs', JSON.stringify({ theme: 'light' }));
		}
		requestAnimationFrame(() => { window.firstTheme = document.documentElement.dataset.theme || 'auto'; });`})

	b.open(srv.URL + "/")
	b.waitFor("the hello", root+`.dataset.conn === 'up'`)
	b.open(srv.URL + "/?seed=1")
	b.waitFor("the first paint has Sode's theme, not the kit's stored copy", `window.firstTheme === 'dark'`)
	b.waitFor("the hello", root+`.dataset.conn === 'up'`)

	b.open(srv.URL + "/?seed=1&theme=light")
	b.waitFor("a theme in the URL does not paint first", `window.firstTheme === 'dark'`)
	b.waitFor("the hello", root+`.dataset.conn === 'up'`)

	// A held theme shows, and the kit's stored copy keeps the viewer's theme.
	b.eval(`import('./device.js').then((m) => { m.holdTheme('light'); return true; })`)
	b.waitFor("the held theme shows", root+`.dataset.theme === 'light'`)
	b.waitFor("the kit's stored copy keeps the viewer's theme", `JSON.parse(localStorage.getItem('belay-ui-prefs')).theme === 'dark'`)
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', '115'); return true; })`)
	b.waitFor("a later change keeps the viewer's theme in the copy", `(() => { const k = JSON.parse(localStorage.getItem('belay-ui-prefs')); return k.theme === 'dark' && k.scale === '115'; })()`)
	b.eval(`import('./device.js').then((m) => { m.holdTheme(''); m.setPref('scale', ''); return true; })`)
	b.waitFor("letting go shows the viewer's theme", root+`.dataset.theme === 'dark'`)

	// Each change skips the transition of the one before.
	b.eval(`import('./device.js').then((m) => { for (const t of ['light', 'dark', 'light', 'dark']) m.setPref('theme', t); return true; })`)
	b.waitFor("the last theme shows", root+`.dataset.theme === 'dark'`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 500))`)
	b.check()
}

// The kit's default Scale is Auto, which grows a window over 2400 px. Sode has fixed steps only, on each page and in
// the manual, which has no Sode prefs.
func TestChromeKitScaleStaysFixed(t *testing.T) {
	b := startBrowser(t)
	srv := seamServer(t, simApp(t, startSim(t)))
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 3840, "height": 2160, "deviceScaleFactor": 1, "mobile": false})
	const root = `document.documentElement`
	// The manual comes first, while no Sode page has written the kit's stored copy.
	for _, path := range []string{"/manual/", "/", "/log", "/panels"} {
		b.open(srv.URL + path)
		b.waitFor(path+" at Scale 100", root+`.dataset.scale === '100' && getComputedStyle(`+root+`).fontSize === '16px'`)
	}
	b.check()
}
