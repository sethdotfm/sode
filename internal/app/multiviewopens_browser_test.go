package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const mvOpensJS = `window.$id = (id) => document.getElementById(id);
	window.menu = document.querySelector('.sode-ed__menu');
	window.opensItem = () => [...menu.querySelectorAll(':scope > li')].find((n) => n.querySelector('.bl-menu__item span')?.textContent === 'Opens Page');
	window.choices = () => [...(opensItem()?.querySelectorAll('.bl-menu__sub .bl-menu__item') || [])];
	window.choiceText = () => choices().map((n) => n.textContent + (n.disabled ? ' off' : '') + (n.getAttribute('aria-current') ? ' now' : '')).join('|');
	window.rows = () => document.querySelectorAll('#ed-pages .sode-pages__row').length;
	window.kindsOf = (k) => document.querySelectorAll('#ed-grid .sode-ed__sq--' + k).length;
	window.openPage = (n) => document.querySelectorAll('#ed-pages .sode-pages__row')[n - 1].querySelector('[data-act="open"]').click();
	window.opensNow = () => $id('ed-cell-page').selectedOptions[0].textContent; true`

// pickOpens presses a choice of Opens Page in the smart menu with the mouse.
func (b *tab) pickOpens(choice string) {
	b.t.Helper()
	b.eval(`opensItem().dataset.at = ''; true`)
	pointAt(b, `.sode-ed__menu [data-at]`)
	b.waitFor("the choice "+choice, fmt.Sprintf(`(() => { const n = choices().find((x) => x.querySelector('span').textContent === %q); if (!n?.offsetWidth) return false; n.dataset.pick = ''; return true; })()`, choice))
	realClick(b, `.sode-ed__menu [data-pick]`)
}

// pickTwo selects the two cells at the top left.
func pickTwo(b *tab) {
	b.t.Helper()
	pickSquare(b, 1, 1)
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": "ArrowRight", "code": "ArrowRight", "windowsVirtualKeyCode": 39, "modifiers": modShift})
	b.waitFor("two cells", `document.querySelectorAll('#ed-grid .is-sel').length === 2`)
}

