package app

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// holdDst sets or frees a hold of another system on every level of a destination, as the router reports it.
func holdDst(a *App, uid string, dst int, kind int, on bool) {
	u, _ := a.unit(uid)
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, l := range a.r().levelsOf(uid).byUI {
		a.applyProtect(u, a.r(), swp08.Protect{Matrix: a.r().cfg.Routers[0].Matrix, Level: l.Wire, Dst: dst, Device: 77, Protected: on, Kind: kind}, true)
	}
}

// takeCount leaves out the entries that the holds themselves make.
const takeCount = `window.__core.S.hist.filter((e) => !e.protect).length`

const pause = `new Promise((r) => setTimeout(() => r(true), 900))` // past the lockout

// When a hold comes on each destination of an open Confirm, Take goes off with the reason. It comes back with a new letter when
// the holds end. One destination that is free keeps Take on. No button moves.
func TestChromeConfirmStopsWithEachDestinationHeld(t *testing.T) {
	b, a := confirmPage(t, false)
	b.eval(loadCore)
	uid := routerUIDs(a)[0]
	dst := func(name string) int {
		return int(evalNum(b, `[...window.__core.routerData('').dstBy.values()].find((i) => i.name === '`+name+`').n`))
	}
	d1, d2 := dst("DSM1"), dst("DSM2")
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
	prompt := `document.querySelector('#confirm-body .sode__prompt').textContent`
	out := `document.querySelectorAll('#confirm-body .sode-preview tbody tr[data-state="out"]').length`
	stopped := `document.getElementById('confirm-ok').disabled && ` + prompt + ` === 'Nothing to take: each destination is protected. Press Esc to cancel.'`
	before := b.eval(spots).(string)

	holdDst(a, uid, d1, swp08.KindProtect, true)
	b.waitFor("one row left out", out+` === 1`)
	b.waitFor("Take comes back for the free destination", on)
	holdDst(a, uid, d2, swp08.KindRouterLock, true)
	b.waitFor("two rows left out", out+` === 2`)
	b.eval(pause)
	if !b.eval(stopped).(bool) {
		t.Errorf("each destination is held, but Take is off = %v and the prompt is %q", b.eval(`document.getElementById('confirm-ok').disabled`), b.eval(prompt))
	}
	if got := b.eval(spots).(string); got != before {
		t.Errorf("the holds moved a button: %s, then %s", before, got)
	}
	b.shot("stopped")
	letter := b.eval(confirmState).(string)
	realKey(b, strings.ToLower(letter[:1]), "Key"+letter[:1], int(letter[0]))
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	if b.eval(`document.getElementById('confirm').hidden`).(bool) || evalNum(b, takeCount) != 0 {
		t.Fatal("a press sent the take while each destination was held")
	}

	holdDst(a, uid, d2, swp08.KindRouterLock, false)
	b.waitFor("Take comes back", on)
	if got := b.eval(confirmState).(string); got[:1] == letter[:1] {
		t.Errorf("Take came back with the same letter %q", got)
	}
	if got := b.eval(spots).(string); got != before {
		t.Errorf("the end of a hold moved a button: %s, then %s", before, got)
	}
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	b.waitFor("the take goes to the free destination only", takeCount+` === 2 && window.__core.S.hist.filter((e) => !e.protect && e.ok).map((e) => e.dst).join() === '`+fmt.Sprint(d2)+`'`)
	b.check()
}

