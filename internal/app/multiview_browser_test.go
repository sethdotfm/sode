package app

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// mvCell is a cell of the shown Page by its square.
func mvCell(r, c int) string {
	return fmt.Sprintf(`[...document.querySelectorAll('.sode-panel__cell')].find((x) => x.style.gridRowStart === '%d' && x.style.gridColumnStart === '%d')`, r, c)
}

func mvBody(settings string) string {
	return fmt.Sprintf(`{"name":"Producer","rows":2,"cols":4,"settings":%s,"pages":[
		{"id":"index","name":"Index","cells":[{"r":1,"c":1,"kind":"goToPage","page":"m2"}]},
		{"id":"m1","name":"Wall","cells":[
			{"r":1,"c":1,"kind":"destination","n":%d,"page":"cams"},
			{"r":1,"c":2,"kind":"destination","n":5,"page":"gone"},
			{"r":1,"c":3,"kind":"destination","n":7,"page":"off"},
			{"r":1,"c":4,"kind":"destination","n":8},
			{"r":2,"c":1,"kind":"goToPage","page":"index"}]},
		{"id":"m2","name":"Desk","cells":[{"r":1,"c":1,"kind":"destination","n":5,"page":"cams"},{"r":1,"c":2,"kind":"goToPage","page":"m1"}]},
		{"id":"cams","name":"Cams","cells":[
			{"r":1,"c":1,"kind":"source","n":%d},
			{"r":1,"c":2,"kind":"source","n":3},
			{"r":1,"c":3,"kind":"backToMultiview"},
			{"r":1,"c":4,"kind":"take"}]},
		{"id":"off","enabled":false,"cells":[]}]}`, settings, simDst, simSrc)
}

