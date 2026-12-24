package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// presetsDialogApp: two Everyone presets, Studio and Wall, and a Guest who can change them
// (Trusted). It waits for the names, so a take and a fill can read them.
func presetsDialogApp(t *testing.T) (*tab, *App) {
	t.Helper()
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.GuestRole = config.RoleTrusted
		c.Presets = []config.Preset{
			{ID: "p1", Name: "Studio", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}},
			{ID: "p2", Name: "Wall", Items: []config.PresetItem{presetItem(3, nil, 4, 5)}},
		}
	})
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.open(srv.URL + "/")
	b.waitFor("the Presets strip", `!!document.querySelector('#patch-view [data-presets] .sode__presets-all')?.offsetParent`)
	// More shows before the presets come.
	b.waitFor("its two presets", presetChips+`.length === 2`)
	return b, a
}

const (
	presetsOpen  = `!!document.getElementById('presets-search')?.offsetParent`
	presetsShut  = `!document.getElementById('presets-search')?.offsetParent`
	presetsName  = `document.getElementById('presets-name').value`
	presetsNote  = `document.getElementById('presets-note').textContent`
	presetsRows  = `[...document.querySelectorAll('#presets .sode-presets__row')]`
	presetsOnRef = `document.querySelector('#presets-list [aria-selected="true"]')?.dataset.ref`
)

// openPresetsMore opens the dialog with More, as a person does.
func openPresetsMore(b *tab) {
	b.t.Helper()
	b.eval(`document.querySelector('#patch-view [data-presets] .sode__presets-all').click(); true`)
	b.waitFor("the Presets dialog", presetsOpen)
}

func savedPreset(a *App, id string) (config.Preset, bool) {
	for _, p := range a.r().cfg.Presets {
		if p.ID == id {
			return p, true
		}
	}
	return config.Preset{}, false
}

// The Broken banner's Edit opens the one Presets dialog on that preset, with its routes in the take Confirm's table.
func TestChromePresetsDialogOpensOnBrokenEdit(t *testing.T) {
	b, _ := presetsDialogApp(t)
	b.eval(`(async () => { (await import('/core.js')).emit('editPresetAt', { kind: 'preset', scope: 'global', id: 'p2', name: 'Wall' }); return true })()`)
	b.waitFor("the dialog opens on Wall", presetsOpen+` && `+presetsName+` === 'Wall' && `+presetsOnRef+` === 'global:p2'`)
	b.waitFor("its routes are the Confirm's table", `document.querySelectorAll('#presets .sode-preview__table tbody tr').length === 2 && /2 routes/.test(document.querySelector('#presets .sode-preview__head').textContent)`)
	if n := b.eval(`document.querySelectorAll('.bl-modal-backdrop:not([hidden]) .bl-modal').length`); n != float64(1) {
		t.Fatalf("%v dialogs show, want one", n)
	}
	b.check()
}

// presetsSaved: the server has the preset. Save is also disabled while the save is on its way (aria-busy).
const presetsSaved = `(document.getElementById('presets-save').disabled && !document.getElementById('presets-save').hasAttribute('aria-busy'))`

