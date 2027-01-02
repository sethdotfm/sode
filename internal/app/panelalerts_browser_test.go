package app

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// alertsApp is Ana's app with one watched panel for each name. lose makes the named devices of a panel lost, and keeps
// the ones after "|" online.
func alertsApp(t *testing.T, names ...string) (a *App, url, ana string, ids []string, lose func(id, devices string)) {
	t.Helper()
	a = simApp(t, startSim(t))
	var skew atomic.Int64
	a.mon.now = func() time.Time { return time.Now().Add(time.Duration(skew.Load())) }
	srv := seamServer(t, a)
	ana = userKey(t, a, "Ana")
	for _, n := range names {
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":%q}`, n))
		watchPanel(t, a, id, ana)
		ids = append(ids, id)
	}
	lose = func(id, devices string) {
		t.Helper()
		gone, on, _ := strings.Cut(devices, "|")
		for _, d := range strings.Split(gone, ",") {
			keepalive(a, id, ana, d)
		}
		skew.Add(int64(time.Minute))
		if on != "" {
			keepalive(a, id, ana, on)
		}
		a.monSweep()
	}
	return a, srv.URL, ana, ids, lose
}

const (
	alertToasts = `[...document.querySelectorAll('[data-panel-toast="lost"] .bl-toast__title')].map((n) => n.textContent).join()`
	alertRows   = `[...(document.querySelector('[data-panel-outage]')?.querySelectorAll('.bl-alert__title') || [])].map((n) => n.textContent).join()`
)

func openAlerts(t *testing.T, url, page string) *tab {
	t.Helper()
	b := startBrowser(t)
	b.open(url + page)
	b.waitFor("the PIN pad", `(import('/core.js').then((m) => m.emit('login')), !!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent)`)
	signInOnPad(b)
	b.waitFor("the Lock is gone", `!document.documentElement.hasAttribute('data-sode-lock')`)
	return b
}

// guardOver waits for the end of guardAll (pressguard.js), which an alert that came started.
func (b *tab) guardOver() {
	b.t.Helper()
	b.eval(`new Promise((r) => setTimeout(() => r(true), 450))`)
}

// A stop for one instance on a toast leaves the instance out on each of the user's pages. The panels page shows it off,
// and a tick there brings it back.
func TestChromePanelAlertStopsOneInstance(t *testing.T) {
	a, url, ana, ids, lose := alertsApp(t, "Studio wall")
	id := ids[0]
	home, list := openAlerts(t, url, "/"), openAlerts(t, url, "/panels")
	keepalive(a, id, ana, "Lobby")
	box := `document.querySelector('[data-watch-instance="Lobby"]')`
	list.waitFor("Notify me is on for each instance of a watched panel", box+`?.checked === true`)

	lose(id, "Lobby|Stage")
	list.waitFor("the toast", alertToasts+` === 'Studio wall lost Lobby'`)
	home.waitFor("the same alert on Home", alertRows+` === 'Studio wall lost Lobby'`)
	if n := home.eval(`document.querySelectorAll('[data-panel-toast]').length`); n != 0.0 {
		t.Errorf("Home shows the outage of its banner in %v toasts too", n)
	}
	same := `(() => { const root = [...document.querySelectorAll('[data-panel-toast], .sode__outage-row')].find((n) => n.getClientRects().length); return JSON.stringify([
		[...root.querySelectorAll('a, button')].map((n) => n.textContent).filter(Boolean),
		/warn/.test(root.className), root.querySelector('use').getAttribute('href').split('#')[1]]); })()`
	if h, l := home.eval(same), list.eval(same); h != l || h != `[["Open panel","Clear for now","Stop notifying for this instance","Stop notifying for this panel"],true,"bl-i-wifi-off"]` {
		t.Errorf("Home has %v, and the toast has %v", h, l)
	}
	home.shot("home")
	list.shot("toast")

	stillPage{tab: list}.click(`[data-panel-toast] [data-panel-alarm="instance"]`)
	list.waitFor("the toast is gone", alertToasts+` === ''`)
	home.waitFor("the alert is gone on Home", `!document.querySelector('[data-panel-outage]').textContent`)
	list.waitFor("Notify me shows off", box+`.checked === false && document.getElementById('panels-watch').checked`)
	keepalive(a, id, ana, "Lobby")
	lose(id, "Lobby|Stage")
	if rows := a.offlineFor(idOf(a, "Ana")); len(rows) != 0 {
		t.Errorf("the left-out instance gives an alert: %v", rows)
	}

	list.waitFor("the box", `!!`+box)
	stillPage{tab: list}.click(`[data-watch-instance="Lobby"]`)
	home.waitFor("a tick brings the alert back", alertRows+` === 'Studio wall lost Lobby'`)

	lose(id, "Stage")
	home.waitFor("the panel is offline", alertRows+` === 'Studio wall is offline'`)
	keepalive(a, id, ana, "Stage")
	home.waitFor("a return is a toast on Home also", `/Studio wall is back/.test(document.querySelector('[data-panel-toast="back"]')?.textContent || '')`)
	home.check()
	list.check()
}

