package app

import (
	"fmt"
	"testing"
)

func TestChromePanelEditorMode(t *testing.T) {
	b, a, ana, id := editorTab(t, `{"name":"Mode","rows":2,"cols":4,"settings":{"mode":"instant","guard":"hold","askInstanceName":false},"cells":[{"r":1,"c":1,"kind":"source","n":1},{"r":1,"c":2,"kind":"take"}]}`)
	b.eval(`document.getElementById('tab-ed-panel').click();
		window.mode = () => document.getElementById('ed-set-mode');
		window.note = () => document.getElementById('ed-set-mode-note');
		window.pick = (v) => { mode().value = v; mode().dispatchEvent(new Event('change', { bubbles: true })); };
		window.places = () => [...document.querySelectorAll('#panel-ed-panel :is(input, select, button)')].map((n) => { const r = n.getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round).join(' '); }).join();
		window.line = () => note().scrollHeight < 1.5 * parseFloat(getComputedStyle(note()).lineHeight); true`)
	b.waitFor("a stored Instant panel with a guard shows Instant", `mode().value === 'instant'`)
	b.waitSaved("and has no change to save")
	settings := func() map[string]any { return readPanel(t, a, ana, id)["settings"].(map[string]any) }
	if s := settings(); s["guard"] != "hold" {
		t.Errorf("the open editor changed the stored panel: %v", s)
	}
	for _, scale := range []string{"100", "150"} {
		b.eval(`window.blPrefs.set('scale', '` + scale + `'); true`)
		b.waitFor("the Scale", fmt.Sprintf(`getComputedStyle(document.documentElement).fontSize === '%spx'`, map[string]string{"100": "16", "150": "24"}[scale]))
		b.eval(`mode().scrollIntoView({ block: 'center' }); pick('instant'); window.at = ''; true`)
		// A new Scale moves the page some frames later too.
		b.waitFor("the page to stand still", `(() => { const was = at; window.at = places(); return at === was; })()`)
		for _, c := range []struct{ id, word, hint string }{
			{"take", "Take", "Take sends it"}, {"hold", "Hold to Take", "Hold Take to send it"}, {"double", "Press Take twice", "second Take sends it"}, {"instant", "Instant", "at once"},
		} {
			b.eval(`pick('` + c.id + `'); true`)
			b.waitFor(scale+": "+c.word+" says what a press does on one line, and nothing moves",
				fmt.Sprintf(`mode().value === %q && mode().selectedOptions[0].textContent === %q && note().textContent.includes(%q) && line() && places() === at`, c.id, c.word, c.hint))
			b.shotOf(c.id+"-"+scale, "#ed-side")
		}
	}
	b.eval(`window.blPrefs.set('scale', '100'); pick('double'); true`)
	b.eval(`document.getElementById('ed-set-kiosk').click(); true`)
	b.eval(`document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'z', ctrlKey: true, bubbles: true, cancelable: true })); true`)
	b.waitFor("one undo takes the choice back and keeps Kiosk mode", `mode().value === 'instant' && document.getElementById('ed-set-kiosk').checked && document.getElementById('ed-status').textContent === 'Undid mode change.'`)
	b.eval(`pick('hold'); document.getElementById('ed-save').click(); true`)
	b.waitSaved("saved")
	if s := settings(); s["guard"] != "hold" || s["mode"] == "instant" || s["kiosk"] != true {
		t.Errorf("Hold to Take stored %v", s)
	}
	b.eval(`pick('instant'); document.getElementById('ed-save').click(); true`)
	b.waitSaved("saved as Instant")
	if s := settings(); s["guard"] != nil || s["mode"] != "instant" {
		t.Errorf("Instant stored %v", s)
	}
	b.check()
}
