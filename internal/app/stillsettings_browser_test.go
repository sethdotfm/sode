package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The cases of the strict button rule that need more than the page of TestChromeButtonsStayInPlace: Settings with two
// routers, the Lock and the setup wizard.
func stillWindow(b *tab) {
	b.t.Helper()
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
}

func stillSettingsAt(section string) func(stillPage) {
	return func(p stillPage) {
		stillSettings(p)
		p.eval(fmt.Sprintf(`document.querySelector('[data-section=%q]').scrollIntoView({ block: 'start', behavior: 'instant' }); true`, section))
		p.waitFor("the section holds still", `new Promise((r) => { const y = scrollY; setTimeout(() => r(y === scrollY), 200); })`)
	}
}

func stillDialog(open, shows string) func(stillPage) {
	return func(p stillPage) {
		stillSettings(p)
		p.wait(open)
		p.click(open)
		p.wait(shows)
	}
}

// stillAct is pressHoldsStill for a change that is no press on a control. act runs in the page, and each button and
// field in root keeps its place and size. It presses nothing, so a refused value can be checked too.
func (p stillPage) stillAct(what, root, act, until string) {
	p.t.Helper()
	const boxes = `JSON.stringify([...document.querySelectorAll('%s')].flatMap((r) => [...r.querySelectorAll('button, input, select, a.bl-btn')])
		.filter((e) => e.checkVisibility({ visibilityProperty: true })).map((e) => { const r = e.getBoundingClientRect(); return [e.id || e.textContent.trim().slice(0, 30), Math.round(r.left), Math.round(r.top + scrollY), Math.round(r.width), Math.round(r.height)].join(' '); }))`
	// The side list is sticky, so a page that still scrolls to a pick moves it.
	p.waitFor("the page holds still", `new Promise((r) => { const y = scrollY; setTimeout(() => r(y === scrollY), 200); })`)
	was := p.eval(fmt.Sprintf(boxes, root))
	p.eval(act)
	p.waitFor(what, until)
	if now := p.eval(fmt.Sprintf(boxes, root)); now != was {
		p.t.Errorf("%s: a control moved:\n  %v\n  %v", what, was, now)
	}
}

func TestChromeSettingsErrorsMoveNothing(t *testing.T) {
	b := startBrowser(t)
	b.leave.Store(true)
	_, uid := twoNamedRouters(t, b)
	pickRouter(b, uid)
	p := stillPage{tab: b}
	leave := func(id, v string) string {
		return fmt.Sprintf(`(() => { const f = document.getElementById(%q); f.value = %q; f.dispatchEvent(new Event('input', { bubbles: true })); f.dispatchEvent(new FocusEvent('focusout', { bubbles: true })); return true; })()`, id, v)
	}
	has := func(id string) string {
		return fmt.Sprintf(`!!document.getElementById(%q).closest('.sode__rgroup').querySelector('.sode__field-err')?.textContent`, id)
	}
	for _, c := range [][2]string{{"cfg-rt-address", "nohost"}, {"cfg-rt-matrix", "20"}, {"cfg-rt-levels", "0"}, {"cfg-rt-levelWireOffset", "999"}, {"cfg-rt-protectDevice", "99999"}} {
		p.stillAct("the error of "+c[0], "#router-detail", leave(c[0], c[1]), has(c[0]))
		b.shot("err-" + c[0])
	}
	for _, c := range [][2]string{{"cfg-color-1", "cfg-colors-err"}, {"cfg-role-source", "cfg-role-colors-err"}} {
		if b.eval(`!document.getElementById('`+c[0]+`')`) == true {
			t.Errorf("no field %s", c[0])
			continue
		}
		p.stillAct("the error of "+c[0], "#settings-view", leave(c[0], "#zzz"), `document.getElementById('`+c[1]+`').textContent !== ''`)
		b.shot("err-" + c[0])
	}
	// A color that looks like a status gives a warning that names it (hard rule 6), and the box is not refused.
	p.stillAct("the warning of a Role color", "#settings-view", leave("cfg-role-source", "#ff0000"), `document.getElementById('cfg-role-source').closest('.bl-field').querySelector('.sode__colornote').textContent === 'This color looks like a failure.' && !document.getElementById('cfg-role-source').classList.contains('bl-input--invalid')`)
	b.shot("warning")
	b.check()
}

