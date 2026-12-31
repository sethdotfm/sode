package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

// busyRouter records an External each second until the test ends: one that repeats in one stack, or a new row each time.
func busyRouter(t *testing.T, a *App, stack bool) {
	uid := routerUIDs(a)[0]
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; ; i++ {
			dst := 30
			if !stack {
				dst += i % 70
			}
			a.record(&logstore.Entry{Time: time.Now(), Router: uid, Src: 7 + i%2, Dst: dst, Levels: []int{1, 2, 3}, Prev: [][2]int{{1, 4}, {2, 4}, {3, 4}}, OK: true, Ext: true})
			select {
			case <-stop:
				return
			case <-time.After(time.Second):
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-done })
}

func (b *tab) mouse(kind string, x, y float64) {
	m := map[string]any{"type": kind, "x": x, "y": y}
	if kind != "mouseMoved" {
		m["button"], m["clickCount"] = "left", 1
	}
	b.call("Input.dispatchMouseEvent", m)
}

// swipeLeft drags one finger from the middle of what expr gives.
func (b *tab) swipeLeft(expr string) {
	x, y := touchAt(b, expr)
	b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []map[string]any{{"x": x, "y": y}}})
	for i := 1.0; i <= 6; i++ {
		b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchMove", "touchPoints": []map[string]any{{"x": x - 18*i, "y": y}}})
	}
	// The finger stops before it goes up. Else Chrome on Linux reads a fling, and a tap that comes soon only ends it.
	for range 3 {
		idle(b, 40)
		b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchMove", "touchPoints": []map[string]any{{"x": x - 108, "y": y}}})
	}
	b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []map[string]any{}})
}

func idle(b *tab, ms int) {
	b.eval(fmt.Sprintf(`new Promise((r) => setTimeout(() => r(true), %d))`, ms))
}

// watchRows keeps what the History list gets, so a lost press says why. rowsSaw gives it and starts again.
const watchRows = `(() => {
	window.rowsSaw = [];
	const add = (x) => rowsSaw.push(Math.round(performance.now()) + ' ' + x);
	for (const k of ['pointerdown', 'pointermove', 'pointerup', 'pointercancel', 'click'])
		window.addEventListener(k, (e) => {
			if (k === 'pointermove' && e.pointerType !== 'mouse') return;
			add(k + ' ' + e.pointerType + ' ' + Math.round(e.clientX) + ',' + Math.round(e.clientY) + ' on ' + e.target.tagName + ' of ' + (e.target.closest?.('[data-key]')?.dataset.key || e.target.id));
			if (k === 'click') setTimeout(() => e.defaultPrevented && add('the click was stopped'));
		}, true);
	new MutationObserver(() => add('draw')).observe(document.getElementById('m-recent-list'), { childList: true });
	return true;
})()`

func rowsSaw(b *tab) string { return evalText(b, `rowsSaw.splice(0).join(' | ')`) }

const (
	rowHoldPresses = 10
	rowDst         = `.querySelector('.sode-chip--dst').textContent.trim()`
)

