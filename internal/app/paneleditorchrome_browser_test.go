package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestChromeEditorChrome(t *testing.T) {
	b, _, _, id := editorTab(t, `{"name":"Wall","rows":4,"cols":8,"cells":[{"r":1,"c":1,"kind":"source","n":1},{"r":1,"c":2,"kind":"source","n":2},{"r":2,"c":1,"kind":"destination"}]}`)
	b.waitFor("state beside Save", `document.getElementById('ed-state').closest('.sode-ed__state').parentNode === document.getElementById('ed-save').parentNode`)
	b.waitFor("Copy link beside Open panel", `!document.getElementById('ed-copylink').disabled && document.getElementById('ed-copylink').parentNode === document.getElementById('ed-open').parentNode`)
	b.waitFor("the link's path in Identity", `document.querySelector('#panel-ed-panel .sode-linkrow__text')?.value === 'panels/`+id+`'`)
	b.waitFor("picker at least 14rem", `document.getElementById('ed-pick').getBoundingClientRect().width >= 14 * parseFloat(getComputedStyle(document.documentElement).fontSize)`)
	b.eval(`window.copied = ''; navigator.clipboard.writeText = async (t) => { window.copied = t }; document.getElementById('ed-copylink').click()`)
	b.waitFor("link copied", `/\/panels\/`+id+`#install=[0-9a-f]{16}$/.test(window.copied) &&document.getElementById('ed-status').textContent === 'Link copied.'`)

	b.eval(`window.grid = document.getElementById('ed-grid');
		window.press = (init) => grid.dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init }));
		press({ key: 'ArrowDown' }); press({ key: 'ArrowRight', shiftKey: true }); true`)
	b.waitFor("only Merge shows a shortcut, Ctrl+m (the Control sign on a Mac)", `/^(Ctrl\+|⌃)m$/.test([...document.querySelectorAll('.sode-ed__menu .sode-ed__keys')].map(n => n.textContent).join()) && document.querySelector('.sode-ed__menu').textContent.includes('Type: Source')`)
	// Cmd+M is left to macOS, which minimises the window with it.
	b.eval(`window.menuKey = (key, mods = {}) => document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mods }));
		document.querySelector('.sode-ed__menu .bl-menu__item').focus(); menuKey('m')`)
	b.waitFor("bare M did nothing", `document.querySelectorAll('.sode-ed__sq').length === 32`)
	b.eval(`menuKey('m', { ctrlKey: true })`)
	b.waitFor("merged by Ctrl+M", `document.querySelectorAll('.sode-ed__sq').length < 32 && document.querySelector('.sode-ed__menu .bl-menu__item').textContent.includes('Unmerge')`)
	b.eval(`press({ key: 'm', metaKey: true })`)
	if n := b.eval(`document.querySelectorAll('.sode-ed__sq').length`); n == float64(32) {
		t.Errorf("Cmd+M on the grid unmerged; it belongs to macOS")
	}
	b.eval(`press({ key: 'm', ctrlKey: true })`)
	b.waitFor("unmerged by Ctrl+M on the grid", `document.querySelectorAll('.sode-ed__sq').length === 32`)
	b.eval(`document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }))`)
	b.waitFor("a click outside closed the menu", `document.querySelector('.sode-ed__menu').hidden`)
	b.eval(`press({ key: 'ArrowDown' }); press({ key: 'ArrowRight', shiftKey: true }); document.querySelector('.sode-ed__menu .bl-menu__item').focus(); menuKey('f'); true`)
	b.waitFor("bare F in the menu did not open Find", `document.activeElement !== document.querySelector('.sode-find input')`)
	b.eval(`grid.focus(); press({ key: 'f' })`)
	b.waitFor("bare typing on the grid still opens Find", `document.activeElement === document.querySelector('.sode-find input')`)
	b.eval(`document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: 'm', bubbles: true, cancelable: true }))`)
	if n := b.eval(`document.querySelectorAll('.sode-ed__sq').length`); n != float64(32) {
		t.Errorf("typing M in the Find box changed the grid: %v squares", n)
	}
	b.shot("chrome")
	b.check()
}

