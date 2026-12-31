package app

import (
	"fmt"
	"strings"
	"testing"
)

// mvEditorTab opens the editor on a wall of six destinations with a Take cell, a Page of sources and a disabled Page.
func mvEditorTab(t *testing.T, settings string) (*tab, *App, string, string) {
	b, a, ana, id := editorTab(t, fmt.Sprintf(`{"name":"Producer","rows":2,"cols":4,"settings":%s,"pages":[
		{"id":"aaaa0001","name":"Wall","cells":[
			{"r":1,"c":1,"kind":"destination","n":%d,"page":"aaaa0003"},{"r":1,"c":2,"kind":"destination","n":5},{"r":1,"c":3,"kind":"destination","n":6},
			{"r":2,"c":1,"kind":"destination","n":7},{"r":2,"c":2,"kind":"destination","n":8},{"r":2,"c":3,"kind":"destination","n":9},
			{"r":1,"c":4,"kind":"goToPage","page":"aaaa0002"}]},
		{"id":"aaaa0002","name":"Cams","cells":[{"r":1,"c":1,"kind":"source","n":%d}]},
		{"id":"aaaa0003","name":"Old","enabled":false,"cells":[{"r":1,"c":1,"kind":"take"},{"r":1,"c":2,"kind":"backToMultiview"}]}]}`, settings, simDst, simSrc))
	b.leave.Store(true)
	waitNamesAndTally(t, a, ana)
	b.waitFor("the loaded panel", `document.getElementById('ed-state').textContent === 'Saved' && document.fonts.status === 'loaded'`)
	b.eval(`window.$id = (id) => document.getElementById(id);
		window.opens = (v) => { const s = $id('ed-cell-page'); s.value = v; s.dispatchEvent(new Event('change')); };
		window.lines = () => $id('ed-multiview-warn').hasAttribute('data-slot-off') ? [] : [...$id('ed-multiview-warn').querySelectorAll('li')].map((x) => x.textContent);
		window.page = (n) => document.querySelectorAll('#ed-pages .sode-pages__row')[n - 1];
		window.key = (key, code, init = {}) => { $id('ed-grid').focus(); $id('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, key, code, ...init })); };
		true`)
	return b, a, ana, id
}

func (b *tab) mvLines(what string, want ...string) {
	b.t.Helper()
	b.waitFor(what, fmt.Sprintf(`lines().join('|') === %q`, strings.Join(want, "|")))
}

