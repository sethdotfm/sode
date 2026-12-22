package app

import (
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// presetsDialogApp: two Everyone presets, Studio on key 1 and Wall with no key, and a Guest who can change them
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
		c.PresetKeys = []config.PresetKey{{Key: 1, Preset: "preset:global:p1"}}
	})
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.open(srv.URL + "/")
	b.waitFor("the Presets strip", `!!document.querySelector('#patch-view [data-presets] .sode__presets-all')?.offsetParent`)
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

// A click on a row edits it in place; Enter applies it to the table and Save writes it, with the dialog still open.
// Remove and Type a route change the table too, and the Key changes in four actions from the closed page.
func TestChromePresetsDialogEditRowAndSave(t *testing.T) {
	b, a := presetsDialogApp(t)
	openPresetsMore(b)
	b.waitFor("Studio is first and selected", presetsOnRef+` === 'global:p1' && `+presetsName+` === 'Studio'`)
	// Key: Alt+1 to Alt+2, then Save. More, pick (Studio is selected), Key, Save.
	b.eval(`(() => { const k = document.getElementById('presets-key'); k.value = '2'; k.dispatchEvent(new Event('change')); return true })()`)
	b.waitFor("Save shows for the change", `!document.getElementById('presets-save').hidden`)
	b.eval(`document.getElementById('presets-save').click(); true`)
	b.waitFor("the key moved to 2", `document.getElementById('presets-save').hidden && `+presetsOpen)
	for i := 0; ; i++ {
		ks := a.r().cfg.PresetKeys
		if len(ks) == 1 && ks[0].Key == 2 {
			break
		}
		if i > 100 {
			t.Fatalf("preset keys %+v, want Studio on 2", ks)
		}
		time.Sleep(50 * time.Millisecond)
	}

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
	b.waitFor("saved, still open", `document.getElementById('presets-save').hidden && `+presetsOpen)
	p, ok := savedPreset(a, "p2")
	if !ok || len(p.Items) != 2 || len(p.Items[0].Dsts) != 1 || p.Items[0].Dsts[0].N != 4 || p.Items[1].Src.N != 1 || p.Items[1].Dsts[0].N != 6 {
		t.Fatalf("Wall saved as %+v", p.Items)
	}
	// Remove the second route with its button, then Save.
	b.eval(presetsRows + `[1].querySelector('.sode-preview__tail button').click(); true`)
	b.waitFor("one route left", presetsRows+`.length === 1`)
	b.eval(`document.getElementById('presets-save').click(); true`)
	b.waitFor("saved again", `document.getElementById('presets-save').hidden`)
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
