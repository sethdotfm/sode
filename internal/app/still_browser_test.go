package app

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// The strict owner rule in AGENTS.md: a press never changes the shape or place of a button or field.
// How to add a case: docs/agents/browser-checks.md, "Buttons stay in place".

// stillLists are the lists, the only parts the rule leaves out. The [data-still-list] marker is for a list that has no
// class of its own. A button beside a list is not in it: never add a dialog, a toolbar or a footer here.
var stillLists = []string{
	"[role=listbox]", "[role=menu]:not(.sode-ed__menu)", "[data-still-list]",
	".sode-ed__menu > li:has(> .bl-menu__item)", // the smart menu's items; its row of buttons holds still
	"#history", "#m-recent-list", ".sode__sets-run", ".sode__staged-list",
	"#result", ".sode__below", // the result and the routes under the patch boxes
	".sode__filters-ed", // the rules in the Filters dialog
	".sode-presets__routes",
	".sode__box-id", // the ID chip comes and goes with the pick, inside a box that holds still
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
	xy := b.stillInWindow(press)
	b.stillStart(root, press)
	send := func(kind string, buttons int) {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": xy[0], "y": xy[1], "button": "left", "buttons": buttons, "clickCount": 1})
	}
	send("mousePressed", 1)
	// Held for some frames, so a look that only the pressed state has is measured too.
	b.eval(`new Promise((r) => setTimeout(() => r(true), 80))`)
	send("mouseReleased", 0)
	b.waitFor("the answer to the press on "+press, until)
	return b.stillStop(fmt.Sprintf(`window.__still.under(%v, %v)`, xy[0], xy[1]))
}

// stillInWindow points at the control and gives its middle. After a resize, the page can still move the control out of the
// window when the scroll is done. A press there reaches nothing, so it scrolls again until the place holds.
func (b *tab) stillInWindow(press string) []any {
	b.t.Helper()
	for range 5 {
		b.eval(fmt.Sprintf(`document.querySelector(%q)?.scrollIntoView({ block: 'nearest', behavior: 'instant' }); true`, press))
		pointAt(b, press)
		b.stillBoxes(press)
		at := b.eval(fmt.Sprintf(`(() => { const r = document.querySelector(%q).getBoundingClientRect(), x = r.x + r.width / 2, y = r.y + r.height / 2; return [x, y, x >= 0 && y >= 0 && x < innerWidth && y < innerHeight]; })()`, press)).([]any)
		if at[2] == true {
			return at[:2]
		}
	}
	b.t.Fatalf("buttons stay in place: %s does not stay in the window", press)
	return nil
}

func (b *tab) stillStart(root, press string) {
	b.t.Helper()
	lists, _ := json.Marshal(stillLists)
	if msg := b.eval(fmt.Sprintf(stillJS+`(%q, %q, %s)`, stillTol, root, press, lists)); msg != "" {
		b.t.Fatalf("buttons stay in place: %v", msg)
	}
}