// TestChromeMultiviewEditorManyPips: Opens Page on the whole wall, the warnings, Find and a save while warnings show.
func TestChromeMultiviewEditorManyPips(t *testing.T) {
	b, a, ana, id := mvEditorTab(t, `{"mode":"take","multiview":true}`)
	b.mvLines("the wall warns", "Page 1, Wall: 1 pip opens Page 3 (disabled), no Take cell.")

	pressSquare(b, 1, 1, false)
	pressSquare(b, 2, 4, true)
	b.waitFor("Opens Page shows for the Destination cells of a mixed selection, with their different targets",
		`!!$id('ed-cell-page').getClientRects().length && document.querySelector('label[for=ed-cell-page]').textContent === 'Opens Page' && $id('ed-cell-page').selectedOptions[0].textContent === 'Different Pages' && $id('ed-cell-page-warn').textContent === '1 of 6 cells open a deleted, disabled or empty Page.'`)
	b.shot("different-pages")
	b.eval(`opens(''); true`)
	b.waitFor("None is a choice while the targets differ", `$id('ed-cell-page').value === ''`)
	b.mvLines("no pips, no warnings")
	b.eval(`key('z', 'KeyZ', { ctrlKey: true }); true`)
	b.waitFor("undo brings the different targets back", `$id('ed-cell-page').value === 'mixed'`)

	b.eval(`opens('aaaa0002'); true`)
	b.waitFor("one target for all", `$id('ed-cell-page').value === 'aaaa0002' && $id('ed-cell-page-warn').hasAttribute('data-slot-off')`)
	b.mvLines("both Pages warn", "Page 1, Wall: no Take cell.", "Page 2, Cams: no Take cell, no Back to Multiview cell.")
	b.shot("warnings")
	b.eval(`key('z', 'KeyZ', { ctrlKey: true }); true`)
	b.waitFor("one undo reverses all six", `$id('ed-cell-page').value === 'mixed'`)
	b.eval(`key('Z', 'KeyZ', { ctrlKey: true, shiftKey: true }); true`)
	b.waitFor("and a redo", `$id('ed-cell-page').value === 'aaaa0002'`)

	b.eval(`page(2).querySelector('[data-act="delete"]').click(); true`)
	b.waitFor("Delete Page counts the pips", `document.querySelector('#ed-pages .sode-ov__keyconfirm').textContent.includes('1 Go to Page cell leads to it and will turn dashed. 6 pips open it and will turn dashed.')`)
	b.shot("delete-page")
	b.eval(`[...document.querySelectorAll('#ed-pages .sode-ov__keyconfirm button')].find((x) => x.textContent === 'Cancel').click(); true`)

	b.eval(`$id('ed-save').click(); true`)
	b.waitFor("with no Take cell on any Page, the save asks first", `!!$id('ed-notake')`)
	b.shot("save-asks")
	b.eval(`$id('ed-notake-save').click(); true`)
	b.waitSaved("a save works while warnings show")
	b.waitFor("the warnings stay", `lines().length === 2`)
	if raw := apiSend(a, "GET", "/api/v1/panels/"+id, ana, "").Body.String(); strings.Count(raw, `"page":"aaaa0002"`) != 7 {
		t.Errorf("want six pips and the Go to Page cell on Cams: %s", raw)
	}

	b.eval(`page(2).querySelector('[data-act="open"]').click(); true`)
	b.waitFor("Page 2", `!!document.querySelector('#ed-grid .sode-ed__sq--source')`)
	pressSquare(b, 1, 3, false)
	b.eval(`key('b', 'KeyB'); true`)
	b.eval(`(() => { const i = document.querySelector('.sode-find input'); i.value = 'back to'; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	row := `[...document.querySelectorAll('.sode-find__row')].find((x) => x.textContent === 'Back to Multiview')`
	b.waitFor("Find has Back to Multiview", `!!`+row)
	b.shot("find")
	b.eval(row + `.click(); true`)
	b.mvLines("the way back is there", "Page 1, Wall: no Take cell.", "Page 2, Cams: no Take cell.")
	b.eval(`$id('tab-ed-panel').click(); true`)
	b.eval(`$id('ed-set-multiview').click(); true`)
	b.mvLines("no warnings with Multiview off")
	pressSquare(b, 2, 1, false)
	b.eval(`key('b', 'KeyB'); true`)
	b.waitFor("Find has it no more", `!!document.querySelector('.sode-find__row') && !`+row)
	b.check()
}

// TestChromeButtonsStayInPlaceMultiviewEditor: the warnings and Opens Page come and go, and no control moves.
func TestChromeButtonsStayInPlaceMultiviewEditor(t *testing.T) {
	b, _, _, _ := mvEditorTab(t, `{"mode":"take"}`)
	for _, w := range []int{1440, 1000, 740} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": 900, "deviceScaleFactor": 1, "mobile": false})
		// Escape: the smart menu of a selection can cover the sidebar.
		b.eval(`key('Escape', 'Escape'); $id('tab-ed-panel').click(); true`)
		// The resize can come later than the answer to the call, and a press before it misses the switch.
		b.waitFor(fmt.Sprint(w, " px"), fmt.Sprintf(`innerWidth === %d`, w))
		what := fmt.Sprintf("%d wide, ", w)
		b.pressHoldsStill(what+"Multiview on", "main", "label:has(> #ed-set-multiview)", `lines().length === 1`)
		b.eval(`scrollTo(0, 1e6); true`)
		if b.stillBoxes("#ed-side"); b.eval(`(() => { const w = $id('ed-multiview-warn').getBoundingClientRect(), s = $id('ed-side').getBoundingClientRect(); return w.top < s.bottom && w.bottom > s.top && w.right > s.left; })()`) == true {
			t.Errorf("%sthe warnings cover the sidebar", what)
		}
		b.pressHoldsStill(what+"Page 1 off", "main", `.sode-pages__row:nth-child(1) label:has(> [data-act="enable"])`, `!page(1).querySelector('[data-act="enable"]').checked`)
		b.eval(`page(1).querySelector('[data-act="enable"]').click(); true`)
		for _, m := range [][2]string{
			{"instant", `lines().join() === 'Page 1, Wall: 1 pip opens Page 3 (disabled).'`},
			{"take", `lines().join().includes('no Take cell')`},
		} {
			b.stillBoxes("#ed-set-mode")
			b.stillStart("main", "#ed-set-mode")
			b.eval(fmt.Sprintf(`(() => { const m = $id('ed-set-mode'); m.focus({ preventScroll: true }); m.value = %q; m.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`, m[0]))
			b.waitFor("Mode "+m[0], m[1])
			if bad := b.stillStop(`''`); len(bad) > 0 {
				t.Errorf("%sMode %s changed %d controls:\n  %s", what, m[0], len(bad), strings.Join(bad, "\n  "))
			}
		}

		// The editor reads the square under the pointer, so the grid must be in the window and clear of the header.
		b.eval(`$id('ed-grid').scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
		pressSquare(b, 1, 1, false)
		pressSquare(b, 2, 3, true)
		b.waitFor("Opens Page", `!!$id('ed-cell-page').getClientRects().length`)
		// The press that opens the list also hides the smart menu.
		b.eval(`$id('ed-cell-page').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true })); true`)
		b.stillBoxes("#ed-cell-page")
		for _, v := range []string{"aaaa0002", "", "aaaa0003"} {
			b.stillStart("main", "#ed-cell-page")
			b.eval(fmt.Sprintf(`opens(%q); true`, v))
			b.waitFor("the choice", fmt.Sprintf(`$id('ed-cell-page').value === %q`, v))
			if bad := b.stillStop(`''`); len(bad) > 0 {
				t.Errorf("%sOpens Page %q changed %d controls:\n  %s", what, v, len(bad), strings.Join(bad, "\n  "))
			}
		}
		b.eval(`key('z', 'KeyZ', { ctrlKey: true }); key('z', 'KeyZ', { ctrlKey: true }); key('z', 'KeyZ', { ctrlKey: true }); $id('ed-set-multiview').click(); true`)
		b.mvLines("off again")
	}
	b.check()
}