// A click on a row edits it in place; Enter applies it to the table and Save writes it, with the dialog still open.
// Remove and Type a route change the table too.
func TestChromePresetsDialogEditRowAndSave(t *testing.T) {
	b, a := presetsDialogApp(t)
	openPresetsMore(b)
	b.waitFor("Studio is first and selected", presetsOnRef+` === 'global:p1' && `+presetsName+` === 'Studio'`)
	// Wall: edit its row in place.
	b.eval(`[...document.querySelectorAll('#presets-list [role="option"]')].find((r) => r.textContent.includes('Wall')).click(); true`)
	b.waitFor("Wall selected", presetsName+` === 'Wall'`)
	b.eval(presetsRows + `[0].click(); true`)
	b.waitFor("the row edits in place", `document.activeElement?.id?.endsWith('-src')`)
	b.eval(`(() => { const d = document.activeElement.closest('.sode-presets__edit').querySelector('[id$="-dsts"]'); d.value = '5'; d.dispatchEvent(new Event('input', { bubbles: true })); d.focus(); return true })()`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter applies the row: one route", presetsRows+`.length === 1 && !document.querySelector('#presets [data-editing]')`)
	// Type a route adds a second row.
	b.eval(`document.getElementById('presets-add').click(); true`)
	b.eval(`document.querySelector('#presets [data-item="type"]').click(); true`)
	b.waitFor("a new row in edit", `!!document.querySelector('#presets [data-editing] input')`)
	b.eval(`(() => {
		const box = document.querySelector('#presets .sode-presets__edit');
		const set = (k, v) => { const i = box.querySelector('[id$="-' + k + '"]'); i.value = v; i.dispatchEvent(new Event('input', { bubbles: true })); };
		set('src', '2'); set('dsts', '7');
		box.querySelector('[id$="-dsts"]').focus();
		return true;
	})()`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("two routes", presetsRows+`.length === 2`)
	b.eval(`document.getElementById('presets-save').click(); true`)
	b.waitFor("saved, still open", presetsSaved+` && `+presetsOpen)
	p, ok := savedPreset(a, "p2")
	if !ok || len(p.Items) != 2 || len(p.Items[0].Dsts) != 1 || p.Items[0].Dsts[0].N != 4 || p.Items[1].Src.N != 1 || p.Items[1].Dsts[0].N != 6 {
		t.Fatalf("Wall saved as %+v", p.Items)
	}
	// Remove the second route with its button, then Save.
	b.eval(presetsRows + `[1].querySelector('.sode-preview__tail button').click(); true`)
	b.waitFor("one route left", presetsRows+`.length === 1`)
	b.eval(`document.getElementById('presets-save').click(); true`)
	b.waitFor("saved again", presetsSaved)
	if p, _ := savedPreset(a, "p2"); len(p.Items) != 1 {
		t.Fatalf("Wall has %d items after Remove, want 1", len(p.Items))
	}
	b.check()
}

// Unsaved changes: a move to another preset, New and Close each warn once in the note; a second try discards them.
func TestChromePresetsDialogUnsavedWarning(t *testing.T) {
	b, a := presetsDialogApp(t)
	openPresetsMore(b)
	b.waitFor("Studio", presetsName+` === 'Studio'`)
	b.eval(`(() => { const n = document.getElementById('presets-name'); n.value = 'Studio X'; n.dispatchEvent(new Event('input')); document.getElementById('presets-search').focus(); return true })()`)
	realKey(b, "ArrowDown", "ArrowDown", 40)
	b.waitFor("the move warns and stays", presetsName+` === 'Studio X' && /Unsaved changes/.test(`+presetsNote+`)`)
	realKey(b, "ArrowDown", "ArrowDown", 40)
	b.waitFor("the second move discards", presetsName+` === 'Wall'`)
	b.eval(`(() => { const n = document.getElementById('presets-name'); n.value = 'Wall X'; n.dispatchEvent(new Event('input')); return true })()`)
	b.eval(`document.getElementById('presets-new').click(); true`)
	b.waitFor("New warns", presetsName+` === 'Wall X' && /Unsaved changes/.test(`+presetsNote+`)`)
	b.eval(`document.getElementById('presets-close').click(); true`)
	b.waitFor("Close discards after the warning", presetsShut)
	for _, p := range a.r().cfg.Presets {
		if strings.HasSuffix(p.Name, " X") {
			t.Fatalf("an unsaved name was saved: %q", p.Name)
		}
	}
	b.check()
}

// Enter in the search takes the selected preset through the take Confirm.
func TestChromePresetsDialogEnterTakes(t *testing.T) {
	b, _ := presetsDialogApp(t)
	openPresetsMore(b)
	b.eval(`(() => { const s = document.getElementById('presets-search'); s.value = 'wall'; s.dispatchEvent(new Event('input')); return true })()`)
	b.waitFor("the search selects Wall", presetsName+` === 'Wall'`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the take Confirm of Wall", presetsShut+` && !document.getElementById('confirm').hidden && document.getElementById('confirm').textContent.includes('Wall')`)
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	b.check()
}

// Shift+Enter fills the patch boxes from the selected preset and sends nothing.
func TestChromePresetsDialogShiftEnterFills(t *testing.T) {
	b, _ := presetsDialogApp(t)
	openPresetsMore(b)
	b.waitFor("Studio", presetsName+` === 'Studio'`)
	realKeyMods(b, "Enter", "Enter", 13, modShift)
	b.waitFor("the boxes hold Studio's route", presetsShut+` && document.getElementById('src').value.includes('`+simSrcName+`') && document.getElementById('confirm').hidden`)
	b.check()
}

// A route row in view shows its levels as small swatches, the History bar's size, and each number still fits its
// swatch. The main page's level picks keep their full size.
func TestChromePresetsDialogSmallLevels(t *testing.T) {
	b, _ := presetsDialogApp(t)
	openPresetsMore(b)
	b.waitFor("Studio selected", presetsName+` === 'Studio'`)
	if n := b.eval(`document.querySelectorAll('#presets .sode-presets__routes .sode-level').length`); n == float64(0) {
		t.Fatalf("no level swatches in the row: %v", b.eval(presetsRows+`[0].outerHTML`))
	}
	b.shot("view")
	var got struct {
		Swatch, Pick float64
		Cut          int
	}
	raw := b.eval(`JSON.stringify((() => {
		const sw = [...document.querySelectorAll('#presets .sode-presets__routes .sode-level')];
		const pick = document.querySelector('#patch-view .sode-level');
		return {
			swatch: sw[0].getBoundingClientRect().width,
			pick: pick ? pick.getBoundingClientRect().width : 0,
			cut: sw.filter((s) => s.scrollWidth > s.clientWidth + 1).length,
		};
	})())`)
	if err := json.Unmarshal([]byte(raw.(string)), &got); err != nil {
		t.Fatal(err)
	}
	if got.Pick == 0 || got.Swatch >= got.Pick*0.75 {
		t.Errorf("a view swatch is %.1f px wide and a main page pick %.1f px; want the swatch clearly smaller", got.Swatch, got.Pick)
	}
	if got.Cut > 0 {
		t.Errorf("%d swatch numbers do not fit their swatch", got.Cut)
	}
	// Wall takes all 17 levels: level 1 alone on the left, two rows high as on the main page, then two rows of 8. Each
	// number is in the middle of its swatch.
	b.eval(`[...document.querySelectorAll('#presets-list [role="option"]')].find((r) => r.textContent.includes('Wall')).click(); true`)
	b.waitFor("Wall's swatches", presetsName+` === 'Wall' && document.querySelectorAll('#presets .sode-presets__routes tbody tr:first-child .sode-level').length === 17`)
	var wall struct {
		Rows   []int
		OffMid float64
		Tall   float64
		Other  float64
	}
	raw = b.eval(`JSON.stringify((() => {
		const sw = [...document.querySelectorAll('#presets .sode-presets__routes tbody tr:first-child .sode-level')];
		const rows = new Map();
		let off = 0;
		for (const s of sw) {
			const r = s.getBoundingClientRect(), n = s.querySelector('.sode-level__num').getBoundingClientRect();
			rows.set(Math.round(r.top), (rows.get(Math.round(r.top)) || 0) + 1);
			off = Math.max(off, Math.abs((n.top - r.top) - (r.bottom - n.bottom)));
		}
		return { rows: [...rows.values()], offMid: off, tall: sw[0].getBoundingClientRect().height, other: sw[1].getBoundingClientRect().height };
	})())`)
	if err := json.Unmarshal([]byte(raw.(string)), &wall); err != nil {
		t.Fatal(err)
	}
	if len(wall.Rows) != 2 || wall.Rows[0] != 9 || wall.Rows[1] != 8 {
		t.Errorf("17 swatches in rows %v, want [9 8]", wall.Rows)
	}
	if wall.Tall < 2*wall.Other {
		t.Errorf("level 1 is %.1f px high and the others %.1f px; want it two rows high", wall.Tall, wall.Other)
	}
	if n := b.eval(`[...document.querySelectorAll('#presets .sode-presets__routes tbody tr:first-child .sode-level')].filter((s) => (s.textContent.length > 1) !== s.classList.contains('sode-level--two')).length`); n != float64(0) {
		t.Errorf("%v swatches have the two-digit mark wrong", n)
	}
	if wall.OffMid > 1 {
		t.Errorf("a swatch number is %.1f px off the middle", wall.OffMid)
	}
	b.check()
}

// A move to This browser that its storage cannot take leaves the preset with Everyone, and the dialog says so.
func TestChromePresetsDialogMoveNeedsStorage(t *testing.T) {
	b, a := presetsDialogApp(t)
	openPresetsMore(b)
	b.waitFor("Studio is selected", presetsName+` === 'Studio'`)
	failStorage(b, "*")
	b.eval(`(() => {
		const s = document.getElementById('presets-scope');
		s.value = 'local';
		s.dispatchEvent(new Event('change', { bubbles: true }));
		document.getElementById('presets-save').click();
		return true;
	})()`)
	b.waitFor("the note says it is not saved", presetsNote+`.includes('full or blocked')`)
	if _, ok := savedPreset(a, "p1"); !ok {
		t.Fatal("the move removed Studio from Everyone")
	}
	failStorage(b, "")
	b.eval(`document.getElementById('presets-save').click(); true`)
	b.waitFor("the move lands", presetsNote+` === 'Saved for This browser.'`)
	if _, ok := savedPreset(a, "p1"); ok {
		t.Fatal("Studio is still with Everyone after the move")
	}
	if n := b.eval(`JSON.parse(localStorage.getItem('sode-presets')).length`); n != float64(1) {
		t.Fatalf("This browser has %v presets, want 1", n)
	}
	b.check()
}

// failStorage makes each localStorage write of key throw, or of every key with "*". "" lets them all pass again.
func failStorage(b *tab, key string) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`(() => {
		window.keepSetItem ||= Storage.prototype.setItem;
		const key = %q;
		Storage.prototype.setItem = function (k, v) {
			if (key === '*' || key === k) throw new DOMException('full', 'QuotaExceededError');
			window.keepSetItem.call(this, k, v);
		};
		return true;
	})()`, key))
}