func TestChromeMultiviewPanel(t *testing.T) {
	b := startBrowser(t)
	sim, stopSim := startSimStoppable(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, mvBody(`{"mode":"take","multiview":true}`))
	waitNamesAndTally(t, a, ana)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.querySelector('.sode-lock.is-on')`)
	b.eval(`window.cell = (r, c) => [...document.querySelectorAll('.sode-panel__cell')].find((x) => x.style.gridRowStart === String(r) && x.style.gridColumnStart === String(c));
		window.at = () => localStorage.getItem('sode-panel-page-` + id + `');
		window.line = () => document.getElementById('panel-status').textContent; true`)
	press := func(r, c int) { b.eval(fmt.Sprintf(`cell(%d, %d).click(); true`, r, c)) }
	is := func(what, expr string) {
		t.Helper()
		b.waitFor(what, expr)
	}
	is("the index", `at() === 'index' && !!cell(1, 1)`)
	press(1, 1)
	is("the Desk multiview", `at() === 'm2'`)
	press(1, 2)
	is("the Wall multiview, with names", `at() === 'm1' && cell(1, 1).textContent.includes('DSM1')`)
	is("pips to a deleted and a disabled Page are greyed", `cell(1, 2).disabled && cell(1, 3).disabled && !cell(1, 1).disabled && !cell(1, 4).disabled`)
	press(1, 2)
	press(1, 4)
	is("a Destination cell with no target is only viewed", `at() === 'm1' && cell(1, 4).dataset.v === '1'`)
	b.shot("multiview-page")

	pressTwice(b, ".sode-panel__cell--destination", 150*time.Millisecond)
	is("the pip opened its Source Page", `at() === 'cams' && line() === 'Choose a source for DSM1.'`)
	b.eval(`new Promise((ok) => setTimeout(() => ok(true), 600))`)
	if s := b.eval(`cell(1, 1).dataset.s`); s == "pending" {
		t.Error("the second press of a double tap on the pip staged the source under it")
	}
	b.stillPressAt(".sode-panel__cell--source")
	is("a press after the guard stages it, on the same Page", `at() === 'cams' && cell(1, 1).dataset.s === 'pending' && !cell(1, 4).disabled`)
	is("the source says Staged, and Back to Multiview says Back", `cell(1, 1).dataset.state === 'next' && cell(1, 1).textContent.endsWith('Staged') && cell(1, 3).textContent === 'Back' && cell(1, 3).getAttribute('aria-label') === 'Back to Multiview'`)
	b.shot("source-page")
	press(1, 3)
	is("Back shows the pip staged", `at() === 'm1' && cell(1, 1).dataset.s === 'staged'`)
	press(1, 1)
	is("a press on the staged pip opens its Page and keeps the source staged", `at() === 'cams' && cell(1, 1).dataset.s === 'pending'`)
	press(1, 4)
	waitRouted(t, a, ana, simDst, simSrc)
	is("the Page stays after the take", `at() === 'cams' && cell(1, 1).dataset.s === 'current'`)
	press(1, 3)
	press(2, 1)
	press(1, 1)
	press(1, 1)
	is("the other multiview opened the shared Source Page", `at() === 'cams' && line().startsWith('Choose a source for') && !line().includes('DSM1')`)
	press(1, 3)
	is("Back returns to the multiview of the pip that was pressed", `at() === 'm2'`)

	save := func(settings string) {
		t.Helper()
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, mvBody(settings)); rec.Code != 200 {
			t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
		}
		b.waitFor("refresh banner", `!document.getElementById('panel-update').hidden`)
		b.eval(`document.getElementById('panel-apply').click(); true`)
		b.waitFor("the new copy", `document.getElementById('panel-update').hidden`)
	}
	press(1, 1)
	save(`{"mode":"instant","multiview":true}`)
	is("the live update keeps the Page and the pip", `at() === 'cams' && !cell(1, 3).disabled`)
	press(1, 2)
	waitRouted(t, a, ana, 5, 3)
	is("an Instant press keeps the Page", `at() === 'cams' && cell(1, 2).dataset.s === 'current'`)

	stopSim()
	is("Offline", `!document.getElementById('panel-offline').hidden`)
	press(1, 3)
	is("Back works while the panel is Offline", `at() === 'm2'`)
	press(1, 1)
	if got := b.eval(`at()`); got != "m2" {
		t.Errorf("a pip press while Offline went to %v", got)
	}
	b.check()
}

// With Multiview off, or with Fixed destination too, the stored pips do nothing.
func TestChromeMultiviewOff(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	for i, settings := range []string{`{"mode":"take"}`, fmt.Sprintf(`{"mode":"take","multiview":true,"fixedDests":[{"n":%d}]}`, simDst)} {
		id := makePanel(t, a, ana, mvBody(settings))
		key := `localStorage.getItem('sode-panel-page-` + id + `')`
		b.open(srv.URL + "/panels/" + id)
		if i == 0 {
			signInOnPad(b)
		}
		b.waitFor("the panel", `!document.querySelector('.sode-lock.is-on') && !!document.querySelector('.sode-panel__cell--goToPage')`)
		b.eval(`localStorage.setItem('sode-panel-page-` + id + `', 'm1'); location.reload(); true`)
		if i == 0 {
			b.waitFor("the names", `!!`+mvCell(1, 2)+` && `+mvCell(1, 1)+`.textContent.includes('DSM1')`)
			b.eval(mvCell(1, 2) + `.click(); true`)
			b.waitFor("a Destination cell with a stored target is only viewed", key+` === 'm1' && `+mvCell(1, 2)+`.dataset.v === '1' && !`+mvCell(1, 2)+`.disabled`)
		} else {
			b.waitFor("Fixed destination draws no Destination cell", key+` === 'm1' && !!document.querySelector('.sode-panel__cell--goToPage') && !document.querySelector('.sode-panel__cell--destination')`)
		}
		b.eval(`localStorage.setItem('sode-panel-page-` + id + `', 'cams'); location.reload(); true`)
		b.waitFor("Back to Multiview is greyed", `document.querySelector('.sode-panel__cell--backToMultiview')?.disabled === true`)
	}
	b.check()
}

// From the switch in the editor to a take: the Live Editor runs the panel first, then the panel page does.
func TestChromeMultiviewFromTheEditor(t *testing.T) {
	b, a, ana, id := editorTab(t, fmt.Sprintf(`{"name":"Producer","rows":2,"cols":4,"settings":{"mode":"take"},"pages":[
		{"id":"wall","name":"Wall","cells":[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"destination","n":5}]},
		{"id":"cams","name":"Cams","cells":[{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":4,"kind":"take"}]},
		{"id":"off","name":"Old","enabled":false,"cells":[]}]}`, simDst, simSrc))
	waitNamesAndTally(t, a, ana)
	b.eval(`window.$id = (id) => document.getElementById(id);
		window.sel = (r, c) => { const sq = document.querySelector('#ed-grid .sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]'); const q = sq.getBoundingClientRect(); const at = { bubbles: true, cancelable: true, button: 0, clientX: q.x + 4, clientY: q.y + 4 }; sq.dispatchEvent(new PointerEvent('pointerdown', at)); document.dispatchEvent(new PointerEvent('pointerup', at)); };
		window.type = (label) => [...document.querySelectorAll('.sode-ed__menu .bl-menu__sub .bl-menu__item')].find((x) => x.querySelector('span')?.textContent === label);
		window.opens = (v) => { const s = $id('ed-cell-page'); s.value = v; s.dispatchEvent(new Event('change')); };
		window.shown = () => !!$id('ed-cell-page').getClientRects().length; true`)
	tabTo := func(name string) { b.eval(`$id('tab-ed-` + name + `').click(); true`) }

	b.eval(`sel(2, 1); true`)
	b.waitFor("Type has no Back to Multiview while Multiview is off", `!!type('Take') && !type('Back to Multiview')`)
	b.eval(`sel(1, 1); true`)
	tabTo("cell")
	b.waitFor("a Destination cell has no Opens Page while Multiview is off", `!!$id('ed-cell-caption').getClientRects().length && !shown()`)
	tabTo("panel")
	b.eval(`$id('ed-set-multiview').click(); true`)
	b.waitFor("Multiview is on, so no fixed destination can be added", `$id('ed-set-multiview').checked && $id('ed-fixed-find').disabled`)
	b.shot("editor-switch")
	tabTo("cell")
	b.waitFor("Opens Page shows", `shown() && document.querySelector('label[for=ed-cell-page]').textContent === 'Opens Page' && $id('ed-cell-page').value === ''`)
	top := func() any {
		return b.eval(`JSON.stringify(['ed-cell-page', 'ed-cell-caption', 'ed-cell-size'].map((x) => { const r = $id(x).getBoundingClientRect(); return [r.x, r.y, r.width, r.height]; }))`)
	}
	was := top()
	b.eval(`opens('off'); true`)
	b.waitFor("the warning about a disabled Page", `$id('ed-cell-page-warn').textContent.includes('is disabled')`)
	b.shot("editor-opens-page")
	if now := top(); now != was {
		t.Errorf("Opens Page moved the fields: %v, was %v", now, was)
	}
	b.eval(`opens('cams'); true`)
	b.waitFor("the target is set", `$id('ed-cell-page').value === 'cams' && $id('ed-cell-page-warn').hasAttribute('data-slot-off')`)

	b.eval(`document.querySelectorAll('#ed-pages .sode-pages__row')[1].querySelector('[data-act="open"]').click(); true`)
	b.waitFor("Page 2", `!!document.querySelector('#ed-grid .sode-ed__sq--source')`)
	b.eval(`sel(1, 3); true`)
	b.waitFor("Type offers Back to Multiview", `!!type('Back to Multiview')`)
	b.eval(`type('Back to Multiview').click(); true`)
	b.waitFor("the cell is on the grid", `document.querySelector('#ed-grid .sode-ed__sq--backToMultiview')?.textContent === 'Back to Multiview'`)
	b.shot("editor-back-cell")
	b.eval(`$id('ed-save').click(); true`)
	b.waitSaved("saved")
	raw := apiSend(a, "GET", "/api/v1/panels/"+id, ana, "").Body.String()
	for _, want := range []string{`"multiview":true`, `"page":"cams"`, `"kind":"backToMultiview"`} {
		if !strings.Contains(raw, want) {
			t.Errorf("the save has no %s: %s", want, raw)
		}
	}

	b.eval(`document.querySelectorAll('#ed-pages .sode-pages__row')[0].querySelector('[data-act="open"]').click(); true`)
	b.waitFor("Page 1", `document.querySelectorAll('#ed-grid .sode-ed__sq--destination').length === 2`)
	b.eval(`$id('ed-live').click(); true`)
	live := `document.querySelector('#ed-live-view .sode-panel__cell--`
	b.waitFor("the Live Editor runs the Multiview Page", live+`destination')?.textContent.includes('DSM1')`)
	b.eval(live + `destination').click(); true`)
	b.waitFor("its pip opens the Source Page", live+`backToMultiview')?.textContent === 'Back'`)
	b.shot("live-editor")
	b.eval(live + `backToMultiview').click(); true`)
	b.waitFor("and Back returns", `!!`+live+`destination')`)

	b.leave.Store(true)
	b.eval(`location.href = '/panels/` + id + `'; true`)
	b.waitFor("the panel page", `!document.getElementById('ed-grid') && document.querySelector('.sode-panel__cell--destination')?.textContent.includes('DSM1') && !document.querySelector('.sode-lock.is-on')`)
	b.eval(`document.querySelector('.sode-panel__cell--destination').click(); document.querySelector('.sode-panel__cell--source').click(); document.querySelector('.sode-panel__take').click(); true`)
	waitRouted(t, a, ana, simDst, simSrc)
	b.check()
}

// stillPressAt is one press of the real mouse at the middle of sel.
func (b *tab) stillPressAt(sel string) {
	b.t.Helper()
	box := b.stillBoxes(sel)[0]
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": (box.Left + box.Right) / 2, "y": (box.Top + box.Bottom) / 2, "button": "left", "clickCount": 1})
	}
}
