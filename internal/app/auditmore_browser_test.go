package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The later groups of TestChromeAuditCapture (auditcapture_browser_test.go), and the measures of each state.

// auditMeasure gives one row for each control and text block that a person sees: at most 400.
const auditMeasure = `(() => {
	const A = window.__audit;
	const WHAT = 'button, input, select, textarea, summary, a[href], label, th, td, h1, h2, h3, h4, h5, h6, .bl-badge, .sode-chip, .sode-level, ' +
		['button', 'tab', 'link', 'heading', 'menuitem', 'menuitemradio', 'menuitemcheckbox', 'option', 'gridcell', 'columnheader', 'rowheader', 'switch', 'slider'].map((r) => '[role="' + r + '"]').join(', ');
	const ownText = (e) => [...e.childNodes].some((n) => n.nodeType === 3 && n.data.trim());
	const clear = (c) => c === 'transparent' || /(, |\/ )0\)$/.test(c);
	const seen = (e, r) => {
		if (r.width < 2 || r.height < 2 || r.right <= 0 || r.bottom <= 0 || r.left >= innerWidth || r.top >= innerHeight) return false;
		if (!e.checkVisibility({ visibilityProperty: true, opacityProperty: true })) return false;
		if (getComputedStyle(e).pointerEvents === 'none') return true;
		const x = Math.min(innerWidth - 1, Math.max(0, r.left + r.width / 2)), y = Math.min(innerHeight - 1, Math.max(0, r.top + r.height / 2));
		const hit = document.elementFromPoint(x, y);
		return !hit || e.contains(hit) || hit.contains(e) || hit.closest('label')?.control === e;
	};
	const out = [];
	for (const e of document.body.querySelectorAll('*')) {
		if (out.length === 400) break;
		// An uptime bar's color is the link's state in that part of the hour, which changes from run to run.
		if (e.closest('svg, .sode-up__bar') || !(e.matches(WHAT) || ownText(e))) continue;
		const r = e.getBoundingClientRect();
		if (!seen(e, r)) continue;
		const s = getComputedStyle(e);
		let bg = '';
		for (let n = e; n && !bg; n = n.parentElement) {
			const c = getComputedStyle(n).backgroundColor;
			if (!clear(c)) bg = c;
		}
		const cls = [...e.classList].filter((c) => /^(sode|bl)-/.test(c)).slice(0, 2);
		const field = e.matches('input, textarea, select');
		const text = field ? (e.type === 'password' ? '' : e.value || e.placeholder || '') : e.textContent || e.getAttribute('aria-label') || '';
		out.push({
			name: e.tagName.toLowerCase() + (e.id ? '#' + A.text(e.id).replace(/[0-9a-f]{16}/g, 'ID') : cls.map((c) => '.' + c).join('')),
			text: A.text(text).slice(0, 40),
			box: [r.x, r.y, r.width, r.height].map(Math.round),
			size: s.fontSize,
			weight: s.fontWeight,
			color: s.color,
			bg,
			border: parseFloat(s.borderTopWidth) && s.borderTopStyle !== 'none' ? s.borderTopColor : '',
			radius: s.borderTopLeftRadius,
		});
	}
	return out;
})()`

func runAuditMore(t *testing.T, dir string) {
	runAudit(t, dir, 1000, "multiview", auditMultiview)
	runAudit(t, dir, 1100, "buttons", auditButtons)
	runAudit(t, dir, 1200, "public", auditPublic)
	runAudit(t, dir, 1300, "editormore", auditEditorMore)
	runAudit(t, dir, 1400, "home", auditHome)
	runAudit(t, dir, 1500, "phonemore", auditPhoneMore)
	runAudit(t, dir, 1600, "tablet", auditTablet)
	runAudit(t, dir, 1700, "docs", auditDocs)
	runAudit(t, dir, 1800, "scale150", auditScale150)
}