// An External comes in each second. Each press on a button of the row that the person aimed at opens the Confirm of that row.
func TestChromeHistoryBusyRouterPresses(t *testing.T) {
	b, a, url := phoneApp(t)
	b0(b, url)
	for i := range 3 {
		otherRow(b, a, 20+i)
	}
	for _, stack := range []bool{true, false} {
		name := map[bool]string{true: "one stack", false: "new rows"}[stack]
		t.Run(name, func(t *testing.T) {
			busyRouter(t, a, stack)
			// opens gives the words of the Confirm, or ” after a second with none.
			opens := func(sheet string) string {
				return evalText(b, `new Promise((r) => { const end = performance.now() + 1000; const f = () => { const s = `+sheet+`; s || performance.now() > end ? r(s) : setTimeout(f, 30); }; f(); })`)
			}
			judge := func(how, verb, dst, got string, good *int) {
				if strings.Contains(got, "Confirm "+verb) && strings.Contains(got, dst) {
					*good++
				} else if got != "" {
					t.Errorf("%s: a press on %s of the row of %s asks: %s", how, verb, dst, got)
				}
			}

			cancel := func() {
				if evalText(b, phoneSheet) != "" {
					b.phoneTapAt(touchAt(b, `document.getElementById('m-sheet-cancel')`))
					b.waitFor("the sheet closes", phoneSheet+` === ''`)
				}
			}
			b.phoneOpen(phoneViews[3], url)
			b.waitFor("rows", `document.querySelectorAll('#m-recent-list > li').length >= 4`)
			b.eval(watchRows)
			good := 0
			for i := range rowHoldPresses {
				rowsSaw(b)
				b.swipeLeft(fmt.Sprintf(`document.querySelectorAll('#m-recent-list > li')[%d].querySelector('.sode-m__recent-route')`, i%3))
				idle(b, 300+i*70)
				const row = `document.querySelector('.sode-m__recent-row--open')`
				if b.eval(`!!`+row) != true {
					t.Logf("swipe %d opened no row: %s", i, rowsSaw(b))
					continue
				}
				dst := evalText(b, row+rowDst)
				x, y := touchAt(b, row+`.querySelector('.sode-m__undo')`)
				rowsSaw(b)
				b.phoneTapAt(x, y)
				got := opens(phoneSheet)
				saw := rowsSaw(b)
				if got == "" && !strings.Contains(saw, "click") && b.eval(`!!`+row) == true {
					// The browser kept the tap for itself, so the page had no press to answer.
					t.Logf("the browser sent no click after swipe %d: %s", i, saw)
					dst = evalText(b, row+rowDst)
					b.phoneTapAt(touchAt(b, row+`.querySelector('.sode-m__undo')`))
					got = opens(phoneSheet)
					saw = rowsSaw(b)
				}
				was := good
				if judge("swipe", "undo", dst, got, &good); good == was {
					t.Logf("the press after swipe %d opened no Confirm: %s", i, saw)
				}
				b.shot("swipe")
				cancel()
				b.eval(`import('./mobilehistory.js').then((m) => { m.closeSwipes(); return true; })`)
				idle(b, 150)
			}
			if good != rowHoldPresses {
				t.Errorf("swipe: %d of %d presses on Undo opened its Confirm", good, rowHoldPresses)
			}

			for n, verb := range []string{"undo", "redo"} {
				good = 0
				for i := range rowHoldPresses {
					b.eval(`document.getElementById('m-thread').scrollTop = 0; true`)
					x, y := touchAt(b, fmt.Sprintf(`document.querySelectorAll('#m-recent-list > li')[%d].querySelector('.sode__hist-toggle')`, i%2))
					b.phoneTapAt(x, y)
					idle(b, 300+i*70)
					const row = `document.querySelector('#m-recent-list > li:has(.sode-m__detail)')`
					if b.eval(`!!`+row) != true {
						continue
					}
					dst := evalText(b, row+rowDst)
					act := row + fmt.Sprintf(`.querySelectorAll('.sode-m__recent-acts button')[%d]`, n)
					b.eval(act + `.scrollIntoView({ block: 'nearest', behavior: 'instant' }); true`) // a stack lists its changes first
					x, y = touchAt(b, act)
					b.phoneTapAt(x, y)
					judge("open row", verb, dst, opens(phoneSheet), &good)
					b.shot("open-" + verb)
					cancel()
					b.eval(row + `?.querySelector('.sode__hist-toggle').click(); true`)
					idle(b, 150)
				}
				if good != rowHoldPresses {
					t.Errorf("open row: %d of %d presses on %s opened its Confirm", good, rowHoldPresses, verb)
				}
			}

			b.desktopOpen(url)
			good = 0
			for i, n := 0, 0; n < rowHoldPresses && i < 3*rowHoldPresses; i++ {
				b.mouse("mouseMoved", 5, 5)
				idle(b, 100)
				x, y := touchAt(b, fmt.Sprintf(`[...document.querySelectorAll('#history .sode__hist-actions')].at(%d).querySelector('button:not(.sode__hist-more-btn)')`, i%3))
				b.mouse("mouseMoved", x+float64(i%5), y)
				idle(b, 450+i*30)
				row := fmt.Sprintf(`(document.elementFromPoint(%g, %g)?.closest('button')?.textContent.startsWith('Undo') && document.elementFromPoint(%[1]g, %[2]g).closest('tr'))`, x+float64(i%5), y)
				if b.eval(`!!`+row) != true {
					continue // a row came in before the pointer was there
				}
				n++
				dst := evalText(b, row+rowDst)
				b.mouse("mousePressed", x+float64(i%5), y)
				b.mouse("mouseReleased", x+float64(i%5), y)
				judge("desktop", "undo", dst, opens(desktopSheet), &good)
				b.shot("desktop")
				b.eval(`document.getElementById('confirm').hidden || document.getElementById('confirm-cancel').click(); true`)
			}
			if good != rowHoldPresses {
				t.Errorf("desktop: %d of %d presses on Undo opened its Confirm", good, rowHoldPresses)
			}
		})
	}
	b.check()
}

