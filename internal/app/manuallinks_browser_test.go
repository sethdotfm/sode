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
	id := makePanel(t, a, ana, `{"name":"Wall","acts":"api","rows":1,"cols":2,"cells":[{"r":1,"c":1,"kind":"take"}]}`)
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

	b.leave.Store(true)
	b.open(srv.URL + "/panels/editor?panel=" + id)
	b.waitFor("the editor", `document.getElementById('ed-state').textContent === 'Saved'`)
	b.eval(catchOpen + `; document.getElementById('tab-ed-panel').click(); true`)
	link := `document.getElementById('ed-set-multiview').closest('.sode__field').querySelector('a[data-manual]')`
	b.waitFor("the link beside the Multiview switch", link+`.offsetParent && `+link+`.getAttribute('href') === 'manual/buttons-panels.html#multiview' && !`+link+`.closest('label')`)
	b.eval(link + `.addEventListener('click', (e) => { e.preventDefault(); window.sodeClicked = true; }); ` + link + `.scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
	b.shot("multiview-switch")
	realClick(b, `#ed-side a[data-manual]`)
	b.waitFor("a click on the link leaves the switch as it is", `window.sodeClicked && !document.getElementById('ed-set-multiview').checked`)
	b.eval(`document.getElementById('ed-set-multiview').click(); true`)
	check("Ready layout", click("#ed-layouts"), "ed-layout-title", "manual/buttons-panels.html#multiview")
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
	b.waitFor("the link", `getComputedStyle(`+link+`).opacity === '1' && !`+link+`.inert && `+link+`?.getAttribute('href') === 'manual/troubleshooting.html#locked' && !!`+link+`.offsetParent`)
	b.shot("lock")
	// The keys have the same place and size without the link, also in a short window and at a large Scale.
	const moved = `(() => {
		const at = () => [...document.querySelectorAll('.sode-lock__key, .sode-lock__brand')].map((n) => { const r = n.getBoundingClientRect(); return [r.top, r.left, r.height].map(Math.round).join(); }).join(' ');
		const a = ` + link + `, was = at(), h = a.closest('.sode-lock').scrollHeight, r = a.getBoundingClientRect();
		const over = [...document.querySelectorAll('.sode-lock__key, .sode-lock__name, .sode-lock__brand')].some((n) => { const q = n.getBoundingClientRect(); return q.top < r.bottom && r.top < q.bottom && q.left < r.right && r.left < q.right; });
		a.style.display = 'none';
		const same = was === at() && h === a.closest('.sode-lock').scrollHeight;
		a.style.display = '';
		return (same ? '' : 'moves the keys') + (over ? 'is over a part' : '');
	})()`
	for _, h := range []int{800, 713, 520} {
		sizeTo(b, 1280, h)
		b.waitFor("the window size", fmt.Sprintf(`innerHeight === %d`, h))
		if got := b.eval(moved); got != "" {
			t.Errorf("at height %d the link %v", h, got)
		}
	}
	sizeTo(b, 1280, 800)
	for _, d := range "12" {
		realKey(b, string(d), "Digit"+string(d), int(d))
	}
	b.eval(`window.sodeClicks = 0; ` + link + `.addEventListener('click', (e) => { e.preventDefault(); window.sodeClicks++; }); ` + link + `.focus(); true`)
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13, "text": "\r"})
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13})
	b.waitFor("Enter presses the link, and the two digits stay", `window.sodeClicks === 1 && document.querySelector('.sode-lock__dots').textContent === '●●' && document.activeElement === document.querySelector('.sode-lock')`)
	x, y := touchAt(b, link)
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y, "button": "left", "clickCount": 1})
	}
	b.waitFor("a click gives the focus back, so the next Enter is for the PIN", `window.sodeClicks === 2 && document.activeElement === document.querySelector('.sode-lock')`)
	b.eval(catchOpen)
	f1(b)
	if got := b.eval(`window.sodeOpened`); got != "" {
		t.Errorf("F1 under the Lock opened %v", got)
	}
	b.check()
}

