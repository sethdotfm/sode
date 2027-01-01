package app

import (
	"fmt"
	"testing"
)

// The router acknowledges a take to this destination and never does it.
const sightDeadDst = 5

const sightJS = `(() => {
	window.cells = (kind) => [...document.querySelectorAll('.sode-panel__cell--' + kind)];
	window.press = (kind, i = 0) => cells(kind)[i].click();
	window.row = () => { const n = document.getElementById('panel-status'); return n.hidden ? '' : n.textContent.trim(); };
	window.after = (ms) => new Promise((ok) => setTimeout(() => ok(true), ms));
	window.noAnswer = false;
	const real = window.fetch;
	window.fetch = (url, init) => (window.noAnswer && init?.method === 'POST' && String(url).endsWith('api/v1/takes') ? Promise.reject(new TypeError('cut')) : real(url, init));
})();`

// Hard rules 1 to 3 and 10 (AGENTS.md). The row names a destination on a different Page, and Take counts its route. A
// failure has no clock. An Instant panel says that it sends on one press.
func TestChromePanelNeverActsOutOfSight(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	a := simApp(t, startSim(t, fmt.Sprintf("SIM_IGNORE_DSTS=%d", sightDeadDst)))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	signed := false
	open := func(mode string) {
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Sight","rows":2,"cols":4,"settings":{"mode":%q,"askInstanceName":false},"pages":[
			{"id":"outs","cells":[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"destination","n":%d},{"r":1,"c":3,"kind":"goToPage","page":"cams"},{"r":1,"c":4,"kind":"take"}]},
			{"id":"cams","cells":[{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"goToPage","page":"outs"},{"r":1,"c":4,"kind":"take"},{"r":2,"c":1,"kind":"goToPage","page":"end"}]},
			{"id":"end","cells":[{"r":1,"c":3,"kind":"goToPage","page":"cams"},{"r":1,"c":4,"kind":"take"}]}]}`, mode, simDst, sightDeadDst, simSrc, simSrc+1))
		b.open(srv.URL + "/panels/" + id)
		if !signed {
			signInOnPad(b)
			signed = true
		}
		b.waitFor("the names", `cells('destination')[0]?.textContent.includes('DSM1') && !document.querySelector('.sode-lock.is-on')`)
	}
	take := `cells('take')[0].textContent`

	open("take")
	dead := b.eval(`cells('destination')[1].querySelector('.sode-panel__text').textContent`).(string)
	b.eval(`press('destination'); true`)
	b.waitFor("the next step", `cells('destination')[0].dataset.s === 'view' && row() === 'Choose a source for DSM1.'`)
	b.eval(`press('goToPage'); true`)
	b.waitFor("the Page of the sources names the destination", `cells('source').length === 2 && row() === 'Choose a source for DSM1.'`)
	b.shot("changing")
	b.eval(`press('source'); true`)
	src := b.eval(`cells('source')[0].querySelector('.sode-panel__text').textContent`).(string)
	b.waitFor("Take has no count, since the line names the route", fmt.Sprintf(`%s === 'Take' && !cells('take')[0].disabled && row() === '%s is staged for DSM1. Press Take.'`, take, src))
	b.eval(`press('goToPage', 1); true`)
	b.waitFor("a Page that names nothing counts the one route", fmt.Sprintf(`%s === 'Take 1' && row() === 'Staged: %s to DSM1. Press Take 1.'`, take, src))
	b.shot("take-1")
	b.eval(`press('goToPage'); press('goToPage'); press('destination', 1); true`)
	b.waitFor("the Page of the destinations names both", `cells('destination').length === 2 && `+take+` === 'Take'`)
	b.eval(`press('goToPage'); true`)
	b.waitFor("one route is for a destination that this Page does not name", fmt.Sprintf(`row() === 'Choose a source for %s. Staged: %s to DSM1. Press Take 1.' && %s === 'Take 1'`, dead, src, take))
	b.eval(`press('source', 1); true`)
	b.waitFor("two routes", fmt.Sprintf(`row() === 'Changing %s. 2 routes are staged. Press Take 2.' && %s === 'Take 2'`, dead, take))

	b.eval(`press('take'); true`)
	failed := fmt.Sprintf(`row().includes('Failed on %s: no confirmation from router')`, dead)
	b.waitFor("the failed take on the Page that has no cell for it", failed)
	b.shot("failed-elsewhere")
	if b.eval(`after(10500).then(() => `+failed+`)`) != true {
		t.Errorf("a clock took the failed take off the row: %v", b.eval(`row()`))
	}

	b.eval(`noAnswer = true; press('take'); true`)
	lost := `row().includes('Sode did not answer. Take not confirmed.')`
	b.waitFor("no answer", lost)
	if b.eval(`after(10500).then(() => `+lost+`)`) != true {
		t.Errorf("a clock took \"not confirmed\" off the row: %v", b.eval(`row()`))
	}
	b.eval(`press('goToPage'); true`)
	b.waitFor("another Page keeps it", `cells('destination').length === 2 && `+lost)
	b.eval(`press('destination'); true`)
	b.waitFor("a press on a destination ends it", `row().startsWith('Choose a source for DSM1.') && !document.querySelector('#panel-status.bl-note--error')`)

	open("instant")
	b.eval(`press('destination'); press('goToPage'); true`)
	b.waitFor("an Instant panel names the destination and says that a press sends", `row() === 'Changing DSM1. A press sends the route at once.'`)
	b.shot("instant")
	b.eval(`press('source'); true`)
	b.waitFor("the press sent", `cells('source')[0].dataset.s === 'current'`)
	b.eval(`noAnswer = true; press('source', 1); true`)
	b.waitFor("a failure keeps the name of the destination in view", `row() === 'Changing DSM1. Sode did not answer. Take not confirmed.'`)
	b.check()
}

// Hold to take and Press again show with each caption and with Hide text, and an off Take says why to a finger too.
func TestChromePanelGuardSaysItsNextStep(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	p := stillPage{tab: b, url: srv.URL}
	signed := false
	for _, c := range []struct{ guard, idle, next string }{{"double", "", "Press again"}, {"hold", "Hold to take", "Continue to hold"}} {
		for _, look := range []struct{ name, set string }{{"caption", `,"caption":"Send all of it to air"`}, {"hidden text", `,"art":"icon:zap","hideText":true`}} {
			for _, s := range []struct {
				w, h  int
				phone bool
			}{{1440, 900, false}, {820, 500, false}, {375, 812, true}} {
				name := fmt.Sprintf("%s, %s, %d", c.guard, look.name, s.w)
				id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Guard","rows":4,"cols":8,"settings":{"mode":"take","guard":%q,"askInstanceName":false},"cells":[
					{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":4,"c":8,"kind":"take"%s}]}`, c.guard, simDst, simSrc, look.set))
				p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": s.w, "height": s.h, "deviceScaleFactor": 1, "mobile": s.phone})
				b.open(srv.URL + "/panels/" + id)
				if !signed {
					signInOnPad(b)
					signed = true
				}
				b.waitFor(name+": the panel", `cells('destination')[0]?.textContent.includes('DSM1') && !document.querySelector('.sode-lock.is-on') && !document.querySelector('.sode-lock')?.getClientRects().length && document.fonts.status === 'loaded'`)
				// The words are whole inside the cell.
				says := func(want string) string {
					return fmt.Sprintf(`(() => { const t = cells('take')[0], n = t.querySelector('.sode-panel__step'); if (n?.textContent !== %q) return false; if (!n.textContent) return true;
						const r = n.getBoundingClientRect(), q = t.getBoundingClientRect(); return r.height > 0 && r.top >= q.top && r.bottom <= q.bottom && r.left >= q.left && r.right <= q.right && n.scrollWidth <= n.clientWidth + 1; })()`, want)
				}
				b.eval(`(() => { const r = cells('take')[0].getBoundingClientRect(); window.at = [r.x + r.width / 2, r.y + r.height / 2]; return true; })()`)
				at := b.eval(`at`).([]any)
				x, y := at[0].(float64), at[1].(float64)
				if !s.phone {
					b.mouse("mousePressed", x, y)
					b.mouse("mouseReleased", x, y)
					b.waitFor(name+": a press on the off Take says why", `row() === 'Nothing to take: no route is staged.'`)
				}
				b.eval(`press('destination'); press('source'); true`)
				b.waitFor(name+": the step before a press", `!cells('take')[0].disabled && `+says(c.idle))
				if c.guard == "double" {
					p.pressHoldsStill(name, "main", ".sode-panel__take", says(c.next))
					b.shot("again")
					continue
				}
				b.eval(`cells('take')[0].dispatchEvent(new PointerEvent('pointerdown', { bubbles: true })); true`)
				b.waitFor(name+": the step in a hold", says(c.next))
				b.shot("hold")
				b.eval(`cells('take')[0].dispatchEvent(new PointerEvent('pointerup', { bubbles: true })); true`)
			}
		}
	}
	b.check()
}

