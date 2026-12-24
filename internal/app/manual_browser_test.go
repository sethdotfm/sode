package app

import (
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// manualSearch types q in the search box and waits for a first match with the address href.
func manualSearch(b *tab, q, href string) {
	b.t.Helper()
	b.eval(`(() => { const i = document.getElementById('manual-search'); i.focus(); i.value = ''; return true; })()`)
	b.call("Input.insertText", map[string]any{"text": q})
	b.waitFor("the first match for "+q, `document.querySelector('#manual-found [aria-selected="true"]')?.getAttribute('href') === '`+href+`'`)
}

// The manual opens with every page lock on and nobody signed in. Its search, its links and its page list on a phone work,
// also from a folder on disk with no server.
func TestChromeManual(t *testing.T) {
	b := startBrowser(t)
	a := userApp(t, false)
	cfg := a.r().cfg.Clone()
	cfg.Locks = config.Locks{Main: true, Log: true, Panel: true}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(srv.Close)

	folder, err := filepath.Abs(filepath.Join(repoRoot(), "web", "manual"))
	if err != nil {
		t.Fatal(err)
	}
	const title = `document.querySelector('main h1')?.textContent`
	for _, from := range []struct {
		root   string
		inSode bool
	}{
		{srv.URL + "/manual/", true},
		{"file://" + filepath.ToSlash(folder) + "/index.html", false},
	} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 800, "deviceScaleFactor": 1, "mobile": false})
		b.open(from.root)
		b.waitFor("the front page at "+from.root, title+` === 'Sode' && document.readyState === 'complete'`)
		b.waitFor("the kit's font", `getComputedStyle(document.body).fontFamily.startsWith('AH') && document.fonts.check('16px AH')`)
		if got := b.eval(`!document.getElementById('manual-sode').hidden`); got != from.inSode {
			t.Errorf("%s shows Open Sode: %v, want %v", from.root, got, from.inSode)
		}
		b.shot("front")
		manualSearch(b, "undo all", "history.html#undo")
		b.shot("search")
		b.eval(`document.getElementById('manual-search').dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })); true`)
		b.waitFor("the History page at Undo", `location.pathname.endsWith('/history.html') && location.hash === '#undo' && `+title+` === 'History and Undo'`)
		b.eval(`document.getElementById('manual-search').focus(); true`)
		b.call("Input.insertText", map[string]any{"text": "zzqq"})
		b.waitFor("the No match line", `!document.getElementById('manual-none').hidden && document.getElementById('manual-found').hidden`)

		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
		b.waitFor("the folded page list", `!document.getElementById('manual-list').offsetParent`)
		b.eval(`document.getElementById('manual-pages').click(); true`)
		b.waitFor("the open page list", `!!document.getElementById('manual-list').offsetParent && document.getElementById('manual-pages').getAttribute('aria-expanded') === 'true'`)
		b.eval(`document.querySelector('#manual-list a[href="take.html"]').click(); true`)
		b.waitFor("the page Take a route", title+` === 'Take a route'`)
		if wide := b.eval(`document.documentElement.scrollWidth > innerWidth`); wide != false {
			t.Errorf("%s: a page scrolls sideways on a phone", from.root)
		}
	}
	b.check()
}

// The three places that link to the manual: the Palette, the Lock menu and each Settings section.
func TestChromeManualLinks(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	const links = `[...document.querySelectorAll('#settings-view > fieldset:not([hidden]) > legend > .sode__sec-manual')]`
	b.waitFor("a Manual link in each Settings section", links+`.length === document.querySelectorAll('#settings-view > fieldset:not([hidden])').length && `+links+`.length > 10`)
	// The link takes no height: each heading is as high as it is without the link.
	if tall := b.eval(links + `.filter((a) => { const l = a.parentElement, h = l.offsetHeight; a.style.display = 'none'; const was = l.offsetHeight; a.style.display = ''; return h !== was; }).map((a) => a.ariaLabel).join()`); tall != "" {
		t.Errorf("the Manual link makes these headings higher: %v", tall)
	}
	b.shot("settings")
	if gone := b.eval(`Promise.all(` + links + `.map((a) => fetch(a.href).then((r) => (r.ok && a.target === '_blank' ? '' : a.href)))).then((x) => x.filter(Boolean).join())`); gone != "" {
		t.Errorf("links to nothing: %v", gone)
	}

	b.eval(`window.open = (to, where) => { window.sodeOpened = to.href + ' ' + where; }; true`)
	b.eval(`document.getElementById('lock-chip-more').click(); true`)
	b.waitFor("Manual in the Lock menu", `!!document.getElementById('lock-chip-manual')?.offsetParent`)
	b.shot("menu")
	b.eval(`document.getElementById('lock-chip-manual').click(); true`)
	b.waitFor("the manual in a new tab", `window.sodeOpened === '`+srv.URL+`/manual/ _blank'`)

	b.eval(ctrlShiftP)
	b.waitFor("the Palette", paletteShown)
	paletteFind(b, "help", "page:manual")
	b.shot("palette")
	paletteKey(b, "Enter", false)
	b.waitFor("the front page of the manual", `location.pathname === '/manual/' && !!document.querySelector('main h1')`)
	b.check()
}
