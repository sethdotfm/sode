package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// menuFaults gives the first place where another part covers the open menu sel, or "". It looks at a grid of points over
// the menu's part in the window, in from the round corners. A menu's own big scroll bar is a part of the menu. The kit
// takes no pointer on tips, so elementFromPoint gets one for the look. over is what the menu overlaps, for the log.
const menuFaults = `(sel) => {
	const m = [...document.querySelectorAll(sel)].find((x) => x.getClientRects().length && getComputedStyle(x).visibility !== 'hidden');
	if (!m) return { fault: 'not shown', over: '' };
	const was = m.style.pointerEvents;
	m.style.pointerEvents = 'auto';
	const r = m.getBoundingClientRect(), name = (n) => n ? n.tagName.toLowerCase() + (n.id ? '#' + n.id : '') + '.' + [...n.classList].join('.') : 'nothing';
	const x0 = Math.max(0, r.left) + 8, x1 = Math.min(innerWidth, r.right) - 8, y0 = Math.max(0, r.top) + 8, y1 = Math.min(innerHeight, r.bottom) - 8;
	let fault = x1 <= x0 || y1 <= y0 ? 'no part in the window' : '';
	const over = new Set();
	for (let i = 0; i <= 8; i++) for (let j = 0; j <= 24; j++) {
		const x = x0 + ((x1 - x0) * i) / 8, y = y0 + ((y1 - y0) * j) / 24, all = document.elementsFromPoint(x, y), hit = all[0];
		all.forEach((n) => n.matches('.sode__notsaved, .sode__broken, .sode__banner, .sode__degraded, .bl-toolbar, .bl-savebar, .sode__savebar, .bl-banner, .bl-alert') && over.add(name(n)));
		if (!fault && hit && !m.contains(hit) && !hit.closest('.sode-bigscroll')) fault = name(hit) + ' covers it at ' + Math.round(x) + ',' + Math.round(y);
	}
	m.style.pointerEvents = was;
	return { fault, over: [...over].join(' ') };
}`

type menuCase struct {
	name, sel string
	open      func()
}

// menusOnTop opens each menu and looks for a part that covers it. It gives back how many were over a banner or a bar.
func menusOnTop(b *tab, where string, cases []menuCase) int {
	b.t.Helper()
	n := 0
	for _, c := range cases {
		c.open()
		b.waitFor(where+", "+c.name+": it shows", fmt.Sprintf(`(%s)(%q).fault !== 'not shown'`, menuFaults, c.sel))
		time.Sleep(200 * time.Millisecond) // the open animation
		got := b.eval(fmt.Sprintf(`(%s)(%q)`, menuFaults, c.sel)).(map[string]any)
		b.t.Logf("%s, %s: over [%v]", where, c.name, got["over"])
		if got["fault"] != "" {
			b.shot("covered-" + where + "-" + c.name)
			b.t.Errorf("%s, %s: %v", where, c.name, got["fault"])
		}
		if got["over"] != "" {
			n++
		}
	}
	return n
}