// The storage cannot take a Guest's strip order. The note says so after a move in the list, and after a move of the
// preset to This browser. No control moves.
func TestChromePresetsDialogOrderNeedsStorage(t *testing.T) {
	b, _ := presetsDialogApp(t)
	openPresetsMore(b)
	b.waitFor("Studio is selected", presetsName+` === 'Studio'`)
	const spots = `JSON.stringify([...document.querySelectorAll('#presets button, #presets input, #presets select')].filter((x) => x.offsetParent).map((x) => { const r = x.getBoundingClientRect(); return [x.id || x.textContent, r.x, r.y, r.width, r.height].join(' '); }))`
	const down = `document.getElementById('presets-search').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', code: 'ArrowDown', altKey: true, bubbles: true, cancelable: true })); true`
	before := b.eval(spots).(string)
	failStorage(b, "sode-preset-order")
	b.eval(down)
	b.waitFor("the move is not saved", presetsNote+`.includes('full or blocked')`)
	if after := b.eval(spots).(string); after != before {
		t.Errorf("the note moved a control:\n%s\n%s", before, after)
	}
	b.waitFor("Studio is still first", `document.querySelector('#presets-list [role="option"]').dataset.ref === 'global:p1'`)
	failStorage(b, "")
	b.eval(down)
	b.waitFor("a saved order", `!!localStorage.getItem('sode-preset-order')`)
	failStorage(b, "sode-preset-order")
	b.eval(`(() => { const s = document.getElementById('presets-scope'); s.value = 'local'; s.dispatchEvent(new Event('change', { bubbles: true })); document.getElementById('presets-save').click(); return true; })()`)
	b.waitFor("the preset is saved, its place is not", presetsNote+` === 'Saved for This browser. Its place on the Presets strip is not saved.'`)
	b.check()
}
