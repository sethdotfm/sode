package app

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// The panel part of the strict owner rule in AGENTS.md, with the check and the table form of still_browser_test.go.

func (p stillPage) run(id string, w, h int, phone bool) {
	p.t.Helper()
	p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": phone})
	p.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": phone, "maxTouchPoints": 5})
	p.open(p.url + "/panels/" + id)
	ready := `document.querySelector('.sode-panel__cell--source')?.textContent.includes('Zoom')`
	if id == p.grid {
		ready = `!!document.querySelector('.sode-gridpanel__xp:not([hidden])')`
	}
	p.waitFor("the panel runs", ready+` && document.fonts.status === 'loaded' && !document.documentElement.hasAttribute('data-sode-lock')`)
}

func (p stillPage) editor(id string) {
	p.t.Helper()
	p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	p.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": false})
	p.home(false)
	p.open(p.url + "/panels/editor?panel=" + id)
	p.waitFor("the loaded panel", `document.getElementById('ed-name')?.value.startsWith('Still ') && document.getElementById('ed-state').textContent === 'Saved' && !document.documentElement.dataset.sodeLock && document.fonts.status === 'loaded'`)
	p.eval(`document.getElementById('side-tab-panel')?.click() ?? [...document.querySelectorAll('#ed-side [role=tab]')].find((x) => x.textContent === 'Panel')?.click(); true`)
}

// list opens the panels list and presses one action of the Buttons panel.
func (p stillPage) list(act string) {
	p.t.Helper()
	p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	p.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": false})
	p.open(p.url + "/panels")
	sel := fmt.Sprintf(`#panels-detail [data-act=%s]`, act)
	p.wait(sel)
	p.click(sel)
}

const (
	stillRefused = `!document.getElementById('panel-status').hidden`
	stillSource  = `.sode-panel__cell--source`
)

func stillButtons(w, h int, phone bool) func(stillPage) {
	return func(p stillPage) { p.run(p.buttons, w, h, phone) }
}

func stillGridRun(w, h int, phone bool) func(stillPage) {
	return func(p stillPage) { p.run(p.grid, w, h, phone) }
}

func stillEditorOf(p stillPage) { p.editor(p.buttons) }

// stillCell opens the editor with one square selected. menu is the smart menu item whose flyout opens too, or "".
func stillCell(r, c1, c2 int, menu string) func(stillPage) {
	return func(p stillPage) {
		p.t.Helper()
		p.editor(p.buttons)
		pressSquare(p.tab, r, c1, false)
		if c2 != c1 {
			pressSquare(p.tab, r, c2, true)
		}
		// During a drag the menu takes no pointer.
		p.eval(`document.dispatchEvent(new PointerEvent('pointerup', { bubbles: true })); true`)
		p.waitFor("the smart menu", `!!document.querySelector('.sode-ed__menu .bl-menu__item')?.offsetParent`)
		if menu == "" {
			return
		}
		// The pointer is on the item, as in use.
		p.eval(fmt.Sprintf(`(() => { const i = [...document.querySelectorAll('.sode-ed__menu .bl-menu__item')].find((x) => x.textContent.includes(%q)); i.parentElement.dataset.still = 'item'; return true; })()`, menu))
		pointAt(p.tab, `.sode-ed__menu [data-still=item] > .bl-menu__item`)
		p.eval(`new Promise((ok) => setTimeout(ok, 300))`)
		// The still check leaves out a menu, so the case itself compares the places of the flyout's buttons.
		p.eval(`window.flyAt = () => [...document.querySelectorAll('.sode-ed__menu .sode-arttool [data-choice^="label:"], .sode-ed__menu .sode-ed__sub button')].map((x) => { const r = x.getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round); }).join(); window.fly = flyAt(); true`)
	}
}

