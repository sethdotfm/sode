package app

import "testing"

// The one page header of /panels, the editor, the Live Editor and /log (panelsbar.js). It checks the links in order,
// Home and the status. The header is the kit's app toolbar across the window. The site name is first, the Lock bar is in
// it, and the status is at its end, on one line. A long site name is cut and puts nothing off the screen. It also checks the
// editor's unsaved-edits rule and the phone rows.
func TestChromePanelsTopBar(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"}}`)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})

	links := `window.links = (root) => [...root.querySelectorAll('a.bl-btn--icon, .bl-divider--vertical, #ed-live-screen')].filter((n) => !n.classList.contains('sode-gridpanel__whorule')).map((n) =>
		n.matches('.bl-divider--vertical') ? '|' : n.id === 'ed-live-screen' ? 'screen' : n.getAttribute('href') + ':' + (n.querySelector('use')?.getAttribute('href') || 'logo')).join(' ');
		window.noBack = () => !document.body.textContent.includes('Back to Sode');
		// The kit toolbar's end padding: the status ends at the header's content edge.
		window.inEnd = (head) => head.getBoundingClientRect().right - parseFloat(getComputedStyle(head).paddingRight);
		// The header runs across the window; the title is first and the Lock bar is in the header after it.
		window.lined = (head) => {
			const r = (n) => n.getBoundingClientRect(), mid = (n) => r(n).top + r(n).height / 2;
			const lock = head.querySelector(':scope > .sode-lock__who .sode-lock__who-slot'), title = head.querySelector('.sode-panels__title'), conn = head.querySelector(':scope > .sode__conn');
			return !!lock && [lock, title, conn].every((n) => Math.abs(mid(n) - mid(head)) < 2) && r(lock).left >= r(title).right
				&& Math.abs(r(head).left) < 1.5 && Math.abs(r(head).right - innerWidth) < 1.5 && Math.abs(r(conn).right - inEnd(head)) < 1.5;
		};
		// The Lock bar scrolls with the header: after a scroll it keeps its offset to the bar's first button.
		window.sticks = () => {
			const pad = document.body.appendChild(Object.assign(document.createElement('div'), { style: 'height: 3000px' }));
			const first = document.querySelector('.sode-bar .sode-bar__tools > *'), lock = document.querySelector('.sode-lock__who-slot');
			const off = () => lock.getBoundingClientRect().top - first.getBoundingClientRect().top;
			const before = off();
			window.scrollTo({ left: 0, top: 400, behavior: 'instant' });
			const ok = window.scrollY === 400 && first.getBoundingClientRect().top < 0 && Math.abs(off() - before) < 1;
			window.scrollTo({ left: 0, top: 0, behavior: 'instant' });
			pad.remove();
			return ok;
		}; true`
	b.open(srv.URL + "/panels")
	signInOnPad(b)
	b.waitFor("the lock goes", `!document.documentElement.dataset.sodeLock`)
	b.eval(links)
	b.waitFor("/panels has Home and Settings, and the status at the right", `(() => {
		const head = document.querySelector('.sode-panels__head'), conn = head.querySelector(':scope > .sode__conn');
		return links(head) === './:#bl-i-house panels:logo ./#settings:#bl-i-settings docs/buttons-panels.html#make:#bl-i-book-open' && noBack() && !!conn && conn.getBoundingClientRect().right > inEnd(head) - 2
			&& /^Sode \((Alt\+Shift\+|⌥⇧)h\)$/.test(document.querySelector('.sode-bar__home').dataset.sodeTip) && document.querySelector('.sode-bar__home').getAttribute('aria-keyshortcuts') === 'Alt+Shift+H';
	})()`)
	b.waitFor("the site name, the Lock bar and the status are on one line of a header across the window", `lined(document.querySelector('.sode-panels__head'))`)
	b.waitFor("on /panels the Lock bar scrolls with the header", `sticks()`)
	b.eval(`document.querySelector('.sode-panels__title .sode-bar__site').textContent = 'SodeExtremev2222222222'.repeat(8); true`)
	b.waitFor("a long site name is cut, and the header wraps with every part on the screen", `(() => {
		const head = document.querySelector('.sode-panels__head'), name = head.querySelector('.sode-bar__name');
		return name.scrollWidth > name.clientWidth && [...head.children].every((n) => n.getBoundingClientRect().right <= innerWidth + 0.5) && document.documentElement.scrollWidth <= innerWidth;
	})()`)
	b.shot("panels")
	b.eval(`document.querySelector('.sode-bar__home').click(); true`)
	b.waitFor("Home opens Sode", `location.pathname === '/'`)
	b.eval(links)
	b.waitFor("on Home the Lock bar scrolls with the header", `!document.querySelector('.sode-lock__who').hidden && sticks()`)

	b.open(srv.URL + "/panels/editor?panel=" + id)
	b.waitFor("the lists show", `!!document.getElementById('ed-sources-col')?.offsetParent`)
	b.eval(links)
	b.waitFor("the editor has Home, Panels and Settings", `links(document.querySelector('.sode-ed > .sode-panels__head')) === './:#bl-i-house panels:logo ./#settings:#bl-i-settings docs/buttons-panels.html#cells:#bl-i-book-open' && noBack()`)
	b.shot("editor")
	b.eval(`{ const n = document.getElementById('ed-name'); n.value = 'Studio grid 2'; n.dispatchEvent(new Event('input', { bubbles: true })); } true`)
	b.waitFor("an unsaved edit", `!document.getElementById('ed-save').disabled`)
	b.eval(`window.stays = 1; document.querySelector('.sode-ed .sode-bar__home').click(); true`)
	b.waitFor("Home with an unsaved edit asks and stays", `window.stays === 1 && location.pathname.endsWith('/editor') && !!document.getElementById('ed-leave')`)
	b.eval(`document.getElementById('ed-leave-drop').click(); true`)
	b.waitFor("Discard and exit opens Sode", `location.pathname === '/'`)

	b.open(srv.URL + "/panels/editor?panel=" + id)
	b.waitFor("the lists show", `!!document.getElementById('ed-sources-col')?.offsetParent`)
	b.eval(links + `; document.getElementById('ed-live').click(); true`)
	b.waitFor("the Live Editor keeps the page header: Home, Panels, Settings, a rule, Full screen, and the run has no header row", `(() => {
		const head = document.querySelector('.sode-ed > .sode-panels__head'), bar = document.getElementById('ed-live-bar');
		if (!head?.getClientRects().length || !bar) return false;
		const r = head.getBoundingClientRect(), b = bar.getBoundingClientRect();
		return links(head) === './:#bl-i-house panels:logo ./#settings:#bl-i-settings docs/buttons-panels.html#cells:#bl-i-book-open | screen' && b.top >= r.bottom && r.top < 40 && lined(head)
			&& !document.querySelector('#ed-live-view .sode-gridpanel__headrow') && !document.querySelector('#ed-live-view .sode__conn') && !!head.querySelector(':scope > .sode-gridpanel__slot');
	})()`)
	b.shot("live")
	b.eval(`document.querySelector('#ed-sources-list li[data-id="3"] [data-act="pin"]').click(); true`)
	b.waitFor("an unsaved edit in the Live Editor", `!document.getElementById('ed-live-save').hidden`)
	b.eval(`window.stays = 1; document.querySelector('.sode-ed > .sode-bar .sode-bar__panels').click(); true`)
	b.waitFor("Panels with an unsaved edit asks in the Live Editor and stays", `window.stays === 1 && !document.getElementById('ed-live-view').hidden && !!document.getElementById('ed-leave')`)
	b.shot("live-leave")
	b.eval(`document.getElementById('ed-leave-stay').click(); true`)
	b.waitFor("Keep editing keeps the run and the edit", `!document.getElementById('ed-leave') && !document.getElementById('ed-live-view').hidden && !document.getElementById('ed-live-save').hidden`)
	b.eval(`document.querySelector('.sode-ed > .sode-bar .sode-bar__panels').click(); document.getElementById('ed-leave-drop').click(); true`)
	b.waitFor("Discard and exit opens /panels", `location.pathname === '/panels'`)

	b.open(srv.URL + "/log")
	b.eval(links)
	b.waitFor("/log has the same header: Home and Settings, Inbox and the status at the right, on one line", `(() => {
		const head = document.querySelector('.sode-log__head');
		return head.classList.contains('sode-bar') && links(head) === './:#bl-i-house panels:logo ./#settings:#bl-i-settings docs/logs.html#log:#bl-i-book-open' && noBack() && !!head.querySelector('[data-inbox-button]') && lined(head);
	})()`)
	b.waitFor("on /log the Lock bar scrolls with the header", `sticks()`)
	b.shot("log")

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/panels")
	b.waitFor("the phone layout", `document.documentElement.dataset.layout === 'phone'`)
	b.waitFor("the phone bar is the title on its own row, then the icons and the status under it, with the status words and no side scroll", `(() => {
		const head = document.querySelector('.sode-panels__head'), title = head.querySelector('.sode-panels__title'), tools = [...head.querySelectorAll('.sode-bar__tools > a')], conn = head.querySelector('.sode__conn');
		const mid = (n) => { const r = n.getBoundingClientRect(); return r.top + r.height / 2; };
		const dots = [...head.querySelectorAll('.sode__conn .sode__state')].filter((d) => d.getClientRects().length);
		const words = [...head.querySelectorAll('.sode__conn .bl-status > :not(.sode__state)')].filter((n) => n.getClientRects().length).map((n) => n.textContent);
		return !!title && tools.length > 0 && title.getClientRects().length > 0 && mid(title) < mid(tools[0]) - 8 && tools.every((n) => Math.abs(mid(n) - mid(tools[0])) < 12) && mid(conn) >= mid(tools[0]) - 12
			&& dots.length === 2 && words.join() === 'Server,Router' && [...head.children].every((n) => n.getBoundingClientRect().right <= innerWidth + 0.5)
			&& document.documentElement.scrollWidth <= innerWidth && head.getBoundingClientRect().right <= innerWidth;
	})()`)
	b.shot("phone")
	b.check()
}

