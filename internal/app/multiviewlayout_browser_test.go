package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// mvLayoutTab opens the editor on Page 1 with cells, a Page of sources and one cell on it, with helpers for the dialog.
func mvLayoutTab(t *testing.T, rows, cols int, settings string) (*tab, *App, string, string) {
	b, a, ana, id := editorTab(t, fmt.Sprintf(`{"name":"Producer","rows":%d,"cols":%d,"settings":%s,"pages":[
		{"id":"aaaa0001","name":"Wall","cells":[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"clear"}]},
		{"id":"aaaa0002","name":"Cams","cells":[{"r":2,"c":2,"kind":"source","n":%d}]}]}`, rows, cols, settings, simDst, simSrc))
	b.leave.Store(true)
	waitNamesAndTally(t, a, ana)
	b.waitFor("the loaded panel", `document.getElementById('ed-state').textContent === 'Saved' && document.fonts.status === 'loaded' && !!document.querySelector('#ed-grid .sode-ed__sq--clear')`)
	b.eval(`window.$id = (id) => document.getElementById(id);
		window.key = (key, code, init = {}) => { $id('ed-grid').focus(); $id('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, key, code, ...init })); };
		window.kind = (id) => $id('ed-layout-kind-' + id).click();
		window.pips = () => [...document.querySelectorAll('.sode-mvlay__row input:not(:disabled)')].map((x) => x.value);
		window.find = (id, text) => { const i = $id(id); i.focus(); i.value = text; i.dispatchEvent(new Event('input', { bubbles: true })); };
		window.enter = (id, key = 'Enter') => $id(id).dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, key, code: key }));
		window.boxes = () => [...document.querySelectorAll('#ed-grid .has-cell')].map((n) => n.style.gridArea.replace(/span /g, '') + (n.classList.contains('sode-ed__sq--take') ? ' take' : n.classList.contains('sode-ed__sq--destination') ? '' : ' other'));
		window.note = (id) => { const n = $id('ed-layout-' + id); return n && !n.hidden ? n.textContent : ''; };
		true`)
	return b, a, ana, id
}

func (b *tab) mvOpenLayouts() {
	b.t.Helper()
	b.eval(`$id('tab-ed-panel').click(); $id('ed-layouts').click(); true`)
	b.waitFor("the dialog", `!!$id('ed-layout')?.getClientRects().length`)
}

func (b *tab) mvWant(what, expr string, want ...string) {
	b.t.Helper()
	raw, _ := json.Marshal(want)
	b.waitFor(what, fmt.Sprintf(`JSON.stringify(%s) === JSON.stringify(%s)`, expr, raw))
}

