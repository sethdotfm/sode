package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// catchOpen keeps window.open's address in sodeOpened, so a check stays on its page.
const catchOpen = `window.sodeOpened = ''; window.open = (to, where, how) => { window.sodeOpened = [new URL(to).pathname + new URL(to).hash, where, how].join(' '); }; true`

const paletteTypes = `(() => { const i = document.querySelector('.sode-palette__q'); i.value = %q; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`

// manualLast is true when the Palette shows manual rows, each after every other line.
const manualLast = `(() => {
	const all = [...document.querySelectorAll('#palette-list > li')], at = all.findIndex((n) => n.dataset.href);
	return at > 0 && all[at - 1].textContent === 'Manual' && all.slice(at).every((n) => n.dataset.href);
})()`

const palettePicked = `document.querySelector('#palette-list [aria-selected="true"]')`

func escape(b *tab) { realKey(b, "Escape", "Escape", 27) }

func f1(b *tab) { realKey(b, "F1", "F1", 112) }

// Manual rows come last, and Enter goes to one only when no other line can be picked. The search data loads with the first
// typed letter.
func TestChromeManualPalette(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(catchOpen)
	b.eval(ctrlShiftP)
	b.waitFor("the Palette", paletteShown)
	if b.eval(`!!window.sodeManual`) == true {
		t.Error("the manual's search data loaded before a query")
	}
	for _, c := range []struct{ q, href string }{
		{"lost pin", "manual/troubleshooting.html#pin"},
		{"tie line", "manual/routers.html#tie-lines"},
		{"undo", "manual/history.html#undo"},
	} {
		b.eval(fmt.Sprintf(paletteTypes, c.q))
		b.waitFor("manual rows last for "+c.q, manualLast+` && document.querySelector('#palette-list [data-href]').dataset.href === '`+c.href+`'`)
		b.shot(strings.ReplaceAll(c.q, " ", "-"))
	}
	b.eval(fmt.Sprintf(paletteTypes, "filters"))
	b.waitFor("a command that matches is picked, not a manual row", manualLast+` && !!`+palettePicked+` && !`+palettePicked+`.dataset.href`)
	b.eval(fmt.Sprintf(paletteTypes, "lost pin"))
	b.waitFor("the manual row is picked when nothing else matches", palettePicked+`?.dataset.href === 'manual/troubleshooting.html#pin'`)
	paletteKey(b, "Enter", false)
	b.waitFor("Enter opens it in a new tab and closes the Palette", `window.sodeOpened === '/manual/troubleshooting.html#pin _blank noopener' && !(`+paletteShown+`) && location.pathname === '/'`)
	b.check()
}

// Each dialog has a Manual link in its header that opens a new tab. Tab reaches it, it adds no height, and F1 opens it.
func TestChromeManualInDialogs(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	makePanel(t, a, ana, `{"name":"Wall","acts":"api","rows":1,"cols":2,"cells":[{"r":1,"c":1,"kind":"take"}]}`)
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	b.eval(catchOpen)

	check := func(what, open, title, href string) {
		t.Helper()
		b.eval(open + `; true`)
		link := `document.getElementById('` + title + `')?.closest('.bl-modal__header')?.querySelector('a[data-manual]')`
		b.waitFor(what+" has its Manual link", `!!`+link+`?.offsetParent && `+link+`.getAttribute('href') === '`+href+`' && `+link+`.target === '_blank' && `+link+`.rel === 'noopener' && document.activeElement !== `+link)
		if tall := b.eval(`(() => { const a = ` + link + `, h = a.closest('.bl-modal__header'), was = h.offsetHeight; a.style.display = 'none'; const without = h.offsetHeight; a.style.display = ''; return was - without; })()`); tall != float64(0) {
			t.Errorf("%s: the Manual link makes the header %v px higher", what, tall)
		}
		b.shot(title)
		b.eval(`window.sodeOpened = ''; true`)
		f1(b)
		b.waitFor("F1 in "+what, `window.sodeOpened === '/`+href+` _blank noopener'`)
		// The last control's Tab goes round to the first; Shift+Tab from the control after the link lands on the link.
		b.eval(link + `.focus(); true`)
		realKeyMods(b, "Tab", "Tab", 9, 8)
		realKey(b, "Tab", "Tab", 9)
		b.waitFor("Tab reaches the link in "+what, `document.activeElement === `+link)
		escape(b)
		b.waitFor(what+" closed", `!`+link+`?.offsetParent`)
	}
	emit := func(ev string) string { return `import('./core.js').then((m) => m.emit('` + ev + `'))` }
	click := func(sel string) string { return `document.querySelector('` + sel + `').click()` }
	check("Manage users", click("#users-manage"), "users-title", "manual/users.html#add")
	check("Export & Import", click("#xi-open"), "xi-title", "manual/settings.html#export")
	b.eval(`document.getElementById('settings-exit').click(); true`)
	b.waitFor("Home", `document.documentElement.dataset.view !== 'settings'`)
	check("Presets", emit("presetsOpen"), "presets-title", "manual/presets.html#make")
	check("Filters", click("[data-filters]"), "filters-title", "manual/history.html#filters")
	check("the key list", `document.activeElement?.blur(); document.body.dispatchEvent(new KeyboardEvent('keydown', { key: '?', code: 'Slash', shiftKey: true, bubbles: true, cancelable: true }))`, "keys-title", "manual/keyboard.html#anywhere")

	// Under the page's own focus: the Levels box, then no box.
	b.eval(`window.sodeOpened = ''; document.getElementById('lvl').focus(); true`)
	f1(b)
	b.waitFor("F1 in the Levels box", `window.sodeOpened.startsWith('/manual/levels.html#type ')`)
	b.eval(`document.activeElement.blur(); true`)
	f1(b)
	b.waitFor("F1 on Home", `window.sodeOpened.startsWith('/manual/take.html#one ')`)

	b.open(srv.URL + "/panels")
	b.waitFor("the panel list", `!!document.querySelector('[data-act="push"]')`)
	b.eval(catchOpen)
	check("Share", click(`[data-act="share"]`), "share-title", "manual/buttons-panels.html#access")
	check("Push", click(`[data-act="push"]`), "push-title", "manual/buttons-panels.html#make")
	b.check()
}

