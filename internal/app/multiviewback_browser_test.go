package app

import (
	"fmt"
	"testing"
	"time"
)

// TestChromeMultiviewBackDoublePress: Back to Multiview is where a pip is on the Multiview Page. A double tap on it opens
// that Page and presses no pip. A held Enter does the same, also while another key goes down and up.
func TestChromeMultiviewBackDoublePress(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Producer","rows":2,"cols":2,"settings":{"mode":"take","multiview":true},"pages":[
		{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":%d,"page":"cams"}]},
		{"id":"cams","cells":[{"r":1,"c":1,"kind":"backToMultiview"},{"r":1,"c":2,"kind":"source","n":%d}]}]}`, simDst, simSrc))
	waitNamesAndTally(t, a, ana)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the pip", `!document.querySelector('.sode-lock.is-on') && document.querySelector('.sode-pip')?.textContent.includes('DSM1')`)
	b.eval(`window.at = () => localStorage.getItem('sode-panel-page-` + id + `'); true`)
	pause := func() { b.eval(`new Promise((ok) => setTimeout(() => ok(true), 500))`) }

	b.eval(`document.querySelector('.sode-pip').click(); true`)
	b.waitFor("the Source Page", `at() === 'cams'`)
	pressTwice(b, ".sode-panel__cell--backToMultiview", 150*time.Millisecond)
	pause()
	if got := b.eval(`at()`); got != "wall" {
		t.Errorf("a double tap on Back to Multiview ended on %v", got)
	}
	b.stillPressAt(".sode-pip")
	b.waitFor("a press after the guard opens the pip", `at() === 'cams'`)

	pause()
	key := func(typ, key string, code int, repeat bool) {
		ev := map[string]any{"type": typ, "key": key, "code": key, "windowsVirtualKeyCode": code, "autoRepeat": repeat}
		if key == "Enter" && typ == "keyDown" {
			ev["text"] = "\r"
		}
		b.call("Input.dispatchKeyEvent", ev)
	}
	b.eval(`document.querySelector('.sode-panel__cell--backToMultiview').focus(); true`)
	key("keyDown", "Enter", 13, false)
	b.waitFor("Enter on Back", `at() === 'wall' && document.activeElement.matches('.sode-pip')`)
	key("rawKeyDown", "Shift", 16, false)
	key("keyUp", "Shift", 16, false)
	pause()
	key("keyDown", "Enter", 13, true)
	pause()
	if got := b.eval(`at()`); got != "wall" {
		t.Errorf("a held Enter went on to %v", got)
	}
	key("keyUp", "Enter", 13, false)
	key("keyDown", "Enter", 13, false)
	key("keyUp", "Enter", 13, false)
	b.waitFor("a new Enter opens the pip", `at() === 'cams'`)
	b.check()
}
