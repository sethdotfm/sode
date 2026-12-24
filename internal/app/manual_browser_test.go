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

	const title = `document.querySelector('main h1')?.textContent`
	for _, from := range []struct {
		root   string
		inSode bool
	}{
		{srv.URL + "/manual/", true},
		{"file://" + filepath.ToSlash(filepath.Join(repoRoot(), "web", "manual", "index.html")), false},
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
