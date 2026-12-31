package app

import (
	"strings"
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
	if got := b.eval(`[document.getElementById('confirm').hidden, ` + boxText("src") + `, ` + boxText("dst") + `].join('|')`); got != "true|14 CAM 2|3 DSM1" {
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

// The Confirm keeps Tab between its buttons, and a focused button takes Enter and Space. The dialog's description is its
// question.
func TestChromeConfirmTabs(t *testing.T) {
	b, _ := confirmPage(t, false)
	openConfirmOn(b)
	b.eval(loadCore)
	at := `document.activeElement.id || document.activeElement.className`
	var got []string
	for range 4 {
		realKey(b, "Tab", "Tab", 9)
		got = append(got, b.eval(at).(string))
	}
	realKeyMods(b, "Tab", "Tab", 9, modShift)
	got = append(got, b.eval(at).(string))
	want := []string{"sode-preview__scroll", "confirm-cancel", "confirm-ok", "sode-preview__scroll", "confirm-ok"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Tab, Tab, Tab, Tab, Shift+Tab went to %v, want %v", got, want)
		}
	}
	if d := b.eval(`(() => { const [q, key] = document.getElementById('confirm-dialog').getAttribute('aria-describedby').split(' ').map((id) => document.getElementById(id).textContent); return q.startsWith('Take Source 14 CAM 2') && key.startsWith('Press '); })()`); d != true {
		t.Error("the dialog's description is not its question and the key to press")
	}
	// A change of the router locks Take, so the dialog gets the focus of the button and the letter still answers.
	b.eval(routerRoutes("DSM1", `() => 40`))
	b.waitFor("focus on the dialog", `document.activeElement.id === 'confirm-dialog'`)
	realKey(b, "Tab", "Tab", 9)
	realKey(b, "Tab", "Tab", 9)
	realKeyMods(b, "Enter", "Enter", 13, 0)
	b.waitFor("Enter on Cancel closes", `document.getElementById('confirm').hidden`)
	if n := evalNum(b, histCount); n != 0 {
		t.Errorf("Enter on Cancel made %v History entries", n)
	}
	b.check()
}

// The Confirm's letter answers by the place of its key when the layout has no Latin letters. A Latin letter answers as
// typed.
func TestChromeConfirmLetterOnOtherLayouts(t *testing.T) {
	b, _ := confirmPage(t, false)
	openConfirmOn(b)
	b.eval(loadCore)
	press := func(key, code string) {
		b.eval(`document.dispatchEvent(new KeyboardEvent('keydown', { key: '` + key + `', code: '` + code + `', bubbles: true, cancelable: true })); true`)
	}
	letter := b.eval(`document.querySelector('#confirm-ok .sode__key').textContent`).(string)
	other := "q"
	if letter == "Q" {
		other = "w"
	}
	press(other, "Key"+letter)
	if b.eval(`document.getElementById('confirm').hidden`).(bool) {
		t.Fatal("another Latin letter on the key of the letter confirmed")
	}
	press("ф", "Key"+letter)
	b.waitFor("the letter's key takes", histCount+` === 1`)
	b.check()
}

// The phone's sheet: focus goes to the slider, which names the action. Tab stays in the sheet, Esc closes it, and a Lock
// closes it.
func TestChromePhoneSheetKeysAndLock(t *testing.T) {
	b, _ := confirmPage(t, true)
	phonePick(b)
	open := func() {
		b.eval(`document.getElementById('m-go').click(); true`)
		b.waitFor("the sheet", `!document.getElementById('m-sheet').hidden`)
	}
	open()
	if got := b.eval(`document.activeElement.id + ' ' + document.activeElement.getAttribute('aria-label')`); got != "m-slide-handle Slide to take" {
		t.Errorf("focus in the sheet is on %v", got)
	}
	realKey(b, "Tab", "Tab", 9)
	realKey(b, "Tab", "Tab", 9)
	realKey(b, "Tab", "Tab", 9)
	if got := b.eval(`document.activeElement.id`); got != "m-slide-handle" {
		t.Errorf("three Tabs went to %v, want round to the slider", got)
	}
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc closes the sheet", `document.getElementById('m-sheet').hidden`)

	open()
	// As closeModals does it (lock.js).
	b.eval(`Promise.all([import('/core.js'), import('/dialogkeys.js')]).then(([c, d]) => { c.emit('locking'); d.closeShown(); return true; })`)
	b.waitFor("a Lock closes the sheet", `document.getElementById('m-sheet').hidden`)

	b.eval(`Promise.all([import('/core.js'), import('/protects.js'), import('/presets.js')]).then(([c, p, h]) => {
		const d = [...c.routerData('').dstBy.values()].find((i) => i.name === 'DSM1');
		h.boxHost().confirm(p.protectPlan(d, true));
		return true;
	})`)
	b.waitFor("the slider names the Protect", `!document.getElementById('m-sheet').hidden && document.getElementById('m-slide-handle').getAttribute('aria-label') === 'Slide to protect'`)
	b.check()
}

// New names keep the highlight of an open match list on its row.
func TestChromeNamesKeepTheMatch(t *testing.T) {
	b, _ := confirmPage(t, false)
	b.eval(`document.getElementById('src').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "cam"})
	b.waitFor("the matches", `document.querySelectorAll('#src-menu [role="option"]').length > 3`)
	realKey(b, "ArrowDown", "ArrowDown", 40)
	realKey(b, "ArrowDown", "ArrowDown", 40)
	hi := `document.querySelector('#src-menu [aria-selected="true"]').textContent`
	want := b.eval(hi).(string)
	routerRenames(b, `dst.set(`+dstDSM1+`, 'NEW 1'); src.set([...src].find(([, name]) => name === 'BARS')?.[0] ?? 150, 'CAM 0');`)
	if got := b.eval(hi).(string); got != want {
		t.Errorf("the highlight went from %s to %s", want, got)
	}
	b.check()
}

// A small phone at Scale 150: the Confirm sheet shows the whole route of one take before the slide, with one scroll bar
// at most. The Not saved banner has its button under its text.
func TestChromePhoneSheetSmallScreen(t *testing.T) {
	b, _ := confirmPage(t, true)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 320, "height": 640, "deviceScaleFactor": 1, "mobile": true})
	b.eval(`window.blPrefs.set('scale', '150'); true`)
	b.waitFor("Scale 150", `parseFloat(getComputedStyle(document.documentElement).fontSize) > 23`)
	b.eval(`import('/core.js').then((m) => { m.S.notSaved = true; for (const n of document.querySelectorAll('[data-notsaved]')) n.hidden = false; return true; })`)
	b.shot("banner")
	banner := `document.querySelector('#mobile [data-notsaved], .sode-m [data-notsaved]')`
	if got := b.eval(`(() => { const n = ` + banner + `, t = n.querySelector('span').getBoundingClientRect(), a = n.querySelector('a').getBoundingClientRect(); return [a.top >= t.bottom, Math.round(n.getBoundingClientRect().height)].join(' '); })()`).(string); !strings.HasPrefix(got, "true ") {
		t.Errorf("the banner's button is beside its text (height %s)", got)
	}
	phonePick(b)
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the sheet", `!document.getElementById('m-sheet').hidden`)
	b.shot("sheet")
	if got := b.eval(`(() => {
		const inner = document.querySelector('#m-sheet-body .sode-preview__scroll'), body = document.getElementById('m-sheet-body');
		return [inner.scrollHeight <= inner.clientHeight + 1, body.scrollHeight, body.clientHeight, document.documentElement.scrollWidth <= 320].join(' ');
	})()`).(string); !strings.HasPrefix(got, "true ") || !strings.HasSuffix(got, " true") {
		t.Errorf("the preview scrolls in a box of its own, or the page scrolls sideways: %s", got)
	}
	b.check()
}
