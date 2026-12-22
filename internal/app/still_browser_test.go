package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The strict owner rule in AGENTS.md: a press never changes the shape or place of a button or field.
// How to add a case: docs/agents/browser-checks.md, "Buttons stay in place".

// stillLists are the lists, the only parts the rule leaves out. The [data-still-list] marker is for a list that has no
// class of its own. A button beside a list is not in it: never add a dialog, a toolbar or a footer here.
var stillLists = []string{
	"[role=listbox]", "[role=menu]", "[data-still-list]",
	"#history", "#m-recent-list", ".sode__sets-run", ".sode__staged-list",
	".sode__under",      // the routes under the patch boxes
	".sode__filters-ed", // the rules in the Filters dialog

}

// stillJS starts window.__still, a record of each button and field shown in root. It measures them again in every
// frame, so it also sees a shift that lasts only while a Save loads. A control that the page draws again counts as the same one when
// it has the same id, or the same tag and name.
const stillJS = `((rootSel, pressSel, lists) => {
	// No root: the press opens the next step, so only the place under the pointer counts.
	const root = rootSel ? document.querySelector(rootSel) : null, press = document.querySelector(pressSel);
	if (rootSel && !root) return 'no root ' + rootSel;
	if (!press) return 'no control ' + pressSel;
	const CONTROLS = 'button, input, select, textarea, a.bl-btn, [role=button], [role=switch], [role=tab]';
	const shown = (e) => e.isConnected && e.getClientRects().length > 0 && e.checkVisibility({ visibilityProperty: true });
	const text = (e) => (e.getAttribute('aria-label') || (e.id && document.querySelector('label[for="' + e.id + '"]')?.textContent) || e.textContent || e.placeholder || '').trim().replace(/\s+/g, ' ').slice(0, 40);
	const name = (e) => (e.tagName.toLowerCase() + (e.id ? '#' + e.id : '')) + ' "' + text(e) + '"';
	const rect = (e) => { const r = e.getBoundingClientRect(); return [r.left, r.top, r.width, r.height]; };
	const all = () => [...(root?.querySelectorAll(CONTROLS) || [])].filter((e) => shown(e) && !lists.some((l) => e.closest(l)));
	const seen = all().map((e) => ({ e, tag: e.tagName, id: e.id, text: text(e), name: name(e), at: rect(e), bad: null }));
	if (!shown(press)) return pressSel + ' is not shown';
	if (root && !seen.length) return rootSel + ' has no controls';
	const off = (a, b) => a.some((v, i) => Math.abs(v - b[i]) > ` + "%g" + `);
	const fmt = (r) => r.map((v) => v.toFixed(1)).join(', ');
	const now = (s) => {
		if (s.e.isConnected) return s.e;
		const next = all().filter((e) => !seen.some((x) => x.e === e)).find((e) => (s.id ? e.id === s.id : e.tagName === s.tag && text(e) === s.text));
		return next ? (s.e = next) : null;
	};
	const w = { on: true, open: true, last: '', same: 0, frames: 0 };
	const look = () => {
		if (!w.on) return;
		w.open = !root || shown(root);
		if (!w.open) return;
		const at = [];
		for (const s of seen) {
			const e = now(s);
			const r = e && shown(e) ? rect(e) : null;
			at.push(r ? fmt(r) : '');
			if (r && !off(s.at, r)) continue;
			// The worst one is what a person sees: gone beats moved.
			if (!s.bad || !r) s.bad = r ? 'moved from [' + fmt(s.at) + '] to [' + fmt(r) + ']' : 'at [' + fmt(s.at) + '] disappeared';
		}
		const key = at.join('|');
		w.same = key === w.last ? w.same + 1 : 0;
		w.last = key;
		w.frames++;
	};
	const loop = () => { look(); if (w.on) requestAnimationFrame(loop); };
	// Under the pointer afterwards: a Take or a Delete that is not the control just pressed. A lockout makes it safe.
	w.under = (x, y) => {
		const e = document.elementFromPoint(x, y)?.closest(CONTROLS);
		if (!e || e === press || e.disabled) return '';
		return e.matches('.bl-btn--commit, .bl-btn--danger, [data-commit]') ? name(e) + ' is under the pointer after the press' : '';
	};
	w.stop = () => { look(); w.on = false; return seen.filter((s) => s.bad).map((s) => s.name + ' ' + s.bad); };
	w.count = seen.length;
	window.__still = w;
	loop();
	return '';
})`