// The Lock's link opens the manual with a click or Enter, and that Enter sends no PIN. The link moves no key.
func TestChromeManualOnLock(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Locks = config.Locks{Main: true} })
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.waitFor("the PIN pad", padShown)
	b.padName("Ana")
	const link = `document.querySelector('.sode-lock a[data-manual]')`
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	b.waitFor("the link", `getComputedStyle(`+link+`).opacity === '1' && `+link+`?.getAttribute('href') === 'manual/troubleshooting.html#locked' && !!`+link+`.offsetParent`)
	b.shot("lock")
	const underKeys = `(() => { const k = [...document.querySelectorAll('.sode-lock__key')].filter((n) => n.offsetParent), a = ` + link + `.getBoundingClientRect(); return a.top - Math.max(...k.map((n) => n.getBoundingClientRect().bottom)); })()`
	if low := b.eval(underKeys).(float64); low < 8 {
		t.Errorf("the link is %.0f px under the keys, want 8 or more", low)
	}
	// In a window too short for the whole pad, the Lock scrolls and the link stays under the last key.
	sizeTo(b, 1000, 520)
	b.waitFor("a short window", `innerHeight === 520`)
	if low := b.eval(underKeys).(float64); low < 8 {
		t.Errorf("in a short window the link is %.0f px under the keys, want 8 or more", low)
	}
	sizeTo(b, 1280, 800)
	for _, d := range "12" {
		realKey(b, string(d), "Digit"+string(d), int(d))
	}
	b.eval(`window.sodeClicks = 0; ` + link + `.addEventListener('click', (e) => { e.preventDefault(); window.sodeClicks++; }); ` + link + `.focus(); true`)
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13, "text": "\r"})
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13})
	b.waitFor("Enter presses the link, and the two digits stay", `window.sodeClicks === 1 && document.querySelector('.sode-lock__dots').textContent === '●●'`)
	b.eval(catchOpen)
	f1(b)
	if got := b.eval(`window.sodeOpened`); got != "" {
		t.Errorf("F1 under the Lock opened %v", got)
	}
	b.check()
}