// An open menu, list or tip is over each banner and sticky bar. The Not saved, Broken, routers down and result banners
// are up. The Lost link banner stays over the menus (base.css).
func TestChromeMenusOverBanners(t *testing.T) {
	b := startBrowser(t, mouseFlags...)
	b.leave.Store(true)
	a := simRoutersApp(t, []string{startSim(t), startSim(t), "127.0.0.1:1"}, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
	})
	uid := a.r().cfg.Routers[0].UID
	gone := config.Ref{Router: uid, N: 2, Name: "GONE 3"}
	a.cfgMu.Lock()
	err := a.commit(func(c *config.Config) error {
		c.Presets = []config.Preset{{ID: "p1", Name: "Studio", Items: []config.PresetItem{{
			Src: config.Ref{Router: uid, N: 0}, Dsts: []config.Ref{{Router: uid, N: 1}, gone}}},
			Broken: []config.Missing{{Kind: config.MissingDestination, Ref: gone}}}}
		return nil
	}, commitOpts{})
	a.cfgMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	a.cfgPath = ""
	srv := seamServer(t, a)
	waitRouterRead(t, a, userKey(t, a, "Ana"), uid, "DSM1")
	p := stillPage{tab: b, url: srv.URL}

	// The lists hang from the boxes, so the banners under the boxes are up too. A short window puts the most in reach.
	banners := func(scope string) {
		b.waitFor("the Not saved banner", `[...document.querySelectorAll('[data-notsaved]')].some((x) => x.offsetParent)`)
		b.eval(`Promise.all([import('/core.js'), import('/presetstore.js')]).then(([c, m]) => { c.emit('itemUsed', { ...m.findPreset('global', 'Studio'), kind: 'preset', scope: 'global' }); return true; })`)
		b.eval(`import('/banner.js').then((m) => { m.showResult('error', 'Take failed', 'The router did not answer.'); return true; })`)
		b.waitFor("the Broken banner and the result", fmt.Sprintf(`!!document.querySelector('%s [data-broken]')?.offsetParent && [...document.querySelectorAll('.sode__banner')].some((x) => x.offsetParent)`, scope))
	}
	js := func(s string) func() { return func() { t.Helper(); b.eval(s + `; true`) } }
	esc := func() {
		b.eval(`document.activeElement?.blur(); document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true })); true`)
		b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 5, "y": 500})
	}
	typed := func(sel, text string) func() {
		return func() {
			esc()
			b.eval(fmt.Sprintf(`(() => { const f = document.querySelector(%q); f.scrollIntoView({ block: 'nearest', behavior: 'instant' }); if (f.getBoundingClientRect().bottom > innerHeight - 200) f.scrollIntoView({ block: 'center', behavior: 'instant' }); f.focus({ preventScroll: true }); f.select(); return true; })()`, sel))
			b.call("Input.insertText", map[string]any{"text": text})
		}
	}
	lock := menuCase{"Lock menu", "#lock-chip-menu", js(`document.getElementById('lock-chip-more').click()`)}
	// The two status boxes and a tip hang from the same header as the Lock menu.
	bar := []menuCase{
		lock,
		{"status hover box", ".sode-statusinfo--hover", func() { esc(); pointAt(b, "#conn .sode__conn-srv") }},
		{"router list", ".sode-statusinfo:not(.sode-statusinfo--hover)", func() { esc(); b.eval(`document.querySelector('#conn .sode__conn-open').click(); true`) }},
	}
	tip := menuCase{"tip", ".sode__tip", func() {
		b.key("Escape", "Escape", 27, "")
		esc()
		pointAt(b, "#settings-open")
	}}

	p.home(false)
	p.click("#settings-open")
	signInSettings(b)
	over := 0
	for _, size := range [][2]int{{1440, 900}, {1000, 700}} {
		where := fmt.Sprintf("main %d", size[0])
		p.home(false)
		sizeTo(b, size[0], size[1])
		banners("#patch-view")
		if size[0] == 1440 {
			// Without the routers down banner, the Not saved banner is right under the header.
			b.eval(`document.getElementById('conn-degraded').style.display = 'none'; true`)
		}
		over += menusOnTop(b, where, append(append([]menuCase{}, bar...), []menuCase{
			tip,
			{"source matches", ".sode__box--src .sode__menu-pop", typed("#src", "CAM")},
			{"Show all sources", ".sode__box--src .sode__menu-pop", js(`document.querySelector('#src-all button').click()`)},
			{"destination matches", ".sode__box--dst .sode__menu-pop", typed("#dst", "DSM")},
			{"router list of a box", ".sode__router-menu", func() {
				esc()
				x, y := touchAt(b, `document.getElementById('src-router')`)
				for _, k := range []string{"mousePressed", "mouseReleased"} {
					b.call("Input.dispatchMouseEvent", map[string]any{"type": k, "x": x, "y": y, "button": "left", "clickCount": 1})
				}
			}},
			{"History filter matches", "#patch-view .sode__search-box > .sode__menu", typed("#patch-view .sode__search-box > input", "CAM")},
			{"source matches, scrolled under the banner", ".sode__box--src .sode__menu-pop", func() {
				typed("#src", "CAM")()
				b.waitFor("the matches", `!document.getElementById('src-menu').hidden`)
				b.eval(`scrollTo(0, document.querySelector('.sode__box--src').getBoundingClientRect().bottom + scrollY - 10); true`)
			}},
			{"Palette row menu", "#palette-menu", func() {
				b.eval(`scrollTo(0, 0); true`)
				esc()
				b.eval(`import('/palette.js').then((m) => (m.openPalette(), true)); true`)
				b.waitFor("the Palette", `!document.getElementById('palette').hidden`)
				paletteFind(b, "Communication Log", "page:log")
				b.eval(`document.querySelector('#palette-list [aria-selected="true"] [data-mark]').click(); true`)
			}},
			{"Palette", "#palette .bl-modal, #palette", func() { b.key("Escape", "Escape", 27, "") }},
			{"Add routes", "#presets .sode-menubtn__menu", func() {
				b.key("Escape", "Escape", 27, "")
				b.eval(`import('/presetdialog.js').then((m) => { m.openPresets('global', 'Studio'); return true; })`)
				b.waitFor("the Presets dialog", `!!document.getElementById('presets-name').offsetParent`)
				p.click("#presets-add")
			}},
		}...))
	}

	for _, size := range [][2]int{{1440, 900}, {1440, 420}, {700, 500}} {
		where := fmt.Sprintf("Settings %dx%d", size[0], size[1])
		p.home(false)
		sizeTo(b, size[0], size[1])
		p.click("#settings-open")
		b.waitFor("Settings", `document.documentElement.dataset.view === 'settings' && !!document.getElementById('settings-find').offsetParent`)
		over += menusOnTop(b, where, append(append([]menuCase{}, bar...), []menuCase{
			tip,
			{"Search settings", "#settings-found", typed("#settings-find", "e")},
			{"Search settings, scrolled", "#settings-found", js(`scrollTo(0, 60)`)},
			{"no match", "#settings-find-none", func() {
				b.eval(`scrollTo(0, 0); document.getElementById('settings-find').value = ''; true`)
				typed("#settings-find", "zzzz")()
			}},
		}...))
	}

	p.home(true)
	banners(".sode-m")
	over += menusOnTop(b, "phone", []menuCase{
		{"router list", ".sode-m__head > .sode-statusinfo", js(`document.querySelector('.sode-m__head .sode__conn-open, .sode-m__head [aria-haspopup=dialog]').click()`)},
		{"History filter matches", ".sode-m .sode__search-box > .sode__menu", func() {
			b.eval(`document.getElementById('m-filterbox').hidden && document.getElementById('m-filters').click(); true`)
			typed(".sode-m .sode__search-box > input", "CAM")()
		}},
		{"matches", "#m-matches", typed("#m-src", "CAM")},
	})
	if over < 10 {
		t.Errorf("only %d menus were over a banner or a bar, so the check proves next to nothing", over)
	}
	for _, e := range b.problems() {
		// api/health answers 503 while a router is down.
		if !strings.Contains(e, "503 (Service Unavailable)") {
			t.Errorf("page error: %s", e)
		}
	}
}

