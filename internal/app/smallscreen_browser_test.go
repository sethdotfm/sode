package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// smallFault says which control or text of root is out of view or under another, or "". A strip of tabs can scroll
// sideways, and a dialog body can scroll down.
const smallFault = `((root) => {
	const name = (e) => e.tagName.toLowerCase() + (e.id ? '#' + e.id : '') + ' "' + (e.getAttribute('aria-label') || e.textContent || e.placeholder || '').trim().replace(/\s+/g, ' ').slice(0, 40) + '"';
	const px = (r) => '[' + [r.left, r.top, r.right, r.bottom].map(Math.round) + ']';
	const box = root.getBoundingClientRect(), bad = [];
	if (box.left < -1 || box.right > innerWidth + 1 || box.top < -1) bad.push('the box is at ' + px(box) + ' in a window ' + innerWidth + ' wide');
	const shown = (e) => e.getClientRects().length && e.checkVisibility({ visibilityProperty: true });
	const all = [...root.querySelectorAll('button, a, input, select, textarea, label')].filter((e) => shown(e) && !e.closest('.bl-tabs') && !e.matches('.bl-btn-check'));
	for (const e of all) {
		const r = e.getBoundingClientRect();
		if (r.width > 1 && (r.left < Math.max(0, box.left) - 1 || r.right > Math.min(innerWidth, box.right) + 1)) bad.push(name(e) + ' is cut off at ' + px(r));
	}
	const wide = (e) => { const g = document.createRange(); g.selectNodeContents(e); return g.getBoundingClientRect().width; };
	for (const e of all) if (e.matches('.bl-btn:not(.bl-btn--icon)') && wide(e) > e.clientWidth + 1) bad.push('the words of ' + name(e) + ' are cut off');
	const foot = root.querySelector('.bl-modal__footer');
	if (foot && foot.getBoundingClientRect().bottom > innerHeight + 1) bad.push('the footer is below the window');
	// The words that a control or other words cover.
	const inBody = (e) => e.closest('.bl-modal__body');
	const hit = (r, t) => Math.min(r.right, t.right) - Math.max(r.left, t.left) > 2 && Math.min(r.bottom, t.bottom) - Math.max(r.top, t.top) > 6;
	const words = [];
	const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
	for (let n; (n = walk.nextNode());) {
		if (!n.data.trim() || !shown(n.parentElement) || n.parentElement.closest('button, a, select, .bl-tabs, .bl-sr-only, .sode-lock__who-name')) continue;
		const mine = n.parentElement.closest('label');
		const g = document.createRange();
		g.selectNodeContents(n);
		// A list in the body scrolls on its own: only what it shows counts.
		let [top, bottom] = [-Infinity, Infinity];
		for (let p = n.parentElement; p !== root; p = p.parentElement) {
			if (getComputedStyle(p).overflowY === 'visible' || p.matches('.bl-modal__body')) continue;
			const c = p.getBoundingClientRect();
			[top, bottom] = [Math.max(top, c.top), Math.min(bottom, c.bottom)];
		}
		for (const q of g.getClientRects()) {
			const t = { left: q.left, right: q.right, width: q.width, top: Math.max(q.top, top), bottom: Math.min(q.bottom, bottom) };
			if (t.bottom <= t.top) continue;
			if (t.width < 2) continue;
			if (t.right > innerWidth + 1 || t.left < -1) { bad.push('"' + n.data.trim().slice(0, 40) + '" is cut off at ' + px(t)); break; }
			const over = all.find((e) => e !== mine && !mine?.contains(e) && inBody(e) === inBody(n.parentElement) && hit(e.getBoundingClientRect(), t));
			if (over) { bad.push(name(over) + ' is over "' + n.data.trim().slice(0, 40) + '"'); break; }
			const w = words.find((x) => x.n !== n && inBody(x.n.parentElement) === inBody(n.parentElement) && hit(x.t, t));
			if (w) { bad.push('"' + w.n.data.trim().slice(0, 40) + '" is over "' + n.data.trim().slice(0, 40) + '"'); break; }
			words.push({ n, t });
		}
	}
	return bad.slice(0, 6).join('\n  ');
})`

