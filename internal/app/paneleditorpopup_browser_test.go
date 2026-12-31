package app

import (
	"fmt"
	"testing"
)

const popupCells = `{"name":"Popup","rows":4,"cols":8,"cells":[{"r":1,"c":1,"kind":"source","n":1},{"r":1,"c":2,"kind":"destination","n":2}]}`

// One Escape closes the smart menu and gives the focus to the grid, wherever the focus is.
func TestChromeEditorPopupEscape(t *testing.T) {
	b := plainHTTPEditor(t, popupCells)
	b.eval(`window.menu = document.querySelector('.sode-ed__menu');
		window.item = (label) => [...menu.querySelectorAll(':scope > li > .bl-menu__item')].find((n) => n.textContent.startsWith(label));
		window.up = () => !menu.hidden && !!document.querySelector('#ed-grid .is-sel');
		window.shut = () => menu.hidden && !document.querySelector('#ed-grid .is-sel') && document.activeElement.id === 'ed-grid'; true`)
	for _, c := range []struct {
		name, focus string
		ready       string
	}{
		{"the grid", `document.getElementById('ed-grid').focus()`, `document.activeElement.id === 'ed-grid'`},
		{"a menu item", `item('Type').focus()`, `document.activeElement === item('Type')`},
		{"the Find box", `item('Find').click()`, `document.activeElement === document.querySelector('.sode-find input')`},
		{"Cut", `document.querySelector('[data-menu-act="cut"]').focus()`, `document.activeElement.dataset.menuAct === 'cut'`},
		{"nothing", `document.activeElement.blur()`, `document.activeElement === document.body`},
		{"a pick in Type", "", ""},
	} {
		pickSquare(b, 1, 1)
		b.waitFor(c.name+": the menu", `up()`)
		if c.focus != "" {
			b.eval(c.focus + `; true`)
			b.waitFor(c.name+" has the focus", c.ready)
		} else {
			b.eval(`item('Type').dataset.at = ''; true`)
			pointAt(b, `.sode-ed__menu [data-at]`)
			b.eval(`[...item('Type').parentElement.querySelectorAll('.bl-menu__sub button')].find((n) => n.textContent === 'Take').dataset.pick = ''; true`)
			realClick(b, `.sode-ed__menu [data-pick]`)
			b.waitFor("the pick", `!!document.querySelector('#ed-grid .is-sel.sode-panel__cell--take, #ed-grid .is-sel.has-cell') && !document.querySelector('.sode-ed__menu [data-pick]')`)
		}
		realKey(b, "Escape", "Escape", 27)
		if got := b.eval(`shut() ? '' : 'menu ' + (menu.hidden ? 'closed' : 'open') + ', focus on ' + (document.activeElement.id || document.activeElement.tagName)`); got != "" {
			t.Errorf("one Escape with the focus on %s: %v", c.name, got)
			b.eval(`document.getElementById('ed-grid').focus(); true`)
			realKey(b, "Escape", "Escape", 27)
		}
	}

	// An open dialog keeps its Escape, and so does a field of the sidebar.
	pickSquare(b, 1, 1)
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": "ArrowRight", "code": "ArrowRight", "windowsVirtualKeyCode": 39, "modifiers": modShift})
	b.waitFor("two cells", `document.querySelectorAll('#ed-grid .is-sel').length === 2`)
	realClick(b, `[data-menu-act="copy"]`)
	b.waitFor("copied", `stat() === 'Copied 2 cells.'`)
	pickSquare(b, 2, 8)
	realClick(b, `[data-menu-act="paste"]`)
	b.waitFor("the dialog", `!!document.querySelector('#ed-edge:not([hidden])')`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Escape closes the dialog and keeps the menu", `!document.querySelector('#ed-edge:not([hidden])') && up()`)
	pickSquare(b, 1, 1)
	b.eval(`document.getElementById('ed-cell-caption').focus(); true`)
	b.waitFor("the sidebar has the focus", `menu.hidden`)
	realKey(b, "Escape", "Escape", 27)
	if got := b.eval(`!!document.querySelector('#ed-grid .is-sel')`); got != true {
		t.Error("Escape in the sidebar dropped the selection")
	}
	b.check()
}

// At Scale 100 and Density 2 the smart menu is at most 240 px wide, and 80 px high plus 36 px for each item. It shows no key
// and no rule. Its line of facts and its buttons keep their place for each selection.
func TestChromeEditorPopupSize(t *testing.T) {
	b := plainHTTPEditor(t, popupCells)
	b.eval(`window.menu = document.querySelector('.sode-ed__menu');
		window.at = () => { const m = menu.getBoundingClientRect(); return JSON.stringify([...menu.querySelectorAll('.sode-ed__facts, .sode-ed__acts button')].map((n) => { const r = n.getBoundingClientRect(); return [r.x - m.x, r.y - m.y, r.width, r.height]; })); };
		window.size = () => { const n = menu.querySelectorAll(':scope > li > .bl-menu__item').length, r = menu.getBoundingClientRect(); return n + ' items' + (r.width > 0 && r.width <= 240 && r.height <= 80 + 36 * n ? '' : ' in ' + r.width + ' by ' + r.height); }; true`)
	line := func(want string) {
		t.Helper()
		b.waitFor("the line "+want, fmt.Sprintf(`menu.querySelector('.sode-ed__facts').textContent === %q`, want))
	}
	sized := func(want string) {
		t.Helper()
		if got := b.eval(`size()`); got != want {
			t.Errorf("%v, want %s", got, want)
		}
	}
	pickSquare(b, 1, 1)
	line("2 Bars, Source")
	sized("3 items")
	b.eval(`window.was = at(); true`)
	b.shot("one")
	if got := b.eval(`[...menu.querySelectorAll('.sode-ed__acts button')].map((n) => [n.getAttribute('aria-label'), n.getAttribute('aria-keyshortcuts'), n.dataset.sodeTip].join('; ')).join('|')`); got !=
		"Merge; Control+M; Merge: select two or more squares.|Cut; Control+X; Cut (Ctrl+x)|Copy; Control+C; Copy (Ctrl+c)|Paste; Control+V; Paste (Ctrl+v)|Delete; Delete; Delete (Delete)" {
		t.Errorf("the buttons are %v", got)
	}
	if got := b.eval(`menu.innerText.replace(/\s+/g, ' ').trim() + (menu.querySelector('.bl-menu__divider') ? ' with a rule' : '')`); got != "2 Bars, Source Type Find Artwork" {
		t.Errorf("the menu reads %v", got)
	}

	realKeyMods(b, "a", "KeyA", 65, modCtrl)
	line("2 cells, Mixed")
	sized("4 items")
	b.shot("many")
	// A page can add one more (addMenuSection).
	b.eval(`menu.append(menu.lastElementChild.cloneNode(true)); true`)
	sized("5 items")
	b.eval(`menu.lastElementChild.remove(); true`)
	if got := b.eval(`at() === was ? '' : at() + ' was ' + was`); got != "" {
		t.Errorf("many cells moved the line or a button: %v", got)
	}
	pickSquare(b, 3, 3)
	line("Empty")
	if got := b.eval(`at() === was ? '' : at() + ' was ' + was`); got != "" {
		t.Errorf("an empty square moved the line or a button: %v", got)
	}

	// The arrow keys: the row is one stop over the items, and left and right go along it.
	b.eval(`document.querySelector('.sode-ed__menu .bl-menu__item').focus(); true`)
	realKey(b, "ArrowUp", "ArrowUp", 38)
	b.waitFor("the first button that is on", `document.activeElement.dataset.menuAct === 'paste'`)
	pickSquare(b, 1, 1)
	b.eval(`document.querySelector('.sode-ed__menu .bl-menu__item').focus(); true`)
	realKey(b, "ArrowUp", "ArrowUp", 38)
	realKey(b, "ArrowRight", "ArrowRight", 39)
	b.waitFor("along the row", `document.activeElement.dataset.menuAct === 'copy'`)
	realKey(b, "ArrowDown", "ArrowDown", 40)
	b.waitFor("back to the items", `document.activeElement.textContent === 'Type'`)
	b.check()
}
