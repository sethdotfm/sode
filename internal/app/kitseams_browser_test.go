package app

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// The seams of the move to Belay Lab UI (ADR 0014). These checks cross the kit's files, the prefs, the panels and
// the Take.

// kitPageFault names each fault of the page as it shows now. A fault is a body font that is not AH. It is also a
// failed request, or a theme on <html> that is not the one asked for. Empty when all is correct.
const kitPageFault = `((theme) => {
	const out = [];
	const font = getComputedStyle(document.body).fontFamily;
	if (!font.startsWith('AH')) out.push('font ' + font);
	for (const e of performance.getEntriesByType('resource')) if (e.responseStatus >= 400) out.push(e.responseStatus + ' ' + e.name);
	if (document.documentElement.dataset.theme !== theme || getComputedStyle(document.body).colorScheme !== theme) out.push('theme ' + document.documentElement.dataset.theme);
	return out.join('; ');
})`

// setTheme sets the viewer's Theme pref through Sode's prefs (device.js), as the Settings row does.
func setTheme(b *tab, theme string) {
	b.eval(`import('./device.js').then((m) => { m.setPref('theme', '` + theme + `'); return true; })`)
}

// pageClean checks the page in light and dark: the kit's font, no failed request and no console error.
func pageClean(t *testing.T, b *tab, page string) {
	t.Helper()
	was := len(b.problems())
	for _, theme := range []string{"light", "dark"} {
		setTheme(b, theme)
		got := b.eval(kitPageFault + `('` + theme + `')`)
		for end := time.Now().Add(3 * time.Second); got != "" && time.Now().Before(end); got = b.eval(kitPageFault + `('` + theme + `')`) {
			time.Sleep(100 * time.Millisecond)
		}
		if got != "" {
			t.Errorf("%s, %s: %v", page, theme, got)
		}
	}
	if p := b.problems(); len(p) > was {
		t.Errorf("%s: page errors: %s", page, strings.Join(p[was:], " | "))
	}
}

// Each page loads with the kit's font, no failed request and no console error, in light and dark. The pages are the
// lock screen, the main page, Settings, /log and the panels page. Also a Buttons panel, a Grid panel, the panel
// editor and the wizard.
func TestChromeSeamPagesLoadClean(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Desk buttons","acts":"public","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"take"}],"settings":{"mode":"take"}}`, simDst, simSrc))
	grid := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","settings":{"mode":"take","levels":[1,2]}}`)
	sizeTo(b, 1440, 900)

	b.open(srv.URL + "/panels/editor?new")
	b.waitFor("the lock screen", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	pageClean(t, b, "lock screen")
	signInOnPad(b)
	b.waitFor("the editor", `!document.documentElement.dataset.sodeLock && !!document.getElementById('ed-save')`)
	pageClean(t, b, "panel editor")

	for _, p := range []struct{ name, url, ready string }{
		{"main page", "/", `document.documentElement.dataset.conn === 'up' && document.querySelectorAll('#lvl-pick > button').length === 17`},
		{"Settings", "/#settings", `document.documentElement.dataset.view === 'settings' && document.getElementById('account-login').hidden`},
		{"Communication Log", "/log", `document.querySelectorAll('.sode-log tbody tr, .sode-log__row').length > 0`},
		{"panels page", "/panels", `!!document.getElementById('panels-new') && !!document.querySelector('.sode-ov__item')`},
		{"public directory", "/panels/public", `document.querySelectorAll('.sode-pub__tile').length === 1`},
		{"Buttons panel", "/panels/" + buttons + "?instance=Desk", `document.title === 'Desk buttons' && document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`},
		{"Grid panel", "/panels/" + grid + "?instance=Desk", `document.title === 'Studio grid' && !!` + gridXp(3, 3)},
	} {
		b.open(srv.URL + p.url)
		b.waitFor(p.name, `!document.documentElement.dataset.sodeLock && `+p.ready)
		pageClean(t, b, p.name)
	}

	// The wizard is a fresh install on its own server.
	w := seamServer(t, setupApp(t, func(c *config.Config) { c.Routers[0].Address = sim }))
	b.open(w.URL + "/")
	b.waitFor("the wizard", `!document.getElementById('setup').hidden && document.documentElement.hasAttribute('data-sode-setup')`)
	pageClean(t, b, "wizard")
	b.check()
}

