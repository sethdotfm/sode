package app

import (
	"testing"
	"time"
)

// pressTwice presses one place with the real mouse, then again after gap.
func pressTwice(b *tab, sel string, gap time.Duration) {
	b.t.Helper()
	box := b.stillBoxes(sel)[0]
	x, y := (box.Left+box.Right)/2, (box.Top+box.Bottom)/2
	for i := range 2 {
		if i > 0 {
			time.Sleep(gap)
		}
		for _, kind := range []string{"mousePressed", "mouseReleased"} {
			b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y, "button": "left", "clickCount": 1})
		}
	}
}

// A double press on Restore restores one time. The new list has another Restore at the same place, and a press on it
// would put the panel back as it was.
func TestChromePushRestoreDoublePress(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	src := makePanel(t, a, ana, `{"name":"EVS 1","cells":[{"r":1,"c":1,"kind":"take"}]}`)
	e2 := makePanel(t, a, ana, `{"name":"EVS 2"}`)
	if code, _ := pushTo(a, ana, src, e2); code != 200 {
		t.Fatalf("push: %d", code)
	}
	b.open(srv.URL + "/panels")
	signInOnPad(b)
	b.waitFor("Push button", `!document.documentElement.hasAttribute('data-sode-lock') && !document.querySelector('.sode-lock.is-on') && !!document.querySelector('[data-act="push"]')`)
	b.eval(`document.querySelector('[data-act="push"]').click(); true`)
	b.waitFor("the dialog", `!!document.querySelector('#tab-restore')`)
	b.eval(`document.querySelector('#tab-restore').click(); (() => { const s = document.querySelector('#panel-restore select'); s.value = '` + e2 + `'; s.dispatchEvent(new Event('change', { bubbles: true })); })(); true`)
	b.waitFor("one checkpoint", `document.querySelectorAll('#panel-restore [data-cp]').length === 1`)
	pressTwice(b, "#panel-restore [data-cp]", 250*time.Millisecond)
	b.waitFor("the restore, with the copy it kept", `document.querySelectorAll('#panel-restore [data-cp]').length === 2`)
	b.eval(`new Promise((ok) => setTimeout(() => ok(true), 700))`)
	if n := len(checkpointsOf(t, a, ana, e2)); n != 2 {
		t.Errorf("%d checkpoints after a double press, want 2", n)
	}
	if n := cellCount(readPanel(t, a, ana, e2)); n != 0 {
		t.Errorf("EVS 2 has %d cells, so the second press undid the restore", n)
	}
	b.pressHoldsStill("Push, Restore", ".sode-ov__share", "#panel-restore [data-cp]", `document.querySelectorAll('#panel-restore [data-cp]').length === 3`)
	b.check()
}
