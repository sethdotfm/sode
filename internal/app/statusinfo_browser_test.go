package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// statusInfoPage opens Home at a desktop size with a spy on the socket's sends.
func statusInfoPage(t *testing.T, locks config.Locks) *tab {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Locks = locks })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("both links up", `document.getElementById('conn').classList.contains('sode__conn--ok')`)
	b.eval(`window.sent = []; const send = WebSocket.prototype.send; WebSocket.prototype.send = function (d) { sent.push(JSON.parse(d)); return send.call(this, d); }; true`)
	return b
}

// key presses one key on the element with focus, as a person does (Enter and Space on a button click it).
func (b *tab) key(name, code string, vk int, text string) {
	b.t.Helper()
	down := map[string]any{"type": "keyDown", "key": name, "code": code, "windowsVirtualKeyCode": vk}
	if text != "" {
		down["text"] = text
	}
	b.call("Input.dispatchKeyEvent", down)
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": name, "code": code, "windowsVirtualKeyCode": vk})
}

const (
	routerListOpen = `!document.querySelector('#conn > .sode-statusinfo').hidden`
	routerListText = `document.querySelector('#conn > .sode-statusinfo').innerText`
	hoverBoxOpen   = `!document.querySelector('#conn > .sode-statusinfo--hover').hidden`
	hoverBoxText   = `document.querySelector('#conn > .sode-statusinfo--hover').innerText`
	// The hover box has no scroll bar and fits the window.
	hoverBoxFits = `(() => { const t = document.querySelector('#conn > .sode-statusinfo--hover'), c = getComputedStyle(t), r = t.getBoundingClientRect();
		return !['auto', 'scroll'].includes(c.overflowY) && t.scrollHeight <= t.clientHeight + 1 && r.bottom <= innerHeight; })()`
)

// pointAt moves the mouse to the middle of the element that sel finds, with no press.
func pointAt(b *tab, sel string) {
	b.t.Helper()
	xy := b.eval(`(() => { const r = document.querySelector('` + sel + `').getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`).([]any)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": xy[0], "y": xy[1]})
}