// smallView is one window. phone is a touch device, so the page takes the phone layout.
type smallView struct {
	name  string
	w, h  int
	phone bool
	scale string
	theme string
}

func (b *tab) smallOpen(v smallView, url string) {
	b.t.Helper()
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": v.h, "deviceScaleFactor": 1, "mobile": v.phone})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": v.phone, "maxTouchPoints": 5})
	b.open(url)
	b.waitFor("the page", `document.readyState === 'complete' && !!document.querySelector('.sode-lock, #settings-open, [data-act], #panel-title')`)
	time.Sleep(400 * time.Millisecond)
	if b.eval(padShown) == true {
		b.signInAna()
	}
	b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('theme', %q); m.setPref('scale', %q); return document.fonts.ready.then(() => true); })`, v.theme, v.scale))
	want := "desktop"
	if v.phone {
		want = "phone"
	}
	b.waitFor("the "+want+" layout", fmt.Sprintf(`document.documentElement.dataset.layout === %q || (%q === 'desktop' && document.documentElement.dataset.layout !== 'phone')`, want, want))
}

func (b *tab) smallCheck(v smallView, what, root string) {
	b.t.Helper()
	b.eval(`new Promise((r) => setTimeout(() => r(true), 350))`)
	b.shot(what + "-" + v.name)
	if bad := evalText(b, smallFault+`(`+root+`)`); bad != "" {
		b.t.Errorf("%s, %s:\n  %s", what, v.name, bad)
	}
}

// At 320 px and Scale 150 a row that does not fit wraps. No dialog or banner hides an action or draws a control over its
// words, in the phone layout and in a narrow desktop window.
func TestChromeSmallScreenHidesNothing(t *testing.T) {
	b := startBrowser(t)
	show := mePreset("Show", 1, 2)
	sim, stopSim := startSimStoppable(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		bo := mkUser(t, "Bo", "5678")
		bo.Profile.Presets = []config.Preset{show}
		c.Users = append(c.Users, bo)
		c.Locks = config.Locks{Main: true, Panel: true}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	makePanel(t, a, ana, `{"name":"Studio wall","acts":"both","rows":1,"cols":2,"cells":[{"r":1,"c":1,"kind":"take"}]}`)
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
	bo := &client{ip: "10.0.0.9", send: make(chan []byte, 1<<14)}
	a.mu.Lock()
	a.clients[bo] = struct{}{}
	a.mu.Unlock()
	if err := a.UserUnlock(bo, "5678"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.SendCopy(bo, inboxReq{To: []string{"Ana"}, Presets: []cardPresetReq{{Scope: scopeMe, ID: show.ID}}}); err != nil {
		t.Fatal(err)
	}
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})

	views := []smallView{{"phone-320-150", 320, 700, true, "150", "dark"}, {"narrow-320-150", 320, 700, false, "150", "dark"}}
	click := func(sel string) string { return `document.querySelector('` + sel + `').click(); true` }
	emit := func(ev string) string {
		return `import('./core.js').then((m) => { m.emit('` + ev + `'); return true; })`
	}
	const top = `[...document.querySelectorAll('.bl-modal')].filter((n) => n.checkVisibility({ visibilityProperty: true })).at(-1)`
	dialog := func(v smallView, what, open string) {
		b.t.Helper()
		b.eval(open)
		b.waitFor(what+" opens at "+v.name, `!!`+top)
		b.smallCheck(v, what, top)
		b.eval(`document.activeElement?.blur(); true`)
		for range 4 {
			if b.eval(`!`+top) == true {
				break
			}
			escape(b)
			time.Sleep(100 * time.Millisecond)
		}
		b.waitFor(what+" closes", `!`+top)
	}
	for _, v := range views {
		b.smallOpen(v, srv.URL+"/")
		b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
		dialog(v, "Presets", emit("presetsOpen"))
		dialog(v, "Filters", `(document.getElementById('m-filterbox').hidden && document.getElementById('m-filters').click(), [...document.querySelectorAll('[data-filters]')].find((n) => n.offsetParent).click()); true`)
		dialog(v, "Inbox", `[...document.querySelectorAll('[data-inbox-button]')].find((n) => n.offsetParent).click(); true`)
		const shown = `[...document.querySelectorAll('%s')].find((n) => n.offsetParent)`
		b.eval(`import('./core.js').then((m) => { m.S.notSaved = true; m.S.historyUnsaved = { n: 3, err: 'permission denied' }; m.emit('hello'); m.emit('itemUsed', { kind: 'preset', scope: 'global', id: 'p1' }); return import('./banner.js'); }).then((m) => { m.showResult('error', 'Outside your Rights', 'DSM1 is outside your Rights.', null, 'fixRights'); return true; })`)
		for _, s := range [][2]string{{"Not saved", "[data-notsaved]"}, {"History not saved", "[data-history-unsaved]"}, {"Broken", "[data-broken]"}, {"Result", ".sode__banner-in"}} {
			n := fmt.Sprintf(shown, s[1])
			b.waitFor(s[0]+" shows", `!!`+n)
			b.eval(n + `.scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
			b.smallCheck(v, s[0], n)
		}

		b.smallOpen(v, srv.URL+"/#settings")
		b.waitFor("Settings", `!!document.getElementById('account-profile')`)
		for _, s := range [][2]string{{"My API keys", "#account-keys"}, {"My API clients", "#account-clients"}, {"My profile", "#account-profile"}, {"Copy this browser", "#account-copy"}, {"Export and Import", "#account-transfer"}, {"Manage users", "#users-manage"}} {
			if b.eval(fmt.Sprintf(`(() => { const n = document.querySelector(%q); return !!n && !n.hidden && !n.closest('[hidden]'); })()`, s[1])) != true {
				t.Logf("%s: no %s", v.name, s[0])
				continue
			}
			dialog(v, s[0], click(s[1]))
		}

		if v.phone {
			continue // the phone's list has no Share, Push or Assign
		}
		b.smallOpen(v, srv.URL+"/panels")
		b.waitFor("the panel list", `!!document.querySelector('.sode-ov__item')`)
		b.eval(`document.querySelector('.sode-ov__item').click(); true`)
		b.waitFor("the panel's actions", `!!document.querySelector('[data-act="share"]')`)
		for _, s := range [][2]string{{"Share", "share"}, {"Push", "push"}, {"Assign", "assign"}} {
			if b.eval(`!!document.querySelector('[data-act="`+s[1]+`"]')`) != true {
				t.Logf("%s: no %s", v.name, s[0])
				continue
			}
			dialog(v, s[0], click(`[data-act="`+s[1]+`"]`))
		}
	}
	stopSim()
	for _, v := range views {
		b.smallOpen(v, srv.URL+"/")
		const down = `[...document.querySelectorAll('.sode__down')].find((n) => n.offsetParent || n.getClientRects().length)`
		b.waitFor("Lost link shows", `!!`+down+`?.querySelector('.sode-fix-link')`)
		b.smallCheck(v, "Lost link", down)
	}
	b.check()
}

