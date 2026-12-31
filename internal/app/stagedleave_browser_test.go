package app

import (
	"fmt"
	"testing"
	"time"
)

// leaveAsked runs js, which leaves the page, and reports whether the browser asked first. The answer is Stay.
func leaveAsked(b *tab, js string) bool {
	b.t.Helper()
	// A press, since Chrome asks only on a page that a person used.
	b.mouseAt(2, 2)
	b.eval(`setTimeout(() => { ` + js + ` }, 50); true`)
	for i := 0; i < 20; i++ {
		if _, err := b.send("Page.handleJavaScriptDialog", map[string]any{"accept": false}); err == "" {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

// Staged routes are in the page only, so the browser asks before they go. A reload that Sode starts, and a kiosk, never
// wait for an answer.
func TestChromeStagedRoutesAskBeforeLeave(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	const away = `location.assign(new URL('gone', location.href))`
	const own = `import('./leaveguard.js').then((m) => m.selfReload())`
	fresh := `!window.old && document.readyState === 'complete'`

	home := func() {
		b.open(srv.URL + "/")
		b.waitFor("the main page", fresh+` && document.querySelectorAll('#lvl-pick > button').length === 17`)
	}
	home()
	popTyped(b, "dst", "DSM1")
	if leaveAsked(b, away) {
		t.Error("Home asked with one destination in the box and nothing staged")
	}

	home()
	popTyped(b, "dst", "DSM1")
	b.eval(`window.old = 1; document.getElementById('dst-add').click(); true`)
	b.waitFor("a chip", `document.querySelectorAll('#dst-chips > *').length === 1`)
	if !leaveAsked(b, away) {
		t.Error("Home did not ask with an added destination")
	}

	home()
	b.eval(`window.old = 1; document.getElementById('grid-open').click(); true`)
	gridShow(b, 9, 9)
	b.eval(gridXp(9, 9) + `.click()`)
	b.waitFor("one route staged", `document.getElementById('grid-staged-count').textContent === '1 route'`)
	if !leaveAsked(b, away) {
		t.Error("Home did not ask with a route staged on the Grid popup")
	}
	if leaveAsked(b, own) {
		t.Error("a reload that Sode starts asked on Home")
	}
	b.waitFor("Home reloaded", fresh)

	for _, p := range []struct{ name, body, stage string }{
		{"a Buttons panel", fmt.Sprintf(`{"name":"Plain","rows":2,"cols":4,"settings":{"mode":"take"},"cells":[
			{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"take"}]}`, simDst, simSrc), ""},
		{"a Grid panel", `{"name":"Grid","type":"grid","settings":{"mode":"take"},"sources":{"members":"all"},"destinations":{"members":"all"}}`, "grid"},
	} {
		id := makePanel(t, a, ana, p.body)
		load := func(hash string) {
			b.open("about:blank")
			b.open(srv.URL + "/panels/" + id + hash)
		}
		stage := func() {
			b.t.Helper()
			if p.stage == "grid" {
				b.waitFor("the grid draws", `!!document.querySelector('.sode-gridpanel__xp:not([hidden])')`)
				gridShow(b, 9, 9)
				b.eval(`window.old = 1; ` + gridXp(9, 9) + `.click()`)
				b.waitFor("staged on the Grid panel", `!document.getElementById('panel-staged').hidden`)
				return
			}
			b.waitFor("the names", mvCell(1, 1)+`?.textContent.includes('DSM1')`)
			b.eval(`window.old = 1; ` + mvCell(1, 1) + `.click(); ` + mvCell(1, 2) + `.click(); true`)
			b.waitFor("staged on the Buttons panel", `!`+mvCell(1, 3)+`.disabled`)
		}
		load("")
		if p.stage == "" {
			signInOnPad(b)
		}
		b.waitFor("the panel is open", `!document.querySelector('.sode-lock.is-on') && !document.querySelector('main.sode-panels').hasAttribute('data-opening')`)
		stage()
		if !leaveAsked(b, away) {
			t.Errorf("%s did not ask", p.name)
		}
		if leaveAsked(b, own) {
			t.Errorf("a reload that Sode starts asked on %s", p.name)
		}
		load("#kiosk=1")
		stage()
		if leaveAsked(b, away) {
			t.Errorf("%s in kiosk mode asked", p.name)
		}
	}
}
