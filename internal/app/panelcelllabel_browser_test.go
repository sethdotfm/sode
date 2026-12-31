package app

import (
	"encoding/json"
	"fmt"
	"testing"
)

// The Label selector of the Artwork flyout: a preview, two cells in one undo step, and the save. Then the panel page
// draws the artwork at full strength in the room that the label leaves, and never under it.
func TestChromeEditorCellLabel(t *testing.T) {
	b, a, ana, id := editorTab(t, `{"name":"Labels","rows":2,"cols":4,"settings":{"mode":"instant","askInstanceName":false},"cells":[
		{"r":1,"c":1,"kind":"source","n":1,"art":"icon:video","artB":"2"},{"r":1,"c":2,"kind":"source","n":2,"art":"icon:tv","hideText":true},
		{"r":1,"c":3,"kind":"clear"},{"r":2,"c":1,"kind":"source","n":3,"art":"icon:tv"},
		{"r":2,"c":2,"rs":1,"cs":2,"kind":"source","n":4,"caption":"Studio North camera eleven","art":"icon:tv","labelPos":"bottom"}]}`)
	b.call("Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true})
	b.waitFor("grid drawn", `document.querySelectorAll('#ed-grid .sode-ed__sq.has-cell').length === 5`)
	pressSquare(b, 1, 1, false)
	pressSquare(b, 1, 4, true)
	b.eval(`window.tool = () => document.querySelector('.sode-arttool');
		window.sq = (r, c) => document.querySelector('.sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]');
		window.pos = () => [1, 2, 3].map((c) => sq(1, c).dataset.hideText ? 'hide' : sq(1, c).dataset.labelPos || '-').join();
		window.pressed = (root) => [...root.querySelectorAll('[data-choice^="label:"][aria-pressed="true"]')].map((x) => x.textContent).join();
		tool().parentElement.querySelector(':scope > .bl-menu__item').click(); true`)
	b.waitFor("the cells differ, so no choice is pressed", `getComputedStyle(tool()).display !== 'none' && pressed(tool()) === '' && pos() === '-,hide,-'`)
	b.eval(`tool().querySelector('[data-choice="label:top"]').focus(); true`)
	b.waitFor("a focused choice previews on the cells with artwork", `pos() === 'top,top,-' && tool().querySelector('.sode-find__note').textContent === 'Puts the label above the artwork on 2 cells. 1 cell with no artwork skipped. 1 empty square skipped.'`)
	b.shot("flyout")
	b.eval(`tool().querySelector('[data-choice="label:hide"]').focus(); true`)
	b.waitFor("the preview follows the focus", `pos() === 'hide,hide,-'`)
	b.eval(`key = (k) => document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true })); key('Escape'); true`)
	b.waitFor("Esc puts the look back and closes the menu", `document.querySelector('.sode-ed__menu').hidden && pos() === '-,hide,-'`)
	pressSquare(b, 1, 1, false)
	pressSquare(b, 1, 4, true)
	b.eval(`tool().parentElement.querySelector(':scope > .bl-menu__item').click(); tool().querySelector('[data-choice="label:top"]').click(); true`)
	b.waitFor("Top on both cells, pressed in both selectors", `pos() === 'top,top,-' && pressed(tool()) === 'Top' && pressed(document.getElementById('ed-cell-label')) === 'Top'`)
	b.eval(`document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'z', ctrlKey: true, bubbles: true, cancelable: true })); true`)
	b.waitFor("one Undo takes both back", `pos() === '-,hide,-' && pressed(tool()) === ''`)
	b.eval(`tool().parentElement.querySelector(':scope > .bl-menu__item').click(); tool().querySelector('[data-choice="label:bottom"]').click(); true`)
	b.waitFor("Bottom on both cells", `pos() === 'bottom,bottom,-'`)
	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitSaved("saved")
	got := map[string]string{}
	for _, x := range page1Cells(readPanel(t, a, ana, id)) {
		c := x.(map[string]any)
		v, _ := json.Marshal([]any{c["labelPos"], c["hideText"]})
		got[fmt.Sprintf("%v,%v", c["r"], c["c"])] = string(v)
	}
	for at, want := range map[string]string{"1,1": `["bottom",null]`, "1,2": `["bottom",null]`, "1,3": `[null,null]`, "2,1": `[null,null]`} {
		if got[at] != want {
			t.Errorf("cell %s stored labelPos and hideText %s, want %s", at, got[at], want)
		}
	}

	b.eval(`location.href = location.href.replace(/editor.*/, '` + id + `'); true`)
	b.waitFor("the live cells", `document.querySelectorAll('.sode-panel__cell').length === 5 && document.querySelectorAll('.sode-panel__cell--source')[0].querySelector('.sode-panel__text')?.textContent === 'Bars'`)
	b.eval(`window.look = (i) => {
		const cell = document.querySelectorAll('.sode-panel__cell--source')[i], art = cell.querySelector('.sode-panel__art');
		const a = art.getBoundingClientRect(), x = cell.querySelector('.sode-panel__text').getBoundingClientRect(), c = cell.getBoundingClientRect();
		return { dim: getComputedStyle(art).opacity, apart: a.bottom <= x.top + 0.5, over: a.top < x.top && a.bottom > x.bottom, tall: a.height / c.height, inside: x.bottom <= c.bottom && x.top >= c.top };
	}; true`)
	b.waitFor("Bottom: the artwork is over the label, at full strength", `[0, 1, 3].every((i) => { const l = look(i); return l.dim === '1' && l.apart && l.tall > 0.4 && l.inside; })`)
	b.waitFor("a cell with no stored place keeps the dimmed artwork behind the name", `(() => { const l = look(2); return l.dim === '0.3' && l.over; })()`)
	b.shot("live")
	b.check()
}
