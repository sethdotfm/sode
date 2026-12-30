package app

import "testing"

// The simulator's numberOffset is 1, so the ID that people see is one more than the stored n.
//
// The ID of a Source and a Destination: always in the editor's square, in the block at the top of the Cell tab, and on
// the panel page only for a cell with Show ID, with its text hidden too.
func TestChromeEditorCellShowsID(t *testing.T) {
	b, a, ana, id := editorTab(t, `{"name":"IDs","rows":2,"cols":4,"settings":{"mode":"instant","askInstanceName":false},"cells":[
		{"r":1,"c":1,"kind":"source","n":1},{"r":1,"c":2,"kind":"source","n":3,"art":"icon:tv","hideText":true},
		{"r":1,"c":3,"kind":"destination","n":2},{"r":1,"c":4,"kind":"take"},{"r":2,"c":1,"kind":"source","n":4}]}`)
	b.call("Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true})
	b.eval(`window.sq = (r, c) => document.querySelector('.sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]');
		window.ids = () => [1, 2, 3, 4].map((c) => sq(1, c).querySelector('.sode-ed__id')?.textContent || '-').join();
		window.facts = () => [...document.querySelectorAll('#panel-ed-cell .sode-facts .bl-kv__item')].map((n) => n.children[0].textContent + ': ' + n.children[1].textContent).join(' | ');
		window.box = () => document.getElementById('ed-cell-showid'); true`)
	b.waitFor("each Source and Destination square has its ID", `ids() === '2,4,3,-' && sq(1, 1).querySelector('.sode-ed__text').textContent === 'Bars'`)
	pressSquare(b, 1, 1, false)
	b.waitFor("one cell", `facts() === 'ID: 2 | Name: Bars | Type: Source' && !box().checked && !box().disabled`)
	b.shot("one")
	pressSquare(b, 1, 4, true)
	b.waitFor("several cells", `facts() === 'Cells: 4 | Type: Mixed | Source IDs: 2 to 4 | Destination IDs: 3'`)
	b.eval(`box().click(); true`)
	b.waitFor("Show ID on", `box().checked && !box().indeterminate`)
	pressSquare(b, 2, 1, false)
	b.waitFor("the other cell is off", `facts().startsWith('ID: 5') && !box().checked`)
	pressSquare(b, 1, 4, false)
	b.waitFor("a Take has no ID to show", `facts() === 'Type: Take' && box().disabled`)
	b.shot("take")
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