func TestChromeButtonsStayInPlacePanels(t *testing.T) {
	stillRun(t, []stillCase{
		{"Buttons panel, a refused source", stillButtons(1440, 900, false), "main", stillSource, stillRefused},
		{"Buttons panel, narrow", stillButtons(820, 700, false), "main", stillSource, stillRefused},
		{"Buttons panel, phone", stillButtons(375, 812, true), "main", stillSource, stillRefused},
		{"Buttons panel, normal width", func(p stillPage) {
			p.run(p.buttons, 1440, 900, false)
			p.click("#panel-full")
		}, "main", stillSource, stillRefused},
		{"Buttons panel, kiosk", func(p stillPage) {
			p.run(p.buttons, 1440, 900, false)
			p.click("#panel-kiosk")
		}, "main", stillSource, stillRefused},
		{"Live Editor, a refused source", func(p stillPage) {
			p.editor(p.buttons)
			p.click("#ed-live")
			p.waitFor("the run", `document.querySelector('#ed-live-view .sode-panel__cell--source')?.textContent.includes('Zoom')`)
		}, "#ed-live-view", "#ed-live-view " + stillSource, `!document.querySelector('#ed-live-view .sode-panel__status').hidden`},
		{"Grid panel, a crosspoint", stillGridRun(1440, 900, false), "main", `.sode-gridpanel__xp[data-src="13"][data-dst="4"]`, `!document.getElementById('panel-take').disabled`},
		{"Grid panel, phone, a crosspoint", stillGridRun(375, 812, true), "main", `.sode-gridpanel__xp[data-src="2"][data-dst="1"]`, `!document.getElementById('panel-take').disabled`},
		{"Grid panel, phone, a level", func(p stillPage) {
			p.run(p.grid, 375, 812, true)
			p.click("#panel-more")
		}, "main", "#panel-lvl-pick > button:nth-child(3)", `document.getElementById('panel-lvl').value !== ''`},
		{"Grid panel, phone, all levels", func(p stillPage) {
			p.run(p.grid, 375, 812, true)
			p.click("#panel-more")
		}, "main", "#panel-lvl-all", `true`},
		{"Editor, Copy link", stillEditorOf, "main", "#ed-copylink", `!document.getElementById('ed-status').hidden`},
		{"Editor, the sidebar's Copy link", stillEditorOf, "main", "#ed-side .sode-linkrow button", `document.querySelector('#ed-side .sode-linkrow [role=status]').textContent !== ''`},
		{"Editor, landscape", stillEditorOf, "main", "label:has(> #ed-set-landscape)", `document.getElementById('ed-fullscreen-note').textContent !== ''`},
		{"Editor, Multiview", stillEditorOf, "main", "label:has(> #ed-set-multiview)", `document.getElementById('ed-fixed-find').disabled`},
		{"Editor, Add Page", stillEditorOf, "main", "#ed-page-add", `document.querySelectorAll('.sode-pages__row').length === 2`},
		{"Editor, rename a Page", stillEditorOf, ".sode-pages__tools", `[data-act="rename"]`, `!!document.querySelector('.sode-pages__rename')`},
		{"Editor, Save template", func(p stillPage) {
			p.editor(p.buttons)
			p.click("#ed-templates")
			p.waitFor("the empty list", `document.querySelector('.sode-tpl__list')?.textContent.includes('No templates yet')`)
		}, ".bl-modal:has(#tpl-save)", "#tpl-save", `!!document.querySelector('.sode-tpl__row')`},
		{"Editor, the Label selector", stillCell(4, 7, 7, ""), "main", `#ed-cell-label [data-choice="label:top"]`, `document.querySelector('#ed-cell-label [data-choice="label:top"]').getAttribute('aria-pressed') === 'true'`},
		{"Editor, the Label selector of the Artwork flyout", stillCell(4, 7, 7, "Artwork"), "body", `.sode-arttool [data-choice="label:top"]`, `flyAt() === fly && document.querySelector('#ed-cell-label [data-choice="label:top"]').getAttribute('aria-pressed') === 'true'`},
		{"Editor, the first letter of a cell's text", func(p stillPage) {
			stillCell(1, 1, 1, "")(p)
			p.wait("#ed-cell-caption")
			p.eval(`document.querySelector('.sode__field:has(> #ed-cell-caption) > label').addEventListener('click', (e) => { e.preventDefault(); const i = document.getElementById('ed-cell-caption'); i.value = 'Q'; i.dispatchEvent(new Event('input', { bubbles: true })); }); true`)
		}, "#ed-side", ".sode__field:has(> #ed-cell-caption) > label", `document.querySelector('#ed-grid .is-sel')?.textContent.includes('Q') && !document.getElementById('ed-save').disabled`},
		{"Editor, Show ID", stillCell(1, 1, 1, ""), "main", "label:has(> #ed-cell-showid)", `document.getElementById('ed-cell-showid').checked`},
		{"Editor, Multi-select", stillCell(1, 1, 2, "Multi-select"), "body", `.sode-ed__menu [data-still=item] .bl-menu__sub li:nth-child(4) .bl-menu__item`, `[...document.querySelectorAll('.sode-ed__sub [aria-current]')].some((x) => x.textContent.includes('Down, then across'))`},
		{"Editor, Sources follow the router", func(p stillPage) { p.editor(p.grid) }, "main", "label:has(> #ed-sources-all)", `!document.getElementById('ed-sources-all').checked`},
		{"Editor, Add all", func(p stillPage) {
			p.editor(p.grid)
			p.eval(`document.getElementById('ed-sources-all').click(); true`)
			p.waitFor("its own list", `!document.getElementById('ed-sources-clear').matches('[aria-disabled="true"]')`)
			p.eval(`document.getElementById('ed-sources-clear').click(); (() => { const f = document.getElementById('ed-sources-find'); f.value = 'cam'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
			p.wait("#ed-sources-add")
		}, "#ed-sources-col .sode-edge__add", "#ed-sources-add", `/^All \d+ matches are on the panel\. Clear the search to see more\.$/.test(document.getElementById('ed-sources-router-empty').textContent)`},
		{"Share, Copy link", func(p stillPage) {
			p.list("share")
			p.wait(".sode-ov__share .sode-linkrow button")
		}, ".sode-ov__share", ".sode-ov__share .sode-linkrow button", `document.querySelector('.sode-ov__share .sode-linkrow [role=status]').textContent !== ''`},
		{"Push, tick a panel", func(p stillPage) {
			p.list("push")
			p.wait(".sode-ov__push")
		}, ".bl-modal:has(.sode-ov__push)", ".sode-ov__people label", `document.querySelector('.sode-ov__push').textContent.includes('1 panel')`},
	})
}

// Four fills from Find: the selection moves on each, and the flyout, the menu and the scroll of the list stay.
func TestChromeButtonsStayInPlaceFind(t *testing.T) {
	stillRun(t, []stillCase{{"Editor, Find", func(p stillPage) {
		stillCell(2, 1, 1, "Find")(p)
		realClick(p.tab, `.sode-ed__menu [data-still=item] > .bl-menu__item`)
		p.waitFor("the list", `document.querySelectorAll('.sode-ed__menu .sode-find__row').length > 40`)
		p.eval(`document.querySelector('.sode-ed__menu .sode-find__list').scrollTop = 300; true`)
		at := `JSON.stringify(['.sode-ed__menu', '.sode-ed__menu .sode-find input', '.sode-ed__menu .sode-find__list'].map((s) => { const r = document.querySelector(s).getBoundingClientRect(); return [r.x, r.y, r.width].map(Math.round); })) + document.querySelector('.sode-ed__menu .sode-find__list').scrollTop`
		sel := `document.querySelector('#ed-grid .is-sel')?.dataset.c`
		was := p.eval(at)
		p.eval(`(() => { const l = document.querySelector('.sode-ed__menu .sode-find__list').getBoundingClientRect(); window.spot = [l.x + 80, l.y + 100]; return true; })()`)
		spot := p.eval(`spot`).([]any)
		for i := range 4 {
			from := p.eval(sel)
			p.mouse("mouseMoved", spot[0].(float64), spot[1].(float64)+float64(i%2))
			p.mouse("mousePressed", spot[0].(float64), spot[1].(float64)+float64(i%2))
			p.mouse("mouseReleased", spot[0].(float64), spot[1].(float64)+float64(i%2))
			p.waitFor("the next square", fmt.Sprintf(`%s && %s !== %q`, sel, sel, from))
			p.eval(`new Promise((r) => setTimeout(() => r(true), 150))`)
			if now := p.eval(at); now != was {
				p.t.Errorf("fill %d moved Find\nwas %v\nnow %v", i+1, was, now)
			}
		}
	}, "main", "#ed-copylink", `!document.getElementById('ed-status').hidden`}})
}

// TestChromePanelSignInKeepsCells: a sign-out, and a longer user name after it, move no cell and no header button.
func TestChromePanelSignInKeepsCells(t *testing.T) {
	stillRun(t, []stillCase{{"Buttons panel, narrow", func(p stillPage) {
		p.run(p.buttons, 820, 700, false)
		boxes := func() string {
			return p.eval(`JSON.stringify([...document.querySelectorAll('.sode-panel__cell, .sode-panels__head button, .sode-panels__head a')].filter((n) => n.offsetParent).map((n) => { const r = n.getBoundingClientRect(); return [n.id, r.x, r.y, r.width, r.height].join(' '); }))`).(string)
		}
		was := boxes()
		for _, who := range []string{``, `Signed in as A very long user name`} {
			p.eval(fmt.Sprintf(`(() => { const n = document.querySelector('.sode-lock__who-name'); n.textContent = %q; return new Promise((r) => setTimeout(() => r(true), 300)); })()`, who))
			if now := boxes(); now != was {
				p.t.Errorf("with the name %q the controls moved\nwas %s\nnow %s", who, was, now)
			}
		}
	}, "main", stillSource, stillRefused}})
}

const panelBoxes = `JSON.stringify([...document.querySelectorAll('.sode-panel__cell, #panel-take, #panel-clear, .sode-gridpanel__scroll')].filter((n) => n.getClientRects().length).map((n) => { const r = n.getBoundingClientRect(); return [n.id, r.x, r.y, r.width, r.height].map((v) => typeof v === 'number' ? Math.round(v * 2) / 2 : v).join(' '); }))`

// The row of the update banner holds it whole and covers nothing that takes a press.
const bannerClear = `(() => {
	const u = document.getElementById('panel-update').getBoundingClientRect();
	const cut = ['panel-snooze', 'panel-apply'].filter((id) => { const r = document.getElementById(id).getBoundingClientRect(); return r.width < 1 || r.left < u.left || r.right > u.right + 1 || r.top < u.top || r.bottom > u.bottom + 1 || r.right > innerWidth; });
	const over = [...document.querySelectorAll('.sode-panel__cell, #panel-take, #panel-clear, .sode-gridpanel__scroll')].filter((n) => { const r = n.getBoundingClientRect(); return r.width && r.left < u.right && r.right > u.left && r.top < u.bottom - 0.5 && r.bottom > u.top + 0.5; }).map((n) => n.id || n.className);
	return [...cut, ...over].join(', ');
})()`

// TestChromePanelBannerKeepsCells: "Panel changed" shows, counts, snoozes and applies with no cell moved.
func TestChromePanelBannerKeepsCells(t *testing.T) {
	b := startBrowser(t)
	b.patience = 60 * time.Second
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons := func(name string) string {
		cells := make([]string, 0, 32)
		for i := range 32 {
			kind := fmt.Sprintf(`"kind":"source","n":%d`, i+1)
			if i == 1 {
				kind = fmt.Sprintf(`"kind":"destination","n":%d`, simDst)
			} else if i == 30 {
				kind = `"kind":"clear"`
			} else if i == 31 {
				kind = `"kind":"take"`
			}
			cells = append(cells, fmt.Sprintf(`{"r":%d,"c":%d,%s}`, i/8+1, i%8+1, kind))
		}
		return fmt.Sprintf(`{"name":%q,"rows":4,"cols":8,"cells":[%s],"settings":{"mode":"take","askInstanceName":false}}`, name, strings.Join(cells, ","))
	}
	grid := func(name string) string {
		return fmt.Sprintf(`{"name":%q,"type":"grid","sources":{"members":"all"},"destinations":{"members":"all"},"settings":{"mode":"takeOnly","askInstanceName":false}}`, name)
	}
	signed := false
	for _, c := range []struct {
		name  string
		body  func(string) string
		w, h  int
		phone bool
		prep  string
	}{
		{"Buttons", buttons, 1440, 900, false, ""},
		{"Buttons, low window", buttons, 1000, 480, false, ""},
		{"Buttons, kiosk", buttons, 1440, 700, false, "#panel-kiosk"},
		{"Buttons, phone", buttons, 375, 812, true, ""},
		{"Grid, phone", grid, 375, 812, true, ""},
	} {
		t.Run(c.name, func(sub *testing.T) {
			b.t = sub
			defer func() { b.t = t }()
			id := makePanel(t, a, ana, c.body("Before"))
			p := stillPage{tab: b, url: srv.URL}
			p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": c.w, "height": c.h, "deviceScaleFactor": 1, "mobile": c.phone})
			p.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": c.phone, "maxTouchPoints": 5})
			p.open(p.url + "/panels/" + id)
			if !signed {
				signInOnPad(b)
				signed = true
			}
			p.waitFor("the panel", `document.getElementById('panel-title').textContent === 'Before' && !document.documentElement.hasAttribute('data-sode-lock') && !!document.querySelector('.sode-panel__cell--source, .sode-gridpanel__xp:not([hidden])') && document.fonts.status === 'loaded'`)
			if c.prep != "" {
				p.click(c.prep)
				p.waitFor("the kiosk", `document.documentElement.hasAttribute('data-sode-kiosk')`)
			}
			p.eval(`new Promise((r) => setTimeout(() => r(true), 300))`)
			was := p.eval(panelBoxes).(string)
			same := func(when string) {
				sub.Helper()
				p.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
				if now := p.eval(panelBoxes).(string); now != was {
					sub.Errorf("%s moved the cells\nwas %s\nnow %s", when, was, now)
				}
			}
			if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, c.body("After")); rec.Code != 200 {
				sub.Fatalf("save: %d %s", rec.Code, rec.Body.String())
			}
			p.waitFor("the banner", `!document.getElementById('panel-update').hidden`)
			same("the banner")
			if bad := p.eval(bannerClear).(string); bad != "" {
				sub.Errorf("the banner cuts or covers: %s", bad)
			}
			b.shot("banner")
			apply := `document.getElementById('panel-apply').getBoundingClientRect().x`
			x := p.eval(apply)
			p.click("#panel-snooze")
			p.waitFor("the snooze", `getComputedStyle(document.getElementById('panel-snooze')).visibility === 'hidden'`)
			same("Snooze")
			if now := p.eval(apply); now != x {
				sub.Errorf("Snooze moved Apply now from %v to %v", x, now)
			}
			p.click("#panel-apply")
			p.waitFor("the new copy", `document.getElementById('panel-title').textContent === 'After' && document.getElementById('panel-update').hidden`)
			same("Apply now")
		})
	}
	b.check()
}

// TestChromeGridPanelPhoneTakeCount: Take and Clear hold still on the phone up to a count of three digits, at each Scale.
func TestChromeGridPanelPhoneTakeCount(t *testing.T) {
	stillRun(t, []stillCase{{"levels at Scale 130", func(p stillPage) {
		for _, scale := range []string{"100", "115", "150", "130"} {
			p.home(false)
			p.eval(`import('/device.js').then((m) => { m.setPref('scale', '` + scale + `'); return true; })`)
			p.run(p.grid, 375, 812, true)
			p.shot("scale-" + scale)
			if bad := p.eval(`(() => {
				const take = document.getElementById('panel-take'), clear = document.getElementById('panel-clear');
				const at = () => [take, clear].map((n) => { const r = n.getBoundingClientRect(); return [r.x, r.y, r.width, r.height].join(' '); }).join(' | ');
				const was = at(), html = take.innerHTML, bad = [];
				for (const word of ['Take 2', 'Take 20', 'Take 100']) {
					const w = document.createTreeWalker(take, NodeFilter.SHOW_TEXT);
					for (let n = w.nextNode(); n; n = w.nextNode()) if (/Take/.test(n.data)) n.data = word;
					if (at() !== was) bad.push(word + ': ' + was + ' to ' + at());
					take.innerHTML = html;
				}
				const chip = document.querySelector('.sode-gridpanel__chip'), num = chip.firstChild.data;
				chip.hidden = false;
				chip.firstChild.data = '100';
				if (chip.scrollWidth > chip.clientWidth || chip.getBoundingClientRect().width < 20 || chip.getBoundingClientRect().right > chip.parentNode.getBoundingClientRect().right + 0.5) bad.push('the chip cuts 100');
				if (at() !== was) bad.push('the chip moved Take');
				chip.firstChild.data = num;
				chip.hidden = !num;
				if (take.getBoundingClientRect().right > innerWidth) bad.push('Take is past the screen');
				if (clear.scrollWidth > clear.clientWidth + 2) bad.push('Clear is cut');
				return bad.join('; ');
			})()`).(string); bad != "" {
				p.t.Errorf("Scale %s: %s", scale, bad)
			}
		}
	}, "main", `.sode-gridpanel__xp[data-src="2"][data-dst="1"]`, `document.querySelector('.sode-gridpanel__chip').textContent === '1 staged' && !document.getElementById('panel-take').disabled`}})
}