// touch is a touch window with no mouse. mobile is the phone's viewport.
func (au *audit) touch(w, h int, mobile bool) {
	au.size(w, h, mobile)
	au.b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
}

// visit opens url and signs in as Ana when the PIN pad shows, then waits for ready.
func (au *audit) visit(url, ready string) bool {
	if !au.open(url, `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent || (`+ready+`)`) {
		return false
	}
	if v, _ := au.b.evalTry(auditLocked); v == true && !au.pad("Ana", "1234") {
		return false
	}
	if !au.wait("the page at "+url, ready) {
		return false
	}
	au.park()
	return true
}

func (au *audit) typeIn(id, text string) {
	au.js(fmt.Sprintf(`(() => { const t = document.getElementById('%s'); t.focus(); t.value = %q; t.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`, id, text))
}

const (
	auditUp = `document.documentElement.dataset.conn === 'up'`
	// The window after its Page changes takes no press for this long (pressguard.js).
	auditGuard = 600
)

// auditWallPanel has three pips of router A, one of router B (%[2]q), and a Page of two sources.
const auditWallPanel = `{"name":"Producer","rows":3,"cols":4,"settings":{"mode":"take","multiview":true,"askInstanceName":false},"pages":[
	{"id":"wall","cells":[
		{"r":1,"c":1,"kind":"destination","router":%[1]q,"n":2,"page":"cams"},
		{"r":1,"c":2,"kind":"destination","router":%[1]q,"n":3,"page":"cams","caption":%[3]q},
		{"r":1,"c":3,"kind":"destination","router":%[1]q,"n":4,"page":"cams"},
		{"r":2,"c":1,"kind":"destination","router":%[2]q,"n":2,"page":"cams"},
		{"r":3,"c":3,"kind":"clear"},{"r":3,"c":4,"kind":"take"}]},
	{"id":"cams","cells":[
		{"r":1,"c":1,"kind":"source","router":%[1]q,"n":2},{"r":1,"c":2,"kind":"source","router":%[1]q,"n":3},
		{"r":3,"c":1,"kind":"backToMultiview"},{"r":3,"c":3,"kind":"clear"},{"r":3,"c":4,"kind":"take"}]}]}`

const auditWallReady = `document.readyState === 'complete' && cells('destination')[0]?.textContent.includes('MV 3 PIP 1') && cells('destination')[3]?.textContent.includes('DSM1')`

// wall is a Multiview panel on two routers. The simulator does not do a take to destination 4. stop stops router B.
func (au *audit) wall() (a *App, root, url, key string, stop func()) {
	t := au.t
	simA := au.sim(simNames(t, "dst 2 MV 3 PIP 1", "dst 3 MV 3 PIP 2", "dst 4 MV 3 PIP 3", "src 2 CAM 1", "src 3 STADIUM BEAUTY 1"), "SIM_IGNORE_DSTS=4")
	simB, stop := au.simStoppable()
	a = simRoutersApp(t, []string{simA, simB}, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Routers[0].NameLength = 16
	})
	srv := au.serve(a)
	key = userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, key, uids[0], "MV 3 PIP 1")
	waitRouterRead(t, a, key, uids[1], "DSM1")
	id := au.panel(makePanel(t, a, key, fmt.Sprintf(auditWallPanel, uids[0], uids[1], mvLineHeld)))
	return a, srv.URL, srv.URL + "/panels/" + id, key, stop
}