// A panel page that cannot open keeps its header: the title and the Lock bar are side by side.
func TestChromeNoPanelHereHeader(t *testing.T) {
	b, _, url, _, _ := directoryBrowser(t, 0)
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	views := []smallView{{"desk", 1280, 800, false, "100", "dark"}, {"narrow-320-150", 320, 700, false, "150", "light"}, {"phone-390", 390, 844, true, "100", "dark"}}
	for _, v := range views {
		b.smallOpen(v, url+"/panels/nothere?instance=Hall")
		b.waitFor("the refusal", `!document.getElementById('panel-open-panels').hidden`)
		b.smallCheck(v, "No panel", `document.querySelector('.sode-panels')`)
		if bad := evalText(b, `(() => {
			const who = document.querySelector('.sode-lock__who'), title = document.getElementById('panel-title');
			if (!who.getClientRects().length) return document.documentElement.dataset.layout === 'phone' ? '' : 'no Lock bar';
			const g = document.createRange();
			g.selectNodeContents(title);
			const a = who.getBoundingClientRect(), r = g.getBoundingClientRect();
			return Math.min(a.right, r.right) - Math.max(a.left, r.left) > 0 && Math.min(a.bottom, r.bottom) - Math.max(a.top, r.top) > 0 ? 'the title is over the Lock bar' : '';
		})()`); bad != "" {
			t.Errorf("%s: %s", v.name, bad)
		}
	}
}
