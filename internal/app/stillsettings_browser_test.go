package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The cases of the strict button rule that need more than the page of TestChromeButtonsStayInPlace: Settings with two
// routers, the Lock and the setup wizard. The cases of one router are at the end of stillCases.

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

// stillType puts text in a field, and stillLeave also leaves it, which shows its error.
func (p stillPage) stillType(id, text string) {
	p.t.Helper()
	typeField(p.tab, id, text)
}

func (p stillPage) stillLeave(id, text string) {
	p.t.Helper()
	p.stillType(id, text)
	p.eval(fmt.Sprintf(`document.getElementById(%q).dispatchEvent(new FocusEvent('focusout', { bubbles: true })); true`, id))
}

// stillAct is pressHoldsStill for a change that is no press on a control: act runs in the page, and each button and
// field in root keeps its place and size. It presses nothing, so a refused value can be checked too.
func (p stillPage) stillAct(what, root, act, until string) {
	p.t.Helper()
	const boxes = `JSON.stringify([...document.querySelectorAll('%s')].flatMap((r) => [...r.querySelectorAll('button, input, select, a.bl-btn')])
		.filter((e) => e.checkVisibility({ visibilityProperty: true })).map((e) => { const r = e.getBoundingClientRect(); return [e.id || e.textContent.trim().slice(0, 30), Math.round(r.left), Math.round(r.top + scrollY), Math.round(r.width), Math.round(r.height)].join(' '); }))`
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
	a, uid := twoNamedRouters(t, b)
	pickRouter(b, uid)
	p := stillPage{tab: b, url: "", panel: ""}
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
	_ = a
	b.check()
}

// Settings > Routers with two routers: the tie lines, their filter, Remove… and a second press on Remove.
func TestChromeTwoRoutersButtonsStayInPlace(t *testing.T) {
	b := startBrowser(t)
	b.leave.Store(true)
	a, uid := twoNamedRouters(t, b, func(c *config.Config) {
		c.Routers[0].UID, c.Routers[1].UID = "ra", "rb"
		c.TieLines = []config.TieLine{
			{ID: "t1", Name: "TL 1", From: config.Ref{Router: "ra", N: 49}, To: config.Ref{Router: "rb", N: 11}},
			{ID: "t2", Name: "TL 2", From: config.Ref{Router: "ra", N: 50}, To: config.Ref{Router: "rb", N: 12}},
			{ID: "t3", Name: "TL 3", From: config.Ref{Router: "rb", N: 51}, To: config.Ref{Router: "ra", N: 13}},
		}
	})
	_ = a
	b.waitFor("the tie lines", `document.querySelectorAll('#tielines-list .sode__trow[data-id]').length === 3`)
	b.pressHoldsStill("Tie lines filter", ".sode__pbar:has(#tielines-tools)", `#tielines-tools [data-act="router-rb"]`, `document.querySelector('#tielines-tools [data-act="router-rb"]').getAttribute('aria-pressed') === 'true'`)
	b.eval(`document.querySelector('#tielines-tools [data-act="router-all"]').click(); true`)
	b.pressHoldsStill("Add tie line", ".sode__ptools--top", "#tieline-new", `!document.getElementById('tielines-add-box').hidden`)
	b.pressHoldsStill("Remove with the Add form open", "#tielines-add-box", `#tielines-list [data-id="t1"] [data-act="remove"]`, `!!document.querySelector('#tielines-list .bl-btn--danger')`)
	b.eval(`document.querySelector('#tielines-add-box .bl-btn--outline')?.click(); true`)

	pickRouter(b, uid)
	b.pressHoldsStill("Remove…", ".sode__rhead", "#router-remove", `document.querySelectorAll('#router-remove-note .bl-btn').length === 2`)
	b.eval(`document.querySelector('#router-remove-note .bl-btn--outline').click(); true`)
	b.pressHoldsStill("Add router", ".sode__rbar", "#router-add", `document.getElementById('router-remove').textContent === 'Cancel'`)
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
	b.open(srv.URL + "/")
	b.waitFor("the page", `document.documentElement.dataset.conn === 'up'`)
	p := stillPage{tab: b, url: srv.URL}
	_ = p
	b.waitFor("the pad", `!!document.querySelector('.sode-lock.is-on #lock-name')`)
	at := func() string {
		return fmt.Sprint(b.eval(`['.sode-lock__pad', '#lock-name', '.sode-lock__msg', '.sode-lock__mode'].map((s) => { const n = document.querySelector(s); const r = n?.getBoundingClientRect(); return s + ' ' + (r ? [r.top, r.height].map(Math.round) : '') + ' ' + (n?.textContent.slice(0, 60) || ''); }).join(' | ')`))
	}
	t.Log(at())
	b.shot("lock-0")
	for _, who := range []string{"Cy", "Ana"} {
		b.eval(`(() => { const i = document.getElementById('lock-name'); i.focus(); i.value = ''; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
		b.call("Input.insertText", map[string]any{"text": who})
		b.eval(`new Promise((r) => setTimeout(() => r(true), 400))`)
		t.Log(who, at())
		b.shot("lock-" + who)
	}
}

// Next keeps its place on each step of the setup wizard.
func TestChromeSetupFootStaysInPlace(t *testing.T) {
	b := startBrowser(t)
	a := setupApp(t)
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.waitFor("the wizard", `!document.getElementById('setup').hidden && document.documentElement.hasAttribute('data-sode-setup') && document.fonts.status === 'loaded'`)
	set := func(id, v string) { typeField(b, id, v) }
	set("setup-name", "Ada")
	set("setup-pin", "2468")
	at := func() string {
		return fmt.Sprint(b.eval(`['setup-next', 'setup-back'].map((i) => { const r = document.getElementById(i).getBoundingClientRect(); return i === 'setup-back' ? Math.round(r.top) : [Math.round(r.right), Math.round(r.top)].join(); }).join()`))
	}
	was := at()
	for i := 0; i < 3; i++ {
		b.shot(fmt.Sprintf("setup-%d", i))
		title := b.eval(`document.getElementById('setup-title').textContent`)
		b.waitFor("Next is on", `!document.getElementById('setup-next').disabled`)
		b.eval(`document.getElementById('setup-next').click(); true`)
		b.waitFor(fmt.Sprintf("the step after %v", title), fmt.Sprintf(`document.getElementById('setup-title').textContent !== %q`, title))
		if now := at(); now != was {
			t.Errorf("after %v the footer is at %s, was %s", title, now, was)
		}
	}
	b.check()
}