// The same for the other pages: the panels list, both editors, a panel page of each type and the log.
func TestChromeMenusOverBarsOnPages(t *testing.T) {
	b := startBrowser(t, mouseFlags...)
	b.leave.Store(true)
	base, pages := overflowSetup(t, b, func(*config.Config) {})
	lock := menuCase{"Lock menu", "#lock-chip-menu", func() { b.eval(`document.getElementById('lock-chip-more').click(); true`) }}
	hover := menuCase{"status hover box", ".sode-statusinfo--hover", func() { pointAt(b, ".sode-bar .sode__conn-srv") }}
	list := menuCase{"router list", ".sode-statusinfo:not(.sode-statusinfo--hover)", func() { b.eval(`document.querySelector('.sode-bar .sode__conn-open').click(); true`) }}
	cell := menuCase{"cell menu", ".sode-ed__menu", func() {
		b.eval(`document.querySelector('#ed-grid .sode-ed__sq').scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
		realClick(b, "#ed-grid .sode-ed__sq")
	}}
	inHeader := func() (out []menuCase) {
		if b.eval(`!!document.getElementById('lock-chip-more')?.offsetParent`).(bool) {
			out = append(out, lock)
		}
		if b.eval(`!!document.querySelector('.sode-bar .sode__conn-srv')`).(bool) {
			out = append(out, hover, list)
		}
		return out
	}
	for _, size := range [][2]int{{1440, 900}, {760, 420}} {
		for _, pg := range pages[3:] {
			sizeTo(b, size[0], size[1])
			openOverflowPage(b, base, pg)
			if b.eval(`!!document.querySelector('.sode-panel__update')`).(bool) {
				b.eval(`(() => { const u = document.querySelector('.sode-panel__update'); u.hidden = false; u.style.visibility = 'visible'; return true; })()`)
			}
			menusOnTop(b, fmt.Sprintf("%s %d", pg.name, size[0]), inHeader())
		}
		b.open(base + "/panels/editor?new")
		b.waitFor("the editor", `!!document.querySelector('#ed-grid .sode-ed__sq') && !document.documentElement.dataset.sodeLock`)
		menusOnTop(b, fmt.Sprintf("editor %d", size[0]), append(inHeader(), cell))
	}
	b.check()
}