// A press that comes as the Lock comes up is not for the link, which is under the pointer before it shows.
func TestChromeManualOnLockIgnoresEarlyPress(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Locks = config.Locks{Main: true} })
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.signInAna()
	b.eval(`window.sodeClicks = 0; addEventListener('click', (e) => {
		if (!e.target.closest?.('.sode-lock a[data-manual]')) return;
		if (!e.defaultPrevented) window.sodeClicks++;
		e.preventDefault();
	}); true`)
	const link = `document.querySelector('.sode-lock a[data-manual]')`
	b.eval(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'l', code: 'KeyL', ctrlKey: true, bubbles: true, cancelable: true })); true`)
	b.waitFor("the Lock comes up", `!!document.querySelector('.sode-lock.is-on')`)
	at := b.eval(`(() => { const r = ` + link + `.getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`).([]any)
	press := func() {
		for _, kind := range []string{"mousePressed", "mouseReleased"} {
			b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": at[0], "y": at[1], "button": "left", "clickCount": 1})
		}
	}
	press()
	if n := b.eval(`window.sodeClicks`); n != float64(0) {
		t.Error("a press as the Lock comes up opened the manual")
	}
	b.eval(`new Promise((r) => setTimeout(() => r(true), 1300))`)
	press()
	b.waitFor("the link works when it shows", `window.sodeClicks === 1`)
	b.check()
}

// The messages with How to fix this: a destination outside the user's Rights, a router down and the Server link down. The
// last one opens the service worker's copy.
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
	b.waitFor("the worker controls the page", `!!navigator.serviceWorker.controller && document.querySelector('#conn-down .sode__down-title')?.textContent === 'Lost link: the Router link is down'`)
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
	b.eval(catchOpen)
	b.eval(`window.sodeF1 = null; addEventListener('keydown', (e) => { if (e.key === 'F1') window.sodeF1 = e.defaultPrevented; }); true`)
	f1(b)
	if got := b.eval(`String(window.sodeF1) + window.sodeOpened`); got != "true" {
		t.Errorf("F1 on a panel: prevented and opened are %v, want true and nothing", got)
	}
	b.eval(ctrlShiftP)
	b.waitFor("the Palette", paletteShown)
	b.eval(fmt.Sprintf(paletteTypes, "manual"))
	b.waitFor("the matches", `document.querySelector('.sode-palette__q').value === 'manual' && !!document.querySelector('#palette-list')`)
	if got := b.eval(`[...document.querySelectorAll('#palette-list > li')].some((n) => /^Manual/.test(n.textContent.trim()))`); got != false {
		t.Error("the Palette of a Public panel lists the manual")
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

// The Offline cover has the link for a signed-in user. A click in its first second does nothing, since it can be the second
// press on a cell.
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

// noManualKey fails when F1 opens the manual over a take dialog.
func (b *tab) noManualKey(over string) {
	b.t.Helper()
	b.eval(catchOpen)
	f1(b)
	if got := b.eval(`window.sodeOpened`); got != "" {
		b.t.Errorf("F1 over %s opened %v", over, got)
	}
}

// F1 opens nothing over the Confirm of a take. TestChromeTiePickerTakesByMouse has the Tie line picker, where it opens
// the manual, and the tie Confirm.
func TestChromeManualKeyNotOverConfirm(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(catchOpen)
	b.eval(`document.getElementById('confirm').hidden = false; true`)
	b.noManualKey("the Confirm")
	b.eval(`document.getElementById('confirm').hidden = true; true`)
	f1(b)
	b.waitFor("F1 with no Confirm", `window.sodeOpened !== ''`)
	b.check()
}

// The phone layout: the result's link is not on the row of Take, and the Lock's link is over no key.
func TestChromeManualOnPhone(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Locks = config.Locks{Main: true} })
	srv := seamServer(t, a)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	b.open(srv.URL + "/")
	b.waitFor("the phone's pad", `document.documentElement.dataset.layout === 'phone' && `+padShown)
	const rows = `(a, ns) => { const r = a.getBoundingClientRect(); return ns.filter((n) => n.offsetParent).some((n) => { const q = n.getBoundingClientRect(); return r.top < q.bottom && q.top < r.bottom; }); }`
	if on := b.eval(`(` + rows + `)(document.querySelector('.sode-lock a[data-manual]'), [...document.querySelectorAll('.sode-lock__key, .sode-lock__name, .sode-lock__brand')])`); on != false {
		t.Error("the Lock's link is on the row of a key, the Name box or the site name")
	}
	b.shot("lock")
	b.signInAna()
	b.eval(`import('./banner.js').then((m) => m.showResult('error', 'Outside your Rights', 'DSM1 is outside your Rights.', null, 'fixRights')).then(() => true)`)
	const link = `[...document.querySelectorAll('a[href="manual/troubleshooting.html#rights"]')].find((n) => n.offsetParent)`
	b.waitFor("the result's link", `!!`+link)
	b.eval(link + `.scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
	b.shot("result")
	if on := b.eval(`(` + rows + `)(` + link + `, [...document.querySelectorAll('button')].filter((n) => /^(Take|Clear)/.test(n.textContent.trim())))`); on != false {
		t.Error("the result's link is on the row of Take or Clear")
	}
	b.check()
}

// A press on How to fix this moves no control of the main page. The cases are the result, Not saved, History is
// not saved, Broken, Degraded and Lost link.
func TestChromeButtonsStayInPlaceFixLinks(t *testing.T) {
	b := startBrowser(t)
	simA, stopA := startSimStoppable(t)
	simB, stopB := startSimStoppable(t)
	a := simRoutersApp(t, []string{simA, simB})
	uid := routerUIDs(a)[0]
	gone := config.Ref{Router: uid, N: 2, Name: "GONE 3"}
	a.cfgMu.Lock()
	err := a.commit(func(c *config.Config) error {
		c.Presets = []config.Preset{{ID: "p1", Name: "Studio", Items: []config.PresetItem{{Src: config.Ref{Router: uid, N: 0}, Dsts: []config.Ref{gone}}},
			Broken: []config.Missing{{Kind: config.MissingDestination, Ref: gone}}}}
		return nil
	}, commitOpts{})
	a.cfgMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	srv := seamServer(t, a)
	waitRouterRead(t, a, userKey(t, a, "Ana"), uid, "DSM1")
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up' && document.fonts.status === 'loaded'`)
	// The link opens no tab here: a page in the background measures no frames.
	b.eval(`window.sodeFixed = 0; addEventListener('click', (e) => {
		if (!e.target.closest('a[data-manual], [data-notsaved-fix]')) return;
		if (!e.defaultPrevented) window.sodeFixed++;
		e.preventDefault();
	}); true`)
	press := func(what, link string) {
		t.Helper()
		b.waitFor(what+" shows its link", fmt.Sprintf(`!!document.querySelector(%q)?.getClientRects().length`, link))
		settle(b)
		// The link does nothing in its first 400 ms (manuallink.js).
		b.eval(`new Promise((r) => setTimeout(() => { window.sodeFixed = 0; r(true); }, 450))`)
		b.pressHoldsStill(what, "#patch-view", link, `window.sodeFixed === 1`)
		b.pressHoldsStill(what+", the boxes", ".sode__boxes", link, `window.sodeFixed === 2`)
	}
	b.eval(`import('./banner.js').then((m) => { m.showResult('error', 'Outside your Rights', 'DSM1 is outside your Rights.', null, 'fixRights'); return true; })`)
	press("the result", "#result .sode-fix-link")
	b.eval(`import('./core.js').then((m) => { m.S.notSaved = true; m.S.historyUnsaved = { n: 3, err: 'permission denied' }; m.emit('hello'); m.emit('itemUsed', { kind: 'preset', scope: 'global', id: 'p1' }); return true; })`)
	press("Not saved", ".sode > [data-notsaved] a")
	press("History is not saved", "#patch-view [data-history-unsaved] .sode-fix-link")
	press("Broken", "#patch-view [data-broken] .sode-fix-link")
	stopB()
	press("Degraded", "#conn-degraded .sode-fix-link")
	stopA()
	b.waitFor("the last reason, since a new one draws the banner again", `(document.getElementById('conn-down').textContent.match(/connection refused/g) || []).length === 2`)
	if n := b.eval(`new Promise((r) => {
		let n = 0;
		new MutationObserver(() => n++).observe(document.getElementById('conn-down'), { childList: true });
		setTimeout(() => r(n), 5000);
	})`); n != float64(0) {
		t.Errorf("the Lost link banner was drawn %v times in 5 s with the same words", n)
	}
	press("Lost link", "#conn-down .sode-fix-link")
	b.check()
}