// The name in the row and the count on Take come together, and no control moves.
func TestChromeButtonsStayInPlacePanelRow(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	a := simApp(t, startSim(t), mvLookPreset)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	p := stillPage{tab: b, url: srv.URL}
	signed := false
	for _, look := range []struct{ name, set, cap string }{{"plain", `"guard":"none"`, ``}, {"guard and caption", `"guard":"double"`, `,"caption":"Send"`}, {"kiosk", `"guard":"hold","kiosk":true`, ``}} {
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Row","rows":2,"cols":4,"settings":{"mode":"take","askInstanceName":false,%s},"cells":[
			{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":2,"kind":"preset","scope":"everyone","id":"look","name":"Look"},{"r":2,"c":3,"kind":"clear"},{"r":2,"c":4,"kind":"take"%s}]}`, look.set, simSrc, look.cap))
		for _, s := range []struct {
			w, h  int
			phone bool
		}{{1440, 900, false}, {375, 812, true}} {
			p.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": s.w, "height": s.h, "deviceScaleFactor": 1, "mobile": s.phone})
			b.open(srv.URL + "/panels/" + id)
			if !signed {
				signInOnPad(b)
				signed = true
			}
			b.waitFor("the panel", `cells('preset')[0]?.disabled === false && cells('source')[0].textContent.includes('Zoom') && !document.querySelector('.sode-lock.is-on') && document.fonts.status === 'loaded'`)
			p.pressHoldsStill(fmt.Sprintf("%s, %d", look.name, s.w), "main", ".sode-panel__cell--preset", `/^Changing .+ 12 routes are staged\. Press Take 12\.$/.test(row()) && /12/.test(cells('take')[0].textContent)`)
			p.pressHoldsStill(fmt.Sprintf("%s, %d, Clear", look.name, s.w), "main", ".sode-panel__cell--clear", `row() === 'Choose a preset.' && !/12/.test(cells('take')[0].textContent)`)
		}
	}
	b.check()
}

// A window whose route waits is in the line on the Page of another window, and after Take the line says what is on. The
// line has about the size of a cell name.
func TestChromePanelStepLine(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	cams := fmt.Sprintf(`{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":2,"c":1,"kind":"backToMultiview"},{"r":2,"c":4,"kind":"take"}`, simSrc, simSrc+1)
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Wall","rows":2,"cols":4,"settings":{"mode":"take","multiview":true,"askInstanceName":false},"pages":[
		{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":%d,"page":"cams"},{"r":1,"c":2,"kind":"destination","n":%d,"page":"cams"},{"r":2,"c":4,"kind":"take"}]},
		{"id":"cams","cells":[%s]}]}`, simDst, sightDeadDst, cams))
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the names", `cells('destination')[0]?.textContent.includes('DSM1') && row() === 'Choose a window to change.' && !document.querySelector('.sode-lock.is-on')`)
	b.waitFor("the line has the size of a name", `(() => { const px = (n) => parseFloat(getComputedStyle(n).fontSize), line = document.querySelector('#panel-status span'), name = document.querySelector('.sode-tile__main');
		return getComputedStyle(line).fontWeight >= 700 && Math.abs(px(line) / px(name) - 1) < 0.25; })()`)
	b.eval(`press('destination'); press('source'); true`)
	b.waitFor("the route of this window", `/^.+ is staged for DSM1\. Press Take\.$/.test(row())`)
	b.eval(`press('backToMultiview'); press('destination', 1); true`)
	b.waitFor("the window of the staged route, on the Page of another", `/^Choose a source for .+\. Staged: .+ to DSM1\. Press Take 1\.$/.test(row()) && cells('take')[0].textContent === 'Take 1'`)
	b.shot("other window")
	b.eval(`press('take'); true`)
	b.waitFor("what the take changed", `row().endsWith(' is now in DSM1.')`)
	if b.eval(`after(6000).then(() => row().endsWith(' is now in DSM1.'))`) != true {
		t.Errorf("a clock took the result off the line: %v", b.eval(`row()`))
	}
	b.eval(`press('source'); true`)
	b.waitFor("the next press ends it", `!row().includes('is now in')`)
	b.check()
}