// A click in the sidebar puts the smart menu away but keeps the selection. So the Cell tab keeps its cell and
// the menu no longer sits over the fields. The next grid click brings the menu back.
func TestChromeEditorMenuLeavesSidebar(t *testing.T) {
	b, _, _, _ := editorTab(t, `{"name":"Wall","rows":2,"cols":2,"cells":[{"r":1,"c":1,"kind":"take"}]}`)
	b.waitFor("sidebar built", `!!document.querySelector('#ed-side .bl-tab')`)
	b.eval(`window.down = (el) => { const r = el.getBoundingClientRect(); el.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, clientX: r.x + 4, clientY: r.y + 4 })); };
		window.sq = () => document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"]');
		down(sq()); true`)
	b.waitFor("the menu is beside the selection", `!document.querySelector('.sode-ed__menu').hidden && !!document.querySelector('.sode-ed__sq.is-sel')`)
	b.waitFor("the Cell tab opened", `document.querySelector('#ed-side .bl-tab[aria-selected="true"]')?.textContent === 'Cell'`)
	b.eval(`down(document.getElementById('ed-cell-caption')); document.getElementById('ed-cell-caption').focus(); true`)
	b.waitFor("a click in the sidebar hid the menu", `document.querySelector('.sode-ed__menu').hidden`)
	b.waitFor("and kept the selection", `!!document.querySelector('.sode-ed__sq.is-sel') && document.querySelector('#ed-side .bl-tab[aria-selected="true"]')?.textContent === 'Cell'`)
	b.eval(`const c = document.getElementById('ed-cell-caption'); c.value = 'Go'; c.dispatchEvent(new Event('input', { bubbles: true })); true`)
	b.waitFor("editing the cell kept the menu away", `document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"] .sode-ed__text')?.textContent === 'Go' && document.querySelector('.sode-ed__menu').hidden`)
	b.eval(`down(sq()); true`)
	b.waitFor("a grid click brings the menu back", `!document.querySelector('.sode-ed__menu').hidden`)
	b.eval(`down(document.getElementById('ed-side')); true`)
	b.waitFor("the menu goes away again", `document.querySelector('.sode-ed__menu').hidden`)
	b.eval(`document.getElementById('ed-grid').focus(); document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true, cancelable: true })); true`)
	b.waitFor("an arrow key brings it back too", `!document.querySelector('.sode-ed__menu').hidden && !!document.querySelector('.sode-ed__sq.is-sel[data-c="2"]')`)
	b.check()
}

// A toast or the Lost link banner comes while the user edits a cell. A press or focus in it keeps the selection and the
// menu.
func TestChromeEditorToastKeepsSelection(t *testing.T) {
	b, a, _, id := editorTab(t, `{"name":"Wall","rows":2,"cols":2,"cells":[{"r":1,"c":1,"kind":"take"}]}`)
	b.waitFor("sidebar built", `!!document.querySelector('#ed-side .bl-tab')`)
	b.eval(`window.down = (el) => { const r = el.getBoundingClientRect(); el.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, clientX: r.x + 4, clientY: r.y + 4 })); };
		window.menu = () => document.querySelector('.sode-ed__menu');
		window.held = () => !menu().hidden && !!document.querySelector('.sode-ed__sq.is-sel') && document.querySelector('#ed-side .bl-tab[aria-selected="true"]')?.textContent === 'Cell';
		down(document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"]')); true`)
	b.waitFor("a cell is selected, with its menu", `held()`)
	notice, _ := json.Marshal(panelNoticeMsg{T: "panelNotice", State: "lost", Panel: id, Name: "Wall", Device: "Lobby tablet", Secs: 30})
	a.mu.Lock()
	for c := range a.clients {
		a.deliver(c, notice)
	}
	a.mu.Unlock()
	close := `.sode-toasts .bl-toast__close`
	b.waitFor("the toast", `!!document.querySelector('`+close+`')?.offsetParent`)
	b.shot("toast")
	b.eval(`document.querySelector('.sode-toasts a').focus(); true`)
	b.waitFor("focus in the toast keeps them", `held()`)
	at := b.stillBoxes(close)[0]
	b.mouseAt((at.Left+at.Right)/2, (at.Top+at.Bottom)/2)
	b.waitFor("Dismiss takes the toast away and keeps them", `!document.querySelector('`+close+`') && held()`)
	b.eval(`(() => { const n = document.getElementById('conn-down'); n.hidden = false; n.append(Object.assign(document.createElement('button'), { textContent: 'Help' })); down(n.lastChild); n.lastChild.focus(); n.replaceChildren(); n.hidden = true; return true; })()`)
	b.waitFor("the Lost link banner keeps them too", `held()`)
	b.eval(`down(document.querySelector('.sode-ed__bar')); true`)
	b.waitFor("a press on the toolbar still drops the selection", `!document.querySelector('.sode-ed__sq.is-sel')`)
	b.check()
}