// One router: one Routers icon, a button. A hover on the Server status shows the hover box: Server run time, the
// Router's grey Connected dot, address and the uptime strip (Log rights). The record is new, so the strip asks 24 hours
// and then picks 1 hour, which the record fills. The strip is an image with the summary as its label and a time axis
// that ends at now. Escape closes it and the pointer leaving closes it. Focus on the Routers icon shows it too. Enter
// opens the router list, which stays open, and the hover box goes. Its row starts open with what the hover box showed:
// the address, the same window's strip and a Communication Log link. A person who is not an Administrator sees no
// Router settings link. Enter closes the row. Escape closes the list and gives focus back to the button, with no hover
// box. A click outside closes it.
func TestChromeStatusInfoWithLogRights(t *testing.T) {
	b := statusInfoPage(t, config.Locks{})
	b.waitFor("a Server icon and one Router icon in a button, each with its state badge, spoken name and visible word", `(() => {
		const st = [...document.querySelectorAll('#conn .sode__state')];
		const use = (n, sel) => n.querySelector(sel)?.getAttribute('href');
		const open = document.querySelector('#conn-routers > button.sode__conn-open');
		return st.length === 2 && st.every((d) => d.dataset.state === 'ok' && d.getAttribute('role') === 'img' && use(d, '.sode__state-badge use') === '#bl-i-circle-check')
			&& use(st[0], ':scope > svg use') === '#bl-i-server' && use(st[1], ':scope > svg use') === '#bl-i-sode-server-nas'
			&& st.map((d) => d.getAttribute('aria-label')).join('|') === 'Server connected|Router connected'
			&& [...document.querySelectorAll('#conn .bl-status')].map((s) => s.textContent).join('|') === 'Server|Router'
			&& !!open && open.contains(st[1]) && open.getAttribute('aria-expanded') === 'false' && !document.getElementById('conn').hasAttribute('title');
	})()`)
	b.waitFor("the hover box is shut", `!(`+hoverBoxOpen+`)`)
	pointAt(b, "#conn .sode__conn-srv")
	b.waitFor("a hover on the Server status shows the hover box", hoverBoxOpen+` && !(`+routerListOpen+`)`)
	b.waitFor("Server run time from api/health", `/Server run time\s*\d+ (second|minute)/.test(`+hoverBoxText+`)`)
	b.waitFor("Router, the header's mark for Connected and the address", `/Router\s*Connected/.test(`+hoverBoxText+`) && /Address\s*127\.0\.0\.1:/.test(`+hoverBoxText+`)
		&& document.querySelector('#conn > .sode-statusinfo--hover .sode-routerlist__state > svg use')?.getAttribute('href') === '#bl-i-circle-check'`)
	b.waitFor("the 1-hour strip, an image with its summary, over a time axis", `(() => {
		const box = document.querySelector('#conn > .sode-statusinfo--hover'), bars = box.querySelector('.sode-up__bars');
		return !!bars && bars.querySelectorAll('.sode-up__bar').length > 0 && bars.getAttribute('role') === 'img'
			&& /^Router uptime, last 1 hour: Recorded .+ of 1 h\. [\d.]+% up in the recorded time, no drops$/.test(bars.getAttribute('aria-label'))
			&& /Router link up for/.test(box.innerText) && /Last 1 hour: Recorded /.test(box.innerText) && box.querySelector('.sode-up__axis').innerText.trim().endsWith('now');
	})()`)
	b.waitFor("a 24-hour ask, then a 1-hour ask, above log.js's ids", `(() => {
		const up = sent.filter((m) => m.t === 'uptime');
		return up.length === 2 && up.every((m) => m.id >= 1e9 && !!m.router) && up.map((m) => (m.to - m.from) / 3600000).join() === '24,1';
	})()`)
	if !b.eval(hoverBoxFits).(bool) {
		t.Fatal("the hover box scrolls or runs off the window")
	}
	b.shot("hover")
	// Escape starts Keyboard mode too. Its scroll to History would take the icon away from the pointer.
	b.eval(`(() => { for (const k of ['scrollIntoView', 'scrollTo', 'scrollBy']) Element.prototype[k] = window[k] = () => {}; return true; })()`)
	b.key("Escape", "Escape", 27, "")
	b.waitFor("Escape closes it", `!(`+hoverBoxOpen+`)`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 700, "y": 600})
	pointAt(b, "#conn .sode__conn-open")
	b.waitFor("a hover on the Routers icon shows it", hoverBoxOpen)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 700, "y": 600})
	b.waitFor("the pointer leaving closes it", `!(`+hoverBoxOpen+`)`)
	b.eval(`sent.length = 0; document.querySelector('#conn .sode__conn-open').focus(); true`)
	b.waitFor("focus on the Routers icon shows it", hoverBoxOpen+` && document.querySelector('#conn .sode__conn-open').getAttribute('aria-describedby') === document.querySelector('#conn > .sode-statusinfo--hover').id`)
	b.waitFor("its uptime ask is answered", `document.querySelectorAll('#conn > .sode-statusinfo--hover .sode-up__bar').length > 0`)
	b.eval(`sent.length = 0; true`)
	b.key("Enter", "Enter", 13, "\r")
	b.waitFor("Enter opens the list, focus goes to its row, and the hover box goes", routerListOpen+` && document.querySelector('#conn .sode__conn-open').getAttribute('aria-expanded') === 'true'
		&& document.activeElement.classList.contains('sode-routerlist__head') && !(`+hoverBoxOpen+`)`)
	b.waitFor("Server run time from api/health", `/Server run time\s*\d+ (second|minute)/.test(`+routerListText+`)`)
	b.waitFor("one row, Connected in plain text, no find box", `(() => {
		const rows = [...document.querySelectorAll('#conn .sode-routerlist__item')];
		const st = rows[0]?.querySelector('.sode-routerlist__state');
		return rows.length === 1 && st.textContent === 'Connected' && !st.dataset.state && document.querySelector('#conn .sode-routerlist__find').hidden;
	})()`)
	b.waitFor("the row starts open as the hover box was: address, 1-hour strip and Communication Log, no Router settings", `(() => {
		const head = document.querySelector('#conn .sode-routerlist__head'), body = document.querySelector('#conn .sode-routerlist__body');
		const links = [...body.querySelectorAll('a')].map((a) => a.textContent + ' ' + a.getAttribute('href'));
		return head.getAttribute('aria-expanded') === 'true' && !body.hidden && /Address\s*127\.0\.0\.1:/.test(body.innerText)
			&& body.querySelectorAll('.sode-up__bar').length > 0 && /Router link up for/.test(body.innerText) && /Last 1 hour: Recorded /.test(body.innerText)
			&& links.join('|') === 'Communication Log log';
	})()`)
	b.waitFor("one uptime ask, for the window that the hover box picked", `(() => {
		const up = sent.filter((m) => m.t === 'uptime');
		return up.length === 1 && up[0].id >= 1e9 && up[0].to - up[0].from === 3600000;
	})()`)
	b.key("Enter", "Enter", 13, "\r")
	b.waitFor("Enter closes the row", `document.querySelector('#conn .sode-routerlist__head').getAttribute('aria-expanded') === 'false' && document.querySelector('#conn .sode-routerlist__body').hidden`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 700, "y": 600})
	b.eval(`new Promise((r) => setTimeout(r, 400))`)
	if !b.eval(routerListOpen).(bool) {
		t.Fatal("the list closed when the pointer left it")
	}
	b.key("Escape", "Escape", 27, "")
	b.waitFor("Escape closes and gives focus back to the button", `!(`+routerListOpen+`) && document.activeElement === document.querySelector('#conn .sode__conn-open')`)
	b.eval(`new Promise((r) => setTimeout(r, 300))`)
	if b.eval(hoverBoxOpen).(bool) {
		t.Fatal("the focus given back to the Routers icon opened the hover box")
	}
	b.key(" ", "Space", 32, " ")
	b.waitFor("Space opens it again", routerListOpen)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mousePressed", "x": 700, "y": 600, "button": "left", "clickCount": 1})
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseReleased", "x": 700, "y": 600, "button": "left", "clickCount": 1})
	b.waitFor("a click outside closes it", `!(`+routerListOpen+`)`)
	b.check()
}