// TestChromeMultiviewLayoutApply: the list fills and changes, and the layout replaces the Page. One undo brings the Page
// back. The Cell tab changes a pip that keeps its Page.
func TestChromeMultiviewLayoutApply(t *testing.T) {
	b, a, ana, id := mvLayoutTab(t, 4, 8, `{"mode":"take","multiview":true}`)
	b.mvOpenLayouts()
	names := b.eval(`pips()`).([]any)
	if len(names) != 4 || !strings.HasPrefix(names[0].(string), "3 DSM") || !strings.HasPrefix(names[3].(string), "6 ") {
		t.Fatalf("the list fills from the destination of the Page: %v", names)
	}
	b.waitFor("the dialog says what goes", `note('replaces') === 'Page 1 has 2 cells. The layout replaces them.'`)
	b.eval(`find('ed-layout-pip-2', '40'); true`)
	b.waitFor("the matches", `!!document.querySelector('.sode-mvlay__row .sode-destpick__list:not([hidden]) .active')`)
	b.shot("pick")
	b.eval(`enter('ed-layout-pip-2'); find('ed-layout-pip-3', ''); true`)
	b.waitFor("a changed pip and one with none", `pips()[1].startsWith('40 ') && pips()[2] === '' && pips()[3].startsWith('6 ')`)
	b.eval(`enter('ed-layout-pip-3', 'Escape'); true`)
	b.waitFor("Escape closes the list only", `!!$id('ed-layout') && !document.querySelector('.sode-destpick__list:not([hidden])')`)
	b.eval(`$id('ed-layout-page').value = 'aaaa0002'; true`)
	b.shot("changed")
	b.eval(`$id('ed-layout-apply').click(); true`)
	b.mvWant("2 x 2 with Take", `boxes()`, "1 / 1 / 2 / 2", "1 / 3 / 2 / 2", "1 / 5 / 4 / 2 take", "3 / 1 / 2 / 2", "3 / 3 / 2 / 2")
	b.shot("applied")
	b.eval(`key('z', 'KeyZ', { ctrlKey: true }); true`)
	b.mvWant("one undo", `boxes()`, "1 / 1 / 1 / 1", "1 / 2 / 1 / 1 other")
	b.eval(`key('Z', 'KeyZ', { ctrlKey: true, shiftKey: true }); true`)
	b.waitFor("a redo", `boxes().length === 5`)

	pressSquare(b, 1, 1, false)
	b.waitFor("the Cell tab has the destination", `$id('ed-cell-dest')?.value.startsWith('3 DSM') && $id('ed-cell-page').value === 'aaaa0002'`)
	b.eval(`find('ed-cell-dest', '50'); enter('ed-cell-dest'); true`)
	b.waitFor("another destination, the same Page", `$id('ed-cell-dest').value.startsWith('50 ') && $id('ed-cell-page').value === 'aaaa0002'`)
	b.eval(`$id('ed-save').click(); true`)
	b.waitSaved("the save")
	var p struct {
		Pages []struct {
			DefaultArt *bool
			Cells      []struct {
				Kind, Page string
				N          *int
			}
		}
	}
	raw := apiSend(a, "GET", "/api/v1/panels/"+id, ana, "").Body.Bytes()
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	if on := p.Pages[0].DefaultArt; on == nil || *on {
		t.Error("the new Multiview Page shows Default artwork")
	}
	var got []string
	for _, c := range p.Pages[0].Cells {
		n := "none"
		if c.N != nil {
			n = fmt.Sprint(*c.N)
		}
		got = append(got, strings.TrimSpace(c.Kind+" "+n+" "+c.Page))
	}
	want := "destination 49 aaaa0002|destination 39 aaaa0002|take none|destination none aaaa0002|destination 5 aaaa0002"
	if strings.Join(got, "|") != want {
		t.Errorf("stored cells: got %s, want %s", strings.Join(got, "|"), want)
	}
	b.check()
}