func auditMultiview(au *audit) {
	_, _, url, _, stopB := au.wall()
	au.start(true)
	au.b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	if !au.visit(url, auditWallReady) {
		return
	}
	au.snap("multiview", "wall-idle", "a Multiview panel, long source name and long caption")
	press := func(kind string, i int) {
		au.sleep(auditGuard)
		au.js(fmt.Sprintf(`cells('%s')[%d].click(); document.activeElement?.blur(); true`, kind, i))
	}
	sources := func() bool { return au.wait("the Source Page", `cells('source').length === 2`) }
	back := func() bool {
		press("backToMultiview", 0)
		return au.wait("the wall", `cells('destination').length === 4`)
	}
	press("destination", 0)
	if sources() {
		au.park()
		au.snap("multiview", "source-page", "the first window pressed")
		press("source", 1)
		au.wait("Staged", `cells('source')[1].dataset.state === 'next'`)
		au.park()
		au.snap("multiview", "source-staged", "then the second source")
		if back() && au.wait("Staged on the window", `cells('destination')[0].dataset.state === 'next'`) {
			au.park()
			au.snap("multiview", "wall-staged", "then Back to Multiview")
			press("take", 0)
			if au.wait("the take", `cells('destination')[0].getAttribute('aria-label').includes('connected')`) {
				au.noTab("the result goes after five seconds", "multiview", "just-taken", "then Take")
			}
		}
	}
	au.last = "failed take"
	au.wait("the result goes", `!cells('destination')[0].getAttribute('aria-label').includes('connected')`)
	press("destination", 2)
	if sources() {
		press("source", 0)
		press("take", 0)
		au.sleep(auditGuard)
		if back() && au.wait("Failed", `/failed: /.test(cells('destination')[2].getAttribute('aria-label'))`) {
			au.park()
			au.noTab("the result goes after five seconds", "multiview", "take-failed", "a take that the simulator does not do")
		}
	}
	au.last = "router down"
	stopB()
	if au.wait("router B down", `cells('destination')[3].getAttribute('aria-label').includes('router down')`) {
		au.park()
		au.snap("multiview", "router-down", "router B's simulator stopped")
	}
}

func auditButtons(au *audit) {
	t := au.t
	simA := au.sim("SIM_IGNORE_DSTS=3")
	simB, stopB := au.simStoppable()
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) { c.Users[0].Role = config.RoleTrusted })
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "DSM1")
	panel := func(name, mode, guard string, router int) string {
		return srv.URL + "/panels/" + au.panel(makePanel(t, a, ana, fmt.Sprintf(`{"name":%q,"rows":2,"cols":4,"cells":[
			{"r":1,"c":1,"kind":"destination","router":%[3]q,"n":%[4]d},{"r":1,"c":2,"kind":"destination","router":%[3]q,"n":3},
			{"r":2,"c":1,"kind":"source","router":%[3]q,"n":%[5]d},{"r":2,"c":2,"kind":"source","router":%[3]q,"n":4},
			{"r":1,"c":4,"kind":"clear"},{"r":2,"c":4,"kind":"take"}],"settings":{"mode":%[2]q,"guard":%[6]q,"askInstanceName":false}}`, name, mode, uids[router], simDst, simSrc, guard)))
	}
	take, instant, double, onB := panel("Desk", "take", "", 0), panel("Instant desk", "instant", "", 0), panel("Guarded desk", "take", "double", 0), panel("B desk", "take", "", 1)
	au.start(true)
	au.b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	ready := `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`
	press := func(kind string, i int) {
		au.sleep(auditGuard)
		au.js(fmt.Sprintf(`cells('%s')[%d].click(); document.activeElement?.blur(); true`, kind, i))
	}

	if au.visit(take, ready) {
		press("destination", 1)
		press("source", 0)
		press("take", 0)
		if au.wait("the failure", `!!cells('destination')[1].dataset.result && cells('destination')[1].dataset.result !== 'connected'`) {
			au.park()
			au.noTab("the result goes after a time", "panel-buttons", "take-failed", "a take that the simulator does not do")
		}
	}
	if au.visit(instant, ready) {
		au.snap("panel-buttons", "instant-idle", "an Instant mode panel")
		press("destination", 0)
		au.park()
		au.snap("panel-buttons", "instant-destination-picked", "Instant mode, a Destination cell pressed")
	}
	if au.visit(double, ready) {
		press("destination", 0)
		press("source", 0)
		au.wait("Take armed", `!cells('take')[0].disabled`)
		press("take", 0)
		au.sleep(300)
		au.park()
		au.noTab("the guard ends after a time", "panel-buttons", "guard-second-press", "Press Take twice, one press on Take", "dark")
	}
	if au.visit(onB, ready) {
		au.last = "router down"
		stopB()
		if au.wait("router B down", `document.getElementById('panel-status').textContent.includes('Router B is down')`) {
			au.snap("panel-buttons", "router-down", "cells on router B, its simulator stopped")
		}
	}
	au.last = "offline"
	if au.visit(take, ready) {
		srv.CloseClientConnections()
		srv.Close()
		if au.wait("the offline cover", `!document.getElementById('panel-offline').hidden`) {
			au.sleep(500)
			au.snap("panel-buttons", "offline", "Sode's server closed")
		}
	}
}