// Without Log rights (a Guest under the log lock) the hover box and an open row are text only. The page never asks for
// uptime, since a refused ask writes a locked row to the Communication Log.
func TestChromeStatusInfoWithoutLogRights(t *testing.T) {
	b := statusInfoPage(t, config.Locks{Log: true})
	pointAt(b, "#conn .sode__conn-srv")
	b.waitFor("hover box open", hoverBoxOpen)
	b.waitFor("Server run time and Router in the hover box", `/Server run time\s*\d+ (second|minute)/.test(`+hoverBoxText+`) && /Router\s*Connected/.test(`+hoverBoxText+`)`)
	b.eval(`new Promise((r) => setTimeout(r, 500))`)
	if got := b.eval(`[document.querySelectorAll('.sode-statusinfo .sode-up__bar').length, sent.filter((m) => m.t === 'uptime').length]`).([]any); got[0] != float64(0) || got[1] != float64(0) {
		t.Fatalf("hover box: bars, uptime asks = %v, want none", got)
	}
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 700, "y": 600})
	b.waitFor("hover box shut", `!(`+hoverBoxOpen+`)`)
	b.eval(`document.querySelector('#conn .sode__conn-open').click(); true`)
	b.waitFor("list open", routerListOpen)
	b.waitFor("Server run time", `/Server run time\s*\d+ (second|minute)/.test(`+routerListText+`)`)
	b.waitFor("the row starts open", `/Address/.test(document.querySelector('#conn .sode-routerlist__body').innerText)`)
	b.eval(`new Promise((r) => setTimeout(r, 500))`)
	if got := b.eval(`[document.querySelectorAll('.sode-statusinfo .sode-up__bar').length, sent.filter((m) => m.t === 'uptime').length]`).([]any); got[0] != float64(0) || got[1] != float64(0) {
		t.Fatalf("bars, uptime asks = %v, want none", got)
	}
	b.check()
}