// TestChromeMultiviewLayoutShapes: each layout in Instant mode, and a router with too few destinations. On a panel that
// is too small, one undo also brings the size back.
func TestChromeMultiviewLayoutShapes(t *testing.T) {
	b, _, _, _ := mvLayoutTab(t, 6, 6, `{"mode":"instant","multiview":true}`)
	shape := func(id, note, was, size string, want ...string) {
		t.Helper()
		b.mvOpenLayouts()
		b.eval(fmt.Sprintf(`kind(%q); true`, id))
		b.waitFor(id+" names the size that it needs", fmt.Sprintf(`note('grow') === %q`, note))
		b.shot("dialog-" + id)
		b.eval(`$id('ed-layout-apply').click(); true`)
		b.mvWant(id, `boxes()`, want...)
		b.waitFor("the size", fmt.Sprintf(`$id('ed-cols').value + 'x' + $id('ed-rows').value === %q`, size))
		b.eval(`key('z', 'KeyZ', { ctrlKey: true }); true`)
		b.waitFor("one undo brings the cells and the size back", fmt.Sprintf(`boxes().length === 2 && $id('ed-cols').value + 'x' + $id('ed-rows').value === %q`, was))
	}
	shape("2x2", "", "6x6", "6x6", "1 / 1 / 3 / 3", "1 / 4 / 3 / 3", "4 / 1 / 3 / 3", "4 / 4 / 3 / 3")
	shape("3x3", "", "6x6", "6x6", "1 / 1 / 2 / 2", "1 / 3 / 2 / 2", "1 / 5 / 2 / 2", "3 / 1 / 2 / 2", "3 / 3 / 2 / 2", "3 / 5 / 2 / 2", "5 / 1 / 2 / 2", "5 / 3 / 2 / 2", "5 / 5 / 2 / 2")
	shape("1+5", "", "6x6", "6x6", "1 / 1 / 4 / 4", "1 / 5 / 2 / 2", "3 / 5 / 2 / 2", "5 / 1 / 2 / 2", "5 / 3 / 2 / 2", "5 / 5 / 2 / 2")
	shape("2+8", "", "6x6", "4x4", "1 / 1 / 2 / 2", "1 / 3 / 2 / 2", "3 / 1 / 1 / 1", "3 / 2 / 1 / 1", "3 / 3 / 1 / 1", "3 / 4 / 1 / 1", "4 / 1 / 1 / 1", "4 / 2 / 1 / 1", "4 / 3 / 1 / 1", "4 / 4 / 1 / 1")
	b.eval(`$id('ed-cols').value = '3'; $id('ed-cols').dispatchEvent(new Event('change', { bubbles: true })); true`)
	b.waitFor("a small panel", `$id('ed-cols').value === '3' && boxes().length === 2`)
	shape("4x4", "This layout needs 4 columns by 6 rows. The panel has 3 columns by 6 rows. All Pages get the new size.", "3x6", "4x6",
		"1 / 1 / 1 / 1", "1 / 2 / 1 / 1", "1 / 3 / 1 / 1", "1 / 4 / 1 / 1", "2 / 1 / 1 / 1", "2 / 2 / 1 / 1", "2 / 3 / 1 / 1", "2 / 4 / 1 / 1", "3 / 1 / 1 / 1", "3 / 2 / 1 / 1", "3 / 3 / 1 / 1", "3 / 4 / 1 / 1", "4 / 1 / 1 / 1", "4 / 2 / 1 / 1", "4 / 3 / 1 / 1", "4 / 4 / 1 / 1")

	b.eval(`document.querySelectorAll('#ed-pages [data-act="open"]')[1].click(); true`)
	b.waitFor("the other Page is as it was", `boxes().join() === '2 / 2 / 1 / 1 other'`)
	b.eval(`document.querySelectorAll('#ed-pages [data-act="open"]')[0].click(); true`)

	b.mvOpenLayouts()
	b.eval(`find('ed-layout-first', '119'); enter('ed-layout-first'); true`)
	b.waitFor("too few destinations", `note('few') === 'The router has too few destinations. Pips 3 to 4 have none.' && pips()[1].startsWith('120 ') && pips()[2] === ''`)
	b.shot("too-few")
	b.eval(`find('ed-layout-pip-3', '7'); enter('ed-layout-pip-3'); true`)
	b.waitFor("a choice for one of them", `note('few') === 'The router has too few destinations. Pip 4 has none.'`)
	b.eval(`$id('ed-layout-cancel').click(); $id('ed-set-multiview').click(); true`)
	b.waitFor("no layouts with Multiview off", `!$id('ed-layout') && $id('ed-layouts').disabled && boxes().length === 2`)
	b.check()
}

// TestChromeMultiviewLayoutSmaller: a layout takes away the rows and columns that it does not fill, and the dialog gives the
// new size first. When a different Page has a cell there, the size stays.
func TestChromeMultiviewLayoutSmaller(t *testing.T) {
	b, _, _, _ := mvLayoutTab(t, 4, 8, `{"mode":"take","multiview":true}`)
	b.eval(mvOpensJS)
	size := `$id('ed-cols').value + 'x' + $id('ed-rows').value`
	go1 := `[...$id('ed-layout-apply').children].filter((x) => !x.hasAttribute('data-slot-off')).map((x) => x.textContent).join()`
	b.mvOpenLayouts()
	b.waitFor("the dialog says the new size", `note('smaller') === 'This layout fills 6 columns by 4 rows. The panel has 8 columns by 4 rows. All Pages get the new size. No other Page loses a cell.' && `+go1+` === 'Make smaller and apply'`)
	b.shot("smaller")
	b.eval(`kind('4x4'); true`)
	b.waitFor("each layout has its own size", `note('smaller').startsWith('This layout fills 5 columns by 4 rows.')`)
	b.eval(`kind('2x2'); $id('ed-layout-apply').click(); true`)
	b.waitFor("the panel is smaller", size+` === '6x4' && boxes().length === 5 && $id('ed-status').textContent === 'Page 1 has the 2 x 2 layout. The panel is now 6 columns by 4 rows.'`)
	b.shot("smaller-applied")
	b.eval(`key('z', 'KeyZ', { ctrlKey: true }); true`)
	b.waitFor("one undo brings the cells and the size back", size+` === '8x4' && boxes().length === 2`)

	pickSquare(b, 1, 1)
	b.pickOpens("New Source Page")
	b.waitFor("the Source Page has Take in the last square", `boxes().includes('4 / 8 / 1 / 1 take')`)
	b.eval(`openPage(1); true`)
	b.waitFor("Page 1", `kindsOf('clear') === 1`)
	b.mvOpenLayouts()
	b.waitFor("the size stays", `note('smaller') === '' && `+go1+` === 'Apply'`)
	b.eval(`$id('ed-layout-apply').click(); true`)
	b.waitFor("the layout", size+` === '8x4' && boxes().length === 5 && $id('ed-status').textContent === 'Page 1 has the 2 x 2 layout.'`)
	b.eval(`openPage(3); true`)
	b.waitFor("the Source Page has its two cells", `boxes().join() === '1 / 1 / 1 / 1 other,4 / 8 / 1 / 1 take'`)
	b.check()
}

