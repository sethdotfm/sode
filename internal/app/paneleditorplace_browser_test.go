package app

import (
	"fmt"
	"testing"
)

// overSelection names each part of the open menu that is over the selection or out of the window, or "".
const overSelection = `(() => {
	const sel = [...document.querySelectorAll('#ed-grid .is-sel')].map((n) => n.getBoundingClientRect());
	const bad = [];
	const look = (name, n) => {
		const r = n.getBoundingClientRect();
		if (!r.width) return bad.push(name + ' not shown');
		if (r.left < 0 || r.top < 0 || r.right > document.documentElement.clientWidth || r.bottom > document.documentElement.clientHeight) bad.push(name + ' out of the window');
		if (sel.some((s) => r.left < s.right - 1 && r.right > s.left + 1 && r.top < s.bottom - 1 && r.bottom > s.top + 1)) bad.push(name + ' over the selection');
	};
	look('menu', menu);
	for (const li of menu.children) {
		const sub = li.querySelector(':scope > .bl-menu__sub');
		if (!sub) continue;
		li.querySelector('.bl-menu__item').focus();
		look(li.querySelector('.bl-menu__item > span').textContent, sub);
	}
	document.getElementById('ed-grid').focus();
	return bad.join(', ');
})()`

// The smart menu and each flyout keep off the selected cells, for a selection of any shape. The menu holds still while a
// person types in Find, and it follows the selection on a scroll.
func TestChromeEditorMenuOffSelection(t *testing.T) {
	b, _, _, _ := editorTabPrep(t, `{"name":"Wide","rows":4,"cols":8,"cells":[{"r":2,"c":2,"kind":"source","n":1}]}`, func(b *tab, _ *App, _, _ string) {
		sizeTo(b, 1600, 900)
	})
	b.call("Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true})
	b.eval(`window.menu = document.querySelector('.sode-ed__menu');
		window.press = (r, c, shift = false) => { const sq = document.querySelector('#ed-grid .sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]'); const q = sq.getBoundingClientRect(); sq.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, shiftKey: shift, clientX: q.x + 4, clientY: q.y + 4 })); document.dispatchEvent(new PointerEvent('pointerup', { bubbles: true })); };
		window.pick = (r1, c1, r2, c2) => { document.elementFromPoint = (x, y) => document.elementsFromPoint(x, y).find((n) => n.closest('#ed-grid')); press(r1, c1); if (r1 !== r2 || c1 !== c2) press(r2, c2, true); delete document.elementFromPoint; };
		true`)
	b.waitFor("Artwork in the menu", `(menu.hidden && pick(1, 1, 1, 1), !!document.querySelector('.sode-arttool'))`)
	look := func(name string, r1, c1, r2, c2 int) {
		t.Helper()
		b.eval(fmt.Sprintf(`pick(%d, %d, %d, %d); true`, r1, c1, r2, c2))
		if got := b.eval(overSelection); got != "" {
			t.Errorf("%s: %v", name, got)
			b.shot("over-" + name)
		}
	}
	for r := 1; r <= 4; r++ {
		for c := 1; c <= 8; c++ {
			look(fmt.Sprintf("cell %d,%d", r, c), r, c, r, c)
		}
		look(fmt.Sprintf("row %d", r), r, 1, r, 8)
	}
	for c := 1; c <= 8; c++ {
		look(fmt.Sprintf("column %d", c), 1, c, 4, c)
	}

	b.eval(`pick(2, 5, 2, 5); document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'z', bubbles: true, cancelable: true })); true`)
	b.waitFor("Find open", `document.activeElement === document.querySelector('.sode-find input')`)
	b.shot("place-find")
	b.eval(`window.where = () => JSON.stringify([menu, document.querySelector('.sode-find')].map((n) => { const r = n.getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round); })); window.was = where(); true`)
	for _, text := range []string{"zoo", "zoom 1", "nothing at all", ""} {
		b.eval(fmt.Sprintf(`(() => { const i = document.querySelector('.sode-find input'); i.value = %q; i.dispatchEvent(new Event('input')); return true; })()`, text))
		if got := b.eval(`where() === was ? '' : where() + ' was ' + was`); got != "" {
			t.Errorf("typing %q in Find moved the menu or the flyout: %v", text, got)
		}
	}
	b.eval(`document.getElementById('ed-grid').focus(); pick(1, 1, 4, 8); true`)
	b.shot("place-all")

	b.eval(`window.blPrefs.set('scale', '150'); true`)
	b.waitFor("Scale 150", `parseFloat(getComputedStyle(document.documentElement).fontSize) > 20`)
	b.stillBoxes("#ed-grid")
	look("Scale 150, 2,2", 2, 2, 2, 2)
	look("Scale 150, 4,8", 4, 8, 4, 8)
	b.eval(`pick(4, 7, 4, 8); document.querySelector('.sode-arttool').parentElement.querySelector('.bl-menu__item').click(); true`)
	b.shot("place-150")
	b.eval(`window.blPrefs.set('scale', '100'); true`)
	b.waitFor("Scale 100", `parseFloat(getComputedStyle(document.documentElement).fontSize) < 20`)

	sizeTo(b, 480, 700)
	b.eval(`window.blPrefs.set('scale', '150'); true`)
	b.waitFor("Scale 150", `parseFloat(getComputedStyle(document.documentElement).fontSize) > 20`)
	b.eval(`document.getElementById('ed-grid').scrollIntoView({ block: 'center', behavior: 'instant' }); pick(1, 2, 1, 2); true`)
	b.waitFor("the button row stays in a small window", `(() => { const r = document.querySelector('.sode-ed__acts').getBoundingClientRect(); const b = [...document.querySelectorAll('.sode-ed__acts button')]; return b.length === 5 && r.width > 0 && r.left >= 0 && r.right <= innerWidth && b.every((n) => n.getBoundingClientRect().right <= innerWidth); })()`)
	b.shot("place-small")
	b.eval(`window.blPrefs.set('scale', '100'); true`)
	b.waitFor("Scale 100", `parseFloat(getComputedStyle(document.documentElement).fontSize) < 20`)

	// The narrow layout has the sidebar under the grid, so the page scrolls.
	sizeTo(b, 760, 420)
	b.eval(`pick(2, 5, 2, 5); window.scrollTo({ top: 150, behavior: 'instant' }); true`)
	b.waitFor("the menu follows a scroll, off the selection", `scrollY > 50 && (() => { const m = menu.getBoundingClientRect(), s = document.querySelector('#ed-grid .is-sel').getBoundingClientRect(); return m.right <= s.left || m.left >= s.right || m.bottom <= s.top || m.top >= s.bottom; })()`)
	b.check()
}

// The menu lies over the squares beside the selection. A press there with Shift held is for the square, not the menu.
func TestChromeEditorMenuGivesWayToShift(t *testing.T) {
	b, _, _, _ := editorTabPrep(t, `{"name":"Wide","rows":4,"cols":8,"cells":[{"r":1,"c":1,"kind":"take"}]}`, func(b *tab, _ *App, _, _ string) {
		sizeTo(b, 1600, 900)
	})
	b.waitFor("Artwork in the menu", `!!document.querySelector('.sode-arttool') || (document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true })), false)`)
	realClick(b, `#ed-grid .sode-ed__sq[data-r="1"][data-c="1"]`)
	b.waitFor("the menu is over the next square", `(() => { const r = document.querySelector('#ed-grid .sode-ed__sq[data-c="2"]').getBoundingClientRect(); return !!document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)?.closest('.sode-ed__menu'); })()`)
	at := b.eval(`(() => { const r = document.querySelector('#ed-grid .sode-ed__sq[data-c="2"]').getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`).([]any)
	shift := func(kind string, mods int) {
		b.call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": "Shift", "code": "ShiftLeft", "windowsVirtualKeyCode": 16, "modifiers": mods})
	}
	press := func() {
		for _, k := range []string{"mouseMoved", "mousePressed", "mouseReleased"} {
			b.call("Input.dispatchMouseEvent", map[string]any{"type": k, "x": at[0], "y": at[1], "button": "left", "clickCount": 1, "modifiers": modShift})
		}
	}
	shift("rawKeyDown", modShift)
	press()
	b.waitFor("Shift-click took the square under the menu", `[...document.querySelectorAll('#ed-grid .is-sel')].map((n) => n.dataset.r + n.dataset.c).join() === '11,12'`)
	shift("keyUp", 0)
	b.waitFor("the menu is back", `getComputedStyle(document.querySelector('.sode-ed__menu')).visibility === 'visible'`)

	// A capital letter on the grid still opens Find, and a Shift press in Find keeps it open.
	shift("rawKeyDown", modShift)
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": "Z", "code": "KeyZ", "text": "Z", "windowsVirtualKeyCode": 90, "modifiers": modShift})
	b.waitFor("Find open with the capital", `document.activeElement === document.querySelector('.sode-find input') && document.activeElement.value.startsWith('Z')`)
	shift("rawKeyDown", modShift)
	b.waitFor("Find stays", `document.activeElement === document.querySelector('.sode-find input') && getComputedStyle(document.querySelector('.sode-find')).visibility === 'visible'`)
	shift("keyUp", 0)
	b.check()
}
