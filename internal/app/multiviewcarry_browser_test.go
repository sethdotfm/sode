package app

import (
	"fmt"
	"testing"
)

// Pips copied to another panel come in with no Opens Page, and the status line counts them. A panel that a Push gave
// both Multiview and Fixed destination opens in the editor, says why Multiview does nothing, and saves with both.
func TestChromeMultiviewCarriedInTheEditor(t *testing.T) {
	var plain, both string
	b, a, ana, id := editorTabPrep(t, `{"name":"Producer","rows":4,"cols":4,"settings":{"multiview":true},"pages":[
		{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":1,"page":"cams"},{"r":1,"c":2,"kind":"destination","n":2,"page":"cams"},{"r":1,"c":3,"kind":"goToPage","page":"cams"},{"r":1,"c":4,"kind":"take"}]},
		{"id":"cams","cells":[{"r":1,"c":1,"kind":"backToMultiview"}]}]}`, func(_ *tab, a *App, key, id string) {
		plain = makePanel(t, a, key, `{"name":"Plain","rows":4,"cols":4,"cells":[]}`)
		both = makePanel(t, a, key, `{"name":"Both","settings":{"fixedDests":[{"n":3}]}}`)
		if code, body := pushTo(a, key, id, both); code != 200 {
			t.Fatalf("push: %d %v", code, body)
		}
	})
	b.eval(`window.$id = (id) => document.getElementById(id);
		window.stat = () => $id('ed-status').textContent;
		navigator.clipboard.writeText = async (t) => { window.copied = t };
		window.press = (key, code, init = {}) => { const g = $id('ed-grid'); g.focus(); g.dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, key, code, ...init })); };
		window.pasteEvent = (text) => { const dt = new DataTransfer(); dt.setData('text/plain', text); const g = $id('ed-grid'); g.focus(); g.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true })); };
		window.load = (id) => { const p = $id('ed-pick'); p.value = id; p.dispatchEvent(new Event('change')); }; true`)
	b.eval(`press('ArrowDown', 'ArrowDown'); for (let i = 0; i < 3; i++) press('ArrowRight', 'ArrowRight', { shiftKey: true }); press('c', 'KeyC', { ctrlKey: true }); true`)
	b.waitFor("copied", `stat() === 'Copied 4 cells.'`)

	b.eval(fmt.Sprintf(`load(%q); true`, plain))
	b.waitFor("the plain panel", `$id('ed-name').value === 'Plain'`)
	b.eval(`press('ArrowDown', 'ArrowDown'); pasteEvent(window.copied); true`)
	b.waitFor("the count of pips with no target", `stat() === 'Pasted 4 cells. 1 Go to Page cell unassigned (the Page is on another panel). 2 Destination cells lost Opens Page (the Page is on another panel).'`)
	b.shot("multiview-paste-note")
	b.eval(`$id('ed-save').click(); true`)
	b.waitSaved("the paste is saved")
	for i, v := range page1Cells(readPanel(t, a, ana, plain)) {
		if c := mapOf(v); c["page"] != nil || c["kind"] == "destination" && c["n"] == nil {
			t.Errorf("pasted cell %d: %v", i, c)
		}
	}

	b.eval(fmt.Sprintf(`load(%q); true`, both))
	b.waitFor("the panel with both settings", `$id('ed-name').value === 'Both'`)
	b.eval(`$id('tab-ed-panel').click(); true`)
	b.waitFor("the switch is on, can be turned off, and says why it does nothing",
		`$id('ed-set-multiview').checked && !$id('ed-set-multiview').disabled && document.body.innerText.includes('No effect while Fixed destination is on.')`)
	b.eval(`$id('ed-set-multiview').scrollIntoView({ block: 'center' }); true`)
	b.shot("multiview-both-settings")
	b.eval(`{ const n = $id('ed-name'); n.value = 'Both 2'; n.dispatchEvent(new Event('input', { bubbles: true })); n.dispatchEvent(new Event('change', { bubbles: true })); } true`)
	b.waitFor("an unsaved change", `$id('ed-state').textContent !== 'Saved'`)
	b.eval(`$id('ed-save').click(); true`)
	b.waitSaved("the panel with both is saved")
	got := readPanel(t, a, ana, both)
	if s, want := mvSum(t, got), mvSum(t, readPanel(t, a, ana, id)); got["name"] != "Both 2" || s != want || fmt.Sprint(fixedOf(got)) != "[3]" {
		t.Errorf("after the save: %v %s, fixed %v, want %s", got["name"], s, fixedOf(got), want)
	}
	b.check()
}