// The Server status acts as the Routers icon does. Each is the kit's ghost button. A hover on either shows the hover
// box. A click on either opens the router list, which starts with the Server link and its run time. Escape gives
// focus back to the button that opened the list. On the phone a press on the Server status opens the list too, and it
// has no native title.
func TestChromeStatusInfoServerActsAsRouters(t *testing.T) {
	b := statusInfoPage(t, config.Locks{})
	const srv, rt = "#conn .sode__conn-srv", "#conn-routers > .sode__conn-open"
	b.waitFor("the Server status is the kit's ghost button, as the Routers icon is", `(() => {
		const s = document.querySelector('`+srv+`'), r = document.querySelector('`+rt+`');
		return !!s && s.tagName === 'BUTTON' && s.type === 'button' && ['bl-btn', 'bl-btn--ghost'].every((c) => s.classList.contains(c) && r.classList.contains(c)) && ![s, r].some((n) => n.classList.contains('bl-btn--sm'))
			&& s.contains(document.getElementById('conn-srv-dot')) && s.textContent === 'Server' && s.getAttribute('aria-label') === 'Server connected. Router list'
			&& s.getAttribute('aria-expanded') === 'false' && s.getAttribute('aria-controls') === r.getAttribute('aria-controls')
			&& s.getAttribute('aria-describedby') === document.querySelector('#conn > .sode-statusinfo--hover').id;
	})()`)
	b.sameHeight("status buttons and the bar's other buttons", srv, rt, ".sode-bar__settings", ".sode-lock__more")
	pointAt(b, srv)
	b.waitFor("a hover on the Server status shows the hover box", hoverBoxOpen+` && !(`+routerListOpen+`)`)
	realClick(b, srv)
	b.waitFor("a click on the Server status opens the router list and the hover box goes", routerListOpen+` && !(`+hoverBoxOpen+`)
		&& document.querySelector('`+srv+`').getAttribute('aria-expanded') === 'true' && document.querySelector('`+rt+`').getAttribute('aria-expanded') === 'false'`)
	b.waitFor("the list starts with the Server rows", `/Server link\s*Connected/.test(`+routerListText+`) && /Server run time\s*\d+ (second|minute)/.test(`+routerListText+`)`)
	b.key("Escape", "Escape", 27, "")
	b.waitFor("Escape closes it and gives focus back to the Server status", `!(`+routerListOpen+`) && document.activeElement === document.querySelector('`+srv+`')
		&& document.querySelector('`+srv+`').getAttribute('aria-expanded') === 'false'`)
	realClick(b, srv)
	b.waitFor("a click opens it again", routerListOpen)
	realClick(b, srv)
	b.waitFor("a second click closes it", `!(`+routerListOpen+`)`)
	realClick(b, rt)
	b.waitFor("a click on the Routers icon opens the same list", routerListOpen+` && document.querySelector('`+rt+`').getAttribute('aria-expanded') === 'true'
		&& document.querySelector('`+srv+`').getAttribute('aria-expanded') === 'false'`)
	realClick(b, srv)
	b.waitFor("a click on the other status closes it", `!(`+routerListOpen+`)`)

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(b.eval(`location.href`).(string))
	b.waitFor("the phone's Server status is a button with no native title", `(() => {
		if (document.documentElement.dataset.layout !== 'phone' || document.getElementById('m-ws-dot').dataset.state !== 'ok') return false;
		const s = document.querySelector('.sode-m__head .sode__conn-srv');
		return !!s && s.tagName === 'BUTTON' && s.contains(document.getElementById('m-ws-dot')) && !document.querySelector('.sode-m__head [title]:has(#m-ws-dot), .sode-m__head .sode__conn-srv[title]');
	})()`)
	b.eval(`document.querySelector('.sode-m__head .sode__conn-srv').click(); true`)
	b.waitFor("a press opens the router list", `document.querySelector('.sode-m__head > .sode-statusinfo:not(.sode-statusinfo--hover)')?.hidden === false
		&& /Server run time/.test(document.querySelector('.sode-m__head > .sode-statusinfo:not(.sode-statusinfo--hover)').innerText)`)
	b.check()
}

