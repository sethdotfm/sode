package app

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// docsSearch types q in the search box and waits for a first match with the address href.
func docsSearch(b *tab, q, href string) {
	b.t.Helper()
	b.eval(`(() => { const i = document.getElementById('docs-search'); i.focus(); i.value = ''; return true; })()`)
	b.call("Input.insertText", map[string]any{"text": q})
	b.waitFor("the first match for "+q, `document.querySelector('#docs-found [aria-selected="true"]')?.getAttribute('href') === '`+href+`'`)
}

// The Docs open with every page lock on and nobody signed in. Its search, its links and its page list on a phone work,
// also from a folder on disk with no server.
func TestChromeDocs(t *testing.T) {
	b := startBrowser(t)
	a := userApp(t, false)
	cfg := a.r().cfg.Clone()
	cfg.Locks = config.Locks{Main: true, Log: true, Panel: true}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(srv.Close)

	folder, err := filepath.Abs(filepath.Join(repoRoot(), "web", "docs"))
	if err != nil {
		t.Fatal(err)
	}
	const title = `document.querySelector('main h1')?.textContent`
	for _, from := range []struct {
		root   string
		inSode bool
	}{
		{srv.URL + "/docs/", true},
		{"file://" + filepath.ToSlash(folder) + "/index.html", false},
	} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 800, "deviceScaleFactor": 1, "mobile": false})
		b.open(from.root)
		b.waitFor("the front page at "+from.root, title+` === 'Sode' && document.readyState === 'complete'`)
		b.waitFor("the kit's font", `getComputedStyle(document.body).fontFamily.startsWith('AH') && document.fonts.check('16px AH')`)
		if got := b.eval(`!document.getElementById('docs-sode').hidden`); got != from.inSode {
			t.Errorf("%s shows Open Sode: %v, want %v", from.root, got, from.inSode)
		}
		b.shot("front")
		docsSearch(b, "manual", "index.html")
		docsSearch(b, "undo all", "history.html#undo")
		b.shot("search")
		b.eval(`document.getElementById('docs-search').dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })); true`)
		b.waitFor("the History page at Undo", `location.pathname.endsWith('/history.html') && location.hash === '#undo' && `+title+` === 'History and Undo'`)
		b.eval(`document.getElementById('docs-search').focus(); true`)
		b.call("Input.insertText", map[string]any{"text": "zzqq"})
		b.waitFor("the No match line", `!document.getElementById('docs-none').hidden && document.getElementById('docs-found').hidden`)

		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
		b.waitFor("the folded page list", docsPages+`.offsetParent === null`)
		b.eval(`document.getElementById('docs-pages').click(); true`)
		b.waitFor("the open page list", `!!`+docsPages+`.offsetParent && document.getElementById('docs-pages').getAttribute('aria-expanded') === 'true'`)
		b.eval(docsPages + `.querySelector('a[href="take.html"]').click(); true`)
		b.waitFor("the page Take a route", title+` === 'Take a route'`)
		if wide := b.eval(`document.documentElement.scrollWidth > innerWidth`); wide != false {
			t.Errorf("%s: a page scrolls sideways on a phone", from.root)
		}
	}
	b.check()
}

// docsPages is the page list that the Pages button opens on a phone.
const docsPages = `document.getElementById(document.getElementById('docs-pages').getAttribute('aria-controls'))`