// Everyone's default Scale 150 and Ana's profile Density 3 apply on the main page and on the Grid panel page. At
// that size the Grid has no overlap or cut words. A panel with its own stored theme keeps it when the theme key
// or the viewer's Theme pref changes the viewer's theme.
func TestChromeSeamScaleDensityAndHeldTheme(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.DeviceDefaults.Scale = "150"
		c.Users[0].Persistent = true
		c.Users[0].Profile.Prefs = map[string]string{"density": "3"}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	grid := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","settings":{"mode":"take","levels":[1,2]}}`)
	dark := makePanel(t, a, ana, `{"name":"Dark wall","cells":[{"kind":"source","n":1}],"settings":{"theme":"dark"}}`)
	const root = `document.documentElement`
	layered := root + `.dataset.density === '3' && Math.abs(parseFloat(getComputedStyle(` + root + `).fontSize) - 24) < 0.05`
	sizeTo(b, 1920, 1080)

	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", root+`.dataset.view === 'settings'`)
	signInSettings(b)
	b.eval(`location.hash = ''; true`)
	b.waitFor("the main page at Everyone's Scale 150 and Ana's Density 3", root+`.dataset.view !== 'settings' && `+layered)
	// The level picks and History's Undo follow Density as the other controls do, and nothing in the patch row is cut.
	if rec := apiPost(a, "/api/v1/takes", ana, `{"routes":[{"src":5,"dst":2,"levels":[1]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	b.waitFor("a History row with Undo", `!!document.querySelector('#history .sode__hist-actions > :nth-last-child(2).bl-btn')`)
	pick, small := b.boxes("#lvl-pick > button:nth-child(2)")[0], b.tokenPx("#lvl-pick", "--bl-control-h-sm")
	if h := pick.Bottom - pick.Top; math.Abs(h-small) > 0.5 {
		t.Errorf("at Density 3 a level pick is %.1f px high, want control-h-sm (%.1f px)", h, small)
	}
	undo, ctl := b.boxes("#history .sode__hist-actions > :nth-last-child(2)")[0], b.tokenPx("#history", "--bl-control-h")
	if h := undo.Bottom - undo.Top; math.Abs(h-ctl) > 0.5 {
		t.Errorf("at Density 3 Undo is %.1f px high, want control-h (%.1f px)", h, ctl)
	}
	b.noClip("the patch row's words at Density 3", "#lvl-all", "#patch", "#clear-all")
	if one := b.eval(`(() => { const a = document.getElementById('lvl-all'); return a.getClientRects().length > 0 && [...a.childNodes].every((n) => n.nodeType !== 1 || n.getBoundingClientRect().top === a.firstElementChild.getBoundingClientRect().top); })()`); one != true {
		t.Error("at Density 3 Select All's words are on two lines")
	}
	if fits := b.eval(`(() => { const i = document.getElementById('lvl'), cs = getComputedStyle(i), c = document.createElement('canvas').getContext('2d'); c.font = cs.font; return i.placeholder !== '' && c.measureText(i.placeholder).width + parseFloat(cs.paddingLeft) + parseFloat(cs.paddingRight) <= i.clientWidth; })()`); fits != true {
		t.Error("at Density 3 the Levels placeholder is cut")
	}

	overlaps := strings.Replace(gridOverlaps, "SELS", strings.Join(gridDeckParts, "|"), 1)
	b.open(srv.URL + "/panels/" + grid + "?instance=Desk")
	b.waitFor("the Grid panel", `!document.documentElement.dataset.sodeLock && !!`+gridXp(3, 3))
	b.waitFor("the Grid panel at Everyone's Scale 150 and Ana's Density 3", layered)
	for _, s := range [][2]int{{1920, 1080}, {2500, 750}} {
		at := fmt.Sprintf("%dx%d at scale 150 density 3", s[0], s[1])
		sizeTo(b, s[0], s[1])
		b.waitFor(at, fmt.Sprintf(`innerWidth === %d`, s[0]))
		b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))`)
		if o := b.eval(overlaps); o != "" {
			t.Errorf("%s: %v", at, o)
		}
		b.noClip(at+": the deck's words are whole", "#panel-lvl-all", "#panel-clear", "#panel-take", ".sode-gridpanel__find-mode", ".sode-gridpanel__name", "#panel-levels .sode__box-head")
		b.shot(fmt.Sprintf("layered-%dx%d", s[0], s[1]))
	}

	sizeTo(b, 1920, 1080)
	setTheme(b, "light")
	b.open(srv.URL + "/panels/" + dark)
	b.waitFor("the panel runs in its stored theme", `document.title === 'Dark wall' && `+root+`.dataset.theme === 'dark'`)
	realKeyMods(b, "T", "KeyT", 84, modAlt|modShift)
	setTheme(b, "light")
	b.eval(`new Promise((r) => setTimeout(() => r(true), 500))`)
	if got := b.eval(root + `.dataset.theme + ' ' + getComputedStyle(document.body).colorScheme + ' ' + localStorage.getItem('sode-theme')`); got != "dark dark light" {
		t.Errorf("after the theme key and a light Theme pref the stored-theme panel shows %v, want dark dark light", got)
	}
	b.check()
}