// From an empty new panel to a changed window: the switch, New Source Page, the first save and a take. No ready layout, and
// no save in between.
func TestChromeMultiviewNewSourcePage(t *testing.T) {
	b, a, ana, _ := editorTab(t, `{"name":"Other"}`)
	b.leave.Store(true)
	waitNamesAndTally(t, a, ana)
	n := simSrc
	if _, err := a.artDefaults.set(ArtDefault{Kind: artKindSource, Router: routerUIDs(a)[0], N: &n, Name: "Zoom 1", Art: "icon:mic"}, nil); err != nil {
		t.Fatal(err)
	}
	b.eval(`location.href = '/panels/editor?new'; true`)
	b.waitFor("a new panel", `!document.documentElement.dataset.sodeLock && document.querySelector('.sode-ed__menu') && document.getElementById('ed-pick').value === '' && document.getElementById('ed-pick').options.length === 2 && document.fonts.status === 'loaded'`)
	b.eval(mvOpensJS)
	if got := b.eval(`$id('ed-state').textContent`); got != "" {
		t.Errorf("a new panel with no edit reads %v", got)
	}
	place := func(r, c int, name string) {
		t.Helper()
		pickSquare(b, r, c)
		realKeyMods(b, name[:1], "Key"+name[:1], int(name[0]), 0)
		b.eval(fmt.Sprintf(`(() => { const i = document.querySelector('.sode-find input'); i.value = %q; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`, name))
		b.waitFor(name+" is found", fmt.Sprintf(`document.querySelector('.sode-find__row')?.textContent.includes(%q)`, name))
		realKey(b, "Enter", "Enter", 13)
		b.waitFor(name+" is on the grid", fmt.Sprintf(`document.querySelector('#ed-grid .sode-ed__sq[data-r="%d"][data-c="%d"]').textContent.includes(%q)`, r, c, name))
	}
	place(1, 1, "DSM1")
	place(1, 2, "DSM2")
	pickSquare(b, 1, 1)
	if got := b.eval(`!!opensItem()`); got != false {
		t.Error("the menu has Opens Page while Multiview is off")
	}
	b.eval(`$id('tab-ed-panel').click(); $id('ed-set-multiview').click(); true`)

	pickTwo(b)
	b.waitFor("one Page: only New Source Page", `choiceText() === 'New Source Page'`)
	b.pickOpens("New Source Page")
	made := `rows() === 2 && document.querySelector('#ed-pages .is-focus') === document.querySelectorAll('#ed-pages .sode-pages__row')[1] && kindsOf('backToMultiview') === 1 && kindsOf('take') === 1`
	b.waitFor("the new Page is open, with the way back and Take", made)
	b.waitFor("the menu is closed and the grid has the focus", `menu.hidden && document.activeElement.id === 'ed-grid'`)
	b.waitFor("the status says what is next", `$id('ed-status').textContent === 'Added Page 2. 2 cells open it. Put the sources on it.'`)
	b.shot("new-source-page")

	realKeyMods(b, "z", "KeyZ", 90, modCtrl)
	b.waitFor("one undo takes the Page away and goes back to the cells", `rows() === 1 && kindsOf('destination') === 2 && document.querySelectorAll('#ed-grid .is-sel').length === 2 && choiceText() === 'New Source Page' && opensNow() === 'None'`)
	realKeyMods(b, "Z", "KeyZ", 90, modCtrl|modShift)
	b.waitFor("a redo brings both back and opens the Page", made)

	b.eval(`openPage(1); true`)
	b.waitFor("Page 1", `kindsOf('destination') === 2`)
	pickSquare(b, 1, 2)
	b.waitFor("each cell opens it", `choiceText() === 'New Source Page|Page 2 now'`)
	b.shot("choices")
	b.eval(`openPage(2); true`)
	b.waitFor("the Source Page", `kindsOf('backToMultiview') === 1`)
	place(1, 2, "Zoom 1")
	place(1, 3, "DSM3")
	pickSquare(b, 1, 3)
	b.waitFor("Page 1 is a choice before the first save", `choiceText() === 'New Source Page|Page 1'`)
	b.pickOpens("Page 1")
	b.waitFor("the cell opens Page 1", `choiceText() === 'New Source Page|Page 1 now' && opensNow() === 'Page 1' && !menu.hidden`)

	b.eval(`$id('ed-save').click(); true`)
	b.waitSaved("the first save")
	id := b.eval(`new URLSearchParams(location.search).get('panel')`).(string)
	var p struct {
		Pages []struct {
			ID         string
			DefaultArt *bool
			Cells      []struct{ Kind, Page string }
		}
	}
	if err := json.Unmarshal(apiSend(a, "GET", "/api/v1/panels/"+id, ana, "").Body.Bytes(), &p); err != nil || len(p.Pages) != 2 {
		t.Fatalf("the stored panel: %v, %+v", err, p)
	}
	for i, want := range []string{"destination opens 2|destination opens 2", "backToMultiview|source|destination opens 1|take"} {
		if on := p.Pages[i].DefaultArt; on == nil || *on {
			t.Errorf("Page %d shows Default artwork", i+1)
		}
		var got []string
		for _, c := range p.Pages[i].Cells {
			s := c.Kind
			for j, pg := range p.Pages {
				if c.Page != "" && c.Page == pg.ID {
					s += fmt.Sprint(" opens ", j+1)
				}
			}
			got = append(got, s)
		}
		if strings.Join(got, "|") != want {
			t.Errorf("Page %d holds %q, want %q", i+1, strings.Join(got, "|"), want)
		}
	}
	realKeyMods(b, "z", "KeyZ", 90, modCtrl)
	b.waitFor("undo goes on after the first save", `$id('ed-state').textContent === 'Unsaved changes' && kindsOf('destination') === 1`)

	b.eval(`location.href = '/panels/` + id + `'; true`)
	b.waitFor("the panel page", `!document.getElementById('ed-grid') && document.querySelector('.sode-panel__cell--destination')?.textContent.includes('DSM1') && !document.querySelector('.sode-lock.is-on')`)
	b.stillPressAt(".sode-panel__cell--destination")
	b.waitFor("the window opens the Source Page", `document.querySelector('.sode-panel__cell--backToMultiview')?.textContent === 'Back'`)
	b.waitFor("the source shows no Default artwork", `document.querySelector('.sode-panel__cell--source').textContent.includes('Zoom 1') && !document.querySelector('.sode-panel__cell--source .sode-panel__art')`)
	b.waitFor("the guard is over", `new Promise((ok) => setTimeout(() => ok(true), 500))`)
	b.stillPressAt(".sode-panel__cell--source")
	b.waitFor("Take is on", `!document.querySelector('.sode-panel__take').disabled`)
	realClick(b, ".sode-panel__take")
	waitRouted(t, a, ana, simDst, simSrc)

	b.eval(`location.href = '/panels/editor?panel=` + id + `'; true`)
	b.waitFor("the editor", `document.getElementById('ed-state')?.textContent === 'Saved' && document.querySelectorAll('#ed-pages .sode-pages__row').length === 2`)
	b.eval(mvOpensJS)
	b.eval(`openPage(2); true`)
	b.waitFor("the Source Page", `kindsOf('source') === 1 && !document.querySelector('.sode-ed__sq--source .sode-panel__art')`)
	pickSquare(b, 1, 2)
	b.waitFor("the switch of the Page is off", `$id('ed-default-page').offsetWidth > 0 && !$id('ed-default-page').checked`)
	b.eval(`$id('ed-default-page').click(); true`)
	b.waitFor("the square shows its Default artwork", `!!document.querySelector('.sode-ed__sq--source .sode-panel__art') && $id('ed-state').textContent === 'Unsaved changes'`)
	b.shot("default-artwork-on")
	realKeyMods(b, "z", "KeyZ", 90, modCtrl)
	b.waitFor("one undo turns it off", `!$id('ed-default-page').checked && !document.querySelector('.sode-ed__sq--source .sode-panel__art')`)
	b.eval(`$id('ed-default-page').click(); $id('ed-save').click(); true`)
	b.waitSaved("the save")
	if raw := apiSend(a, "GET", "/api/v1/panels/"+id, ana, "").Body.String(); strings.Count(raw, `"defaultArt":false`) != 1 {
		t.Errorf("the switch changed more than its Page: %s", raw)
	}
	b.check()
}

