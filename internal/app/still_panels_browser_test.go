package app

import (
	"fmt"
	"testing"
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
		{"Editor, Add Page", stillEditorOf, "main", "#ed-page-add", `document.querySelectorAll('.sode-pages__row').length === 2`},
		{"Editor, rename a Page", stillEditorOf, ".sode-pages__tools", `[data-act="rename"]`, `!!document.querySelector('.sode-pages__rename')`},
		{"Editor, Save template", func(p stillPage) {
			p.editor(p.buttons)
			p.click("#ed-templates")
			p.waitFor("the empty list", `document.querySelector('.sode-tpl__list')?.textContent.includes('No templates yet')`)
		}, ".bl-modal:has(#tpl-save)", "#tpl-save", `!!document.querySelector('.sode-tpl__row')`},
		{"Editor, Sources follow the router", func(p stillPage) { p.editor(p.grid) }, "main", "label:has(> #ed-sources-all)", `!document.getElementById('ed-sources-all').checked`},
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
