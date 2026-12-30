package app

import "testing"

// The simulator's numberOffset is 1, so the ID that people see is one more than the stored n.
//
// The editor always shows the ID of a Source and a Destination, in the square and in the facts blocks. The panel page
// shows it only for a cell with Show ID, with its text hidden too.
func TestChromeEditorCellShowsID(t *testing.T) {
	b, a, ana, id := editorTab(t, `{"name":"IDs","rows":2,"cols":4,"settings":{"mode":"instant","askInstanceName":false},"cells":[
		{"r":1,"c":1,"kind":"source","n":1},{"r":1,"c":2,"kind":"source","n":3,"art":"icon:tv","hideText":true},
		{"r":1,"c":3,"kind":"destination","n":2},{"r":1,"c":4,"kind":"take"},{"r":2,"c":1,"kind":"source","n":4}]}`)
	b.call("Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true})
	b.eval(`window.sq = (r, c) => document.querySelector('.sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]');
		window.ids = () => [1, 2, 3, 4].map((c) => sq(1, c).querySelector('.sode-ed__id')?.textContent || '-').join();
		window.facts = () => [...document.querySelectorAll('#panel-ed-cell .sode-facts .bl-kv__item')].map((n) => n.children[0].textContent + ': ' + n.children[1].textContent).join(' | ');
		window.rows = () => [...document.querySelectorAll('.sode-ed__menu .sode-facts .bl-kv__item')].map((n) => n.children[0].textContent + ': ' + n.children[1].textContent).join(' | ');
		window.first = () => { const m = document.querySelector('.sode-ed__menu'); return m.querySelector('.bl-menu__item').getBoundingClientRect().top - m.getBoundingClientRect().top; };
		window.clipped = () => [...document.querySelectorAll('.sode-ed__menu .bl-kv__item')].some((n) => n.getBoundingClientRect().bottom > document.querySelector('.sode-ed__menu .sode-facts').getBoundingClientRect().bottom + 0.5);
		window.box = () => document.getElementById('ed-cell-showid'); true`)
	b.waitFor("each Source and Destination square has its ID", `ids() === '2,4,3,-' && sq(1, 1).querySelector('.sode-ed__text').textContent === 'Bars'`)
	pressSquare(b, 1, 1, false)
	b.waitFor("one cell", `facts() === 'ID: 2 | Name: Bars | Type: Source' && !box().checked && !box().disabled`)
	b.waitFor("the smart menu shows the same", `rows() === facts() && !clipped()`)
	b.eval(`window.at = first(); true`)
	b.shot("one")
	pressSquare(b, 1, 4, true)
	b.waitFor("several cells", `facts() === 'Cells: 4 | Type: Mixed | Source IDs: 2 to 4 | Destination IDs: 3'`)
	b.waitFor("the menu's items stay in place", `rows() === facts() && !clipped() && first() === at`)
	b.shot("many")
	b.eval(`box().click(); true`)
	b.waitFor("Show ID on", `box().checked && !box().indeterminate`)
	pressSquare(b, 2, 1, false)
	b.waitFor("the other cell is off", `facts().startsWith('ID: 5') && !box().checked`)
	pressSquare(b, 1, 4, false)
	b.waitFor("a Take has no ID to show", `facts() === 'Type: Take' && box().disabled`)
	pressSquare(b, 2, 3, false)
	b.waitFor("an empty square", `rows() === 'Type: Empty' && first() === at`)
	b.shot("empty")
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.eval(`window.blPrefs.set('scale', '150'); window.blPrefs.set('density', '3'); true`)
	pressSquare(b, 1, 1, false)
	pressSquare(b, 1, 3, true)
	b.waitFor("Scale 150: every item is inside the menu and the window", `(() => { const m = document.querySelector('.sode-ed__menu').getBoundingClientRect(), it = [...document.querySelectorAll('.sode-ed__menu > li')].at(-1).getBoundingClientRect(); return !clipped() && it.height > 0 && it.bottom <= m.bottom && m.bottom <= innerHeight; })()`)
	b.eval(`for (const [k, v] of [['cols', 8], ['rows', 4]]) { const i = document.getElementById('ed-' + k); i.value = v; i.dispatchEvent(new Event('input', { bubbles: true })); i.dispatchEvent(new Event('change', { bubbles: true })); } true`)
	b.waitFor("a small square keeps its whole ID", `(() => { const s = sq(1, 1), i = s.querySelector('.sode-ed__id'), r = document.createRange(); r.selectNodeContents(i.lastChild); const t = r.getBoundingClientRect(), c = s.getBoundingClientRect(); return document.querySelectorAll('#ed-grid .sode-ed__sq').length > 20 && c.width < 60 && t.width > 0 && t.top >= c.top && t.bottom <= c.bottom && t.left >= c.left && t.right <= c.right; })()`)
	b.shot("small")
	b.eval(`window.blPrefs.set('scale', '100'); window.blPrefs.set('density', '2'); true`)
	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitSaved("saved")
	for i, x := range page1Cells(readPanel(t, a, ana, id)) {
		if got, want := x.(map[string]any)["showId"], []any{true, true, true, nil, nil}[i]; got != want {
			t.Errorf("cell %d stored showId %v, want %v", i, got, want)
		}
	}

	b.eval(`location.href = location.href.replace(/editor.*/, '` + id + `'); true`)
	b.waitFor("the live cells show the IDs that are on", `[...document.querySelectorAll('.sode-panel__cell')].map((n) => n.querySelector('.sode-panel__id')?.textContent || '-').join() === '2,4,3,-,-'`)
	b.waitFor("with the text hidden, the ID is under the artwork", `(() => {
		const cell = document.querySelectorAll('.sode-panel__cell')[1], r = (s) => cell.querySelector(s).getBoundingClientRect();
		const c = cell.getBoundingClientRect(), id = r('.sode-panel__id');
		return r('.sode-panel__text').width <= 1 && r('.sode-panel__art').bottom <= id.top + 0.5 && id.bottom <= c.bottom && id.width > 0;
	})()`)
	b.shot("live")
	b.check()
}