const stillTol = 0.5

// stillErr presses the control press with the real mouse. It gives each button or field in root that moved, changed size
// or disappeared while root stayed open. until is the page's answer to the press; after it, the page must hold
// still. When the press closes root, only the place under the pointer counts.
func (b *tab) stillErr(root, press, until string) []string {
	b.t.Helper()
	b.eval(fmt.Sprintf(`document.querySelector(%q)?.scrollIntoView({ block: 'nearest', behavior: 'instant' }); true`, press))
	pointAt(b, press)
	b.stillBoxes(press)
	xy := b.eval(fmt.Sprintf(`(() => { const r = document.querySelector(%q).getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`, press)).([]any)
	lists, _ := json.Marshal(stillLists)
	if msg := b.eval(fmt.Sprintf(stillJS+`(%q, %q, %s)`, stillTol, root, press, lists)); msg != "" {
		b.t.Fatalf("buttons stay in place: %v", msg)
	}
	send := func(kind string, buttons int) {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": xy[0], "y": xy[1], "button": "left", "buttons": buttons, "clickCount": 1})
	}
	send("mousePressed", 1)
	// Held for some frames, so a look that only the pressed state has is measured too.
	b.eval(`new Promise((r) => setTimeout(() => r(true), 80))`)
	send("mouseReleased", 0)
	b.waitFor("the answer to the press on "+press, until)
	b.waitFor("the page holds still after "+press, `!window.__still.open || window.__still.same > 15`)
	raw, _ := json.Marshal(b.eval(fmt.Sprintf(`[...window.__still.stop(), window.__still.under(%v, %v)].filter(Boolean)`, xy[0], xy[1])))
	var bad []string
	if err := json.Unmarshal(raw, &bad); err != nil {
		b.t.Fatalf("buttons stay in place: %v", err)
	}
	return bad
}

// pressHoldsStill fails the check for each fault that stillErr gives.
func (b *tab) pressHoldsStill(what, root, press, until string) {
	b.t.Helper()
	bad := b.stillErr(root, press, until)
	b.shot("after")
	if len(bad) > 0 {
		b.t.Errorf("%s: a press on %s changed %d controls:\n  %s", what, press, len(bad), strings.Join(bad, "\n  "))
	}
}

// stillPage is what each opener works on: one browser, signed in as Ana (Administrator), and its server.
type stillPage struct {
	*tab
	url, panel string
}

func (p stillPage) click(sel string) {
	p.t.Helper()
	p.eval(fmt.Sprintf(`document.querySelector(%q).click(); true`, sel))
}

func (p stillPage) wait(sel string) {
	p.t.Helper()
	p.waitFor(sel+" shows", fmt.Sprintf(`!!document.querySelector(%q)?.getClientRects().length`, sel))
}

func (p stillPage) home(phone bool) {
	p.t.Helper()
	w, h := 1440, 900
	if phone {
		w, h = 375, 812
	}
	p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": phone})
	p.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": phone, "maxTouchPoints": 5})
	p.open(p.url + "/")
	picks := `document.querySelectorAll('#lvl-pick > button').length === 17`
	if phone {
		picks = `document.documentElement.dataset.layout === 'phone'`
	}
	p.waitFor("the main page", `document.documentElement.dataset.conn === 'up' && !document.documentElement.hasAttribute('data-sode-lock') && document.fonts.status === 'loaded' && `+picks)
}

// The openers: each brings the page to the state that a case presses in. A new screen is one opener and its cases.
func stillMain(p stillPage) {
	p.home(false)
	popTyped(p.tab, "src", "CAM 2")
	popTyped(p.tab, "dst", "DSM 1")
	p.waitFor("the route under the boxes", `!document.getElementById('save-preset').disabled && !!document.querySelector('#src-under .sode__bar')`)
}

