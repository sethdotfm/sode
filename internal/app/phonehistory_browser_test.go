package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

// otherRow writes one External route, a row that this person did not make. It waits until the page has it.
// It gives the name of the destination.
func otherRow(b *tab, a *App, dst int) string {
	b.t.Helper()
	uid := routerUIDs(a)[0]
	a.record(&logstore.Entry{Time: time.Now(), Router: uid, Src: 7, Dst: dst, Levels: []int{1, 2, 3}, Prev: [][2]int{{1, 4}, {2, 4}, {3, 4}}, OK: true, Ext: true})
	b.waitFor("the External row", fmt.Sprintf(`import('./core.js').then((c) => c.S.hist[0]?.ext === true && c.S.hist[0].dst === %d)`, dst))
	b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
	return evalText(b, fmt.Sprintf(`import('./core.js').then((c) => c.dstItem(%d, '', '%s').label)`, dst, uid))
}

const (
	phoneSheet   = `(document.getElementById('m-sheet').hidden ? '' : document.getElementById('m-sheet').innerText.replace(/\s+/g, ' '))`
	desktopSheet = `(document.getElementById('confirm').hidden ? '' : document.getElementById('confirm').innerText.replace(/\s+/g, ' '))`
	// Undo in the History head.
	phoneUndo = `document.getElementById('m-undo')`
)

func (b *tab) mouseAt(x, y float64) {
	for i, kind := range []string{"mouseMoved", "mousePressed", "mouseReleased"} {
		m := map[string]any{"type": kind, "x": x, "y": y}
		if i > 0 {
			m["button"], m["clickCount"] = "left", 1
		}
		b.call("Input.dispatchMouseEvent", m)
	}
}

// Undo on the phone puts back this person's own newest take. A row of another system that comes in moves it nowhere
// and changes nothing in what it does.
func TestChromePhoneUndoIsMine(t *testing.T) {
	b, a, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	b.phoneTake()
	b.waitFor("Undo", `!!`+phoneUndo+` && !`+phoneUndo+`.matches('[aria-disabled="true"]')`)
	b.eval(`import('./banner.js').then(async (m) => { m.dismissResult((await import('./core.js')).S.result); return true; })`)
	b.eval(pause)
	b.eval(pause)
	b.stillBoxes("#m-recent")
	x, y := touchAt(b, phoneUndo)
	other := otherRow(b, a, 9)
	b.phoneTapAt(x, y)
	b.eval(pause)
	b.shot("sheet")
	if got := evalText(b, phoneSheet); !strings.Contains(got, "DSM1") || strings.Contains(got, other) {
		t.Errorf("a tap on Undo after a row came in asks: %s", got)
	}
	b.check()
}

// An Undo by another person takes the target away. The button is then off, and does not go on to an older take.
func TestChromePhoneUndoGoneIsOff(t *testing.T) {
	b, a, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	b.phoneTake()
	b.waitFor("Undo", `!`+phoneUndo+`.matches('[aria-disabled="true"]')`)
	first := evalText(b, `document.querySelector('#m-recent-list > li').dataset.key`)
	b.phoneTake()
	b.waitFor("the second take", `document.querySelector('#m-recent-list > li').dataset.key !== '`+first+`' && !`+phoneUndo+`.matches('[aria-disabled="true"]')`)
	var last logstore.Entry
	if err := json.Unmarshal([]byte(evalText(b, `import('./core.js').then((c) => JSON.stringify(c.S.hist[0]))`)), &last); err != nil {
		t.Fatal(err)
	}
	undo := last
	undo.ID, undo.Time, undo.Client, undo.Undo = 0, time.Now(), "Ana", &last.ID
	a.record(&undo)
	b.waitFor("the Undo of the other person", fmt.Sprintf(`import('./core.js').then((c) => c.S.hist[0].undo === %d)`, last.ID))
	b.eval(pause)
	if got := evalText(b, phoneUndo+`.matches('[aria-disabled="true"]') + ' ' + `+phoneUndo+`.getAttribute('aria-label')`); !strings.HasPrefix(got, "true") {
		t.Errorf("after another person undid the take, Undo is still on: %s", got)
	}
	b.check()
}

