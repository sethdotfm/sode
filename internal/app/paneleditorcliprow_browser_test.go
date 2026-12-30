package app

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// The usual address of Sode is plain HTTP, where a browser has no navigator.clipboard. sode.test is such an address: the
// loopback address and localhost count as secure.
func plainHTTPEditor(t *testing.T, body string) *tab {
	t.Helper()
	// The name is this machine, so a proxy in the environment is not for it. Chrome sends ws:// through one.
	t.Setenv("no_proxy", strings.TrimPrefix(os.Getenv("no_proxy")+",sode.test", ","))
	b := startBrowser(t, "--host-resolver-rules=MAP sode.test 127.0.0.1")
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	id := makePanel(t, a, userKey(t, a, "Ana"), body)
	sizeTo(b, 1600, 900)
	b.call("Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true})
	b.open(strings.Replace(srv.URL, "127.0.0.1", "sode.test", 1) + "/panels/editor?panel=" + id)
	signInOnPad(b)
	b.waitFor("panel loaded", `!document.documentElement.dataset.sodeLock && !!document.querySelector('.sode-ed__sq.has-cell')`)
	if got := b.eval(`isSecureContext + ' ' + typeof navigator.clipboard`); got != "false undefined" {
		t.Fatalf("the page has a clipboard: %v", got)
	}
	b.eval(`window.stat = () => document.getElementById('ed-status').textContent;
		window.kinds = () => [...document.querySelectorAll('#ed-grid .has-cell')].map((n) => n.dataset.r + n.dataset.c).join();
		window.off = () => [...document.querySelectorAll('.sode-ed__clip button')].map((n) => +n.disabled).join(''); true`)
	return b
}

func edSquare(r, c int) string {
	return fmt.Sprintf(`#ed-grid .sode-ed__sq[data-r="%d"][data-c="%d"]`, r, c)
}

// pickSquare clears the selection first, so the menu does not lie over the square.
func pickSquare(b *tab, r, c int) {
	b.t.Helper()
	if b.eval(`!!document.querySelector('#ed-grid .is-sel')`) == true {
		b.eval(`document.getElementById('ed-grid').focus(); true`)
		realKey(b, "Escape", "Escape", 27)
		b.waitFor("no selection", `!document.querySelector('#ed-grid .is-sel')`)
	}
	realClick(b, edSquare(r, c))
}

const clipRowCells = `{"name":"Row","rows":4,"cols":8,"cells":[{"r":1,"c":1,"kind":"take"},{"r":1,"c":2,"kind":"clear"}]}`

// Cut, Copy, Paste and Delete under the smart menu, with the mouse and no navigator.clipboard.
func TestChromeEditorClipRow(t *testing.T) {
	b := plainHTTPEditor(t, clipRowCells)
	pickSquare(b, 1, 1)
	b.waitFor("the row under the menu", `off() === '0000' && (() => { const m = document.querySelector('.sode-ed__menu').getBoundingClientRect(), r = document.querySelector('.sode-ed__clip').getBoundingClientRect(); return r.width > 0 && r.top >= m.bottom && r.top - m.bottom < 20 && r.left === m.left; })()`)
	if got := b.eval(`[...document.querySelectorAll('.sode-ed__clip button')].map((n) => (n.querySelector('svg') ? '' : 'no icon ') + n.innerText.replace(/\s+/g, ' ')).join('|')`); got != "Cut Ctrl+x|Copy Ctrl+c|Paste Ctrl+v|Delete Delete" {
		t.Errorf("the row reads %v", got)
	}
	b.shot("clip-row")
	if got := b.eval(`(() => { const m = document.querySelector('.sode-ed__menu').getBoundingClientRect(), r = document.querySelector('.sode-ed__clip').getBoundingClientRect(); return !!document.elementFromPoint(r.right - 8, m.bottom - 8)?.closest('#ed-grid'); })()`); got != true {
		t.Error("the empty room beside the menu takes the presses for the squares under it")
	}

	realClick(b, `[data-clip="copy"]`)
	b.waitFor("copied", `stat() === 'Copied 1 cell.'`)
	pickSquare(b, 3, 3)
	b.waitFor("an empty square has only Paste", `off() === '1101'`)
	realClick(b, `[data-clip="paste"]`)
	b.waitFor("Paste puts in the kept block", `stat() === 'Pasted 1 cell.' && kinds() === '11,12,33' && document.activeElement.id === 'ed-grid'`)
	realClick(b, `[data-clip="delete"]`)
	b.waitFor("Delete empties the square", `kinds() === '11,12' && off() === '1101'`)
	realKeyMods(b, "z", "KeyZ", 90, modCtrl)
	b.waitFor("one undo step for Delete", `kinds() === '11,12,33'`)

	pickSquare(b, 1, 2)
	realClick(b, `[data-clip="cut"]`)
	b.waitFor("cut", `stat() === 'Cut 1 cell.' && kinds() === '11,33'`)
	pickSquare(b, 4, 1)
	realClick(b, `[data-clip="paste"]`)
	b.waitFor("the cut cell is back", `kinds() === '11,33,41'`)
	b.check()
}

// At Scale 150 a window can be too short for the facts, every item and the button row. The Cell tab has the facts too, so
// they give way, and each item and each button stays in the window with nothing over it.
func TestChromeEditorMenuInShortWindow(t *testing.T) {
	b := plainHTTPEditor(t, clipRowCells)
	b.eval(`window.blPrefs.set('scale', '150'); window.cut = () => { const all = [...document.querySelectorAll('.sode-ed__menu > li > .bl-menu__item, .sode-ed__clip button')]; if (all.length < 9) return 'only ' + all.length; return all.filter((n) => { const r = n.getBoundingClientRect(); return r.top < 0 || r.bottom > innerHeight || r.left < 0 || r.right > innerWidth || !n.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)); }).map((n) => n.textContent).join(); }; true`)
	for _, s := range []struct {
		h     int
		facts bool
	}{{720, true}, {600, true}, {480, false}} {
		sizeTo(b, 1280, s.h)
		b.eval(`document.getElementById('ed-grid').focus(); true`)
		realKeyMods(b, "a", "KeyA", 65, modCtrl)
		b.waitFor(fmt.Sprintf("all items and buttons in a window of %d px", s.h), `cut() === ''`)
		if got := b.eval(`document.querySelector('.sode-ed__head').getClientRects().length > 0`); got != s.facts {
			t.Errorf("at %d px the facts show: %v, want %v", s.h, got, s.facts)
		}
		b.shot(fmt.Sprintf("short-%d", s.h))
	}
	b.check()
}

// A press in the row changes the selection and the items of the menu. The buttons stay under the pointer, and once it
// goes the menu is off the selection again.
func TestChromeButtonsStayInPlaceClipRow(t *testing.T) {
	b := plainHTTPEditor(t, clipRowCells)
	pickSquare(b, 1, 1)
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": "ArrowRight", "code": "ArrowRight", "windowsVirtualKeyCode": 39, "modifiers": modShift})
	b.waitFor("two cells", `document.querySelectorAll('#ed-grid .is-sel').length === 2`)
	b.pressHoldsStill("Copy", ".sode-ed__clip", `[data-clip="copy"]`, `stat() === 'Copied 2 cells.'`)
	pickSquare(b, 2, 6)
	b.pressHoldsStill("Paste of a wider block", ".sode-ed__clip", `[data-clip="paste"]`, `stat() === 'Pasted 2 cells.' && document.querySelectorAll('#ed-grid .is-sel').length === 2`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 5, "y": 5})
	b.waitFor("the menu is off the pasted cells", `(() => { const m = document.querySelector('.sode-ed__pop').getBoundingClientRect(); const sel = [...document.querySelectorAll('#ed-grid .is-sel')].map((n) => n.getBoundingClientRect()); return sel.length === 2 && sel.every((s) => m.right <= s.left || m.left >= s.right || m.bottom <= s.top || m.top >= s.bottom); })()`)
	b.pressHoldsStill("Cut", ".sode-ed__clip", `[data-clip="cut"]`, `stat() === 'Cut 2 cells.'`)
	b.pressHoldsStill("Paste after a cut", ".sode-ed__clip", `[data-clip="paste"]`, `stat() === 'Pasted 2 cells.'`)
	b.pressHoldsStill("Delete", ".sode-ed__clip", `[data-clip="delete"]`, `kinds() === '11,12'`)
	b.check()
}

