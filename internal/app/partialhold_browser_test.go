package app

import (
	"math"
	"strings"
	"testing"
)

// previewState is JS that gives each row of the preview table in box as "state name levels", then the reason of a
// left-out row.
func previewState(box string) string {
	return `[...document.querySelectorAll('` + box + ` .sode-preview tbody tr')].map((r) => [r.dataset.state, r.querySelector('.sode-preview__name').textContent, r.querySelectorAll('.sode-preview__levels > *').length, r.dataset.state === 'out' ? r.cells[1].textContent : ''].join(' ').trim()).join('|')`
}

const partWhy = "Left outProtected by another system (device 77)"

// One held level of a destination leaves out its whole route, as the server refuses it (TestPartHeldRefusesTheWholeRoute).
func TestChromeConfirmPartHeld(t *testing.T) {
	b, a := confirmPage(t, false)
	uid := routerUIDs(a)[0]
	popTyped(b, "src", "CAM 2")
	b.eval(`document.getElementById('dst').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "DSM 1"})
	b.waitFor("the matches", `!document.getElementById('dst-menu').hidden`)
	b.eval(`document.getElementById('dst-add').click(); true`)
	popTyped(b, "dst", "DSM 2")
	b.eval(`document.getElementById('patch').click(); true`)
	on := `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`
	b.waitFor("the Confirm, past its lockout", on)
	spots := `JSON.stringify(['confirm-cancel', 'confirm-ok'].map((id) => { const r = document.getElementById(id).getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round); }))`
	before := b.eval(spots).(string)
	rows := previewState("#confirm-body")

	holdLevel(a, uid, 2, 2, true)
	b.waitFor("the left-out row", `document.querySelector('#confirm-body tr[data-state="out"]') !== null`)
	if got, want := b.eval(rows).(string), "out 3 DSM1 17 "+partWhy+"|change 4 DSM2 17"; got != want {
		t.Errorf("the rows are %q, want %q", got, want)
	}
	b.waitFor("Take comes back for DSM2", on)
	b.shot("one")
	holdLevel(a, uid, 3, 5, true)
	b.waitFor("two left-out rows", `document.querySelectorAll('#confirm-body tr[data-state="out"]').length === 2`)
	b.eval(pause)
	if got, want := b.eval(rows).(string), "out 3 DSM1 17 "+partWhy+"|out 4 DSM2 17 "+partWhy; got != want {
		t.Errorf("the rows are %q, want %q", got, want)
	}
	if p := b.eval(`document.querySelector('#confirm-body .sode__prompt').textContent`).(string); b.eval(on).(bool) || p != "Nothing to take: each destination is protected. Press Esc to cancel." {
		t.Errorf("no route is left, but the prompt is %q", p)
	}
	if got := b.eval(spots).(string); got != before {
		t.Errorf("the holds moved a button: %s, then %s", before, got)
	}
	b.shot("none")
	b.check()
}

func TestChromePhoneConfirmPartHeld(t *testing.T) {
	b, a := confirmPage(t, true)
	phonePick(b)
	b.eval(`document.getElementById('m-go').click(); true`)
	unlocked := `!document.getElementById('m-sheet').hidden && !document.getElementById('m-slide').classList.contains('sode__slide--locked')`
	b.waitFor("the sheet, past its lockout", unlocked)
	spots := `JSON.stringify(['m-slide', 'm-slide-handle', 'm-sheet-cancel'].map((id) => { const r = document.getElementById(id).getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round); }))`
	before := b.eval(spots).(string)
	holdLevel(a, routerUIDs(a)[0], 2, 2, true)
	b.waitFor("the left-out row", `document.querySelector('#m-sheet-body tr[data-state="out"]') !== null`)
	b.eval(pause)
	if got, want := b.eval(previewState("#m-sheet-body")).(string), "out 3 DSM1 17 "+partWhy; got != want {
		t.Errorf("the rows are %q, want %q", got, want)
	}
	if got := b.eval(`document.getElementById('m-sheet-body').textContent`).(string); b.eval(unlocked).(bool) || !strings.HasPrefix(got, "Nothing to take: each destination is protected.") {
		t.Errorf("no route is left, but the sheet says %q", got)
	}
	if got := b.eval(spots).(string); got != before {
		t.Errorf("the hold moved a button: %s, then %s", before, got)
	}
	b.shot("none")
	b.check()
}

// The Grid popup leaves out a destination that is held before its Confirm opens, and one that is held after.
func TestChromeGridPopupPartHeld(t *testing.T) {
	b, a := confirmPage(t, false)
	uid := routerUIDs(a)[0]
	b.waitFor("17 level picks", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	realKeyMods(b, "e", "KeyE", 69, modCtrl)
	b.waitFor("the grid draws", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	gridShow(b, 1, 5)
	for _, d := range []int{5, 6, 7} {
		b.eval(gridXp(1, d) + `.click()`)
	}
	b.waitFor("three routes staged", gridXp(1, 7)+`.dataset.s === 'staged'`)
	holdLevel(a, uid, 5, 2, true)
	b.waitFor("the staged route is marked", gridXp(1, 5)+`.dataset.s === 'left-out'`)
	realClick(b, "#grid-pop .sode-gridpop__take")
	b.waitFor("the Confirm", `!document.getElementById('confirm').hidden`)
	rows := `[...document.querySelectorAll('#confirm-body .sode-preview tbody tr')].map((r) => [r.dataset.state, r.querySelectorAll('.sode-preview__levels > *').length, r.dataset.state === 'out' ? r.cells[1].textContent : ''].join(' ').trim()).join('|')`
	first := "out 17 Left outBars: Protected by another system (device 77)"
	if got, want := b.eval(rows).(string), first+"|change 17|change 17"; got != want {
		t.Errorf("the rows are %q, want %q", got, want)
	}
	holdLevel(a, uid, 6, 3, true)
	b.waitFor("the second left-out row", `document.querySelectorAll('#confirm-body tr[data-state="out"]').length === 2`)
	if got, want := b.eval(rows).(string), first+"|out 17 "+partWhy+"|change 17"; got != want {
		t.Errorf("the rows are %q, want %q", got, want)
	}
	b.shot("popup")
	b.check()
}

func TestChromeGridPanelPartHeld(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uid := routerUIDs(a)[0]
	id := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","settings":{"mode":"take","levels":[1,2]}}`)
	waitNamesAndTally(t, a, ana)
	b.open(srv.URL + "/panels/" + id + "?instance=Desk")
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.querySelector('.sode-lock.is-on')`)
	b.waitFor("crosspoints", gridXp(1, 5)+` !== null`)
	b.eval(gridXp(1, 5) + `.click()`)
	b.eval(gridXp(1, 6) + `.click()`)
	b.waitFor("two routes staged", gridXp(1, 6)+`.dataset.s === 'staged'`)
	b.eval(`document.getElementById('panel-take').click(); true`)
	on := `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`
	b.waitFor("the Confirm, past its lockout", on)
	before := b.boxes("#confirm-cancel, #confirm-ok")
	rows := `[...document.querySelectorAll('#confirm-body .sode-preview tbody tr')].map((r) => [r.dataset.state, r.querySelectorAll('.sode-preview__levels > *').length, r.dataset.state === 'out' ? r.cells[1].textContent : ''].join(' ').trim()).join('|')`
	out := "out 2 Left outBars: Protected by device 77"
	holdLevel(a, uid, 5, 2, true)
	b.waitFor("the left-out row", `document.querySelector('#confirm-body tr[data-state="out"]') !== null`)
	if got, want := b.eval(rows).(string), out+"|change 2"; got != want {
		t.Errorf("the rows are %q, want %q", got, want)
	}
	b.waitFor("Take comes back for the free destination", on)
	holdLevel(a, uid, 6, 1, true)
	b.waitFor("two left-out rows", `document.querySelectorAll('#confirm-body tr[data-state="out"]').length === 2`)
	b.eval(pause)
	if got, want := b.eval(rows).(string), out+"|"+out; got != want || b.eval(on).(bool) {
		t.Errorf("the rows are %q, want %q with Take off", got, want)
	}
	for i, got := range b.boxes("#confirm-cancel, #confirm-ok") {
		was := before[i]
		if d := max(math.Abs(got.Left-was.Left), math.Abs(got.Right-was.Right), math.Abs(got.Top-was.Top), math.Abs(got.Bottom-was.Bottom)); d > layoutTol {
			t.Errorf("the holds moved a button: %v, then %v", was, got)
		}
	}
	b.shot("panel")
	b.check()
}