// A press on a button of a row does nothing right after the rows moved, since another row is then under the finger. It
// works a moment later.
func TestChromeHistoryPressAfterRowsMove(t *testing.T) {
	b, a, url := phoneApp(t)
	for i, c := range []struct {
		name, undo, sheet string
		press             func(x, y float64)
		open              func()
	}{
		{"desktop", `[...document.querySelectorAll('#history tbody:has(> tr) .sode__hist-actions button')].find((n) => n.textContent.trim() === 'Undo')`, desktopSheet, b.mouseAt, func() {
			sizeTo(b, 1280, 1600) // no scroll, so no scroll anchor holds the rows
			b.open(url + "/")
			b.waitFor("the desktop", `document.documentElement.dataset.layout === 'desktop'`)
		}},
		{"phone", `document.querySelector('.sode-m__recent-acts button')`, phoneSheet, b.phoneTapAt, func() {
			b.phoneOpen(phoneViews[3], url)
			b.waitFor("rows", `document.querySelectorAll('#m-recent-list > li').length >= 2`)
			for i := range 2 { // both newest rows open, so a button is where one was
				b.eval(fmt.Sprintf(`document.querySelectorAll('#m-recent-list > li')[%d].querySelector('.sode-m__recent-top button[aria-expanded="false"]').click(); true`, i))
			}
		}},
	} {
		b0(b, url)
		otherRow(b, a, 20+2*i) // other destinations for each layout, or the rows stack
		otherRow(b, a, 21+2*i)
		c.open()
		b.waitFor(c.name+": Undo", `!!`+c.undo+` && !`+c.undo+`.matches(':disabled, [aria-disabled="true"]')`)
		b.eval(pause)
		b.eval(pause)
		b.stillBoxes(map[string]string{"desktop": "#history", "phone": "#m-recent"}[c.name])
		x, y := touchAt(b, c.undo)
		otherRow(b, a, 9+2*i)
		c.press(x, y)
		b.eval(`new Promise((r) => setTimeout(() => r(true), 250))`)
		b.shot(c.name)
		if got := evalText(b, c.sheet); got != "" {
			t.Errorf("%s: a press where the Undo of the newest row was, right after a row came in, asks: %s", c.name, got)
		}
		b.eval(pause)
		b.eval(pause)
		x, y = touchAt(b, c.undo)
		c.press(x, y)
		b.waitFor(c.name+": a later press opens the Confirm", c.sheet+` !== ''`)
		if got := evalText(b, c.sheet); !strings.Contains(got, "External") {
			t.Errorf("%s: the Confirm does not say that the change is an External: %s", c.name, got)
		}
	}
	b.check()
}

// Key u undoes the row that the cursor was put on, wherever that row is now. A row that stacked under a new change is
// another row, so the cursor leaves it and u does nothing.
func TestChromeHistoryKeyUndoKeepsItsRow(t *testing.T) {
	b, a, url := phoneApp(t)
	sizeTo(b, 1280, 1600)
	b0(b, url)
	mine := otherRow(b, a, 20)
	b.waitFor("the row", `document.querySelectorAll('#history [data-key]').length === 1`)
	u := func() { realKey(b, "u", "KeyU", 85) }
	b.eval(`document.activeElement.blur(); true`)
	u() // the first key starts the keyboard mode on the newest row
	b.waitFor("the cursor", `!!document.querySelector('#history .sode-cursor')`)
	otherRow(b, a, 9)
	u()
	b.waitFor("the Confirm", desktopSheet+` !== ''`)
	if got := evalText(b, desktopSheet); !strings.Contains(got, mine) {
		t.Errorf("u undoes another row, want the one to %s: %s", mine, got)
	}
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("no Confirm", desktopSheet+` === ''`)
	key := `(document.querySelector('#history .sode-cursor')?.dataset.key || '')`
	was := evalText(b, key)
	realKey(b, "k", "KeyK", 75)
	b.waitFor("the cursor on the newest row", key+` !== '`+was+`'`)
	otherRow(b, a, 9)
	u()
	b.eval(pause)
	if got := evalText(b, desktopSheet); got != "" {
		t.Errorf("after the row stacked, u asks: %s", got)
	}
	b.check()
}

// b0 makes sure that a page is open, so otherRow has one to wait on.
func b0(b *tab, url string) *tab {
	b.open(url + "/")
	b.waitFor("the page", `document.documentElement.dataset.conn === 'up'`)
	return b
}

// A swipe that starts on one row acts on that row, also when a row comes in under the finger.
func TestChromePhoneSwipeKeepsItsRow(t *testing.T) {
	b, a, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	otherRow(b, a, 20)
	otherRow(b, a, 21)
	b.stillBoxes("#m-recent-list")
	x, y := touchAt(b, `document.querySelector('#m-recent-list > li')`)
	key := evalText(b, `document.querySelector('#m-recent-list > li').dataset.key`)
	at := func(kind string, pts ...map[string]any) {
		b.call("Input.dispatchTouchEvent", map[string]any{"type": kind, "touchPoints": append([]map[string]any{}, pts...)})
	}
	at("touchStart", map[string]any{"x": x, "y": y})
	for i := 1.0; i <= 10; i++ {
		at("touchMove", map[string]any{"x": x - 12*i, "y": y})
		if i == 5 {
			a.record(&logstore.Entry{Time: time.Now(), Router: routerUIDs(a)[0], Src: 7, Dst: 9, Levels: []int{1}, Prev: [][2]int{{1, 4}}, OK: true, Ext: true})
			b.waitFor("the page has the row", `import('./core.js').then((c) => c.S.hist[0]?.dst === 9)`)
		}
	}
	at("touchEnd")
	b.waitFor("the new row shows", `document.querySelector('#m-recent-list > li').dataset.key !== '`+key+`'`)
	b.shot("swiped")
	if got := evalText(b, `[...document.querySelectorAll('.sode-m__recent-row--open')].map((n) => n.dataset.key).join()`); got != key {
		t.Errorf("the swipe opened row %q, want %q", got, key)
	}
	b.check()
}

