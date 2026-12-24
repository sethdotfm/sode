package app

import (
	"testing"
)

// keyDown sends a real key press with no release. repeat is what a held key sends after the first one.
func keyDown(b *tab, key, code string, vk int, repeat bool) {
	b.t.Helper()
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "rawKeyDown", "key": key, "code": code, "windowsVirtualKeyCode": vk, "autoRepeat": repeat})
}

// A held Esc is one Esc: it closes the Confirm and clears nothing, and in Settings it stops at the unsaved warning.
func TestChromeHeldEscIsOneEsc(t *testing.T) {
	b, _ := confirmPage(t, false)
	openConfirmOn(b)
	keyDown(b, "Escape", "Escape", 27, false)
	keyDown(b, "Escape", "Escape", 27, true)
	keyDown(b, "Escape", "Escape", 27, true)
	if got := b.eval(`[document.getElementById('confirm').hidden, document.getElementById('src').value, document.getElementById('dst').value].join('|')`); got != "true|14 CAM 2|3 DSM1" {
		t.Errorf("after a held Esc in the Confirm: %v, want it closed and the boxes kept", got)
	}
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": "Escape", "code": "Escape", "windowsVirtualKeyCode": 27})
	keyDown(b, "Escape", "Escape", 27, false)
	b.waitFor("the next Esc clears the boxes", `document.getElementById('src').value === ''`)

	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	b.eval(`(() => { const f = document.getElementById('cfg-hidden'); f.value = '66'; f.dispatchEvent(new Event('input', { bubbles: true })); f.blur(); return true; })()`)
	b.waitFor("an unsaved edit", `document.getElementById('settings-save').classList.contains('bl-btn--commit')`)
	keyDown(b, "Escape", "Escape", 27, false)
	keyDown(b, "Escape", "Escape", 27, true)
	if got := b.eval(`document.documentElement.dataset.view`); got != "settings" {
		t.Errorf("a held Esc left Settings with an unsaved edit: view %v", got)
	}
	b.leave.Store(true)
	b.check()
}