func TestChromePanelAlertsManyOnHome(t *testing.T) {
	var names []string
	for i := range 6 {
		names = append(names, fmt.Sprintf("Wall %d", i+1))
	}
	a, url, _, ids, lose := alertsApp(t, names...)
	b := openAlerts(t, url, "/")
	lose(ids[0], "Lobby")
	b.waitFor("one alert has no head", alertRows+` === 'Wall 1 is offline' && !document.querySelector('[data-panel-alarm="all"]').offsetParent`)
	for _, id := range ids[1:] {
		lose(id, "Lobby")
	}
	b.waitFor("a row for each, newest first", alertRows+` === 'Wall 6 is offline,Wall 5 is offline,Wall 4 is offline,Wall 3 is offline,Wall 2 is offline,Wall 1 is offline'`)
	b.waitFor("the head counts them", `/6 panels offline/.test(document.querySelector('.sode__outage-head').textContent)`)
	b.waitFor("a big scroll bar", `(() => { const l = document.querySelector('.sode__outage-list'); return l.scrollHeight > l.clientHeight && !!l.nextElementSibling?.matches('.sode-bigscroll') && l.nextElementSibling.getClientRects().length > 0; })()`)
	b.shot("many")

	// The first row's Clear takes that one, and the focus goes to the next row.
	b.eval(`document.querySelector('.sode__outage-row [data-panel-alarm="clear"]').focus(); document.activeElement.click(); true`)
	b.waitFor("that one is gone", alertRows+`.startsWith('Wall 5 is offline,')`)
	b.waitFor("the focus is in the next row", `document.activeElement.matches('[data-panel-alarm="clear"]') && document.activeElement.closest('.sode__outage-row').getAttribute('aria-label') === 'Wall 5 is offline'`)
	stillPage{tab: b}.click(`[data-panel-alarm="all"]`)
	b.waitFor("Clear all for now", `!document.querySelector('[data-panel-outage]').textContent`)
	if !a.mon.watching(idOf(a, "Ana"), ids[0]) {
		t.Error("Clear all ended a watch")
	}
	b.check()
}

// The alert waits while a pointer is down. Then a press in the place where it came does nothing for a moment.
func TestChromeButtonsStayInPlacePanelAlerts(t *testing.T) {
	_, url, _, ids, lose := alertsApp(t, "Wall 1", "Wall 2", "Wall 3")
	b := openAlerts(t, url, "/")
	take := func() float64 {
		return b.eval(`document.querySelector('.sode__takes button')?.getBoundingClientRect().top ?? -1`).(float64)
	}
	was := take()
	if was < 0 {
		t.Fatal("no Take")
	}
	b.eval(`window.down = 0; true`)
	b.mouse("mouseMoved", 5, 400)
	b.mouse("mousePressed", 5, 400)
	lose(ids[0], "Lobby")
	b.eval(`new Promise((r) => setTimeout(() => r(true), 600))`)
	if now := take(); now != was || b.eval(alertRows) != "" {
		t.Errorf("an alert moved Take from %v to %v under a pointer that is down", was, now)
	}
	b.mouse("mouseReleased", 5, 400)
	b.waitFor("the alert comes when the pointer is up", alertRows+` === 'Wall 1 is offline'`)

	lose(ids[1], "Lobby")
	lose(ids[2], "Lobby")
	b.waitFor("three alerts", alertRows+`.split(',').length === 3`)
	b.guardOver()
	b.pressHoldsStill("Clear for now on one of three alerts", ".sode__outage-head", `.sode__outage-row [data-panel-alarm="clear"]`, alertRows+`.split(',').length === 2`)

	p := openAlerts(t, url, "/panels")
	lose(ids[0], "Desk")
	p.waitFor("the toast", `!!document.querySelector('[data-panel-toast="lost"]')`)
	// The lost screen gets a row in the panel's list, before or after the toast. It has its own buttons.
	p.waitFor("the lost screen in the list", `/1 of 1 screen lost/.test(document.querySelector('.sode-ov').textContent)`)
	p.guardOver()
	p.pressHoldsStill("Clear for now on a toast", ".sode-ov", `[data-panel-toast] [data-panel-alarm="clear"]`, alertToasts+` === ''`)
	b.check()
	p.check()
}