// phoneRects gives the place of each control over the field, and of the field and Next.
const phoneRects = `(() => Object.fromEntries([...document.querySelectorAll('#m-thread button, #m-recent-list > li, .sode-m__composer button, .sode-m__composer input, .sode-m__head button')]
	.filter((n) => n.getClientRects().length && !n.closest('#m-result'))
	.map((n, i) => { const r = n.getBoundingClientRect(); return [i + ' ' + (n.id || n.dataset.key || n.textContent.trim().slice(0, 20)), [r.left, r.top, r.width, r.height].map(Math.round).join()]; })))()`

const moved = `((a, b) => Object.keys(a).filter((k) => a[k] !== b[k]).map((k) => k + ': ' + a[k] + ' to ' + b[k]).join('; '))`

// A result comes and goes, and no control moves. The result is whole over the field, or in its own scroll.
func TestChromePhoneResultMovesNothing(t *testing.T) {
	b, a, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	for i := range 6 {
		otherRow(b, a, 20+i)
	}
	for _, v := range phoneViews {
		for _, step := range []string{"rest", "lvl"} {
			b.phoneOpen(v, url)
			b.waitFor("rows", `document.querySelectorAll('#m-recent-list > li').length >= 5`)
			if step == "lvl" {
				phonePick(b)
				b.eval(`document.activeElement.blur(); true`)
			}
			b.waitFor("the whole page", `!document.getElementById('mobile-view').classList.contains('sode-m--typing')`)
			b.stillBoxes("#mobile-view")
			b.eval(`window.__was = ` + phoneRects + `; true`)
			for _, kind := range []string{"ok", "error"} {
				b.eval(fmt.Sprintf(`import('./banner.js').then((m) => { m.showResult('%s', 'Take result', 'CAM 2 to DSM1: the router did not answer on levels 1-17.', null, 'fixFailed'); return true; })`, kind))
				b.stillBoxes("#mobile-view")
				name := fmt.Sprintf("%s, %s, %s", v, step, kind)
				b.shot(fmt.Sprintf("%s-%s-%s%d", step, kind, v.scale, v.w))
				if got := evalText(b, moved+`(window.__was, `+phoneRects+`)`); got != "" {
					t.Errorf("%s: the result moved %s", name, got)
				}
				if bad := evalText(b, phoneInView("#m-result .sode__banner-title", "#m-go", "#m-cancel")); bad != "" {
					t.Errorf("%s: %s", name, bad)
				}
				b.eval(`import('./banner.js').then(async (m) => { m.dismissResult((await import('./core.js')).S.result); return true; })`)
				b.waitFor("the result goes", `!document.querySelector('#m-result > *')`)
				b.stillBoxes("#mobile-view")
				if got := evalText(b, moved+`(window.__was, `+phoneRects+`)`); got != "" {
					t.Errorf("%s: the end of the result moved %s", name, got)
				}
			}
		}
	}
	b.check()
}

// phoneSays: the words show whole in the window and nothing is over them.
func phoneSays(words string) string {
	return fmt.Sprintf(`(() => { const walk = document.createTreeWalker(document.getElementById('mobile-view'), NodeFilter.SHOW_TEXT);
		for (let n; (n = walk.nextNode()); ) {
			if (!n.data.includes(%q)) continue;
			const g = document.createRange(), at = n.data.indexOf(%[1]q); g.setStart(n, at); g.setEnd(n, at + %[2]d);
			const r = g.getBoundingClientRect(), e = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2), end = document.elementFromPoint(r.right - 2, r.top + r.height / 2);
			if (r.width && r.top >= 0 && r.bottom <= innerHeight && r.right <= innerWidth && e && end && (n.parentElement.contains(e) || e.contains(n)) && (n.parentElement.contains(end) || end.contains(n))) return true;
		}
		return false; })()`, words, len(words))
}