// Settings > Routers with two routers: the tie lines, their filter, Remove… and a second press on Remove.
func TestChromeTwoRoutersButtonsStayInPlace(t *testing.T) {
	b := startBrowser(t)
	b.leave.Store(true)
	_, uid := twoNamedRouters(t, b, func(c *config.Config) {
		c.Routers[0].UID, c.Routers[1].UID = "ra", "rb"
		c.TieLines = []config.TieLine{
			{ID: "t1", Name: "TL 1", From: config.Ref{Router: "ra", N: 49}, To: config.Ref{Router: "rb", N: 11}},
			{ID: "t2", Name: "TL 2", From: config.Ref{Router: "ra", N: 50}, To: config.Ref{Router: "rb", N: 12}},
			{ID: "t3", Name: "TL 3", From: config.Ref{Router: "rb", N: 51}, To: config.Ref{Router: "ra", N: 13}},
		}
	})
	stillWindow(b)
	b.eval(`document.getElementById('tielines-app').scrollIntoView({ block: 'start', behavior: 'instant' }); true`)
	b.waitFor("the tie lines", `document.querySelectorAll('#tielines-list .sode__trow[data-id]').length === 3`)
	b.pressHoldsStill("Tie lines filter", ".sode__pbar:has(#tielines-tools)", `#tielines-tools [data-act="router-rb"]`, `document.querySelector('#tielines-tools [data-act="router-rb"]').getAttribute('aria-pressed') === 'true'`)
	b.eval(`document.querySelector('#tielines-tools [data-act="router-all"]').click(); true`)
	b.pressHoldsStill("Add tie line", ".sode__ptools--top", "#tieline-new", `!document.getElementById('tielines-add-box').hidden`)
	b.pressHoldsStill("Remove with the Add form open", "#tielines-add-box", `#tielines-list [data-id="t1"] [data-act="remove"]`, `!!document.querySelector('#tielines-list .sode__confirm-ok')`)
	b.eval(`document.querySelector('#tielines-add-box .bl-btn--outline')?.click(); true`)

	pickRouter(b, uid)
	b.pressHoldsStill("Remove…", ".sode__rhead", "#router-remove", `document.querySelectorAll('#router-remove-note .bl-btn').length === 2`)
	b.eval(`document.querySelector('#router-remove-note .bl-btn--outline').click(); true`)
	b.pressHoldsStill("Add router", ".sode__rbar", "#router-add", `document.getElementById('router-remove').textContent === 'Cancel'`)
	b.check()
}

// The Add tie line form keeps the room of the Router titles, the match list and the error. It does so in a wide window
// and in one column.
func TestChromeTieLineFormStaysInPlace(t *testing.T) {
	b := startBrowser(t)
	b.leave.Store(true)
	twoNamedRouters(t, b)
	p := stillPage{tab: b}
	const root = `[data-section="tie-lines"]`
	for _, w := range []int{1440, 900} {
		sizeTo(b, w, 900)
		b.eval(`document.getElementById('tieline-new').click(); true`)
		b.waitFor("the form", `document.activeElement?.id === 'tieline-from'`)
		b.eval(`document.getElementById('tielines-app').scrollIntoView({ block: 'start', behavior: 'instant' }); true`)
		b.shot(fmt.Sprintf("empty-%d", w))
		p.stillAct("nothing typed", root, `document.getElementById('tieline-add').click(); true`, `document.querySelector('.sode__tedit-err').textContent === 'Not saved: find the destination.'`)
		b.shot(fmt.Sprintf("error-%d", w))
		for _, c := range [][3]string{{"tieline-from", "3", "Studio A"}, {"tieline-to", "B.5", "Stage 2"}} {
			p.stillAct("the matches of "+c[0], root, tieType+`('`+c[0]+`', '`+c[1]+`')`, `!document.getElementById('`+c[0]+`-menu').hidden`)
			b.shot(fmt.Sprintf("%s-list-%d", c[0], w))
			p.stillAct("the Router title of "+c[0], root, tieEnter+`('`+c[0]+`')`, `document.getElementById('`+c[0]+`-end').textContent === '`+c[2]+`'`)
		}
		b.shot(fmt.Sprintf("filled-%d", w))
		b.eval(`document.getElementById('tieline-cancel').click(); true`)
	}
	b.check()
}