func (b *tab) desktopOpen(url string) {
	b.t.Helper()
	sizeTo(b, 1280, 1600)
	b.open(url + "/")
	b.waitFor("the desktop", `document.documentElement.dataset.layout === 'desktop' && document.querySelectorAll('#history .sode__hist-actions').length >= 3`)
}

// The hold ends. A row that waits comes in when the pointer leaves, and after 5 s at most. The result of the person's
// own take brings it in at once.
func TestChromeHistoryHoldEnds(t *testing.T) {
	b, a, url := phoneApp(t)
	b0(b, url)
	for i := range 3 {
		otherRow(b, a, 20+i)
	}
	b.desktopOpen(url)
	const undo = `[...document.querySelectorAll('#history .sode__hist-actions')].at(1).querySelector('button:not(.sode__hist-more-btn)')`
	const top = `document.querySelector('#history [data-key]').dataset.key`
	aim := func(dst int) string {
		b.mouse("mouseMoved", 5, 5)
		idle(b, 100)
		x, y := touchAt(b, undo)
		was := evalText(b, top)
		b.mouse("mouseMoved", x+float64(dst%4), y)
		otherRow(b, a, dst)
		idle(b, 200)
		if got := evalText(b, top); got != was {
			t.Fatalf("a row came in under the pointer: %s over %s", got, was)
		}
		return `!(` + top + ` === '` + was + `')`
	}
	came := aim(30)
	b.mouse("mouseMoved", 5, 5)
	b.waitFor("the row after the pointer left", came)

	came = aim(31)
	start := time.Now()
	b.waitFor("the row after the longest hold", came)
	if d := time.Since(start); d > 6*time.Second || d < 3*time.Second {
		t.Errorf("the row came after %v, want about 5 s", d)
	}

	came = aim(32)
	b.eval(`import('./banner.js').then((m) => { m.showResult('ok', '1 route taken', 'CAM 2 to DSM1'); return true; })`)
	idle(b, 100)
	if b.eval(came) != true {
		t.Error("the row of the person's own take waits after its result")
	}

	// The phone: a row that a tap opened.
	b.phoneOpen(phoneViews[3], url)
	b.waitFor("rows", `document.querySelectorAll('#m-recent-list > li').length >= 4`)
	const first = `document.querySelector('#m-recent-list > li').dataset.key`
	was := evalText(b, first)
	x, y := touchAt(b, `document.querySelector('#m-recent-list .sode__hist-toggle')`)
	b.phoneTapAt(x, y)
	b.waitFor("the open row", `!!document.querySelector('#m-recent-list .sode-m__detail')`)
	otherRow(b, a, 33)
	idle(b, 200)
	if got := evalText(b, first); got != was {
		t.Errorf("a row came in over the open row: %s", got)
	}
	start = time.Now()
	b.waitFor("the row after the longest hold", first+` !== '`+was+`'`)
	if d := time.Since(start); d > 6*time.Second {
		t.Errorf("phone: the row came after %v, want about 5 s", d)
	}
	b.check()
}