// On a phone, the page list opens where the reader is, also far down a page. It is inside the window, it scrolls when it
// is long, and Esc closes it. A link to a heading stops under the sticky bar, which gets high at a large Scale.
func TestChromeDocsPhone(t *testing.T) {
	b := startBrowser(t)
	srv := httptest.NewServer(userApp(t, false).Handler(web.FS))
	t.Cleanup(srv.Close)
	// With reduced motion the page goes to a heading at once.
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	const open = `!!` + docsPages + `.offsetParent && document.getElementById('docs-pages').getAttribute('aria-expanded') === 'true'`
	const closed = `!` + docsPages + `.offsetParent && document.getElementById('docs-pages').getAttribute('aria-expanded') === 'false'`
	press := func(js string) {
		t.Helper()
		x, y := touchAt(b, js)
		for _, kind := range []string{"mousePressed", "mouseReleased"} {
			b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y, "button": "left", "clickCount": 1})
		}
	}
	for _, c := range []struct {
		w, h         int
		scale, theme string
	}{{390, 844, "100", "dark"}, {390, 844, "130", "light"}, {320, 568, "150", "dark"}, {320, 568, "150", "light"}} {
		at := fmt.Sprintf("%d-%s-%s", c.w, c.scale, c.theme)
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": c.w, "height": c.h, "deviceScaleFactor": 1, "mobile": true})
		query := "?scale=" + c.scale + "&theme=" + c.theme

		b.open(srv.URL + "/docs/take.html" + query + "#results")
		b.waitFor("Results at "+at, `location.hash === '#results' && document.readyState === 'complete' && scrollY > 0`)
		b.eval(`document.fonts.ready.then(() => new Promise((ok) => setTimeout(ok, 300)))`)
		if gap := b.eval(`document.getElementById('results').getBoundingClientRect().top - document.querySelector('.sode-docs__bar').getBoundingClientRect().bottom`).(float64); gap < 0 || gap > 80 {
			t.Errorf("%s: the heading is %.0f px under the sticky bar, want 0 to 80", at, gap)
		}
		b.shot("heading-" + at)

		was := b.eval(`scrollY`)
		press(`document.getElementById('docs-pages')`)
		b.waitFor("the open page list at "+at, open)
		b.shot("pages-" + at)
		if bad := b.eval(`(() => {
			const l = ` + docsPages + `, r = l.getBoundingClientRect(), bad = [];
			if (r.top < 0 || r.left < 0 || r.right > innerWidth || r.bottom > innerHeight) bad.push('it is outside the window: ' + JSON.stringify(r));
			const last = l.querySelector('a:last-of-type');
			last.focus();
			const q = last.getBoundingClientRect();
			if (!last.contains(document.elementFromPoint((q.left + q.right) / 2, (q.top + q.bottom) / 2))) bad.push('its last page cannot be reached');
			if (l.querySelector('[aria-current=page]')?.getAttribute('href') !== 'take.html') bad.push('it does not mark this page');
			if (document.documentElement.scrollWidth > innerWidth) bad.push('the page scrolls sideways');
			return bad.join('; ');
		})()`); bad != "" {
			t.Errorf("%s: the page list: %v", at, bad)
		}
		if now := b.eval(`scrollY`); now != was {
			t.Errorf("%s: the page went from %v to %v when the list opened", at, was, now)
		}
		realKey(b, "Escape", "Escape", 27)
		b.waitFor("Esc closes the page list at "+at, closed+` && document.activeElement.id === 'docs-pages'`)

		press(`document.getElementById('docs-pages')`)
		b.waitFor("the page list opens again at "+at, open)
		b.eval(`document.getElementById('docs-search').focus(); true`)
		b.waitFor("the page list closes when the focus goes at "+at, closed)
		b.call("Input.insertText", map[string]any{"text": "router"})
		b.waitFor("the matching pages at "+at, `document.getElementById('docs-found').children.length > 5`)
		if low := b.eval(`document.getElementById('docs-found').getBoundingClientRect().bottom - innerHeight`).(float64); low > 0 {
			t.Errorf("%s: the matching pages end %.0f px below the window", at, low)
		}
		b.shot("found-" + at)
	}
	// A key never breaks inside its name.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	for _, page := range []string{"keyboard", "grid-panels", "history"} {
		b.open(srv.URL + "/docs/" + page + ".html?scale=130")
		b.waitFor("the page "+page, `document.readyState === 'complete' && !!document.querySelector('.sode-docs__text kbd')`)
		b.eval(`document.fonts.ready.then(() => new Promise((ok) => setTimeout(ok, 300)))`)
		if bad := b.eval(`[...document.querySelectorAll('.sode-docs__text kbd')].filter((k) => k.getClientRects().length > 1 || k.scrollHeight > 2 * parseFloat(getComputedStyle(k).fontSize) + 8).map((k) => k.textContent).join(', ')`); bad != "" {
			t.Errorf("%s: broken keys: %v", page, bad)
		}
		if wide := b.eval(`document.documentElement.scrollWidth - innerWidth`).(float64); wide > 0 {
			t.Errorf("%s: the page scrolls sideways by %.0f px", page, wide)
		}
		b.shot("keys-" + page)
	}
	b.check()
}

// The Docs from the Palette's own row and each Settings section. docslinks_browser_test.go has the rest.
func TestChromeDocsLinks(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	const links = `[...document.querySelectorAll('#settings-view > fieldset:not([hidden]) > legend > .sode__sec-docs')]`
	b.waitFor("a Docs link in each Settings section", links+`.length === document.querySelectorAll('#settings-view > fieldset:not([hidden])').length && `+links+`.length > 10`)
	// The link takes no height: each heading is as high as it is without the link.
	if tall := b.eval(links + `.filter((a) => { const l = a.parentElement, h = l.offsetHeight; a.style.display = 'none'; const was = l.offsetHeight; a.style.display = ''; return h !== was; }).map((a) => a.ariaLabel).join()`); tall != "" {
		t.Errorf("the Docs link makes these headings higher: %v", tall)
	}
	b.shot("settings")
	if gone := b.eval(`Promise.all(` + links + `.map((a) => fetch(a.href).then((r) => (r.ok && a.target === '_blank' ? '' : a.href)))).then((x) => x.filter(Boolean).join())`); gone != "" {
		t.Errorf("links to nothing: %v", gone)
	}

	b.eval(`window.open = (to, where) => { window.sodeOpened = to.href + ' ' + where; }; true`)
	b.eval(ctrlShiftP)
	b.waitFor("the Palette", paletteShown)
	paletteFind(b, "help", "page:manual")
	b.shot("palette")
	paletteKey(b, "Enter", false)
	b.waitFor("the front page of the Docs in a new tab", `window.sodeOpened === '`+srv.URL+`/docs/index.html _blank' && location.pathname === '/'`)
	b.check()
}