// Nine routers: A and B up, C to I at an address where nothing listens, so they never connected. The bar has one
// red Routers icon with "7 of 9 down", and no prefixes. The Degraded note is one sentence with Show routers, which
// opens the list. A hover on the Routers icon shows the hover box: the lost routers first, 7 of them, then "And 2
// more", with no scroll bar. The list puts the lost routers first, has a find box, and an open row of a router that
// never connected says "Check the address.". An Administrator's Router settings opens Settings at that router's row. On the
// phone the header fits, a press opens the same list, and it has no Router settings link.
func TestChromeRouterListManyRouters(t *testing.T) {
	b := startBrowser(t)
	// Not a free port that closed: another server can get that one, and any answer makes a router "up" for a moment.
	const dead = "127.0.0.1:1"
	addrs := []string{startSim(t), startSim(t)}
	for range 7 {
		addrs = append(addrs, dead)
	}
	a := simRoutersApp(t, addrs, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Routers[0].Title = "Studio A"
		for i := range c.Routers[1:] {
			c.Routers[i+1].Title = "Studio " + c.Routers[i+1].Prefix
		}
	})
	srv := seamServer(t, a)
	uids := routerUIDs(a)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.eval(`document.getElementById('settings-exit').click(); true`)
	b.waitFor("Home", `document.documentElement.dataset.view !== 'settings'`)
	b.eval(`window.sent = []; const send = WebSocket.prototype.send; WebSocket.prototype.send = function (d) { sent.push(JSON.parse(d)); return send.call(this, d); }; true`)

	b.waitFor("one red Routers icon in the kit's error chip that counts the lost routers", `(() => {
		const st = [...document.querySelectorAll('#conn-routers .sode__state')];
		const open = document.querySelector('#conn-routers > .sode__conn-open');
		return st.length === 1 && st[0].dataset.state === 'error' && open.classList.contains('bl-conn--error') && open.textContent === '7 of 9 down'
			&& st[0].getAttribute('aria-label') === 'Routers: 7 of 9 down' && document.getElementById('conn-addr').textContent === '';
	})()`)
	b.waitFor("the Degraded note is one sentence with Show routers", `(() => {
		const n = document.getElementById('conn-degraded');
		return !n.hidden && n.querySelector('.sode__degraded-lines').textContent === '7 routers are down: C, D, E, F, G, H, I. You cannot patch their destinations now.'
			&& n.querySelector('button')?.textContent === 'Show routers';
	})()`)
	// The retries of a lost router change nothing in the note. noteLog keeps each change with the links at that time.
	b.eval(`import('./core.js').then((c) => {
		const n = document.getElementById('conn-degraded'), at = performance.now(), btn = n.querySelector('button');
		window.noteLog = [], window.noteTries = 0;
		c.on('conn', () => { if (c.linkList().some((r) => r.link === 'connecting')) noteTries++; });
		new MutationObserver(() => {
			if (n.querySelector('button') === btn && !n.hidden) return;
			noteLog.push(Math.round(performance.now() - at) + ' ms: ' + n.textContent + ' | server ' + c.S.wsState + ' ' + (c.S.wsErr || '') + ' | ' + c.linkList().map((r) => r.prefix + ' ' + r.link + ' ' + r.err).join(', '));
		}).observe(n, { childList: true, attributes: true });
		return true;
	})`)
	b.shot("bar")
	pointAt(b, "#conn .sode__conn-open")
	b.waitFor("the hover box: Server rows, then 7 routers, the lost ones first, then And 2 more", `(() => {
		const t = document.querySelector('#conn > .sode-statusinfo--hover');
		if (t.hidden) return false;
		const rs = [...t.querySelectorAll('.sode-statusinfo__router')];
		const more = t.querySelector('.sode-statusinfo__more');
		return /Server run time/.test(t.innerText) && rs.length === 7 && rs.map((r) => r.querySelector('.sode-statusinfo__label').textContent).join(',') === 'Router C Studio C,Router D Studio D,Router E Studio E,Router F Studio F,Router G Studio G,Router H Studio H,Router I Studio I'
			&& rs.every((r) => r.querySelector('.sode-routerlist__state').textContent === 'Never connected') && more?.textContent === 'And 2 more. Click the Routers icon to see all.'
			&& t.lastElementChild === more;
	})()`)
	b.waitFor("a 24-hour strip for each shown router", `document.querySelectorAll('#conn > .sode-statusinfo--hover .sode-statusinfo__router .sode-up__bars').length === 7`)
	if !b.eval(hoverBoxFits).(bool) {
		t.Fatal("the hover box scrolls or runs off the window")
	}
	if n := b.eval(`new Set(sent.filter((m) => m.t === 'uptime').map((m) => m.router)).size`).(float64); n != 7 {
		t.Fatalf("uptime asks for %v routers, want the 7 shown", n)
	}
	b.shot("hover")
	// Each try of a lost router makes two link changes. The server closes a page that sends wsMsgsPerSec messages.
	if n := b.eval(`import('./core.js').then(async (c) => {
		const lost = c.linkList().filter((r) => r.link !== 'up').map((r) => c.routerData(r.uid)), was = lost.map((r) => r.link);
		const from = sent.length;
		for (let i = 0; i < 10; i++) for (const r of lost) { r.link = i % 2 ? 'down' : 'connecting'; c.emit('conn'); }
		lost.forEach((r, i) => { r.link = was[i]; });
		c.emit('conn');
		await new Promise((r) => setTimeout(r, 400));
		return sent.length - from;
	})`).(float64); n > 2 {
		t.Errorf("70 tries of routers that are down made the page send %v messages", n)
	}
	realClick(b, "#conn .sode__conn-open")
	b.waitFor("a click on the Routers icon opens the list and the hover box goes", routerListOpen+` && !(`+hoverBoxOpen+`)`)
	b.key("Escape", "Escape", 27, "")
	b.waitFor("list shut", `!(`+routerListOpen+`)`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 700, "y": 600})
	b.eval(`document.activeElement.blur(); true`)
	b.waitFor("hover box shut", `!(`+hoverBoxOpen+`)`)
	b.waitFor("the lost routers try again", `noteTries > 0`)
	if l := b.eval(`noteLog.join('\n')`).(string); l != "" {
		t.Fatalf("the Degraded note changed while seven routers stayed lost:\n%s", l)
	}
	b.eval(`document.querySelector('#conn-degraded button').click(); true`)
	b.waitFor("Show routers opens the list with focus in the find box", routerListOpen+` && document.activeElement === document.querySelector('#conn .sode-routerlist__find')`)
	b.waitFor("lost routers first, in config order; Connected has no color", `(() => {
		const rows = [...document.querySelectorAll('#conn .sode-routerlist__item')];
		const name = (r) => r.querySelector('.sode-routerlist__name').textContent;
		const st = (r) => r.querySelector('.sode-routerlist__state');
		const lost = rows.slice(0, 7), ok = rows.slice(7);
		return rows.length === 9 && lost.map(name).join(',') === 'Router C Studio C,Router D Studio D,Router E Studio E,Router F Studio F,Router G Studio G,Router H Studio H,Router I Studio I'
			&& lost.every((r) => st(r).textContent === 'Never connected' && st(r).dataset.state === 'error')
			&& ok.map(name).join(',') === 'Router A Studio A,Router B Studio B' && ok.every((r) => st(r).textContent === 'Connected' && !st(r).dataset.state);
	})()`)
	if h := b.eval(`document.querySelector('#conn .sode-routerlist').getBoundingClientRect().height / innerHeight`).(float64); h > 0.61 {
		t.Fatalf("the list is %.0f%% of the window, want a fixed height", h*100)
	}
	b.eval(`(() => { const f = document.querySelector('#conn .sode-routerlist__find'); f.value = 'studio b'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.waitFor("the find box finds router B", `[...document.querySelectorAll('#conn .sode-routerlist__item')].map((r) => r.dataset.router).join() === '`+uids[1]+`'`)
	b.eval(`(() => { const f = document.querySelector('#conn .sode-routerlist__find'); f.value = ''; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.key("ArrowDown", "ArrowDown", 40, "")
	b.waitFor("Down moves to the first row", `document.activeElement === document.querySelector('#conn .sode-routerlist__head')`)
	b.key("Enter", "Enter", 13, "\r")
	b.waitFor("router C's row: address, error, the note and both links", `(() => {
		const body = document.querySelector('#conn .sode-routerlist__item .sode-routerlist__body');
		const links = [...body.querySelectorAll('a')].map((a) => a.textContent);
		return !body.hidden && body.innerText.includes('`+dead+`') && /Error/.test(body.innerText)
			&& body.querySelector('.sode-routerlist__note')?.textContent === 'Check the address.' && links.join('|') === 'Router settings|Communication Log';
	})()`)
	b.shot("list")
	b.eval(`document.querySelector('#conn .sode-routerlist__body a').click(); true`)
	// The Routers section starts near the top of the view: a list redraw while the page scrolls must not stop it.
	b.waitFor("Settings opens at the Routers section with router C's row", `(() => {
		const row = document.querySelector('#routers-list > [data-router="`+uids[2]+`"]');
		if (document.documentElement.dataset.view !== 'settings' || !row) return false;
		const r = row.getBoundingClientRect(), sec = document.querySelector('[data-section="routers"]').getBoundingClientRect();
		return sec.top >= 0 && sec.top < innerHeight / 4 && r.top >= 0 && r.bottom <= innerHeight && row.contains(document.activeElement) && document.querySelector('#conn > .sode-statusinfo').hidden;
	})()`)

	b.eval(`document.getElementById('settings-exit').click(); true`)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/")
	b.waitFor("the phone header fits, with one Routers icon and nothing over another", `(() => {
		if (document.documentElement.dataset.layout !== 'phone') return false;
		const st = document.querySelectorAll('#m-routers .sode__state');
		const s = document.getElementById('m-settings').getBoundingClientRect();
		const row = [...document.querySelectorAll('.sode-m__head > :not(.sode-m__head-actions, .sode-m__links), .sode-m__head-actions > *, .sode-m__links > *')].filter((n) => n.getClientRects().length && n.getBoundingClientRect().width > 0 && !n.classList.contains('sode-statusinfo'));
		const apart = row.length >= 4 && row.every((n, i) => row.slice(0, i).every((p) => { const a = p.getBoundingClientRect(), z = n.getBoundingClientRect(); return a.right <= z.left + 0.5 || z.right <= a.left + 0.5 || a.bottom <= z.top + 0.5 || z.bottom <= a.top + 0.5; }));
		return apart && st.length === 1 && st[0].dataset.state === 'error' && s.right <= innerWidth && s.width > 0
			&& document.querySelector('#m-routers .sode__conn-open').textContent === '7 of 9 down';
	})()`)
	b.eval(`document.querySelector('#m-routers .sode__conn-open').click(); true`)
	b.waitFor("a press opens the list, and the phone has no hover box", `document.querySelector('.sode-m__head > .sode-statusinfo')?.hidden === false && document.querySelector('.sode-m__head > .sode-statusinfo--hover').hidden`)
	b.eval(`document.querySelector('.sode-m__head .sode-routerlist__head').click(); true`)
	b.waitFor("the open row has no Router settings link, and the list fits the screen", `(() => {
		const pop = document.querySelector('.sode-m__head > .sode-statusinfo');
		const links = [...pop.querySelectorAll('.sode-routerlist__body a')].map((a) => a.textContent);
		const r = pop.getBoundingClientRect();
		return links.join('|') === 'Communication Log' && r.left >= 0 && r.right <= innerWidth;
	})()`)
	b.shot("phone")
	for _, e := range b.problems() {
		// api/health answers 503 while Sode is Degraded, with the same body (statusinfo.js askHealth).
		if !strings.Contains(e, "net::ERR_CONNECTION_REFUSED") && !strings.Contains(e, "503 (Service Unavailable)") {
			t.Errorf("page error: %s", e)
		}
	}
}

// The router list at 1920x1080 with two routers. It has a kit divider over the list and under each router. The router names
// start on the left edge of the Server labels, and each state is in their value column. Each row starts open, and its
// rows use the same two columns. No text is cut.
func TestChromeRouterListLines(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t)})
	srv := seamServer(t, a)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("both routers connected", `document.getElementById('conn').classList.contains('sode__conn--ok')`)
	b.eval(`document.querySelector('#conn .sode__conn-open').click(); true`)
	b.waitFor("the list with two routers", routerListOpen+` && document.querySelectorAll('#conn .sode-routerlist__item').length === 2`)
	b.waitFor("Server run time", `/Server run time\s*\d+ (second|minute)/.test(`+routerListText+`)`)
	b.shot("list")
	if !b.eval(`(() => {
		const line = (e) => !!e && e.matches('.bl-divider') && e.getBoundingClientRect().height > 0;
		return line(document.querySelector('#conn .sode-routerlist').previousElementSibling) && [...document.querySelectorAll('#conn .sode-routerlist__item')].every((li) => line(li.lastElementChild));
	})()`).(bool) {
		t.Error("the list has no line over it or under each router")
	}
	const (
		server = "#conn > .sode-statusinfo:not(.sode-statusinfo--hover) > .sode-statusinfo__rows"
		row    = "#conn .sode-routerlist__item:nth-child(%d) .sode-routerlist__%s"
	)
	b.sameLeft("router names on the Server labels' edge", server+" .sode-statusinfo__label", "#conn .sode-routerlist__name")
	b.sameLeft("states in the Server values' column", server+" .sode-statusinfo__value", "#conn .sode-routerlist__state")
	for i := 1; i <= 2; i++ {
		b.sameMiddle(fmt.Sprintf("router %d's name and state on one line", i), fmt.Sprintf(row, i, "name"), fmt.Sprintf(row, i, "state"))
	}
	b.noClip("list text", server+" > * > *", "#conn .sode-routerlist__name", "#conn .sode-routerlist__state")

	b.waitFor("router A's row starts open", `/Address\s*127\.0\.0\.1:/.test(document.querySelector('#conn .sode-routerlist__body').innerText)`)
	body := "#conn .sode-routerlist__body > .sode-statusinfo__rows"
	b.sameLeft("the open row's labels on the same edge", server+" .sode-statusinfo__label", body+" .sode-statusinfo__label", "#conn .sode-routerlist__name")
	b.sameLeft("the open row's values in the same column", server+" .sode-statusinfo__value", body+" .sode-statusinfo__value", "#conn .sode-routerlist__state")
	b.shot("open")
	b.check()
}
