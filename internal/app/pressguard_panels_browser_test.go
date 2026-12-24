package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

// A Push that stops part way says so in the room that the dialog keeps, so no button moves. The words name no file.
func TestChromePushStoppedKeepsButtonsInPlace(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	src := makePanel(t, a, ana, `{"name":"Main wall","cells":[{"r":1,"c":1,"kind":"take"}]}`)
	var bad string
	for i, n := range []string{"Announce position with a long name 1", "Announce position with a long name 2", "Zoom wall with a long name too"} {
		id := makePanel(t, a, ana, `{"name":"`+n+`"}`)
		if i == 2 {
			bad = id
		}
	}
	// A directory in place of the file: the write of this panel fails.
	file := filepath.Join(filepath.Dir(a.cfgPath), "panels", bad+".yaml")
	b.open(srv.URL + "/panels#" + src)
	signInOnPad(b)
	b.waitFor("the Lock is gone", `!document.documentElement.hasAttribute('data-sode-lock') && !document.querySelector('.sode-lock.is-on')`)
	for _, v := range []struct {
		name string
		w, h int
	}{{"wide", 1280, 800}, {"phone", 390, 844}} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": v.h, "deviceScaleFactor": 1, "mobile": v.w < 500})
		b.eval(`[...document.querySelectorAll('button, a')].find((x) => x.textContent.includes('Main wall'))?.click(); true`)
		b.waitFor("Push button", `!!document.querySelector('[data-act="push"]')`)
		b.eval(`document.querySelector('[data-act="push"]').click(); true`)
		b.waitFor("the targets", `document.querySelectorAll('#panel-push input[data-panel]').length === 3`)
		b.eval(`document.querySelectorAll('#panel-push input[data-panel]').forEach((x) => x.click()); true`)
		b.waitFor("three ticks", `document.querySelector('.sode-ov__push').textContent.includes('3 panels')`)
		if err := os.Remove(file); err == nil {
			if err := os.MkdirAll(filepath.Join(file, "x"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		b.pressHoldsStill("Push that stops, "+v.name, ".sode-ov__share", ".sode-ov__push", `document.querySelector('.sode-ov__answer').textContent.includes('Stopped at Zoom wall')`)
		if got := b.eval(`(() => { const n = document.querySelector('.sode-ov__answer'); return n.textContent + '|' + n.classList.contains('bl-note--error') + '|' + (getComputedStyle(n).color !== getComputedStyle(document.querySelector('#panel-push > .sode__hint')).color); })()`).(string); strings.Contains(got, ".yaml") || strings.Contains(got, "/") || !strings.Contains(got, "could not be saved.") || !strings.HasSuffix(got, "|true|true") {
			t.Errorf("%s: the answer is %q", v.name, got)
		}
		b.shot("stopped-" + v.name)
		b.eval(`document.querySelector('.sode-ov__close').click(); true`)
		b.waitFor("closed", `!document.querySelector('.sode-ov__share')`)
	}
	for _, e := range b.problems() {
		if !strings.Contains(e, "status of 500") || !strings.HasSuffix(e, "/push") {
			t.Errorf("page error: %s", e)
		}
	}
}

// On a phone a template's name has its own line, and Delete arms in place.
func TestChromeTemplateRowOnPhone(t *testing.T) {
	b, a, ana, _ := editorTab(t, `{"name":"Wall","cells":[]}`)
	for _, n := range []string{"A template with a long name that goes on and on", "T2"} {
		if rec := apiSend(a, "POST", "/api/v1/panel-templates", ana, `{"name":"`+n+`","scope":"me","rows":2,"cols":2,"cells":[]}`); rec.Code != 201 {
			t.Fatalf("template: %d %s", rec.Code, rec.Body)
		}
	}
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.waitFor("the phone layout", `innerWidth === 390 && !document.querySelector('.sode-lock.is-on')`)
	b.eval(`document.getElementById('ed-templates').click(); true`)
	b.waitFor("two templates", `document.querySelectorAll('.sode-tpl__delete').length === 2`)
	name, row := b.boxes(".sode-tpl__name")[0], b.boxes(".sode-tpl__row")[0]
	if name.Right-name.Left < 0.95*(row.Right-row.Left) || name.Bottom > b.boxes(".sode-tpl__delete")[0].Top {
		t.Errorf("the name %+v has no line of its own in the row %+v", name, row)
	}
	b.pressHoldsStill("Templates on a phone, Delete", ".bl-modal:has(#tpl-save)", ".sode-tpl__delete", `document.querySelector('.sode-tpl__delete').textContent === 'Confirm delete'`)
	b.shot("phone")
	b.check()
}