// A quick second click on Take of a Confirm sends one take only.
func TestChromeSecondClickOnTakeSendsOne(t *testing.T) {
	b, a, url, _, _ := tieReviewApp(t)
	pick := func(src, dst string) {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
		b.open(url + "/")
		b.waitFor("the source", `(() => { const t = document.getElementById('src'); if (!t) return false; t.focus(); t.value = '`+src+`'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('src-opt-0'); })()`)
		b.eval(`document.getElementById('src').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
		b.waitFor("the destination", `(() => { const t = document.getElementById('dst'); t.focus(); t.value = '`+dst+`'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('dst-opt-0'); })()`)
		b.eval(`document.getElementById('dst-add').click(); true`)
		b.waitFor("the destination is added", `document.querySelectorAll('#dst-chips .sode__dst-chip').length === 1`)
		b.eval(`document.getElementById('patch').click(); true`)
	}
	asked := func() int {
		es, _ := a.hist.Page(-1, 1000)
		n := 0
		for _, e := range es {
			if !e.Ext && e.Tie == "" {
				n++
			}
		}
		return n
	}
	dst := 0
	for _, ms := range []int{0, 60, 150, 300, 600} {
		for _, tie := range []bool{false, true} {
			dst++
			name, to, open, take := "the take Confirm", fmt.Sprintf("A%d", dst), `!document.getElementById('confirm').hidden`, "#confirm-ok"
			if tie {
				name, to, open, take = "the tie Confirm", fmt.Sprintf("B%d", dst), reviewConfirm, "#tieconfirm-take"
			}
			pick("A12", to)
			if tie {
				b.waitFor("the picker", reviewPicker)
				b.eval(`document.getElementById('tiepick-take').click(); true`)
			}
			b.waitFor(name, open+` && !document.querySelector('`+take+`').disabled`)
			was := asked()
			x, y := reviewSpot(b, take)
			b.mouse("mouseMoved", x, y)
			for i := 1; i <= 2; i++ {
				b.call("Input.dispatchMouseEvent", map[string]any{"type": "mousePressed", "x": x, "y": y, "button": "left", "clickCount": i})
				b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseReleased", "x": x, "y": y, "button": "left", "clickCount": i})
				if i == 1 {
					time.Sleep(time.Duration(ms) * time.Millisecond)
				}
			}
			idle(b, 900)
			b.shot(fmt.Sprintf("second-%v-%d", tie, ms))
			if n := asked() - was; n != 1 {
				t.Errorf("%s, a second click after %d ms: %d takes, want 1", name, ms, n)
			}
			if b.eval(`document.getElementById('confirm').hidden && !(document.getElementById('tieconfirm')?.hidden === false) && !(document.getElementById('tiepick')?.hidden === false)`) != true {
				t.Errorf("%s: a second click after %d ms opened a dialog", name, ms)
			}
		}
	}
	b.check()
}

// On the desktop the buttons in the open details of a row work on a busy router too.
func TestChromeHistoryBusyRouterDetails(t *testing.T) {
	b, a, url := phoneApp(t)
	b0(b, url)
	uid := routerUIDs(a)[0]
	for i := range 3 {
		otherRow(b, a, 100+i)
	}
	b.desktopOpen(url)
	busyRouter(t, a, false)
	good, aimed := 0, 0
	for i := 0; aimed < rowHoldPresses && i < 16; i++ {
		dst := 14 + i // the simulator has a Router lock on 12
		for _, src := range []int{8, 9} {
			a.record(&logstore.Entry{Time: time.Now(), Router: uid, Src: src, Dst: dst, Levels: []int{1, 2, 3}, Prev: [][2]int{{1, 4}, {2, 4}, {3, 4}}, OK: true, Ext: true})
		}
		row := fmt.Sprintf(`[...document.querySelectorAll('#history tr[data-key]')].find((r) => r.querySelector('.sode-chip--dst')?.textContent.trim().startsWith('%d '))`, dst+1)
		b.waitFor("the stack", `!!`+row+`?.querySelector('.sode__hist-toggle')`)
		idle(b, 100)
		b.eval(row + `.querySelector('.sode__hist-toggle').click(); true`)
		restore := row + `.nextElementSibling.querySelector('.sode__step > button:not(.sode__bar-pick)')`
		b.waitFor("Restore", `!!`+row+`?.nextElementSibling?.querySelector('.sode__step > button:not(.sode__bar-pick):enabled')`)
		label := evalText(b, row+rowDst)
		b.mouse("mouseMoved", 5, 5)
		x, y := touchAt(b, restore)
		b.mouse("mouseMoved", x, y)
		on := fmt.Sprintf(`!!%s?.nextElementSibling?.querySelector('.sode__step > button:not(.sode__bar-pick)')?.contains(document.elementFromPoint(%g, %g))`, row, x, y)
		if b.eval(on) != true {
			continue // a row came in before the pointer was there
		}
		aimed++
		idle(b, 450+i*15)
		if b.eval(on) != true {
			t.Errorf("press %d: the row moved from under the pointer", i)
			continue
		}
		b.mouse("mousePressed", x, y)
		b.mouse("mouseReleased", x, y)
		idle(b, 200)
		if got := evalText(b, desktopSheet); strings.Contains(got, label) {
			good++
		} else if got != "" {
			t.Errorf("a press on Restore of %s asks: %s", label, got)
		}
		b.shot("details")
		b.eval(`document.getElementById('confirm').hidden || document.getElementById('confirm-cancel').click(); true`)
	}
	if good != rowHoldPresses {
		t.Errorf("%d of %d presses on Restore opened its Confirm", good, rowHoldPresses)
	}
	b.check()
}