// What goes wrong while a person types shows at once in words. The field and Next stay in place and keep the focus.
func TestChromePhoneNewsWhileTyping(t *testing.T) {
	b, a, url := phoneApp(t)
	unsaved := func(n int) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.broadcast(historyUnsavedMsg{T: "historyUnsaved", historyUnsaved: historyUnsaved{n, "no space left on device"}})
	}
	page := func(js string) func() { return func() { b.eval(js) } }
	place := `['m-src', 'm-lvl', 'm-go', 'm-cancel'].map((id) => { const r = document.getElementById(id).getBoundingClientRect(); return [r.left, r.top, r.width, r.height].map(Math.round).join(); }).join(' ')`
	for _, v := range phoneViews {
		for _, step := range []string{"src", "lvl"} {
			b.phoneOpen(v, url)
			if step == "lvl" {
				phonePick(b)
				b.phoneSize(v.w, v.kbd)
			} else {
				b.phoneType(v, "src", "CAM")
			}
			b.stillBoxes("#m-bar")
			was := evalText(b, place)
			for _, c := range []struct {
				words   string
				on, off func()
			}{
				{"Take failed", page(`import('./banner.js').then((m) => { m.showResult('error', 'Take failed', 'DSM1: no answer', null, 'fixFailed'); return true; })`),
					page(`import('./banner.js').then(async (m) => { m.dismissResult((await import('./core.js')).S.result); return true; })`)},
				{"History is not saved", func() { unsaved(3) }, func() { unsaved(0) }},
				{"Not saved", page(`import('./core.js').then((c) => { c.S.notSaved = true; c.emit('hello'); return true; })`),
					page(`import('./core.js').then((c) => { c.S.notSaved = false; c.emit('hello'); return true; })`)},
			} {
				name := fmt.Sprintf("%s, %s, %s", v, step, c.words)
				c.on()
				b.eval(pause)
				b.shot(fmt.Sprintf("%s-%s-%s%d", step, strings.Fields(c.words)[0], v.scale, v.w))
				if !b.eval(phoneSays(c.words)).(bool) {
					t.Errorf("%s: the words do not show", name)
				}
				if now := evalText(b, place); now != was {
					t.Errorf("%s: the field and Next moved from %s to %s", name, was, now)
				}
				if got := evalText(b, `document.activeElement.id`); got != "m-"+step {
					t.Errorf("%s: the focus is on %q", name, got)
				}
				c.off()
				b.eval(pause)
			}
		}
	}
	b.check()
}

// A router that goes down while a person types says so in words, and moves neither the field nor Next.
func TestChromePhoneRouterLostWhileTyping(t *testing.T) {
	b := startBrowser(t)
	simA := startSim(t)
	simB, stopB := startSimStoppable(t)
	a := simRoutersApp(t, []string{simA, simB})
	srv := seamServer(t, a)
	for _, u := range routerUIDs(a) {
		waitRouterRead(t, a, userKey(t, a, "Ana"), u, "CAM 2")
	}
	v := phoneViews[0]
	b.phoneOpen(v, srv.URL)
	b.phoneType(v, "src", "CAM")
	b.stillBoxes("#m-bar")
	place := `['m-src', 'm-go'].map((id) => { const r = document.getElementById(id).getBoundingClientRect(); return [r.left, r.top, r.width, r.height].map(Math.round).join(); }).join(' ')`
	was := evalText(b, place)
	stopB()
	b.waitFor("the lost router", phoneSays("Router B is down"))
	b.shot("lost")
	if now := evalText(b, place); now != was || evalText(b, `document.activeElement.id`) != "m-src" {
		t.Errorf("the field and Next moved from %s to %s", was, now)
	}
	b.check()
}

// A row with a long note is two lines of it while it is closed. Open, it says all of it.
func TestChromePhoneLongNoteIsShort(t *testing.T) {
	b, _, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	b.eval(`Promise.all([import('./history.js'), import('./core.js')]).then(([h, c]) => {
		const also = Array.from({ length: 30 }, (_, i) => ({ n: i + 2, name: 'TRK MON ' + i, via: [{ name: 'TIE ' + i }] }));
		h.putEntry({ id: 99999, time: new Date().toISOString(), src: 1, srcName: 'A', dst: 2, dstName: 'B', levels: [1], prev: [], ok: true, ext: true, found: true, also });
		c.emit('history');
		return true;
	})`)
	const note = `document.querySelector('#m-recent-list > li .sode-m__recent-route > .sode__hist-note')`
	b.waitFor("the note", `!!`+note)
	b.shot("closed")
	lines := func() float64 {
		return evalNum(b, `(() => { const n = `+note+`; return n.getBoundingClientRect().height / parseFloat(getComputedStyle(n).lineHeight); })()`)
	}
	if n := lines(); n > 2.1 {
		t.Errorf("the note of a closed row is %.1f lines", n)
	}
	b.phoneTap("#m-recent-list .sode__hist-toggle")
	b.waitFor("the open row", `!!document.querySelector('#m-recent-list .sode-m__detail')`)
	if n := lines(); n < 4 {
		t.Errorf("the note of the open row is %.1f lines", n)
	}
	b.check()
}