// Opens Page in the smart menu: one and many cells, a disabled Page, the limit of 16 Pages and Instant mode. No control
// moves on a choice.
func TestChromeButtonsStayInPlaceMultiviewOpens(t *testing.T) {
	var more strings.Builder
	for i := 3; i <= 15; i++ {
		fmt.Fprintf(&more, `,{"id":"more%d","enabled":true,"cells":[]}`, i)
	}
	b, a, ana, _ := editorTab(t, `{"name":"Full","rows":4,"cols":8,"settings":{"mode":"instant","multiview":true},"pages":[
		{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":3},{"r":1,"c":2,"kind":"destination","n":4},{"r":2,"c":1,"kind":"take"}]},
		{"id":"old","name":"Old","enabled":false,"cells":[]}`+more.String()+`]}`)
	b.leave.Store(true)
	waitNamesAndTally(t, a, ana)
	b.waitFor("the loaded panel", `document.getElementById('ed-state').textContent === 'Saved' && document.fonts.status === 'loaded'`)
	b.eval(mvOpensJS)

	pickSquare(b, 2, 1)
	b.waitFor("a Take cell has no Opens Page", `!menu.hidden && !opensItem()`)
	pickTwo(b)
	b.waitFor("the Pages, but not the one that the cells are on", `choiceText().startsWith('New Source Page|Page 2, Old (disabled)|Page 3|') && choices().length === 15`)
	b.eval(`opensItem().dataset.at = ''; true`)
	pointAt(b, `.sode-ed__menu [data-at]`)
	b.eval(`choices()[2].dataset.pick = ''; true`)
	b.pressHoldsStill("Opens Page for two cells", "main", `.sode-ed__menu [data-pick]`, `opensNow() === 'Page 3' && choices()[2].getAttribute('aria-current') === 'true'`)

	pickSquare(b, 1, 1)
	b.eval(`opensItem().dataset.at = ''; true`)
	pointAt(b, `.sode-ed__menu [data-at]`)
	b.eval(`choices()[0].dataset.pick = ''; true`)
	b.pressHoldsStill("New Source Page", "#ed-pages .sode-pages__bar", `.sode-ed__menu [data-pick]`, `rows() === 16`)
	b.waitFor("Instant mode needs no Take", `kindsOf('backToMultiview') === 1 && kindsOf('take') === 0`)
	b.waitFor("one cell opens it", `$id('ed-status').textContent === 'Added Page 16. 1 cell opens it. Put the sources on it.'`)
	b.eval(`openPage(1); true`)
	b.waitFor("Page 1", `kindsOf('destination') === 2`)
	pickTwo(b)
	b.waitFor("two targets: none is the present one", `opensNow() === 'Different Pages' && !choices().some((n) => n.getAttribute('aria-current'))`)
	b.waitFor("at 16 Pages it is off and says why", `choices()[0].disabled && choices()[0].textContent === 'New Source Page16 Pages at most'`)
	b.eval(`opensItem().dataset.at = ''; true`)
	pointAt(b, `.sode-ed__menu [data-at]`)
	b.shot("sixteen")
	b.check()
}