// A second press at the same place does not answer the question that the first one opened, and does after 400 ms.
func TestChromeSecondPressWaits(t *testing.T) {
	b := startBrowser(t)
	b.leave.Store(true)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Users = append(c.Users, mkUser(t, "Bo", "4321"))
		c.Users[0].Role, c.Users[1].Role = config.RoleAdministrator, config.RoleStandard
		c.FilterSets = []config.FilterSet{{ID: "s1", Name: "Cams", Src: "1-20", Sode: true, Ext: true}}
	})
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	p := stillPage{tab: b, url: srv.URL}
	p.home(false)
	p.click("#settings-open")
	signInSettings(b)
	stillFilters(p)
	const del = "#flt-set-del"
	pointAt(b, del)
	xy := b.eval(`(() => { const r = document.querySelector('` + del + `').getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`).([]any)
	press := func(n int) {
		for _, k := range []string{"mousePressed", "mouseReleased"} {
			b.call("Input.dispatchMouseEvent", map[string]any{"type": k, "x": xy[0], "y": xy[1], "button": "left", "clickCount": n})
		}
	}
	press(1)
	press(2)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 600))`)
	if got := b.eval(`document.querySelector('` + del + `').textContent`); got != "Confirm delete" {
		t.Errorf("after a double press the button says %v, want Confirm delete", got)
	}
	press(1)
	b.waitFor("the set is deleted", `![...document.getElementById('flt-set').options].some((o) => o.textContent.includes('Cams'))`)
	b.check()
}

// The Lock with a user who has no PIN: the pad and the name keep their place.
func TestChromeLockPadStaysInPlace(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Users = append(c.Users, config.User{Name: "Cy", Role: config.RoleStandard})
	})
	srv := seamServer(t, a)
	stillWindow(b)
	b.open(srv.URL + "/")
	b.waitFor("the page", `document.documentElement.dataset.conn === 'up'`)
	b.waitFor("Home is open", `!!document.getElementById('lock-chip-signin')?.offsetParent`)
	b.eval(`document.getElementById('lock-chip-signin').click(); true`)
	b.waitFor("the pad", `!!document.querySelector('.sode-lock.is-on #lock-name')`)
	at := func() any {
		return b.eval(`JSON.stringify(['.sode-lock__pad', '#lock-name', '.sode-lock__msg'].map((s) => { const r = document.querySelector(s).getBoundingClientRect(); return [r.left, r.top, r.width, r.height].map(Math.round); }))`)
	}
	b.eval(`new Promise((r) => setTimeout(() => r(true), 1500))`) // the frame grows and the site name flies in
	was := at()
	b.eval(`(() => { const i = document.getElementById('lock-name'); i.focus(); i.value = ''; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.call("Input.insertText", map[string]any{"text": "Cy"})
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the Lock goes", `!document.querySelector('.sode-lock.is-on')`)
	if now := at(); now != was {
		t.Errorf("the pad moved as the Lock went: %v, was %v", now, was)
	}
	b.check()
}

// Next keeps its place on each step of the setup wizard.
func TestChromeSetupFootStaysInPlace(t *testing.T) {
	b := startBrowser(t)
	a := setupApp(t)
	srv := seamServer(t, a)
	stillWindow(b)
	b.open(srv.URL + "/")
	b.waitFor("the wizard", `!document.getElementById('setup').hidden && document.documentElement.hasAttribute('data-sode-setup') && document.fonts.status === 'loaded'`)
	set := func(id, v string) { typeField(b, id, v) }
	set("setup-name", "Ada")
	set("setup-pin", "2468")
	set("setup-pin2", "2468")
	at := func() string {
		return fmt.Sprint(b.eval(`(() => { const r = document.getElementById('setup-next').getBoundingClientRect(); return [r.right, r.top].map(Math.round).join(); })()`))
	}
	b.eval(`new Promise((r) => setTimeout(() => r(true), 500))`)
	was := at()
	for i := 0; i < 2; i++ {
		b.shot(fmt.Sprintf("setup-%d", i))
		title := b.eval(`document.getElementById('setup-title').textContent`)
		b.waitFor("Next is on", `!document.getElementById('setup-next').disabled`)
		b.eval(`document.getElementById('setup-next').click(); true`)
		if title == "Router setup" {
			// No router answers here, so Next asks first.
			b.waitFor("Next asks", `/^The router does not answer/.test(document.getElementById('setup-err').textContent)`)
			if now := at(); now != was {
				t.Errorf("the question moved the footer to %s, was %s", now, was)
			}
			b.eval(`document.getElementById('setup-next').click(); true`)
		}
		b.waitFor(fmt.Sprintf("the step after %v", title), fmt.Sprintf(`document.getElementById('setup-title').textContent !== %q`, title))
		if now := at(); now != was {
			t.Errorf("after %v the footer is at %s, was %s", title, now, was)
		}
	}
	b.check()
}

// Settings, the bar and the dialogs that Settings opens, on one router.
func TestChromeSettingsDialogsStayInPlace(t *testing.T) {
	stillRun(t, []stillCase{
		{"Bar icons, open Settings", func(p stillPage) { p.home(false) }, "#home-bar .sode-bar__tools", "#settings-open", `document.documentElement.dataset.view === 'settings'`},
		{"Save for me", stillSettingsAt("this-browser"), "#settings-view", "#my-default-theme", `document.getElementById('my-default-theme').disabled`},
		{"Clear mine", stillSettingsAt("this-browser"), "#settings-view", "#my-default-clear-theme", `document.getElementById('my-default-clear-theme').disabled`},
		{"Clear History, Cancel", func(p stillPage) {
			stillSettings(p)
			p.click("#clear-history")
			p.wait("#clear-step2")
		}, "#settings-view .sode__savebar", "#clear-step2 .bl-btn--outline", `document.getElementById('clear-step2').hidden`},
		{"Settings contents list, a topic", stillSettings, "#settings-toc", `.sode__toc-topic[data-topic="server"]`, `document.querySelector('.sode__toc-topic[data-topic="server"]').getAttribute('aria-expanded') === 'true'`},
		{"Phone Settings Exit with unsaved edits", func(p stillPage) {
			stillSettings(p)
			p.eval(`(() => { const f = document.getElementById('cfg-hidden'); f.value += '1'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
			p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 375, "height": 812, "deviceScaleFactor": 1, "mobile": true})
			p.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
			p.waitFor("the phone layout", `document.documentElement.dataset.layout === 'phone'`)
			p.wait("#settings-exit")
		}, ".sode__savebar", "#settings-exit", `!document.getElementById('settings-unsaved').hidden`},
		{"My API keys, a wrong PIN", stillDialog("#account-keys", ".sode__keys-dlg #mykey-name"), ".sode__keys-dlg:has(#mykey-name)", ".sode__keys-dlg:has(#mykey-name) .sode-foot > :last-child", `!document.querySelector(".sode__keys-dlg:has(#mykey-name) .sode__keys-note").hasAttribute("data-slot-off")`},
		{"My API keys, the Assistant switch", stillDialog("#account-keys", ".sode__keys-dlg #mykey-name"), ".sode__keys-dlg:has(#mykey-name)", "#mykey-assistant", `document.getElementById("mykey-assistant").checked`},
		{"My API keys, Copy the command", func(p stillPage) {
			stillDialog("#account-keys", ".sode__keys-dlg #mykey-name")(p)
			p.click("#mykey-assistant")
			p.wait("#mykey-command-copy")
		}, ".sode__keys-dlg:has(#mykey-name)", "#mykey-command-copy", `/^Cop(y|ied)/.test(document.querySelector("#mykey-assistant-scopes [role=status]").textContent)`},
		{"My API clients, no name", stillDialog("#account-clients", ".sode__keys-dlg #myclient-name"), ".sode__keys-dlg:has(#myclient-name)", ".sode__keys-dlg:has(#myclient-name) .sode__keys-new .bl-btn", `true`},
		{"Change my PIN, a short PIN", func(p stillPage) {
			stillDialog("#account-pin", "#sode-pin-new")(p)
			typeField(p.tab, "sode-pin-new", "12")
		}, ".sode-lock__pin-dlg", ".sode-lock__pin-dlg [type=submit]", `document.querySelector('#sode-pin-form > .bl-note--error')?.textContent !== ''`},
		{"Copy this browser, Keep", stillDialog("#account-copy", "#rv-keep"), ".bl-modal:has(#rv-keep) .sode-foot", "#rv-keep", `document.querySelector('.sode__review-apply').textContent === (document.getElementById('rv-keep').checked ? 'Copy' : 'Move')`},
		{"Export, a category", func(p stillPage) {
			stillDialog("#account-transfer", "#own-xi-export")(p)
			p.waitFor("the size", `/\d/.test(document.getElementById('own-xi-export').textContent)`)
		}, ".bl-modal:has(#own-xi-export) .sode-foot", ".bl-modal:has(#own-xi-export) .sode__xi-cats input[type=checkbox]", `true`},
		{"Export, what the file does not hold", func(p stillPage) {
			stillDialog("#account-transfer", "#own-xi-export")(p)
			p.waitFor("the size", `/\d/.test(document.getElementById('own-xi-export').textContent)`)
			p.eval(`(() => {
				HTMLAnchorElement.prototype.click = () => {};
				const live = window.fetch;
				window.fetch = (u, o) => !/export$/.test(u) ? live(u, o) : Promise.resolve(new Response('x', { headers: {
					'X-Sode-Left-Out': encodeURIComponent('12 images are not in the file, since Sode cannot read them: panel Étage, panel Main studio, icon Star and 9 more') } }));
				return true;
			})()`)
		}, ".bl-modal:has(#own-xi-export)", "#own-xi-export", `/12 images.*Étage.*9 more\.$/.test(document.getElementById('own-xi-note').textContent)`},
	})
}