// The alerts and the Open now list fit a small phone at a large Scale, with long names.
func TestChromePanelAlertsFitASmallPhone(t *testing.T) {
	a, url, ana, ids, lose := alertsApp(t, "North control room wall panel with a long name")
	const long = "Reception desk tablet by the north door"
	for _, page := range []string{"/", "/panels"} {
		b := openAlerts(t, url, page)
		b.phoneSize(320, 568)
		b.eval(`import('/device.js').then((m) => { m.setPref('scale', '150'); return new Promise((r) => setTimeout(() => r(true), 400)); })`)
		keepalive(a, ids[0], ana, "Stage")
		lose(ids[0], long+"|Stage")
		root := `[data-panel-toast="lost"]`
		if page == "/" {
			root = `#mobile-view .sode__outage-row`
		}
		b.waitFor("the alert", `!!document.querySelector('`+root+`')?.getClientRects().length`)
		b.shot("alert" + strings.ReplaceAll(page, "/", "-"))
		if bad := b.eval(`(() => {
			const wide = document.scrollingElement.scrollWidth - innerWidth;
			const row = document.querySelector('` + root + `');
			const cut = [...row.querySelectorAll('a, button')].filter((n) => { n.scrollIntoView({ block: 'nearest' }); const r = n.getBoundingClientRect(); return r.left < 0 || r.right > innerWidth || r.top < 0 || r.bottom > innerHeight || n.scrollWidth > n.clientWidth || n.scrollHeight > n.clientHeight; });
			return [wide > 0 && 'the page is ' + wide + ' px too wide', ...cut.map((n) => n.textContent + ' is cut off')].filter(Boolean).join();
		})()`); bad != "" {
			t.Errorf("%s: %v", page, bad)
		}
		if page == "/panels" {
			b.waitFor("the Open now row", `!!document.querySelector('[data-watch-instance="`+long+`"]')`)
			if w := b.eval(`document.scrollingElement.scrollWidth`); w != 320.0 {
				t.Errorf("the panels page is %v px wide", w)
			}
		}
		b.check()
		keepalive(a, ids[0], ana, long)
	}
}

// In a short window at a large Scale a toast scrolls with a big bar, which goes with it. A button whose words fit has
// the kit's height.
func TestChromePanelAlertToastScrolls(t *testing.T) {
	_, url, _, ids, lose := alertsApp(t, "North control room wall panel with a long name", "Wall 2")
	b := openAlerts(t, url, "/panels")
	sizeTo(b, 1280, 800)
	lose(ids[0], "Reception desk tablet by the north door|Stage")
	b.waitFor("the toast", `!!document.querySelector('[data-panel-toast="lost"]')`)
	if bad := b.eval(`(() => {
		const h = [...document.querySelectorAll('[data-panel-toast="lost"] .sode-alert__acts > *')].map((n) => n.offsetHeight);
		return new Set(h).size === 1 && h.length === 4 ? '' : h.join();
	})()`); bad != "" {
		t.Errorf("the buttons do not have the height of the kit's small button: %v", bad)
	}
	b.shot("tall")
	sizeTo(b, 1000, 240)
	b.eval(`import('/device.js').then((m) => { m.setPref('layout', 'desktop'); m.setPref('scale', '150'); return true; })`)
	const bars = `[...document.querySelectorAll('.sode-toasts > .sode-bigscroll')].filter((n) => n.getClientRects().length)`
	b.waitFor("one big bar at the toast's end", `(() => {
		const all = `+bars+`, r = all[0]?.getBoundingClientRect(), n = document.querySelector('[data-panel-toast="lost"]').getBoundingClientRect();
		return all.length === 1 && r.width > 20 && r.right <= n.right && r.top >= n.top && r.bottom <= n.bottom && getComputedStyle(all[0]).pointerEvents !== 'none';
	})()`)
	b.shot("short")
	b.waitFor("a press on the track scrolls", `(() => {
		const n = document.querySelector('[data-panel-toast="lost"]'), all = `+bars+`, r = all[0].getBoundingClientRect();
		window.trackAt = [r.left + r.width / 2, r.bottom - 4];
		return n.scrollTop === 0;
	})()`)
	at := b.eval(`window.trackAt`).([]any)
	for _, k := range []string{"mousePressed", "mouseReleased"} {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": k, "x": at[0], "y": at[1], "button": "left", "clickCount": 1})
	}
	b.waitFor("the toast scrolled", `document.querySelector('[data-panel-toast="lost"]').scrollTop > 0`)
	b.guardOver()
	b.eval(`document.querySelector('[data-panel-toast="lost"] .bl-toast__close').click()`)
	b.waitFor("the bar goes with the toast", `!document.querySelector('.sode-toasts > .sode-bigscroll')`)
	b.check()
}

// An outage can end while a page has no socket, as after a restart of Sode.
func TestChromePanelAlertEndsWhileTheSocketIsDown(t *testing.T) {
	a, url, _, ids, lose := alertsApp(t, "Wall 1", "Wall 2")
	b := openAlerts(t, url, "/")
	for _, id := range ids {
		lose(id, "Lobby")
	}
	b.waitFor("two alerts", alertRows+`.split(',').length === 2`)
	drop := `import('/core.js').then((m) => { m.S.ws.close(); return true; })`
	a.mon.clearAlarm(idOf(a, "Ana"), ids[0], "")
	b.eval(drop)
	b.waitFor("the one that is left", alertRows+` === 'Wall 2 is offline'`)
	a.mon.clearAlarm(idOf(a, "Ana"), ids[1], "")
	b.eval(drop)
	b.waitFor("none is left", alertRows+` === ''`)
	b.check()
}