func auditPublic(au *audit) {
	t := au.t
	sim := au.sim()
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleTrusted
		c.Locks = config.Locks{Main: true, Panel: true}
	})
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	au.start(true)
	url := srv.URL + "/panels/public"
	if au.open(url, `!!document.querySelector('#public-list .bl-empty__msg')`) {
		au.park()
		au.snap("panels-public", "empty", "/panels/public signed out, no Public panel")
	}
	for i, name := range []string{"Lobby", "Studio wall", "MV 3 bottom right, the long replay strip"} {
		au.panel(makePanel(t, a, ana, fmt.Sprintf(`{"name":%q,"rows":2,"cols":4,"acts":"public","cells":[{"r":1,"c":1,"kind":"source","n":%d},{"r":2,"c":3,"cs":2,"kind":"take"}],"settings":{"askInstanceName":false,"kiosk":%t}}`, name, simSrc, i == 1)))
	}
	if au.open(url, `document.querySelectorAll('#public-list .sode-pub__tile').length === 3`) {
		au.park()
		au.snap("panels-public", "list", "/panels/public signed out, three Public panels")
	}
}

func auditEditorMore(au *audit) {
	t := au.t
	sim := au.sim()
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	two := au.panel(makePanel(t, a, ana, `{"name":"Two rows","rows":2,"cols":8}`))
	cells := au.panel(makePanel(t, a, ana, popupCells))
	wall := au.panel(makePanel(t, a, ana, fmt.Sprintf(`{"name":"Producer","rows":4,"cols":8,"settings":{"mode":"take","multiview":true},"pages":[
		{"id":"aaaa0001","name":"Wall","cells":[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"clear"}]},
		{"id":"aaaa0002","name":"Cams","cells":[{"r":2,"c":2,"kind":"source","n":%d}]}]}`, simDst, simSrc)))
	au.start(true)
	editor := func(id string) bool {
		return au.visit(srv.URL+"/panels/editor?panel="+id, `!document.documentElement.hasAttribute('data-sode-lock') && document.getElementById('ed-state')?.textContent === 'Saved' && !!document.querySelector('.sode-ed__sq')`)
	}

	if editor(cells) {
		au.js(`window.menu = document.querySelector('.sode-ed__menu');
			window.item = (label) => [...menu.querySelectorAll(':scope > li > .bl-menu__item')].find((n) => n.textContent.startsWith(label)); true`)
		pressSquare(au.b, 1, 1, false)
		if au.wait("the cell menu", `!menu.hidden && !!item('Type')`) {
			au.js(`item('Type').dataset.at = ''; true`)
			pointAt(au.b, `.sode-ed__menu [data-at]`)
			au.sleep(400)
			au.noTab("an open submenu", "editor", "cell-menu-type", "a cell pressed, the mouse over Type")
			au.js(`item('Find').click(); true`)
			if au.wait("the Find box", `document.activeElement === document.querySelector('.sode-find input')`) {
				au.sleep(400)
				au.noTab("an open submenu", "editor", "cell-menu-find", "a cell pressed, then Find")
			}
		}
	}
	au.last = "layouts"
	if editor(wall) {
		au.js(`document.getElementById('tab-ed-panel').click(); document.getElementById('ed-layouts').click(); true`)
		if au.wait("the layouts dialog", `!!document.getElementById('ed-layout')?.getClientRects().length`) {
			au.sleep(300)
			au.snap("editor", "multiview-layouts", "Panel tab, Use a ready layout")
			au.typeIn("ed-layout-pip-2", "4")
			if au.wait("the matches", `!!document.querySelector('.sode-mvlay__row .sode-destpick__list:not([hidden]) li')`) {
				au.noTab("an open match list", "editor", "multiview-layouts-pick", "typed 4 for the second pip")
			}
		}
	}
	au.last = "leave"
	if editor(two) {
		au.b.leave.Store(true)
		au.typeIn("ed-name", "Two rows edited")
		au.js(fmt.Sprintf(`(() => { const p = document.getElementById('ed-pick'); p.focus(); p.value = %q; p.dispatchEvent(new Event('change', {bubbles: true})); return true; })()`, cells))
		if au.wait("the question", `!!document.getElementById('ed-leave')`) {
			au.sleep(300)
			au.snap("editor", "leave-unsaved", "a new name, then another panel in the picker")
		}
	}
}