func TestChromePhoneConfirmStopsWithEachDestinationHeld(t *testing.T) {
	b, a := confirmPage(t, true)
	b.eval(loadCore)
	uid := routerUIDs(a)[0]
	d1 := int(evalNum(b, `[...window.__core.routerData('').dstBy.values()].find((i) => i.name === 'DSM1').n`))
	phonePick(b)
	b.eval(`document.getElementById('m-go').click(); true`)
	unlocked := `!document.getElementById('m-sheet').hidden && !document.getElementById('m-slide').classList.contains('sode__slide--locked')`
	b.waitFor("the sheet, past its lockout", unlocked)
	spots := `JSON.stringify(['m-slide', 'm-slide-handle', 'm-sheet-cancel'].map((id) => { const r = document.getElementById(id).getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round); }))`
	before := b.eval(spots).(string)
	holdDst(a, uid, d1, swp08.KindRouterLock, true)
	b.waitFor("the row left out", `!!document.querySelector('#m-sheet-body .sode-preview tbody tr[data-state="out"]')`)
	b.eval(pause)
	if got := b.eval(`document.getElementById('m-sheet-body').textContent`).(string); b.eval(unlocked).(bool) || !strings.HasPrefix(got, "Nothing to take: each destination is protected.") {
		t.Errorf("the destination is held, but the slider is on = %v and the sheet says %q", b.eval(unlocked), got)
	}
	b.eval(`document.getElementById('m-slide-handle').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true })); true`)
	if b.eval(`document.getElementById('m-sheet').hidden`).(bool) || evalNum(b, takeCount) != 0 {
		t.Error("the slider sent the take while the destination was held")
	}
	if got := b.eval(spots).(string); got != before {
		t.Errorf("the hold moved a button: %s, then %s", before, got)
	}
	b.shot("stopped")
	if !b.eval(`document.getElementById('m-sheet').hidden`).(bool) {
		holdDst(a, uid, d1, swp08.KindRouterLock, false)
		b.waitFor("the slider unlocks again", unlocked)
	}
	b.check()
}

// The server refuses a take to a destination that is held or outside the Rights when it arrives, and sends nothing.
func TestTakeRefusedWhenHeldAfterConfirm(t *testing.T) {
	for _, kind := range []int{swp08.KindProtect, swp08.KindRouterLock} {
		a := newTestApp(t)
		f := newFakeRouter(t, a)
		f.seed(5, 1, 0, 1, 2)
		holdDst(a, a.r().cfg.Routers[0].UID, 5, kind, true)
		n := f.sends()
		if e := routeOne(t, a, 7, 5, 1, 2, 3); e.OK || !strings.Contains(e.Err, "destination is protected on levels 1, 2, 3") || f.sends() != n {
			t.Errorf("kind %d: %d sends, entry %+v", kind, f.sends()-n, e)
		}
	}
}

// A route across routers that Sode never sent says so in its row and in the open detail, with the reason.
func TestChromeHistoryTieNotSent(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t, simNames(t, "src 11 From A", "dst 3 Stage Mon"))})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	const tie = "aaaaaaaaaaaaaaa1"
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{{ID: tie, Name: "TIE 1", From: config.Ref{Router: uids[0], N: 5}, To: config.Ref{Router: uids[1], N: 11}}}
	})
	holdDst(a, uids[1], 2, swp08.KindRouterLock, true)
	body := fmt.Sprintf(`{"routes":[{"src":{"router":%q,"n":1},"dst":{"router":%q,"n":2},"levels":[1],"ties":[{"id":%q,"expect":{"router":%q,"n":5}}]}]}`, uids[0], uids[1], tie, uids[0])
	rec := apiPost(a, "/api/v1/takes", ana, body, nil)
	const why = "not sent: the destination is protected on level 1: Router lock by another system (device 77)"
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), why) {
		t.Fatalf("the API answer has no reason: %d %s", rec.Code, rec.Body)
	}
	b.open(srv.URL + "/")
	// The hold makes its own row, which can come later than the row of the take.
	row := `[...document.querySelectorAll('#history > tbody')].find((x) => x.textContent.includes('Via TIE 1'))`
	b.waitFor("the row", `!!`+row+`?.querySelector('.sode__hist-toggle')`)
	if got := b.eval(row + `.textContent`).(string); strings.Contains(got, "no answer") || !strings.Contains(got, why) {
		t.Errorf("the row says %q", got)
	}
	// A redraw can come between the look and the click.
	b.waitFor("the open row", `(() => { const r = `+row+`; if (r?.querySelector('.sode__hist-before')) return true; r?.querySelector('.sode__hist-toggle')?.click(); return false; })()`)
	if got := b.eval(row + `.querySelector('.sode__hist-before').textContent`).(string); strings.Contains(got, "no answer") || strings.Contains(got, "Not confirmed") || !strings.Contains(got, why) {
		t.Errorf("the open row says %q", got)
	}
	b.eval(row + `.scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
	b.shot("not-sent")
	b.check()
}