// The same address with the keys: the browser's own paste event has the text. With no such event the kept block is used.
func TestChromeEditorClipKeysOnPlainHTTP(t *testing.T) {
	b := plainHTTPEditor(t, clipRowCells)
	pickSquare(b, 2, 2)
	b.eval(`window.noEvent = () => document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, key: 'v', code: 'KeyV', ctrlKey: true })); noEvent()`)
	b.waitFor("with nothing kept and no clipboard, the line says so", `stat() === 'Nothing pasted: the browser did not let Sode read the clipboard.'`)
	pickSquare(b, 1, 2)
	realKeyMods(b, "c", "KeyC", 67, modCtrl)
	b.waitFor("copied", `stat() === 'Copied 1 cell.'`)
	pickSquare(b, 2, 2)
	realPaste(b)
	b.waitFor("pasted", `stat() === 'Pasted 1 cell.' && kinds() === '11,12,22'`)
	realKeyMods(b, "x", "KeyX", 88, modCtrl)
	b.waitFor("cut", `stat() === 'Cut 1 cell.' && kinds() === '11,12'`)
	pickSquare(b, 3, 3)
	b.eval(`noEvent()`)
	b.waitFor("the kept block with no paste event", `stat() === 'Pasted 1 cell.' && kinds() === '11,12,33'`)
	b.check()
}

// realPaste presses Ctrl+V. commands starts the browser's own paste, which a test key alone does not.
func realPaste(b *tab) {
	b.t.Helper()
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "rawKeyDown", "key": "v", "code": "KeyV", "windowsVirtualKeyCode": 86, "modifiers": modCtrl, "commands": []string{"paste"}})
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": "v", "code": "KeyV", "windowsVirtualKeyCode": 86, "modifiers": modCtrl})
}