// The icons of the page header have one place and the kit's height on every page, and the open page's icon is marked.
// On Home the icon of Home leaves Settings.
func TestChromeBarIconsHaveOnePlace(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, `{"name":"Studio","rows":2,"cols":4,"cells":[{"r":1,"c":1,"kind":"source","n":1}]}`)
	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/panels")
	signInOnPad(b)
	b.waitFor("the lock goes", `!document.documentElement.dataset.sodeLock`)
	const tools = `[...document.querySelectorAll('.sode-bar__tools > *')]`
	const places = `JSON.stringify(` + tools + `.map((n) => { const r = n.getBoundingClientRect(); return [n.getAttribute('aria-label'), r.left, r.width, r.height]; }))`
	want := ""
	for _, p := range []struct{ at, path, ready, current, title string }{
		{"Panels", "/panels", "true", "Panels", "Sode Panels"},
		{"Home", "/", "document.documentElement.dataset.conn === 'up'", "Sode", "Sode"},
		{"Settings", "/#settings", "document.documentElement.dataset.view === 'settings'", "Settings", "Sode Settings"},
		{"the editor", "/panels/editor?panel=" + id, "!!document.querySelector('.sode-ed__sq')", "", "Sode Panel Editor"},
		{"the Log", "/log", "true", "", "Sode Communication Log"},
	} {
		b.open(srv.URL + p.path)
		b.waitFor(p.at, `!!document.querySelector('.sode-bar .sode-lock__who')?.offsetWidth && `+tools+`.length === 5 && document.fonts.status === 'loaded' && `+p.ready)
		b.waitFor(p.at+": the icon of the open page is marked", tools+`.filter((n) => n.getAttribute('aria-current') === 'page').map((n) => n.getAttribute('aria-label')).join() === '`+p.current+`'`)
		b.waitFor(p.at+": the title", `document.querySelector('.sode-bar .sode-bar__name').textContent === '`+p.title+`'`)
		if p.at != "Home" { // its large name is over the boxes
			b.noClip(p.at+": the title", ".sode-bar .sode-bar__name")
		}
		got := b.eval(places).(string)
		if want == "" {
			want = got
			b.waitFor("each button is 36 px high", tools+`.every((n) => n.getBoundingClientRect().height === 36)`)
		} else if got != want {
			t.Errorf("%s: icons at %s, want %s", p.at, got, want)
		}
	}
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings", `document.documentElement.dataset.view === 'settings'`)
	b.eval(`window.here = 1; document.querySelector('.sode-bar__home').click(); true`)
	b.waitFor("Home leaves Settings in the same page", `window.here === 1 && !document.documentElement.dataset.view && document.activeElement?.id === 'src'`)
	b.open(srv.URL + "/panels/" + id)
	b.waitFor("the panel", `!!document.querySelector('.sode-panel__cell')`)
	b.waitFor("a Buttons panel's header buttons are 36 px high too", `(() => {
		const n = [...document.querySelectorAll('.sode-panels__head :is(a, button)')].filter((x) => x.getClientRects().length && !x.closest('#panel-instance'));
		return n.length >= 4 && n.every((x) => x.getBoundingClientRect().height === 36);
	})()`)
	b.check()
}