func stillConfirm(p stillPage) {
	stillMain(p)
	p.click("#patch")
	p.waitFor("the confirm, past its lockout", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
}

func stillPresetSave(p stillPage) {
	stillMain(p)
	p.click("#save-preset")
	p.wait("#preset-save-name")
}

func stillFilters(p stillPage) {
	p.home(false)
	p.click("#patch-view [data-filters]")
	p.wait("#filters-dialog")
	p.click("#flt-visual") // a case can leave Code on
	p.eval(`(() => { const s = document.getElementById('flt-set'); const o = [...s.options].find((x) => x.textContent.includes('Cams')); s.value = o.value; s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`)
	p.waitFor("the set's name", `document.getElementById('flt-set-cur').value === 'Cams'`)
}

func stillSettings(p stillPage) {
	p.home(false)
	p.click("#settings-open")
	p.wait("#settings-view .sode__savebar")
}

func stillSettingsEdited(p stillPage) {
	stillSettings(p)
	p.eval(`(() => { const f = document.getElementById('cfg-hidden'); f.value = f.value === '65' ? '66' : '65'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	p.waitFor("an unsaved edit", `document.getElementById('settings-save').classList.contains('bl-btn--commit')`)
}

func stillUsers(p stillPage) {
	stillSettings(p)
	p.wait("#users-manage")
	p.click("#users-manage")
	p.wait(".sode__users-dlg .sode__users-rm")
}

func stillGrid(p stillPage) {
	stillMain(p)
	realKeyMods(p.tab, "e", "KeyE", 69, modCtrl)
	p.waitFor("the grid draws", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	gridShow(p.tab, 1, 5)
	p.eval(gridXp(1, 5) + `.click(); true`)
	p.waitFor("a staged route", gridXp(1, 5)+`?.dataset.s === 'staged'`)
}

func stillEditor(p stillPage) {
	p.home(false)
	p.open(p.url + "/panels/editor?panel=" + p.panel)
	p.waitFor("the panel", `!!document.getElementById('ed-templates')?.offsetParent && !!document.getElementById('ed-name')?.value && !document.documentElement.dataset.sodeLock && document.fonts.status === 'loaded'`)
	p.eval(`(() => { const f = document.getElementById('ed-name'); f.value += 'x'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	p.waitFor("an unsaved panel", `!document.getElementById('ed-save').disabled`)
}

func stillPhone(step string) func(stillPage) {
	return func(p stillPage) {
		p.home(true)
		for _, s := range [][3]string{{"src", "CAM 2", "dst"}, {"dst", "DSM1", "lvl"}} {
			if step == s[0] {
				p.eval(`document.getElementById('m-` + s[0] + `').focus(); true`)
				p.call("Input.insertText", map[string]any{"text": s[1]})
				p.waitFor("matches", `!document.getElementById('m-matches').hidden`)
				return
			}
			p.eval(`document.getElementById('m-` + s[0] + `').focus(); true`)
			p.call("Input.insertText", map[string]any{"text": s[1]})
			p.waitFor("matches", `!document.getElementById('m-matches').hidden`)
			p.click("#m-go")
			p.waitFor("step "+s[2], `document.getElementById('m-bar').dataset.step === '`+s[2]+`'`)
		}
	}
}

// stillCases is the table of the rule. root is the container whose buttons and fields must stay. press is the control
// that takes a real click, and until is the page's answer to it.
var stillCases = []struct {
	name        string
	open        func(stillPage)
	root, press string
	until       string
}{
	{"main level pick", stillMain, ".sode__boxes", "#lvl-pick > button:nth-child(3)", `document.getElementById('lvl').value !== ''`},
	{"main select all", stillMain, ".sode__boxes", "#lvl-all", `true`},
	{"main Take", stillMain, ".sode__boxes", "#patch", `!document.getElementById('confirm').hidden`},
	{"main Clear", stillMain, ".sode__boxes", "#clear-all", `document.getElementById('src').value === ''`},
	{"main Save as preset", stillMain, ".sode__boxes", "#save-preset", `!!document.getElementById('preset-save-name')?.offsetParent`},
	{"Confirm Cancel", stillConfirm, "#confirm", "#confirm-cancel", `document.getElementById('confirm').hidden`},
	{"Confirm Take", stillConfirm, "#confirm", "#confirm-ok", `document.getElementById('confirm').hidden`},
	{"Confirm Take, the page", stillConfirm, ".sode__boxes", "#confirm-ok", `!!document.querySelector('.sode__banner')`},
	{"Save as preset Cancel", stillPresetSave, "#preset-save", "#preset-save-cancel", `!document.getElementById('preset-save')`},
	{"Save as preset Save", stillPresetSave, "#preset-save", "#preset-save-go", `!document.getElementById('preset-save')`},
	{"Save as preset, name in use", func(p stillPage) {
		stillPresetSave(p)
		p.call("Input.insertText", map[string]any{"text": "Studio"})
		p.eval(`(() => { const s = document.getElementById('preset-save-scope'); s.value = 'global'; s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`)
	}, "#preset-save", "#preset-save-go", `document.getElementById('preset-save-note').textContent !== ''`},
	{"Filters Save as", stillFilters, "#filters", "#flt-set-saveas", `!document.getElementById('flt-set-name-row').hasAttribute('data-slot-off')`},
	{"Filters Code", stillFilters, "#filters", "#flt-code", `document.getElementById('flt-code').getAttribute('aria-pressed') === 'true'`},
	{"Filters Delete", stillFilters, "#filters", "#flt-set-del", `document.getElementById('flt-set-del').textContent === 'Confirm delete'`},
	{"Filters Add rule", stillFilters, "#filters", ".sode__filters-add", `document.querySelectorAll('#flt-src .sode__filters-rule').length === 2`},
	{"Filters Clear all", stillFilters, "#filters", "#flt-clear", `true`},
	{"Filters Save", stillFilters, "#filters", "#flt-save", `document.getElementById('filters').hidden`},
	{"Settings Save", stillSettingsEdited, "#settings-view", "#settings-save", `!!document.getElementById('review')?.offsetParent`},
	{"Settings Save, the review", func(p stillPage) {
		stillSettingsEdited(p)
		p.click("#settings-save")
		p.wait("#review-save")
	}, "#settings-view", "#review-save", `!/Unsaved|Saving/.test(document.getElementById('settings-path').textContent)`},
	{"Settings Exit with unsaved edits", stillSettingsEdited, ".sode__savebar", "#settings-exit", `!document.getElementById('settings-unsaved').hidden`},
	{"Settings Exit at the page's end", func(p stillPage) {
		stillSettingsEdited(p)
		p.eval(`scrollTo({ top: 1e6, behavior: 'instant' }); true`)
	}, ".sode__savebar", "#settings-exit", `!document.getElementById('settings-unsaved').hidden`},
	{"Clear History armed", stillSettings, "#settings-view", "#clear-history", `!document.getElementById('clear-step2').hidden`},
	{"Users Remove armed", stillUsers, ".sode__users-dlg", ".sode__users-row:nth-of-type(2) .sode__users-rm", `!!document.querySelector('.sode__users-rm.bl-btn--danger')`},
	{"Grid popup Clear", stillGrid, "#grid-pop", ".sode-gridpop__clear", `document.querySelector('.sode-gridpop__clear').disabled`},
	{"Grid popup Take", stillGrid, "#grid-pop", ".sode-gridpop__take", `!document.getElementById('confirm').hidden`},
	{"Grid popup Save as preset", stillGrid, "#grid-pop", ".sode-gridpop__save", `!!document.getElementById('preset-save-name')?.offsetParent`},
	{"Panel editor Save", stillEditor, "main", "#ed-save", `document.getElementById('ed-state').textContent === 'Saved'`},
	{"Panel editor Share", stillEditor, "main", "#ed-share", `true`},
	{"Phone Source, Next", stillPhone("src"), "#m-bar .sode-m__actions", "#m-go", `document.getElementById('m-bar').dataset.step === 'dst'`},
	{"Phone Destination, Next", stillPhone("dst"), "", "#m-go", `document.getElementById('m-bar').dataset.step === 'lvl'`},
	{"Phone Destination, Add", stillPhone("dst"), "#m-bar .sode-m__actions", "#m-add", `document.getElementById('m-dst').value === ''`},
	{"Phone Levels, pick", stillPhone("lvl"), ".sode-m__composer", "#m-picks > button:nth-child(3)", `document.getElementById('m-lvl').value !== ''`},
	{"Phone Levels, Go", stillPhone("lvl"), ".sode-m__composer", "#m-go", `true`},

	// Settings, the bar and the dialogs of Settings. The cases with two routers are in stillsettings_browser_test.go.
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
		p.home(true)
		p.open(p.url + "/#settings")
		p.wait("#settings-exit")
		p.eval(`(() => { const f = document.getElementById('cfg-hidden'); f.value += '1'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	}, ".sode__savebar", "#settings-exit", `!document.getElementById('settings-unsaved').hidden`},
	{"My API keys, a wrong PIN", stillDialog("#account-keys", ".sode__keys-dlg #mykey-name"), ".sode__keys-dlg", ".sode__keys-dlg:has(#mykey-name) .sode-foot > :last-child", `!document.querySelector(".sode__keys-dlg:has(#mykey-name) .sode__keys-note").hasAttribute("data-slot-off")`},
	{"My API keys, the Assistant switch", stillDialog("#account-keys", ".sode__keys-dlg #mykey-name"), ".sode__keys-dlg:has(#mykey-name)", "#mykey-assistant", `document.getElementById("mykey-assistant").checked`},
	{"My API clients, no name", stillDialog("#account-clients", ".sode__keys-dlg #myclient-name"), ".sode__keys-dlg:has(#myclient-name)", ".sode__keys-dlg:has(#myclient-name) .sode__keys-new .bl-btn", `true`},
}

func TestChromeButtonsStayInPlace(t *testing.T) {
	b := startBrowser(t)
	b.leave.Store(true) // a case can leave unsaved edits
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Users = append(c.Users, mkUser(t, "Bo", "4321"))
		c.Users[0].Role, c.Users[1].Role = config.RoleAdministrator, config.RoleStandard
		c.Presets = []config.Preset{{ID: "p1", Name: "Studio", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}}}
		c.FilterSets = []config.FilterSet{{ID: "s1", Name: "Cams", Src: "1-20", Sode: true, Ext: true}}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	p := stillPage{tab: b, url: srv.URL, panel: makePanel(t, a, ana, `{"name":"Still","cells":[]}`)}
	p.home(false)
	p.click("#settings-open")
	signInSettings(b)
	for _, c := range stillCases {
		t.Run(c.name, func(sub *testing.T) {
			b.t = sub
			defer func() { b.t = t }()
			c.open(p)
			b.pressHoldsStill(c.name, c.root, c.press, c.until)
		})
	}
	b.check()
}

// The check itself: each way to break the rule is found and named, also a shift that lasts only while a Save loads.
// Lists and a dialog that closes pass. A Take that the press puts under the pointer does not.
func TestChromeStillHelper(t *testing.T) {
	b := startBrowser(t)
	b.eval(`(() => {
		document.body.innerHTML = '<div id="box" style="position:absolute;left:50px;top:50px;width:600px;height:200px">'
			+ '<div style="display:flex;gap:10px"><button id="go">Save</button><button id="take">Take</button><input id="name" aria-label="Name"></div>'
			+ '<ul role="listbox"><li><button id="row">Row</button></li></ul></div>';
		return true;
	})()`)
	for _, c := range []struct{ name, act, want string }{
		{"nothing moves", ``, ""},
		{"a wider label", `go.textContent = 'Save changes'`, `button#take "Take" moved`},
		{"a shift for 100 ms", `go.style.marginRight = '30px'; setTimeout(() => { go.style.marginRight = ''; }, 100)`, `button#take "Take" moved`},
		{"a button that goes", `take.hidden = true`, `button#take "Take" at`},
		{"a new size", `take.style.height = '60px'`, `button#take "Take" moved`},
		{"a button drawn again in its place", `take.outerHTML = take.outerHTML`, ""},
		{"another button in its place", `take.outerHTML = '<button>Send</button>'`, `button#take "Take" at`},
		{"a list row", `document.getElementById('row').style.marginLeft = '40px'`, ""},
		{"the box closes", `document.getElementById('box').hidden = true`, ""},
		{"a Take under the pointer", `document.getElementById('box').hidden = true; document.body.insertAdjacentHTML('beforeend', '<button id="late" class="bl-btn--commit" style="position:fixed;inset:0;width:400px">Take</button>')`,
			`button#late "Take" is under the pointer`},
	} {
		b.eval(`(() => {
			window.done = false;
			document.getElementById('late')?.remove();
			window.html ||= document.body.innerHTML;
			document.body.innerHTML = window.html;
			const go = document.getElementById('go'), take = document.getElementById('take');
			go.onclick = () => { ` + c.act + `; setTimeout(() => { window.done = true; }, 150); };
			return true;
		})()`)
		got := strings.Join(b.stillErr("#box", "#go", `window.done`), "; ")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	b.check()
}
