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

// Back ends the change: no source press goes to the window that was open, on a Source Page that a Go to Page opens.
// The focus, a live update and a reload still know that window or its Page.
func TestChromeMultiviewBackEndsTheChange(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	body := func(name, mode string) string {
		return fmt.Sprintf(`{"name":%q,"rows":2,"cols":3,"settings":{"mode":%q,"multiview":true},"pages":[
		{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":7,"page":"cams"},{"r":1,"c":2,"kind":"destination","n":5,"page":"cams"},{"r":2,"c":1,"kind":"goToPage","page":"cams"}]},
		{"id":"cams","cells":[{"r":1,"c":1,"kind":"source","n":2},{"r":1,"c":2,"kind":"source","n":3},{"r":2,"c":1,"kind":"backToMultiview"},{"r":2,"c":3,"kind":"take"}]}]}`, name, mode)
	}
	signed := false
	for i, mode := range []string{"instant", "take"} {
		t.Run(mode, func(sub *testing.T) {
			b.t = sub
			defer func() { b.t = t }()
			id := makePanel(sub, a, ana, body("Before", mode))
			b.open(srv.URL + "/panels/" + id)
			if !signed {
				signInOnPad(b)
				signed = true
			}
			b.waitFor("the windows", `document.readyState === 'complete' && !document.documentElement.dataset.sodeLock && row() === 'Choose a window to change.' && cells('destination').length === 2 && cells('destination')[1].textContent !== ''`)
			b.eval(`press('destination', 1); true`)
			b.waitFor("the Source Page", `row().startsWith('Choose a source for')`)
			b.eval(`press('source', ` + fmt.Sprint(i) + `); true`)
			if mode == "take" {
				b.waitFor("Take", `!cells('take')[0].disabled`)
				b.eval(`press('take'); true`)
			}
			waitRouted(sub, a, ana, 5, 2+i)
			b.waitFor("the take ended", `cells('source')[`+fmt.Sprint(i)+`].dataset.s === 'current'`)
			b.eval(`after(500).then(() => { cells('backToMultiview')[0].focus(); return true; })`)
			b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13, "text": "\r"})
			b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13})
			b.waitFor("the focus is on the window that was changed", `cells('destination').length === 2 && document.activeElement === cells('destination')[1]`)
			b.eval(`after(500).then(() => { press('goToPage'); return true; })`)
			b.waitFor("the Source Page with no window", `cells('source').length === 2`)
			b.eval(`press('source', ` + fmt.Sprint(1-i) + `); true`)
			b.waitFor("the source press is refused", `row().includes('Choose a window first') && cells('source').every((n) => n.dataset.s === 'idle')`)
			b.eval(`after(1500)`)
			waitRouted(sub, a, ana, 5, 2+i)

			b.eval(`press('backToMultiview'); true`)
			b.waitFor("the Multiview Page", `cells('destination').length === 2`)
			b.eval(`after(500).then(() => { press('destination', 1); return true; })`)
			b.waitFor("the window is open again", `row().startsWith('Choose a source for')`)
			line := b.eval(`row()`)
			if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, body("After", mode)); rec.Code != 200 {
				sub.Fatalf("save: %d %s", rec.Code, rec.Body.String())
			}
			b.waitFor("the banner", `!document.getElementById('panel-update').hidden`)
			b.eval(`document.getElementById('panel-apply').click(); true`)
			b.waitFor("the update keeps the open window", `document.getElementById('panel-update').hidden && row() === `+fmt.Sprintf("%q", line))
			b.eval(`location.reload(); true`)
			b.waitFor("a reload opens the Multiview Page", `document.readyState === 'complete' && !document.documentElement.dataset.sodeLock && row() === 'Choose a window to change.' && cells('destination').length === 2`)
		})
	}
	b.check()
}