// opensDocsTab does press and waits for a new tab at the address path. The page itself stays. It closes the new tab.
func opensDocsTab(b *tab, what, path string, press func()) {
	b.t.Helper()
	b.eval(`window.stays = 1; true`)
	press()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		var got struct {
			TargetInfos []struct{ TargetID, Type, URL string }
		}
		if err := json.Unmarshal(b.call("Target.getTargets", nil), &got); err != nil {
			b.t.Fatal(err)
		}
		for _, x := range got.TargetInfos {
			if x.Type == "page" && strings.HasSuffix(x.URL, path) {
				b.call("Target.closeTarget", map[string]any{"targetId": x.TargetID})
				if b.eval(`window.stays`) != 1.0 {
					b.t.Errorf("%s: the page did not stay", what)
				}
				return
			}
		}
		if time.Now().After(deadline) {
			b.t.Fatalf("%s opened no tab at %s: %+v", what, path, got.TargetInfos)
		}
	}
}

// A real press on the Docs icon, on Home as on the other pages, opens the Docs in a new tab, and the page stays. So
// does the Palette's row, which uses window.open.
func TestChromeDocsOpensANewTab(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	sizeTo(b, 1280, 720)
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	const icon = "#home-bar .sode-bar__docs"
	b.waitFor("the icon on Home", `!!document.querySelector('`+icon+`')?.offsetParent`)
	opensDocsTab(b, "the icon on Home", "/docs/index.html", func() { realClick(b, icon) })
	b.eval(ctrlShiftP)
	b.waitFor("the Palette", paletteShown)
	paletteFind(b, "help", "page:manual")
	opensDocsTab(b, "the Palette's row", "/docs/index.html", func() { realKey(b, "Enter", "Enter", 13) })

	b.open(srv.URL + "/log")
	b.waitFor("the icon on /log", `!!document.querySelector('.sode-bar__docs')?.offsetParent`)
	opensDocsTab(b, "the icon on /log", "/docs/logs.html#log", func() { realClick(b, ".sode-bar__docs") })

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/log")
	b.waitFor("the icon on the phone", `document.documentElement.dataset.layout === 'phone' && !!document.querySelector('.sode-bar__docs')?.offsetParent`)
	opensDocsTab(b, "a tap on the icon", "/docs/logs.html#log", func() { tap(b, `document.querySelector('.sode-bar__docs')`) })
	b.check()
}

// Home's header at 1024 px: each link shows and nothing leaves the screen, also at Scale 150.
func TestChromeHomeBarHoldsDocs(t *testing.T) {
	b := startBrowser(t)
	for _, scale := range []string{"100", "130", "150"} {
		a := simApp(t, startSim(t), func(c *config.Config) { c.DeviceDefaults.Scale = scale })
		srv := seamServer(t, a)
		sizeTo(b, 1024, 700)
		b.open(srv.URL + "/")
		b.waitFor("the header at Scale "+scale, `document.documentElement.dataset.conn === 'up' && !!document.querySelector('#home-bar .sode-bar__docs')?.offsetParent && !!document.getElementById('lock-chip-signin')?.offsetParent`)
		realClick(b, "#lock-chip-signin")
		b.waitFor("the pad", `document.activeElement?.id === 'lock-name'`)
		typeNameThenPin(b)
		b.waitFor("signed in", chipName+` === 'Signed in as Ana' && !document.documentElement.hasAttribute('data-sode-lock')`)
		if bad := b.eval(`(() => {
			const bar = document.getElementById('home-bar'), edge = innerWidth - parseFloat(getComputedStyle(bar).paddingRight) + 1;
			const on = [...bar.querySelectorAll('a, button, .sode__conn, .sode-bar__name')].filter((n) => n.getClientRects().length && !n.closest('.sode-lock__menu, .sode-statusinfo'));
			const r = on.map((n) => n.getBoundingClientRect());
			const out = on.filter((n, i) => r[i].left < 0 || r[i].right > edge || r[i].bottom > bar.getBoundingClientRect().bottom);
			return [...out, ...(document.documentElement.scrollWidth > innerWidth ? [document.documentElement] : [])].map((n) => n.getAttribute('aria-label') || n.className || n.tagName).join();
		})()`); bad != "" {
			t.Errorf("Scale %s: out of the header: %v", scale, bad)
		}
		b.shot("home-1024-" + scale)
	}
	b.check()
}