// The bar's title off Home (panelsbar.js barTitle, bar.css): the kit's toolbar title, the site name, a space and the
// page name. It is the bar's first part, at its start, as on Home (the kit's toolbar). A long name is cut and never runs
// under a button. The Lock flies its site name from the title's site name, and on /log it fades.
func TestChromeBarTitleFirst(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"}}`)
	size := func(w int) {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	}
	size(1440)
	helpers := `window.r = (n) => n.getBoundingClientRect();
		window.head = () => document.querySelector('.sode-bar');
		window.title = () => head().querySelector('.sode-panels__title');
		window.mid = (n) => r(n).left + r(n).width / 2;
		// The title is the bar's first part, on its start padding edge.
		window.first = () => head().firstElementChild === title() && Math.abs(r(title()).left - r(head()).left - parseFloat(getComputedStyle(head()).paddingLeft)) < 1;
		// The title clears every part beside it (a part on another row of the wrapped bar clears it too).
		window.clear = () => {
			const t = r(title()), parts = [...head().children].filter((n) => n !== title() && !n.matches('[class*="__spacer"]') && n.getClientRects().length && r(n).width > 0);
			return parts.every((n) => r(n).right <= t.left || r(n).left >= t.right || r(n).bottom <= t.top || r(n).top >= t.bottom);
		};
		window.named = (site, page) => {
			const t = title(), s = t.querySelector('.sode-bar__site'), p = t.querySelector('.sode-bar__page');
			return t.textContent === site + ' ' + page && t.querySelector('[data-sode-tip]').dataset.sodeTip === site + ' ' + page && s.textContent === site && p.textContent === page;
		};
		window.frames = null;
		// from (a selector) is measured as the Lock measures it: the header can still move after the page shows.
		window.watchBrand = (from) => {
			const brand = document.querySelector('.sode-lock__brand'), run = brand.animate;
			window.frames = null;
			brand.animate = function (f, o) { if (!window.frames) window.frames = { f, at: r(brand), from: from && r(document.querySelector(from)) }; return run.call(this, f, o); };
			return true;
		};
		window.lockNow = () => import('./core.js').then((m) => { m.emit('localLock'); return true; });
		true`
	unlock := func(what string) {
		t.Helper()
		b.waitFor(what+": the held pad", `!!document.querySelector('.sode-lock.is-on') && !!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
		for _, d := range "1234" {
			b.eval(`document.querySelector('.sode-lock__key[data-key="` + string(d) + `"]').click()`)
		}
		b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]')?.offsetParent && document.querySelector('.sode-lock__key[data-key="enter"]').click(); true`)
		b.waitFor(what+": the Lock ends", `!document.documentElement.dataset.sodeLock && !document.querySelector('.sode-lock.is-on')`)
	}
	// The Lock's way in starts at from (a selector): at its centre and its scale. On a panel page the Lock bar and the
	// fonts move the title for a moment after its name shows. So the check reads from when the flight starts.
	fliesFrom := func(what, from string) {
		t.Helper()
		b.waitFor(what+": the Lock is built", `!!document.querySelector('.sode-lock__brand')`)
		b.eval(`watchBrand('` + from + `')`)
		b.eval(`lockNow()`)
		b.waitFor(what+": the Lock flies its site name from "+from, `(() => {
			if (!frames) return false;
			const m = /translate\(([-\d.e]+)px, ([-\d.e]+)px\) scale\(([-\d.e]+)\)/.exec(frames.f[0].transform || ''), at = frames.at, from = frames.from;
			return !!m && Math.abs(+m[1] - (from.left + from.width / 2 - (at.left + at.width / 2))) < 2 && Math.abs(+m[3] - from.width / at.width) < 0.02;
		})()`)
		unlock(what)
	}

	b.open(srv.URL + "/panels")
	signInOnPad(b)
	b.waitFor("the lock goes", `!document.documentElement.dataset.sodeLock`)
	b.eval(helpers)
	b.waitFor("/panels: the site name, a space and Panels, first in the bar and clear of its buttons", `named('Sode', 'Panels') && document.title === 'Sode Panels' && first() && clear()`)
	b.eval(`title().querySelector('.sode-bar__site').textContent = 'Sode Studio West Gallery'.repeat(8); true`)
	b.waitFor("a long name is cut with an ellipsis, clear of the buttons", `(() => {
		const n = title().querySelector('.sode-bar__name');
		return n.scrollWidth > n.clientWidth && first() && clear();
	})()`)
	size(800)
	b.waitFor("a narrow window keeps the cut title first, clear of the buttons", `first() && clear()`)
	size(1440)
	b.open(srv.URL + "/panels")
	b.eval(helpers)
	b.waitFor("the title shows again", `first() && named('Sode', 'Panels')`)
	fliesFrom("/panels", ".sode-bar__site")

	b.open(srv.URL + "/panels/editor?panel=" + id)
	b.waitFor("the lists show", `!!document.getElementById('ed-sources-col')?.offsetParent`)
	b.eval(helpers)
	b.waitFor("the editor: Panel Editor first", `named('Sode', 'Panel Editor') && first() && clear()`)

	b.open(srv.URL + "/log")
	b.eval(helpers)
	b.waitFor("/log: Communication Log first", `named('Sode', 'Communication Log') && document.title === 'Sode Communication Log' && first() && clear() && !!document.querySelector('.sode-lock__brand')`)
	b.eval(`watchBrand()`)
	b.eval(`lockNow()`)
	b.waitFor("/log: the Lock's site name fades in, with no flight", `!!frames && frames.f.every((k) => !k.transform)`)
	unlock("/log")

	// A panel page keeps its own header: the panel's name at the left, where the Lock flies from.
	b.open(srv.URL + "/panels/" + id)
	b.waitFor("the panel page shows the panel's name", `document.getElementById('panel-title')?.textContent === 'Studio grid'`)
	b.eval(helpers)
	fliesFrom("/panels/<id>", "#panel-title")
	b.check()
}