// The messages with How to fix this: a destination outside the user's Rights, a router down, and the Server link down with
// and without the service worker's copy.
func TestChromeManualOnMessages(t *testing.T) {
	b := startBrowser(t)
	sim, stopSim := startSimStoppable(t)
	a := simApp(t, sim, func(c *config.Config) { c.Locks = config.Locks{Main: true} })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	addr := strings.TrimPrefix(srv.URL, "http://")
	srv.Close()
	_, down := restartable(t, b, a, addr)
	base := "http://" + addr
	b.open(base + "/")
	b.signInAna()

	const fix = `document.querySelector('%s a[data-manual]')`
	shows := func(what, sel, href string) {
		t.Helper()
		link := fmt.Sprintf(fix, sel)
		b.waitFor(what, `!!`+link+`?.offsetParent && `+link+`.getAttribute('href') === '`+href+`' && `+link+`.target === '_blank'`)
	}
	b.eval(`import('./banner.js').then((m) => m.showResult('error', 'Outside your Rights', 'DSM1 is outside your Rights.', null, 'fixRights')).then(() => true)`)
	shows("the result's link", "#result", "manual/troubleshooting.html#rights")
	b.shot("result")
	if at := b.eval(`(() => { const l = document.querySelector('#result a[data-manual]').getBoundingClientRect(), t = document.getElementById('patch').getBoundingClientRect(); return l.top >= t.bottom || l.bottom <= t.top; })()`); at != true {
		t.Error("the link is on Take's row")
	}

	stopSim()
	shows("the router's link", "#conn-down", "manual/troubleshooting.html#router")
	b.shot("router")

	b.waitFor("the service worker has the help page", `navigator.serviceWorker.ready.then(() => caches.match('manual/troubleshooting.html')).then((r) => !!r)`)
	b.open(base + "/")
	b.waitFor("the worker controls the page", `!!navigator.serviceWorker.controller && document.documentElement.dataset.conn === 'up'`)
	down()
	shows("the Server link's link", "#conn-down", "manual/troubleshooting.html#server")
	b.shot("server")
	b.open(base + "/manual/troubleshooting.html")
	b.waitFor("the help page opens with Sode down", `document.querySelector('main h1')?.textContent === 'Troubleshooting' && getComputedStyle(document.body).fontFamily.startsWith('AH')`)
	b.shot("kept")
}

// The page bar has a Manual icon on /log, /panels, /panels/editor and /panels/public. A panel page shows no link on a
// kiosk or to a person who is not signed in.
func TestChromeManualOnPanels(t *testing.T) {
	b, _, url, _, ids := directoryBrowser(t, 0)
	const anyLink = `[...document.querySelectorAll('a[data-manual]')].filter((n) => n.offsetParent).length`
	b.open(url + "/panels/public")
	b.waitFor("the directory's icon", `!!document.querySelector('.sode-bar__manual[href="manual/buttons-panels.html#use"][target=_blank]')?.offsetParent`)
	b.shot("directory")
	b.open(url + "/panels/" + ids["Lobby"] + "?instance=Hall")
	b.waitFor("a Public panel", `document.querySelectorAll('.sode-panel__cell').length === 2`)
	if n := b.eval(anyLink); n != float64(0) {
		t.Errorf("a Public panel with nobody signed in shows %v manual links", n)
	}
	b.open(url + "/panels/nothere?instance=Hall#kiosk=1")
	b.waitFor("the page answers", `!!document.querySelector('.sode-lock') || !document.getElementById('panel-open-panels').hidden`)
	if n := b.eval(anyLink); n != float64(0) {
		t.Errorf("a kiosk shows %v manual links", n)
	}
	b.open(url + "/panels")
	b.signInAna()
	b.waitFor("the list's icon", `!!document.querySelector('.sode-bar__manual[href="manual/buttons-panels.html#make"]')?.offsetParent`)
	b.shot("list")
	b.open(url + "/panels/nothere?instance=Hall")
	b.waitFor("the page answers", padShown+` || !document.getElementById('panel-open-panels').hidden`)
	if b.eval(padShown) == true {
		b.signInAna()
	}
	b.waitFor("How to fix this beside Open Panels", `!!document.querySelector('#panel-open-panels a[href="manual/troubleshooting.html#panel"]')?.offsetParent`)
	b.shot("gone")
}

// The Offline cover has the link for a signed-in user, and a click just after the cover shows does nothing: it can be the
// second press on a cell.
func TestChromeManualOnOfflineCover(t *testing.T) {
	b := startBrowser(t)
	sim, stopSim := startSimStoppable(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, `{"name":"Wall","rows":1,"cols":2,"cells":[{"r":1,"c":1,"kind":"take"}]}`)
	b.open(srv.URL + "/panels/" + id + "?instance=Hall")
	signInOnPad(b)
	b.waitFor("the panel", `document.querySelectorAll('.sode-panel__cell').length === 1 && !document.documentElement.dataset.sodeLock`)
	const link = `document.querySelector('#panel-offline-help a[href="manual/troubleshooting.html#panel-offline"]')`
	b.eval(`window.sodeEarly = null; new MutationObserver(() => {
		const a = ` + link + `;
		if (!a || window.sodeEarly !== null) return;
		window.sodeEarly = !a.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }));
	}).observe(document.body, { childList: true, subtree: true }); true`)
	stopSim()
	b.waitFor("the Offline cover's link", `!!`+link+`?.offsetParent && document.activeElement !== `+link)
	if got := b.eval(`window.sodeEarly`); got != true {
		t.Errorf("an early click on the link was stopped: %v, want true", got)
	}
	b.shot("cover")
	b.check()
}