// stillStop waits until the page holds still, and gives the faults since stillStart and the one of the script more.
func (b *tab) stillStop(more string) []string {
	b.t.Helper()
	b.waitFor("the page holds still", `!window.__still.open || window.__still.same > 15`)
	raw, _ := json.Marshal(b.eval(`[...window.__still.stop(), ` + more + `].filter(Boolean)`))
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

// eventHoldsStill is pressHoldsStill for a change that comes from the server, with no press. control is one that root
// must show.
func (b *tab) eventHoldsStill(what, root, control string, event func(), until string) {
	b.t.Helper()
	b.stillBoxes(control)
	b.stillStart(root, control)
	event()
	b.waitFor(what, until)
	bad := b.stillStop(`''`)
	b.shot("after")
	if len(bad) > 0 {
		b.t.Errorf("%s changed %d controls:\n  %s", what, len(bad), strings.Join(bad, "\n  "))
	}
}

// stillPage is what each opener works on: one browser, signed in as Ana (Administrator), and its server.
type stillPage struct {
	*tab
	url, panel string
	// A Buttons and a Grid panel with cells (still_panels_browser_test.go).
	buttons, grid string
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
	p.waitFor("the route under the boxes", `document.getElementById('patch').classList.contains('bl-btn--commit') && !!document.querySelector('#src-under .sode__bar')`)
}

// stillLast makes one take, so Last and Next show, and leaves the boxes empty. The result banner is still up.
func stillLast(p stillPage) {
	stillConfirm(p)
	p.click("#confirm-ok")
	p.waitFor("Last, and the result", `!!document.querySelector('#last-dst:enabled') && !!document.querySelector('#result .sode__banner')`)
}

func stillConfirm(p stillPage) {
	stillMain(p)
	p.click("#patch")
	p.waitFor("the confirm, past its lockout", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
}

// stillRouterChange gives each level of DSM1 another source at the next press, so the open Confirm gets longer.
func stillRouterChange(p stillPage) {
	p.eval(loadCore)
	p.eval(`document.addEventListener('mousedown', () => { ` + routerRoutes("DSM1", `(l) => 40 + l`) + `; }, { once: true }); true`)
}

func stillPresetSave(p stillPage) {
	stillMain(p)
	savePresetOpen(p.tab)
}

func stillPickCams(p stillPage) {
	p.eval(`(() => { const s = document.getElementById('flt-set'); const o = [...s.options].find((x) => x.textContent.includes('Cams')); s.value = o.value; s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`)
	p.waitFor("the set's name", `document.getElementById('flt-set-cur').value === 'Cams'`)
}

func stillFilters(p stillPage) {
	p.home(false)
	p.click("#patch-view [data-filters]")
	p.wait("#filters-dialog")
	p.click("#flt-visual") // a case can leave Code on
	stillPickCams(p)
}

func stillFiltersPhone(p stillPage) {
	p.home(true)
	p.click("#m-filters")
	p.click("#m-filterbox [data-filters]")
	p.wait("#filters-dialog")
	stillPickCams(p)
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

// stillNotAllWritten has the review open at the page's end, where the bar is not stuck. The answer to the save then
// names every store that did not follow.
func stillNotAllWritten(p stillPage) {
	stillSettingsEdited(p)
	long := unfinishedText([]string{"Protect records", "Broken marks of panels", "Default artwork", "saved names", "panel owners", "panel sharing"}, true)
	p.eval(fmt.Sprintf(`(() => { const parse = JSON.parse; JSON.parse = (...a) => { const m = parse(...a); if (m?.t === 'settingsSaveResult') m.unfinished = %q; return m; }; return true; })()`, long))
	p.eval(`scrollTo({ top: 1e6, behavior: 'instant' }); true`)
	p.click("#settings-save")
	p.wait("#review-save")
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

// stillCapture is stillGrid with Capture status on, and with a destination picked when picked is true.
func stillCapture(picked bool) func(stillPage) {
	return func(p stillPage) {
		stillGrid(p)
		p.click(".sode-gridpop__capture")
		p.waitFor("Capture status", `document.querySelector('.sode-gridpop__capture').getAttribute('aria-pressed') === 'true'`)
		if picked {
			p.click(`#grid-pop .sode-gridpanel__dst[data-dst="5"]:not([hidden])`)
			p.waitFor("a route to save", `!document.querySelector('.sode-gridpop__save').disabled`)
		}
	}
}

func stillEditor(p stillPage) {
	p.home(false)
	p.open(p.url + "/panels/editor?panel=" + p.panel)
	// The page starts as a blank panel that has a name too, and the load then writes over an early edit.
	p.waitFor("the loaded panel", `!!document.getElementById('ed-templates')?.offsetParent && document.getElementById('ed-state').textContent === 'Saved' && !document.documentElement.dataset.sodeLock && document.fonts.status === 'loaded'`)
	p.eval(`(() => { const f = document.getElementById('ed-name'); f.value += 'x'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	p.waitFor("an unsaved panel", `!document.getElementById('ed-save').disabled`)
}

const stillGridShown = `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`

// stillPresets opens the Presets dialog on the Everyone preset name.
func stillPresets(p stillPage, name string, phone bool) {
	p.home(phone)
	p.waitFor("the presets of the hello", fmt.Sprintf(`import('/presetstore.js').then((m) => !!m.findPreset('global', %q))`, name))
	p.eval(fmt.Sprintf(`import('/presetdialog.js').then((m) => { m.openPresets('global', %q); return true; })`, name))
	p.waitFor("the Presets dialog", fmt.Sprintf(`!!document.getElementById('presets-name').offsetParent && document.getElementById('presets-name').value === %q`, name))
}

func stillPreset(name string) func(stillPage) {
	return func(p stillPage) { stillPresets(p, name, false) }
}

func stillPresetEdited(phone bool) func(stillPage) {
	return func(p stillPage) {
		stillPresets(p, "Studio", phone)
		// The scope stays, and so does the name for the next case: Save writes "Studio" again.
		p.eval(`(() => { const f = document.getElementById('presets-name'); f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
		p.waitFor("an unsaved preset", `!document.getElementById('presets-save').disabled`)
	}
}

// stillPick starts a pick from the Presets dialog. item is the id of its row in the Add routes menu.
func stillPick(p stillPage, item string) {
	stillPresets(p, "Studio", false)
	p.click("#presets-add")
	p.click(fmt.Sprintf(`#presets [data-item="%s"]`, item))
	p.wait(".sode__pickbar")
}

func stillPickBoxes(p stillPage) {
	stillPick(p, "boxes")
	popTyped(p.tab, "src", "CAM 2")
	popTyped(p.tab, "dst", "DSM 1")
	p.waitFor("Add", `!document.getElementById('patch').disabled`)
}

func stillPickHistory(p stillPage) {
	stillConfirm(p)
	p.click("#confirm-ok")
	p.wait("#history .sode__hist-actions")
	stillPick(p, "history")
	p.wait("#history .sode__pickbox")
}

func stillAddDst(p stillPage) {
	p.home(false)
	popTyped(p.tab, "src", "CAM 2")
	p.eval(`document.getElementById('dst').focus(); true`)
	p.call("Input.insertText", map[string]any{"text": "DSM"})
	p.waitFor("the matches", `!document.getElementById('dst-menu').hidden`)
}

func stillProfile(p stillPage) {
	stillSettings(p)
	p.waitFor("a filter set in Ana's Profile", `import('/profile.js').then((m) => m.saveProfile({ filterSets: [{ id: 'm1', name: 'Mine', src: '1-20', sode: true, ext: true }] })).then((r) => r.ok)`)
	p.click("#account-profile")
	p.wait(".sode__profiles-row")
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

// stillHistoryFind gives a search in Find mode with matches near the top, so a step does not scroll.
// TestChromeButtonsStayInPlaceHistoryFind has the steps that scroll.
func stillHistoryFind(phone bool) func(stillPage) {
	return func(p stillPage) {
		p.home(phone)
		src := "7 + (i % 2)"
		if phone {
			src = "7" // shown as 8; the phone shows few rows, so each one matches
		}
		p.eval(`Promise.all([import('/history.js'), import('/core.js')]).then(([h, c]) => {
			for (let i = 0; i < 6; i++) h.putEntry({ id: 99000 + i, time: new Date().toISOString(), src: ` + src + `, srcName: 'S', dst: 20 + i, dstName: 'D' + i, levels: [1], prev: [], ok: true });
			c.emit('history');
			if (h.searchMode() !== 'find') h.switchSearchMode();
			return true;
		})`)
		root, find := "#history-search", "#history-find"
		if phone {
			root, find = "#m-filterbox", "#m-history-find"
			p.click("#m-filters")
			p.wait(find)
		}
		histType(p.tab, root, "src", "8-8")
		p.waitFor("the first match", stillFindAt(find, 1))
	}
}

func stillFindAt(find string, n int) string {
	return fmt.Sprintf(`document.querySelector('%s .sode__find-count').textContent.startsWith('%d of ')`, find, n)
}

// stillCase is one line of the tables below. root is the container whose buttons and fields must stay. press is the
// control that takes a real click, and until is the page's answer to it.
type stillCase struct {
	name        string
	open        func(stillPage)
	root, press string
	until       string
}

// stillRun runs one table on one app. A failed case can leave a page that no longer answers, so the next case then gets
// a new browser. A browser on a busy machine gets more time.
func stillRun(t *testing.T, cases []stillCase) {
	browserTest(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Users = append(c.Users, mkUser(t, "Bo", "4321"))
		c.Users[0].Role, c.Users[1].Role = config.RoleAdministrator, config.RoleStandard
		for _, s := range [][2]string{{"p1", "Studio"}, {"p2", "Stage"}, {"p3", "Old"}} {
			c.Presets = append(c.Presets, config.Preset{ID: s[0], Name: s[1], Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}})
		}
		c.FilterSets = []config.FilterSet{{ID: "s1", Name: "Cams", Src: "1-20", Sode: true, Ext: true}}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	panel := makePanel(t, a, ana, `{"name":"Still","cells":[]}`)
	buttons := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Still buttons","rows":4,"cols":8,"cells":[
		{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":2,"kind":"destination","n":%d},{"r":4,"c":7,"kind":"clear","art":"icon:tv"},{"r":4,"c":8,"kind":"take"}],
		"settings":{"mode":"take","askInstanceName":false}}`, simSrc, simDst))
	grid := makePanel(t, a, ana, `{"name":"Still grid","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"},"settings":{"mode":"takeOnly","askInstanceName":false}}`)
	start := func() stillPage {
		b := startBrowser(t)
		b.patience = 60 * time.Second
		b.leave.Store(true) // a case can leave unsaved edits
		return stillPage{tab: b, url: srv.URL, panel: panel, buttons: buttons, grid: grid}
	}
	var p stillPage
	signed := false // set in the case, since -run can leave out the first ones
	for _, c := range cases {
		if p.tab == nil {
			p, signed = start(), false
		}
		ok := t.Run(c.name, func(sub *testing.T) {
			b := p.tab
			b.t = sub
			defer func() { b.t = t }()
			if !signed {
				p.home(false)
				p.click("#settings-open")
				signInSettings(b)
				signed = true
			}
			c.open(p)
			b.pressHoldsStill(c.name, c.root, c.press, c.until)
			b.check()
		})
		if !ok {
			p.quit()
			p.tab = nil
		}
	}
}

func TestChromeButtonsStayInPlaceMain(t *testing.T) {
	stillRun(t, []stillCase{
		{"Add destination", stillAddDst, ".sode__boxes", "#dst-add", `document.querySelectorAll('#dst-chips .sode__dst-chip').length === 1 && !document.getElementById('dst-menu').hidden`},
		{"main level pick", stillMain, ".sode__boxes", "#lvl-pick > button:nth-child(3)", `document.getElementById('lvl').value !== ''`},
		{"main select all", stillMain, ".sode__boxes", "#lvl-all", `true`},
		{"main Take", stillMain, ".sode__boxes", "#patch", `!document.getElementById('confirm').hidden`},
		{"Source ID chip", stillMain, ".sode__boxes", "#src-id", `document.getElementById('src-id').hidden && document.getElementById('src').value === '14'`},
		{"main Clear", stillMain, ".sode__boxes", "#clear-all", `document.getElementById('src').value === ''`},
		{"Confirm Cancel", stillConfirm, "#confirm", "#confirm-cancel", `document.getElementById('confirm').hidden`},
		{"Confirm Take", stillConfirm, "#confirm", "#confirm-ok", `document.getElementById('confirm').hidden`},
		{"Confirm, the router changes", func(p stillPage) {
			stillConfirm(p)
			stillRouterChange(p)
		}, "#confirm", "#confirm-title", `document.querySelectorAll('#confirm-body .sode-preview__srcs > div').length > 16 && !document.getElementById('confirm-ok').disabled`},
		{"Confirm Take, the page", stillConfirm, ".sode__boxes", "#confirm-ok", `!!document.querySelector('.sode__banner')`},
		{"Save as preset Cancel", stillPresetSave, "#preset-save", "#preset-save-cancel", `!document.getElementById('preset-save')`},
		{"Save as preset Save", stillPresetSave, "#preset-save", "#preset-save-go", `!document.getElementById('preset-save')`},
		{"Save as preset, name in use", func(p stillPage) {
			stillPresetSave(p)
			p.call("Input.insertText", map[string]any{"text": "Studio"})
			p.eval(`(() => { const s = document.getElementById('preset-save-scope'); s.value = 'global'; s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`)
		}, "#preset-save", "#preset-save-go", `document.getElementById('preset-save-note').textContent !== ''`},
		{"Save as preset, an existing preset", stillPresetSave, "#preset-save", "#preset-save-into", `true`},
		{"Grid popup level pick", stillGrid, ".sode-gridpop__band", "#panel-lvl-pick > button:nth-child(3)", `document.getElementById('panel-lvl').value !== ''`},
		{"Grid popup Capture status", stillGrid, ".sode-gridpop__band", ".sode-gridpop__capture", `document.querySelector('.sode-gridpop__capture').getAttribute('aria-pressed') === 'true'`},
		{"Capture status, a pick", stillCapture(false), ".sode-gridpop__band", `#grid-pop .sode-gridpanel__dst[data-dst="5"]:not([hidden])`, `!document.querySelector('.sode-gridpop__save').disabled`},
		{"Capture status Save as preset", stillCapture(true), ".sode-gridpop__band", ".sode-gridpop__save", `!!document.getElementById('preset-save-name')?.offsetParent`},
		{"Capture status Clear", stillCapture(true), ".sode-gridpop__band", ".sode-gridpop__clear", `document.querySelector('.sode-gridpop__save').disabled`},
		{"Capture status, the end", stillCapture(true), ".sode-gridpop__band", ".sode-gridpop__capture", `!document.querySelector('.sode-gridpop__take').disabled`},
		{"Grid popup All levels", stillGrid, ".sode-gridpop__band", "#panel-lvl-all", `true`},
		{"History three dots", func(p stillPage) { p.home(false) }, "#patch-view", "#history .sode__hist-more-btn", `!!document.querySelector('.sode-more__menu')`},
		{"History level grid", func(p stillPage) { p.home(false) }, ".sode__boxes", "#history .sode__hist-bar .sode__bar-pick", `document.getElementById('lvl').value !== ''`},
		{"History Find or Filter", stillHistoryFind(false), ".sode__recent-tools", "#history-find .bl-switch__input", `document.querySelector('#history-search [data-search-src]').placeholder === 'Filter by Source'`},
		{"History Next match", stillHistoryFind(false), ".sode__recent-tools", `#history-find [data-dir="1"]`, stillFindAt("#history-find", 2)},
		{"History Previous match", func(p stillPage) {
			stillHistoryFind(false)(p)
			p.click(`#history-find [data-dir="1"]`)
			p.waitFor("the second match", stillFindAt("#history-find", 2))
		}, ".sode__recent-tools", `#history-find [data-dir="-1"]`, stillFindAt("#history-find", 1)},
		{"History Failed badge", func(p stillPage) {
			p.home(false)
			p.eval(`Promise.all([import('/history.js'), import('/core.js')]).then(([h, c]) => {
				h.putEntry({ id: 99999, time: new Date().toISOString(), src: 1, srcName: 'A', dst: 2, dstName: 'B', levels: [1], prev: [], ok: false, err: 'no answer' });
				c.emit('history');
				return true;
			})`)
			p.waitFor("the Failed row", `!!document.querySelector('#history .sode__failed')`)
			p.eval(`new Promise((r) => setTimeout(() => r(true), 1100))`) // a new row's buttons ignore an early press (rowguard.js)
		}, "#patch-view", "#history .sode__failed", `!document.querySelector('#history .sode-role--failed')`},
		{"Grid button", stillMain, ".sode__boxes", "#grid-open", stillGridShown},
		{"Pick bar Add", stillPickBoxes, ".sode__pickbar", "#patch", `document.querySelector('.sode__pickbar-note').textContent !== ''`},
		{"Pick bar Add, the boxes", stillPickBoxes, ".sode__boxes", "#patch", `document.querySelector('.sode__pickbar-note').textContent !== ''`},
		{"Pick bar Switch to grid view", stillPickBoxes, ".sode__pickbar", ".sode__pickbar-grid", stillGridShown},
		{"Main page, a filter set", func(p stillPage) { p.home(false) }, "#patch-view", `[data-sets] .sode__sets-run .sode__set:last-child`, `document.querySelector('[data-filters]').classList.contains('bl-btn--selected')`},
		{"Pick bar, choose an entry", stillPickHistory, ".sode__pickbar", "#history .sode__pickbox", `!document.querySelector('.sode__pickbar-add').disabled`},
	})
}

// The boxes row in its three layouts (the width of the window): one row, two rows and one column. What is under the
// boxes grows and shrinks (owner, 2026-12-22), but it never moves a control of the row.
func TestChromeButtonsStayInPlaceComposer(t *testing.T) {
	var cases []stillCase
	for _, w := range []int{1440, 1000, 520} {
		at := func(open func(stillPage)) func(stillPage) {
			return func(p stillPage) {
				open(p)
				sizeTo(p.tab, w, 900)
				p.waitFor("the width", fmt.Sprintf(`innerWidth === %d`, w))
				settle(p.tab)
			}
		}
		for _, c := range []stillCase{
			{"Clear", stillMain, "", "#clear-all", `document.getElementById('src').value === ''`},
			{"Clear, staged routes", func(p stillPage) {
				stillGrid(p)
				p.click("#grid-pop .sode-gridpop__close")
				p.wait("#grid-staged")
			}, "", "#clear-all", `document.getElementById('grid-staged').hidden`},
			{"Last source", stillLast, "", "#last-src", `document.getElementById('last-src').disabled`},
			{"Next destination", stillLast, "", "#next-dst", `document.getElementById('dst').value !== ''`},
			{"Next source", stillLast, "", "#next-src", `document.getElementById('src').value !== ''`},
			{"Add destination", stillMain, "", "#dst-add", `!document.getElementById('dst-chips').hidden`},
			{"Show all destinations", stillLast, "", "#dst-all button", `!document.getElementById('dst-menu').hidden`},
			{"Remove destination", func(p stillPage) {
				stillMain(p)
				p.click("#dst-add")
				p.wait("#dst-chips .bl-chip__remove")
				realKey(p.tab, "Escape", "Escape", 27)
				p.waitFor("the list closes", `document.getElementById('dst-menu').hidden`)
			}, "", "#dst-chips .bl-chip__remove", `document.getElementById('dst-chips').hidden`},
		} {
			cases = append(cases, stillCase{fmt.Sprintf("%d px, %s", w, c.name), at(c.open), ".sode__boxes", c.press, c.until})
		}
	}
	stillRun(t, cases)
}

// Presets and History are under the boxes' own area, which is as high as what it holds. So a press moves them up and
// down, never sideways, and an empty area takes no room.
func TestChromeUnderBoxesMovesOnlyDown(t *testing.T) {
	b := startBrowser(t)
	composerFitSetup(t, b)
	sizeTo(b, 1440, 900)
	b.waitFor("the results go", `!document.querySelector('#result .sode__banner') || (document.querySelector('#result .sode__banner-x').click(), false)`)
	b.eval(`(() => { const c = document.getElementById('clear-all'); if (!c.disabled) c.click(); return true; })()`)
	places := func(when string) (sides string, top float64) {
		b.t.Helper()
		laidOut(b)
		r := b.eval(`(() => {
			const all = ['#patch-view [data-presets]', '#history-bar', '#history'].map((s) => document.querySelector(s).getBoundingClientRect());
			return [all.map((r) => r.left.toFixed(1) + '+' + r.width.toFixed(1)).join(), all[0].top + scrollY];
		})()`).([]any)
		return r[0].(string), r[1].(float64)
	}
	sides, empty := places("empty")
	if gap := b.eval(`document.querySelector('#patch-view [data-presets]').getBoundingClientRect().top - document.querySelector('.sode__boxes').getBoundingClientRect().bottom`).(float64); gap > 4*16 {
		t.Errorf("with empty boxes there is a blank band of %.1f px over Presets", gap)
	}
	pickBoth(b)
	for i := range 3 {
		got, top := places("filled")
		if got != sides {
			t.Errorf("%d destinations added: Presets and History are at %s, want %s", i, got, sides)
		}
		if top <= empty {
			t.Errorf("%d destinations added: Presets are at %.1f px, want under the routes, below %.1f px", i, top, empty)
		}
		popTyped(b, "dst", []string{"DSM4", "DSM5", "TX 2"}[i])
		b.eval(`document.getElementById('dst-add').click(); true`)
		b.waitFor("one more destination", fmt.Sprintf(`document.querySelectorAll('#dst-chips .bl-chip__remove').length === %d`, i+1))
		realKey(b, "Escape", "Escape", 27)
		b.waitFor("the list closes", `document.getElementById('dst-menu').hidden`)
	}
	if got := b.eval(`(() => { const u = [...document.querySelectorAll('.sode__below, .sode__below *:not(.sode__bar, .sode__bar *)')]; return u.filter((n) => /auto|scroll/.test(getComputedStyle(n).overflowY)).length; })()`); got != 0.0 {
		t.Errorf("%v parts under the boxes scroll", got)
	}
	b.eval(`document.getElementById('clear-all').click(); true`)
	if got, top := places("cleared"); got != sides || math.Abs(top-empty) > 0.5 {
		t.Errorf("after Clear, Presets are at %s, %.1f px, want %s, %.1f px", got, top, sides, empty)
	}
	b.check()
}

func TestChromeButtonsStayInPlaceFilters(t *testing.T) {
	stillRun(t, []stillCase{
		{"Filters Save as", stillFilters, "#filters", "#flt-set-saveas", `!document.getElementById('flt-set-name-row').hasAttribute('data-slot-off')`},
		{"Filters Code", stillFilters, "#filters", "#flt-code", `document.getElementById('flt-code').getAttribute('aria-pressed') === 'true'`},
		{"Filters Delete", stillFilters, "#filters", "#flt-set-del", `document.getElementById('flt-set-del').textContent === 'Confirm delete'`},
		{"Filters Add rule", stillFilters, "#filters", ".sode__filters-add", `document.querySelectorAll('#flt-src .sode__filters-rule').length === 2`},
		{"Filters Clear all", stillFilters, "#filters", "#flt-clear", `true`},
		{"Filters on the phone, Add rule", func(p stillPage) {
			stillFiltersPhone(p)
		}, "", ".sode__filters-add", `document.querySelectorAll('#flt-src .sode__filters-rule').length === 2`},
		// The next step: the copy's row takes the place of the set's row, and no button of it is under the pointer.
		// TestChromePhoneDialogRoom has the rest of the dialog.
		{"Filters on the phone, Save as", func(p stillPage) {
			stillFiltersPhone(p)
		}, "", "#flt-set-saveas", `!document.getElementById('flt-set-name-row').hasAttribute('data-slot-off')`},
		{"Filters Save", stillFilters, "#filters", "#flt-save", `document.getElementById('filters').hidden`},
	})
	t.Run("Filters Router", stillFiltersRouter)
}

// The Router select shows with two routers. The set has number terms and no router, so its error note shows until the
// pick. Headless Chrome cannot press a row of a select's own list, so the press on the select makes the pick.
func stillFiltersRouter(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t)}, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.FilterSets = []config.FilterSet{{ID: "s1", Name: "Cams", Src: "1-20", Sode: true, Ext: true}}
	})
	srv := seamServer(t, a)
	for _, uid := range routerUIDs(a) {
		waitRouterRead(t, a, userKey(t, a, "Ana"), uid, "DSM1")
	}
	p := stillPage{tab: b, url: srv.URL}
	stillFilters(p)
	b.waitFor("the error of the number terms", `document.getElementById('flt-save').disabled`)
	b.eval(`(() => {
		const s = document.getElementById('flt-router');
		s.addEventListener('mousedown', (e) => {
			e.preventDefault();
			s.value = s.options[2].value;
			s.dispatchEvent(new Event('change', { bubbles: true }));
		}, { once: true });
		return true;
	})()`)
	b.pressHoldsStill("Filters Router", "#filters", "#flt-router", `document.getElementById('flt-router').selectedIndex === 2 && !document.getElementById('flt-save').disabled`)
	b.check()
}

func TestChromeButtonsStayInPlacePresets(t *testing.T) {
	stillRun(t, []stillCase{
		{"Presets Save", stillPresetEdited(false), "#presets", "#presets-save", `/^Saved/.test(document.getElementById('presets-note').textContent)`},
		{"Presets Close with unsaved edits", stillPresetEdited(false), "#presets", "#presets-close", `document.getElementById('presets-note').textContent !== ''`},
		{"Presets Duplicate", stillPreset("Studio"), "#presets", "#presets-duplicate", `/^Saved a copy/.test(document.getElementById('presets-note').textContent)`},
		{"Presets Item link", stillPreset("Studio"), "#presets", "#presets-link", `!!document.querySelector('#presets .sode__itemlink')?.offsetParent`},
		{"Presets Add routes", stillPreset("Studio"), "#presets", "#presets-add", `!!document.querySelector('.sode-menubtn__menu:not([hidden])')`},
		{"Presets New preset", stillPreset("Studio"), "#presets", "#presets-new", `document.getElementById('presets-name').value === 'New preset'`},
		{"Presets, choose another", stillPreset("Studio"), "#presets", `#presets-list [data-ref="global:p2"]`, `document.getElementById('presets-name').value === 'Stage'`},
		{"Presets Delete", stillPreset("Old"), "#presets", "#presets-delete", `document.getElementById('presets-delete').textContent === 'Confirm delete'`},
		{"Presets Delete, confirmed", func(p stillPage) {
			stillPresets(p, "Old", false)
			p.click("#presets-delete")
		}, "#presets", "#presets-delete", `document.getElementById('presets-note').textContent === 'Deleted Old.'`},
		{"Phone Presets Save", stillPresetEdited(true), "#presets", "#presets-save", `/^Saved/.test(document.getElementById('presets-note').textContent)`},
		{"Phone Presets Delete", func(p stillPage) { stillPresets(p, "Studio", true) }, "#presets", "#presets-delete", `document.getElementById('presets-delete').textContent === 'Confirm delete'`},
	})
}

func TestChromeButtonsStayInPlaceSettings(t *testing.T) {
	stillRun(t, []stillCase{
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
		{"Settings Save, not all written", stillNotAllWritten, ".sode__savebar", "#review-save", `/not complete/.test(document.getElementById('settings-err').textContent) && !document.getElementById('settings-err').hidden`},
		{"Clear History armed", stillSettings, "#settings-view", "#clear-history", `!document.getElementById('clear-step2').hidden`},
		{"Users Remove armed", stillUsers, ".sode__users-dlg", ".sode__users-row:nth-of-type(2) .sode__users-rm", `!!document.querySelector('.sode__users-rm.bl-btn--danger')`},
		{"Profile Remove", stillProfile, ".sode__profiles-dlg", `.sode__profiles-row [aria-label^="Remove"]`, `!!document.querySelector('.sode__profiles-row .bl-btn--danger')`},
	})
}

func TestChromeButtonsStayInPlaceGridEditor(t *testing.T) {
	stillRun(t, []stillCase{
		{"Grid popup, the first crosspoint", func(p stillPage) {
			stillMain(p)
			p.click("#clear-all")
			realKeyMods(p.tab, "e", "KeyE", 69, modCtrl)
			p.waitFor("the grid draws", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
			gridShow(p.tab, 1, 5)
		}, "#grid-pop", `#grid-pop .sode-gridpanel__xp[data-src="2"][data-dst="6"]`, `!document.querySelector('.sode-gridpop__take').disabled`},
		{"Grid popup Clear", stillGrid, "#grid-pop", ".sode-gridpop__clear", `document.querySelector('.sode-gridpop__clear').disabled`},
		{"Grid popup Take", stillGrid, "#grid-pop", ".sode-gridpop__take", `!document.getElementById('confirm').hidden`},
		{"Grid popup Save as preset", stillGrid, "#grid-pop", ".sode-gridpop__save", `!!document.getElementById('preset-save-name')?.offsetParent`},
		{"Panel editor Save", stillEditor, "main", "#ed-save", `document.getElementById('ed-state').textContent === 'Saved'`},
		{"Panel editor Share", stillEditor, "main", "#ed-share", `true`},
	})
}

func TestChromeButtonsStayInPlacePhone(t *testing.T) {
	stillRun(t, []stillCase{
		{"Phone Source, Next", stillPhone("src"), "#m-bar .sode-m__actions", "#m-go", `document.getElementById('m-bar').dataset.step === 'dst'`},
		{"Phone Destination, Next", stillPhone("dst"), "#m-bar .sode-m__actions", "#m-go", `document.getElementById('m-bar').dataset.step === 'lvl'`},
		{"Phone Destination, Add", stillPhone("dst"), "#m-bar .sode-m__actions", "#m-add", `document.getElementById('m-dst').value === ''`},
		{"Phone Levels, pick", stillPhone("lvl"), ".sode-m__composer", "#m-picks > button:nth-child(3)", `document.getElementById('m-lvl').value !== ''`},
		{"Phone Confirm, the router changes", func(p stillPage) {
			stillPhone("lvl")(p)
			p.click("#m-go")
			p.waitFor("the sheet", `!document.getElementById('m-sheet').hidden && !document.getElementById('m-slide').classList.contains('sode__slide--locked')`)
			stillRouterChange(p)
		}, "#m-sheet", "#m-sheet-title", `document.querySelectorAll('#m-sheet-body .sode-preview__srcs > div').length > 16`},
		{"Phone Source, no match", func(p stillPage) {
			stillPhone("src")(p)
			p.eval(`document.getElementById('m-src').select(); true`)
			p.call("Input.insertText", map[string]any{"text": "zzzz"})
			p.waitFor("no matches", `document.getElementById('m-matches').textContent === 'No source matches "zzzz".'`)
			// The refused field shakes in place.
			p.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
		}, "#mobile-view", "#m-go", `document.getElementById('m-nomatch').textContent === 'No match'`},
		{"Phone Source, Cancel", stillPhone("src"), "#m-bar", "#m-cancel", `document.getElementById('m-src').value === ''`},
		{"Phone Filters", func(p stillPage) { p.home(true) }, ".sode-m__composer", "#m-filters", `!document.getElementById('m-filterbox').hidden`},
		{"Phone History Filter", stillHistoryFind(true), "#m-history-find", `#m-history-find label[for="m-history-find-mode-filter"]`, `document.querySelector('#m-filterbox [data-search-src]').placeholder === 'Filter by Source'`},
		{"Phone History Next match", stillHistoryFind(true), "#m-history-find", `#m-history-find [data-dir="1"]`, stillFindAt("#m-history-find", 2)},
		{"Phone Undo in the History head", func(p stillPage) {
			p.home(true)
			p.phoneTake()
			p.waitFor("Undo", `!document.getElementById('m-undo').matches('[aria-disabled="true"]')`)
			p.eval(`new Promise((r) => setTimeout(() => r(true), 1100))`) // a tap this soon after the take does nothing
		}, "#mobile-view", "#m-undo", `!document.getElementById('m-sheet').hidden`},
		{"Phone Levels, No levels", stillPhone("lvl"), ".sode-m__composer", "#m-all", `document.getElementById('m-lvl').placeholder === 'none'`},
		{"Phone, Dismiss of a result", func(p stillPage) {
			p.home(true)
			p.eval(`import('/banner.js').then((m) => { m.showResult('error', 'Take failed', 'DSM1: no answer', null, 'fixFailed'); return true; })`)
			p.wait("#m-result .sode__banner-x")
		}, ".sode-m__stage", "#m-result .sode__banner-x", `!document.querySelector('#m-result > *')`},
		{"Phone Levels, Go", stillPhone("lvl"), ".sode-m__composer", "#m-go", `!document.getElementById('m-sheet').hidden`},
		{"Phone Destination, Next chip", func(p stillPage) {
			stillLast(p)
			p.home(true)
			p.eval(`document.getElementById('m-src').focus(); true`)
			p.waitFor("Next source", `!!document.querySelector('#m-next-chip:enabled')?.offsetParent`)
			p.click("#m-next-chip")
			p.waitFor("the Destination step", `document.getElementById('m-bar').dataset.step === 'dst' && !!document.querySelector('#m-next-chip:enabled')`)
		}, "", "#m-next-chip", `document.getElementById('m-bar').dataset.step === 'lvl'`},
		// Last, since the Scale stays.
		{"Phone Destination, Next at Scale 150 on 320 px", func(p stillPage) {
			stillPhone("dst")(p)
			p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 320, "height": 640, "deviceScaleFactor": 1, "mobile": true})
			p.eval(`import('/device.js').then((m) => { m.setPref('scale', '150'); return true; })`)
			p.waitFor("Scale 150, all in the screen", `parseFloat(getComputedStyle(document.documentElement).fontSize) >= 24 && document.getElementById('m-go').getBoundingClientRect().right <= innerWidth`)
		}, "#m-bar .sode-m__actions", "#m-go", `document.getElementById('m-bar').dataset.step === 'lvl'`},
	})
}

// Next and Go share one place on the phone, so a quick second tap on Next is a tap on Go. It does nothing. A later tap
// opens the Confirm sheet, which sends on a slide only.
func TestChromePhoneNextTappedAgainSendsNothing(t *testing.T) {
	b := startBrowser(t)
	b.patience = 60 * time.Second
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	stillPhone("dst")(stillPage{tab: b, url: srv.URL})
	b.stillBoxes("#m-go")
	xy := b.eval(`(() => { const r = document.getElementById('m-go').getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`).([]any)
	taps := func() {
		for range 4 {
			for _, kind := range []string{"mousePressed", "mouseReleased"} {
				b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": xy[0], "y": xy[1], "button": "left", "clickCount": 1})
			}
		}
	}
	taps()
	b.waitFor("the Levels step", `document.getElementById('m-bar').dataset.step === 'lvl'`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 1000))`)
	if b.eval(`document.getElementById('m-sheet').hidden`) != true {
		t.Error("a quick second tap on Next opened the Confirm sheet")
	}
	taps()
	b.waitFor("the Confirm sheet", `!document.getElementById('m-sheet').hidden`)
	b.shot("sheet")
	// Longer than the lockout, so a take that waits for it would show.
	b.eval(`new Promise((r) => setTimeout(() => r(true), 1000))`)
	if n := evalNum(b, `import('/core.js').then((m) => m.S.hist.length)`); n != 0 {
		t.Errorf("the taps on Next and Go made %v History entries, want 0", n)
	}
	if b.eval(`document.getElementById('m-sheet').hidden`) == true {
		t.Error("the Confirm sheet closed on a tap")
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