func auditHome(au *audit) {
	t := au.t
	sim := au.sim()
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Routers[0].ProtectDevice = 126
	})
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	au.start(true)
	if !au.open(srv.URL+"/", auditMainReady) {
		return
	}
	au.js(`document.getElementById('lock-chip-signin')?.click(); true`)
	if au.wait("the sign-in pad", `document.activeElement?.id === 'lock-name'`) {
		typeNameThenPin(au.b)
		au.wait("signed in", `!document.documentElement.hasAttribute('data-sode-lock')`)
	}
	clearAll := func() {
		au.js(`document.getElementById('clear-all').click(); document.activeElement?.blur(); true`)
		au.sleep(300)
	}
	route := func(dst string) bool {
		if !au.pick("src", simSrcName) || !au.pick("dst", dst) {
			return false
		}
		au.js(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '1'; t.dispatchEvent(new Event('input', {bubbles: true})); document.getElementById('patch').click(); return true; })()`)
		return true
	}

	au.last = "undo confirm"
	if route("DSM1") && au.answerConfirm() && au.wait("Success", `/routes? taken/.test(document.getElementById('result').textContent)`) {
		clearAll()
		realKeyMods(au.b, "z", "KeyZ", 90, modCtrl)
		if au.wait("the Undo confirm", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`) {
			au.snap("main", "undo-confirm", "Ctrl+Z after a take")
			au.js(`document.getElementById('confirm-cancel').click(); true`)
		}
	}

	au.last = "protect change"
	clearAll()
	if au.pick("dst", "DSM1") && au.click(`#dst-under [data-protect="set"]`) && au.wait("the confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`) {
		au.snap("main", "protect-confirm", "Protect under the Destination box")
		if au.answerConfirm() && au.wait("Free is offered", `!!document.querySelector('#dst-under [data-protect="clear"]')`) {
			au.sleep(500)
			au.park()
			au.snap("main", "protect-set", "confirm answered")
		}
	}

	au.last = "refused protected"
	// simProtect takes the wire number: wire 6 is destination 7.
	simProtect(t, sim, true, 6, 99, 17)
	clearAll()
	if au.pick("src", simSrcName) && au.pick("dst", "7") && au.wait("the Protect badge", `/Protect/.test(document.getElementById('dst-under').textContent)`) {
		au.js(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '1'; t.dispatchEvent(new Event('input', {bubbles: true})); document.getElementById('patch').click(); t.blur(); return true; })()`)
		au.sleep(800)
		au.park()
		au.snap("main", "refused-protected", "Take on a destination that another device protects")
		au.js(`document.getElementById('confirm-cancel')?.offsetParent && document.getElementById('confirm-cancel').click(); true`)
	}

	au.last = "no match"
	clearAll()
	au.typeIn("src", "zzzz")
	au.sleep(500)
	au.snap("main", "source-no-match", "typed zzzz in Source")
	au.typeIn("src", "")
	au.js(`(() => { const i = document.querySelector('#history-search [data-search-src]'); i.focus(); i.value = '999'; i.dispatchEvent(new Event('input', {bubbles: true}));
		i.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', code: 'Enter', bubbles: true, cancelable: true})); return true; })()`)
	au.sleep(800)
	au.snap("main", "history-no-match", "typed 999 in Filter by Source, then Enter")
	au.js(`document.querySelector('#history-search [data-search-clear]').click(); document.activeElement.blur(); true`)

	au.last = "offline"
	au.sleep(500)
	// The server's close does not end a WebSocket, so the page's own one is closed too.
	srv.CloseClientConnections()
	srv.Close()
	au.js(`import('./core.js').then((m) => { m.S.ws.close(); return true; })`)
	if au.wait("the page is offline", `document.documentElement.dataset.conn === 'down'`) {
		au.sleep(1500)
		au.park()
		au.snap("main", "offline", "Sode's server closed", "dark")
	}
}

// phonePick types in a phone box and presses its first match. state names the shot of the match list.
func (au *audit) phonePick(id, text, state string, themes ...string) bool {
	au.typeIn(id, text)
	if !au.wait("the phone's matches", `document.getElementById('m-matches')?.hidden === false && !!document.querySelector('#m-matches li')`) {
		return false
	}
	if state != "" {
		au.snap("main", state, "typed "+text, themes...)
	}
	au.js(`document.querySelector('#m-matches li').click(); true`)
	return true
}

// phoneConfirm takes source Zoom 1 to DSM1 up to the sheet, past its lockout.
func (au *audit) phoneConfirm(shots bool, themes ...string) bool {
	state := func(s string) string {
		if shots {
			return s
		}
		return ""
	}
	if !au.phonePick("m-src", simSrcName, "") || !au.wait("the Destination step", `!document.getElementById('m-dst').hidden`) ||
		!au.phonePick("m-dst", "DSM", state("phone-destination-matches"), themes...) {
		return false
	}
	au.sleep(auditGuard)
	au.js(`document.getElementById('m-go').click(); true`)
	if !au.wait("the levels step or the sheet", `!document.getElementById('m-lvl').hidden || !document.getElementById('m-sheet').hidden`) {
		return false
	}
	if v, _ := au.b.evalTry(`document.getElementById('m-sheet').hidden`); v == true {
		au.sleep(auditGuard)
		if shots {
			au.snap("main", "phone-levels", "Next after the Destination", themes...)
		}
		au.js(`document.getElementById('m-go').click(); true`)
	}
	return au.wait("the sheet, past its lockout", `!document.getElementById('m-sheet').hidden && !document.getElementById('m-slide').classList.contains('sode__slide--locked')`)
}

// one is Sode on one router with the panels of the panel groups.
func (au *audit) one() (a *App, root, key, buttons, grid string) {
	t := au.t
	sim := au.sim()
	a = simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := au.serve(a)
	key = userKey(t, a, "Ana")
	waitNamesAndTally(t, a, key)
	buttons, grid = auditPanelSet(au, a, key)
	return a, srv.URL, key, buttons, grid
}

func auditPhoneMore(au *audit) {
	_, _, wall, _, _ := au.wall()
	a, root, key, buttons, _ := au.one()
	t := au.t
	au.panel(makePanel(t, a, key, fmt.Sprintf(`{"name":"Lobby","acts":"public","cells":[{"r":1,"c":1,"kind":"source","n":%d}],"settings":{"askInstanceName":false}}`, simSrc)))
	au.start(false)
	au.b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	au.touch(390, 844, true)
	light := "light"

	if au.visit(root+"/", auditUp+` && !!document.getElementById('m-src')?.offsetParent`) && au.phoneConfirm(true, light) {
		au.snap("main", "phone-confirm", "the Confirm sheet", light)
		au.js(`document.getElementById('m-slide-handle').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true })); true`)
		if au.wait("the result", `document.getElementById('m-sheet').hidden && !!document.querySelector('#m-result > *')`) {
			au.snap("main", "phone-result", "slide to take", light)
		}
		if au.wait("History", `!document.querySelector('#m-result > *') && !!document.querySelector('#m-recent-list li')`) {
			au.js(`document.getElementById('m-recent').scrollIntoView(); document.activeElement?.blur(); true`)
			au.snap("main", "phone-history", "the result gone, History", light)
		}
	}
	au.last = "phone staged"
	if au.click("#m-grid") && au.wait("the Grid popup", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`) {
		au.sleep(400)
		au.js(au.gridAt("#grid-pop", 4, 6) + `?.click(); true`)
		au.js(au.gridAt("#grid-pop", 5, 7) + `?.click(); true`)
		au.sleep(400)
		au.noTab("a windowed grid, whose Tab stops change from run to run", "main", "phone-grid-staged", "Grid popup, two crosspoints pressed", light)
		au.js(`document.querySelector('#grid-pop .sode-gridpop__close').click(); true`)
		au.wait("the popup closes", `document.getElementById('grid-pop').hidden`)
	}
	au.last = "phone added destinations"
	// The phone's main page lists no Grid popup route, so its list of routes is the added destinations.
	if au.visit(root+"/", auditUp+` && !!document.getElementById('m-src')?.offsetParent`) && au.phonePick("m-src", simSrcName, "") &&
		au.wait("the Destination step", `!document.getElementById('m-dst').hidden`) {
		add := func(n string) bool {
			au.sleep(auditGuard)
			au.typeIn("m-dst", n)
			return au.wait("Destination lists "+n, `!!document.querySelector('#m-matches li') && !document.getElementById('m-add').disabled`) && au.click("#m-add")
		}
		if add("DSM1") && add("DSM2") {
			au.sleep(auditGuard)
			au.js(`document.activeElement?.blur(); true`)
			au.snap("main", "phone-staged-list", "two destinations added with +", light)
		}
	}
	au.last = "phone multiview"
	if au.visit(wall, auditWallReady) {
		au.snap("multiview", "phone-wall", "a Multiview panel on the phone", light)
		au.js(`cells('destination')[0].click(); document.activeElement?.blur(); true`)
		if au.wait("the Source Page", `cells('source').length === 2`) {
			au.snap("multiview", "phone-source-page", "the first window pressed", light)
		}
	}
	au.last = "phone editor"
	if au.visit(root+"/panels/editor?panel="+buttons, `!!document.getElementById('ed-save')`) {
		au.sleep(800)
		au.snap("editor", "phone-buttons", "editor of a Buttons panel on the phone", light)
	}
	if au.visit(root+"/docs/", `!!document.querySelector('main h1')`) {
		au.theme = auditDocsTheme
		au.snap("docs", "phone-front", "/docs/ on the phone", light)
		au.theme = auditTheme
	}
	if au.visit(root+"/log", `document.querySelectorAll('#log-rows tr').length > 0`) {
		au.snap("log", "phone", "/log on the phone", light)
	}
	if au.visit(root+"/panels/public", `!!document.querySelector('#public-list .sode-pub__tile')`) {
		au.snap("panels-public", "phone", "/panels/public on the phone", light)
	}
}

func auditTablet(au *audit) {
	_, _, wall, _, _ := au.wall()
	_, root, _, buttons, grid := au.one()
	au.start(false)
	au.b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	au.touch(1180, 820, false)
	dark := "dark"

	if au.visit(root+"/", auditUp+` && !!document.getElementById('grid-open')?.offsetParent`) {
		au.snap("main", "tablet-idle", "1180x820 touch window", dark)
		if au.click("#grid-open") && au.wait("the Grid popup", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`) {
			au.sleep(400)
			au.js(au.gridAt("#grid-pop", 4, 6) + `?.click(); true`)
			au.js(au.gridAt("#grid-pop", 5, 7) + `?.click(); true`)
			au.js(`document.querySelector('#grid-pop .sode-gridpop__close').click(); true`)
			if au.wait("the staged list", `document.getElementById('grid-pop').hidden && document.querySelectorAll('#grid-staged-list li').length >= 2`) {
				au.snap("main", "tablet-staged", "two routes staged from the Grid popup", dark)
			}
		}
	}
	if au.visit(root+"/panels/"+buttons+"?instance=Tablet", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`) {
		au.snap("panel-buttons", "tablet-idle", "Buttons panel on the tablet", dark)
	}
	if au.visit(wall, auditWallReady) {
		au.snap("multiview", "tablet-wall", "a Multiview panel on the tablet", dark)
	}
	if au.visit(root+"/panels/"+grid+"?instance=Tablet", `!!document.querySelector('.sode-gridpanel__xp:not([hidden])')`) {
		au.sleep(400)
		au.snap("panel-grid", "tablet-idle", "Grid panel on the tablet", dark)
	}
	if au.visit(root+"/#settings", `document.documentElement.dataset.view === 'settings'`) {
		au.sleep(400)
		au.snap("settings", "tablet", "Settings on the tablet", dark)
	}
	if au.visit(root+"/panels/editor?panel="+buttons, `!!document.getElementById('ed-save') && !!document.querySelector('.sode-ed__sq')`) {
		au.snap("editor", "tablet-buttons", "editor of a Buttons panel on the tablet", dark)
	}
}

func auditDocsTheme(th string) string {
	return `(window.blPrefs.set('theme', '` + th + `'), true)`
}

func auditDocs(au *audit) {
	t := au.t
	a := userApp(t, false)
	srv := au.serve(a)
	au.start(true)
	au.theme = auditDocsTheme
	ready := `!!document.querySelector('main h1') && !!document.getElementById('docs-search')`
	if au.open(srv.URL+"/docs/", ready) {
		au.park()
		au.snap("docs", "front", "/docs/")
		au.last = "search"
		au.typeIn("docs-search", "panel")
		if au.wait("results", `!document.getElementById('docs-found').hidden`) {
			au.snap("docs", "search-results", "typed panel in the search")
		}
		au.typeIn("docs-search", "zzqq")
		if au.wait("no match", `!document.getElementById('docs-none').hidden`) {
			au.snap("docs", "search-none", "typed zzqq in the search")
		}
	}
	if au.open(srv.URL+"/docs/buttons-panels.html", ready) {
		au.park()
		au.snap("docs", "buttons-panels", "a long page, at its top")
		au.snapFull("docs", "buttons-panels-full", "a long page", "light")
	}
}

func auditScale150(au *audit) {
	_, root, _, buttons, _ := au.one()
	au.start(false)
	au.touch(320, 640, true)
	scale := func() bool {
		au.pref("scale", "150")
		return au.wait("Scale 150", `document.documentElement.dataset.scale === '150'`)
	}
	if au.visit(root+"/", auditUp+` && !!document.getElementById('m-src')?.offsetParent`) && scale() {
		au.sleep(500)
		au.snap("main", "scale150-idle", "320x640 touch window, Scale 150", "dark")
		if au.phoneConfirm(false) {
			au.snap("main", "scale150-confirm", "the Confirm sheet at Scale 150", "dark")
		}
	}
	if au.visit(root+"/panels/"+buttons+"?instance=Small", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`) && scale() {
		au.sleep(500)
		au.snap("panel-buttons", "scale150-idle", "Buttons panel at 320x640, Scale 150", "dark")
	}
}
