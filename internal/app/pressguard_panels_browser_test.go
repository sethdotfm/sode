package app

import (
	"encoding/json"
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

// A template delete cannot be undone, so it needs a second press on the same button after the guard's time. A double
// press deletes nothing.
func TestChromeTemplateDeleteNeedsTwoPresses(t *testing.T) {
	b, a, ana, _ := editorTab(t, `{"name":"Wall","cells":[]}`)
	names := func() (out []string) {
		t.Helper()
		var r struct {
			Templates []struct{ Name string }
		}
		if err := json.Unmarshal(apiDo(a, "GET", "/api/v1/panel-templates", ana, nil).Body.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		for _, x := range r.Templates {
			out = append(out, x.Name)
		}
		return out
	}
	for _, n := range []string{"T1", "T2", "T3"} {
		if rec := apiSend(a, "POST", "/api/v1/panel-templates", ana, `{"name":"`+n+`","scope":"me","rows":2,"cols":2,"cells":[]}`); rec.Code != 201 {
			t.Fatalf("template: %d %s", rec.Code, rec.Body)
		}
	}
	b.waitFor("the Lock is gone", `!document.querySelector('.sode-lock.is-on')`)
	b.eval(`document.getElementById('ed-templates').click(); true`)
	b.waitFor("three templates", `document.querySelectorAll('.sode-tpl__delete').length === 3`)
	b.pressHoldsStill("Templates, Delete", ".bl-modal:has(#tpl-save)", ".sode-tpl__delete", `document.querySelector('.sode-tpl__delete').textContent === 'Confirm delete'`)
	b.eval(`document.querySelectorAll('.sode-tpl__delete')[1].click(); true`)
	b.waitFor("only one Delete is armed", `[...document.querySelectorAll('.sode-tpl__delete')].map((x) => x.textContent).join() === 'Delete,Confirm delete,Delete' && document.querySelectorAll('.bl-btn--danger').length === 1`)
	b.shot("armed")
	b.eval(`new Promise((ok) => setTimeout(() => ok(true), 500))`)

	pressTwice(b, ".sode-tpl__delete", 250*time.Millisecond)
	b.eval(`new Promise((ok) => setTimeout(() => ok(true), 700))`)
	if got := names(); len(got) != 3 {
		t.Fatalf("a double press deleted a template: %v", got)
	}
	// Armed now. The next press deletes T1, and a second one at the same place does nothing to T2.
	pressTwice(b, ".sode-tpl__delete", 250*time.Millisecond)
	b.waitFor("T1 is deleted", `document.querySelectorAll('.sode-tpl__delete').length === 2`)
	b.eval(`new Promise((ok) => setTimeout(() => ok(true), 700))`)
	if got := names(); len(got) != 2 || got[0] != "T2" || got[1] != "T3" {
		t.Errorf("templates %v, want T2 and T3", got)
	}
	b.waitFor("no Delete is armed", `!document.querySelector('.sode-tpl .bl-btn--danger')`)
	b.check()
}