// The smart menu and its flyouts (Type, Find, Artwork) stay clear of the sidebar from every column, and flip sides to do
// so. From the bottom right square of a grid taller than the window, Find and Artwork stay inside the window.
func TestChromeEditorMenuFlipsOffSidebar(t *testing.T) {
	var tall string
	b, _, _, _ := editorTabPrep(t, `{"name":"Wide","rows":4,"cols":8,"cells":[]}`, func(b *tab, a *App, ana, _ string) {
		tall = makePanel(t, a, ana, `{"name":"Tall","rows":12,"cols":8,"cells":[]}`)
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1600, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	})
	b.waitFor("grid drawn", `document.querySelectorAll('#ed-grid .sode-ed__sq').length === 32`)
	b.waitFor("the sidebar is beside the grid", `document.getElementById('ed-side').getBoundingClientRect().left >= document.getElementById('ed-grid').getBoundingClientRect().right`)
	b.eval(`window.menu = document.querySelector('.sode-ed__menu');
		window.sel = (c) => { const sq = document.querySelector('.sode-ed__sq[data-r="2"][data-c="' + c + '"]'); const r = sq.getBoundingClientRect(); sq.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, clientX: r.x + 4, clientY: r.y + 4 })); };
		window.fits = (n) => { const r = n.getBoundingClientRect(); const side = document.getElementById('ed-side').getBoundingClientRect(); return r.width > 0 && r.left >= 0 && r.right <= side.left && r.top >= 0 && r.bottom <= document.documentElement.clientHeight; };
		window.typeItem = () => [...menu.querySelectorAll(':scope > li')].find((li) => li.querySelector(':scope > .bl-menu__item')?.textContent.startsWith('Type'));
		window.sides = {}; true`)
	for c := 1; c <= 8; c++ {
		col := fmt.Sprint(c)
		b.eval(`sel(` + col + `); true`)
		b.waitFor("column "+col+" selected with the menu beside it", `!menu.hidden && !!document.querySelector('.sode-ed__sq.is-sel[data-c="`+col+`"]')`)
		b.waitFor("column "+col+": the menu keeps off the sidebar", `fits(menu)`)
		b.eval(`typeItem().querySelector('.bl-menu__item').focus(); true`)
		b.waitFor("column "+col+": the Type flyout keeps off the sidebar too", `(() => { const sub = typeItem().querySelector('.bl-menu__sub'); return getComputedStyle(sub).display !== 'none' && fits(sub); })()`)
		b.eval(`sides[` + col + `] = menu.dataset.side + (typeItem().querySelector('.bl-menu__sub').classList.contains('bl-menu__sub--left') ? '/sub-left' : '/sub-right'); true`)
	}
	sides := fmt.Sprint(b.eval(`JSON.stringify(sides)`))
	if !strings.Contains(sides, `"8":"left/sub-left"`) {
		t.Errorf("the last column should flip the menu to its left, with its flyout opening left: %s", sides)
	}
	if !strings.Contains(sides, `"1":"right/sub-right"`) {
		t.Errorf("the first column should open right, with its flyout opening right: %s", sides)
	}
	if strings.Contains(sides, `right/sub-left`) || strings.Contains(sides, `left/sub-right`) || !strings.Contains(sides, `"below/`) {
		t.Errorf("a column with no room for the menu and a flyout at one side should have the menu below, and no flyout toward the selection: %s", sides)
	}
	for _, col := range []string{"8", "5"} {
		b.eval(`sel(` + col + `); true`)
		b.waitFor("column "+col+" selected again", `!!document.querySelector('.sode-ed__sq.is-sel[data-c="`+col+`"]')`)
		b.eval(`document.getElementById('ed-grid').focus(); document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'z', bubbles: true, cancelable: true })); true`)
		b.waitFor("Find open from column "+col, `document.activeElement === document.querySelector('.sode-find input')`)
		b.waitFor("column "+col+": Find keeps off the sidebar", `(() => { const f = document.querySelector('.sode-find'); return f.getBoundingClientRect().height > 100 && fits(f); })()`)
		b.eval(`document.querySelector('.sode-arttool').parentElement.querySelector(':scope > .bl-menu__item').click(); true`)
		b.waitFor("Artwork open from column "+col, `document.activeElement === document.querySelector('.sode-arttool input[type=search]')`)
		b.waitFor("column "+col+": Artwork keeps off the sidebar", `(() => { const f = document.querySelector('.sode-arttool'); return f.getBoundingClientRect().height > 100 && fits(f); })()`)
		b.shot("menu-flip-" + col)
	}

	b.call("Emulation.clearDeviceMetricsOverride", map[string]any{})
	b.open(b.eval(`location.origin`).(string) + "/panels/editor?panel=" + tall)
	b.waitFor("the tall grid drawn, at the harness's own window size", `innerWidth === 1280 && !document.documentElement.dataset.sodeLock && document.querySelectorAll('#ed-grid .sode-ed__sq').length === 96`)
	// The page scrolls smoothly, so the square is pressed only after it has arrived in view.
	b.eval(`window.sq = document.querySelector('.sode-ed__sq[data-r="12"][data-c="8"]'); window.scrollTo(0, 1e6); true`)
	b.waitFor("bottom right square in view", `(() => { const r = sq.getBoundingClientRect(); return r.top >= 0 && r.bottom <= document.documentElement.clientHeight + 1; })()`)
	b.stillBoxes(`.sode-ed__sq[data-r="12"][data-c="8"]`)
	b.eval(`(() => { const r = sq.getBoundingClientRect(); sq.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, clientX: r.x + 4, clientY: r.y + 4 })); return true; })()`)
	b.waitFor("bottom right square selected", `!!document.querySelector('.sode-ed__sq.is-sel[data-r="12"][data-c="8"]')`)
	inside := func(sel string) string {
		return `(() => { const r = document.querySelector('` + sel + `').getBoundingClientRect(); return r.height > 100 && r.top >= 0 && r.left >= 0 && r.bottom <= document.documentElement.clientHeight && r.right <= document.documentElement.clientWidth; })()`
	}
	b.eval(`document.getElementById('ed-grid').focus(); document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'z', bubbles: true, cancelable: true })); true`)
	b.waitFor("Find open from the bottom right square", `document.activeElement === document.querySelector('.sode-find input')`)
	b.waitFor("Find sits inside the window", inside(".sode-find"))
	b.shot("find-fit")
	b.eval(`document.querySelector('.sode-arttool').parentElement.querySelector(':scope > .bl-menu__item').click(); true`)
	b.waitFor("Artwork open from the bottom right square", `document.activeElement === document.querySelector('.sode-arttool input[type=search]')`)
	b.waitFor("Artwork sits inside the window", inside(".sode-arttool"))
	b.shot("arttool-fit")
	b.check()
}