// TestChromeButtonsStayInPlaceMultiviewLayout: each control of the dialog and the new ones in the sidebar.
func TestChromeButtonsStayInPlaceMultiviewLayout(t *testing.T) {
	b, _, _, _ := mvLayoutTab(t, 4, 3, `{"mode":"take","multiview":false}`)
	for _, w := range []int{1440, 1000, 740} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": 900, "deviceScaleFactor": 1, "mobile": false})
		what := fmt.Sprintf("%d wide, ", w)
		b.eval(`key('Escape', 'Escape'); $id('tab-ed-panel').click(); true`)
		b.eval(`(async () => {
			const at = () => [scrollY, $id('ed-set-multiview').getBoundingClientRect().y].join();
			for (let was = '', still = 0; still < 10; ) {
				await new Promise(requestAnimationFrame);
				still = at() === was ? still + 1 : 0;
				was = at();
			}
			return true;
		})()`)
		b.pressHoldsStill(what+"Multiview on", "main", "label:has(> #ed-set-multiview)", `!$id('ed-layouts').disabled`)
		b.pressHoldsStill(what+"Use a ready layout", "", "#ed-layouts", `!!$id('ed-layout')`)
		for _, k := range []string{"4x4", "1+5", "2+8", "3x3", "2x2"} {
			b.pressHoldsStill(what+k, "#ed-layout", `label[for="ed-layout-kind-`+k+`"]`, fmt.Sprintf(`$id('ed-layout-kind-%s').checked`, k))
		}
		b.eval(`kind('4x4'); true`)
		for _, id := range []string{"ed-layout-first", "ed-layout-pip-3"} {
			b.pressHoldsStill(what+id, "#ed-layout", "#"+id, `!!document.querySelector('.sode-destpick__list:not([hidden]) .active')`)
			b.eval(fmt.Sprintf(`find(%q, '119'); true`, id))
			b.pressHoldsStill(what+id+", a match", "#ed-layout", ".sode-destpick__list:not([hidden]) .active", fmt.Sprintf(`$id(%q).value.startsWith('119 ')`, id))
		}
		b.waitFor("the notes show", `!!note('grow') && !!note('few')`)
		b.stillStart("#ed-layout", "#ed-layout-page")
		b.eval(`$id('ed-layout-page').value = 'aaaa0002'; $id('ed-layout-page').dispatchEvent(new Event('change')); true`)
		if bad := b.stillStop(`''`); len(bad) > 0 {
			t.Errorf("%sAll pips open: %s", what, strings.Join(bad, "\n  "))
		}
		b.pressHoldsStill(what+"Cancel", "", "#ed-layout-cancel", `!$id('ed-layout')`)

		b.eval(`scrollTo({ top: 0, behavior: 'instant' }); true`)
		pressSquare(b, 1, 1, false)
		b.eval(`$id('tab-ed-cell').click(); true`)
		b.waitFor("the Destination field", `!!$id('ed-cell-dest').getClientRects().length`)
		b.eval(`$id('ed-cell-dest').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true })); true`)
		b.pressHoldsStill(what+"Destination", "#ed-side", "#ed-cell-dest", `!!document.querySelector('#ed-side .sode-destpick__list:not([hidden]) .active')`)
		b.eval(`find('ed-cell-dest', '40'); true`)
		b.pressHoldsStill(what+"a match", "#ed-side", "#ed-side .sode-destpick__list .active", `$id('ed-cell-dest').value.startsWith('40 ')`)
		b.eval(`key('z', 'KeyZ', { ctrlKey: true }); $id('ed-set-multiview').click(); true`)
	}
	b.check()
}