// noGuard is true when the page loaded no guard.js and nothing carries the kit's data-guard.
const noGuard = `(!performance.getEntriesByType('resource').some((e) => /\/guard\.js$/.test(new URL(e.name).pathname)) && !document.querySelector('script[src$="/guard.js"], [data-guard], [data-agent-confirm]'))`

// takeConfirm waits for the churning-letter confirm, checks its letter, and answers it.
func takeConfirm(b *tab, where string) {
	b.waitFor(where+": the confirm asks for its churning letter", `!document.getElementById('confirm').hidden && /^\w$/.test(document.querySelector('#confirm-ok .sode__key')?.textContent) && document.getElementById('confirm-ok').classList.contains('bl-btn--commit')`)
	gridConfirm(b)
}

// A Take on the main page and on the Grid panel is the kit's amber commit button and asks the churning-letter
// confirm. Neither page loads the kit's guard.js.
func TestChromeSeamTakesAmberWithConfirm(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	grid := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","settings":{"mode":"take","levels":[1,2]}}`)
	sizeTo(b, 1440, 900)
	// Canvas turns any color form (oklab from color-mix) into RGB; a probe reads a token in this theme. An oklab mix
	// can step a little out of the RGB box of its two ends, so the box has 10 of room.
	const amber = `((id) => {
		const rgb = (c) => { const x = document.createElement('canvas').getContext('2d'); x.fillStyle = c; x.fillRect(0, 0, 1, 1); return [...x.getImageData(0, 0, 1, 1).data]; };
		const token = (v) => { const p = document.createElement('i'); p.style.color = 'var(' + v + ')'; document.body.append(p); const c = getComputedStyle(p).color; p.remove(); return rgb(c); };
		const t = document.getElementById(id), bg = rgb(getComputedStyle(t).backgroundColor), lo = token('--bl-commit-fill'), hi = token('--bl-commit-fill-hover');
		return t.classList.contains('bl-btn--commit') && !t.classList.contains('bl-btn--danger') && /^Take/.test(t.textContent) &&
			bg.slice(0, 3).every((v, k) => v >= Math.min(lo[k], hi[k]) - 10 && v <= Math.max(lo[k], hi[k]) + 10);
	})`

	b.open(srv.URL + "/")
	b.waitFor("17 level picks", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("the Grid popup", `!document.getElementById('grid-pop').hidden && !!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	gridShow(b, 4, 6)
	b.eval(gridXp(4, 6) + `.click()`)
	b.waitFor("staged", gridXp(4, 6)+`?.dataset.s === 'staged'`)
	b.eval(`document.querySelector('#grid-pop .sode-gridpop__close').click(); true`)
	b.waitFor("the main page's Take is amber", amber+`('patch') && `+noGuard)
	b.eval(`document.getElementById('patch').click(); true`)
	takeConfirm(b, "main page")
	tallyHas(t, a, ana, 6, 4)

	b.open(srv.URL + "/panels/" + grid + "?instance=Desk")
	signInOnPad(b)
	b.waitFor("the grid", `!document.documentElement.dataset.sodeLock && !!`+gridXp(3, 5))
	b.eval(gridXp(3, 5) + `.click(); true`)
	b.waitFor("the Grid panel's Take is amber", amber+`('panel-take') && `+noGuard)
	b.eval(`document.getElementById('panel-take').click(); true`)
	takeConfirm(b, "Grid panel")
	tallyHas(t, a, ana, 5, 3)
	b.check()
}
