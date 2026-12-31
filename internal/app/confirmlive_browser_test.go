package app

import (
	"strconv"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// routerRenames sends the page the names it has, with the changes of edit. edit is JS over src and dst, two maps of number
// to name.
func routerRenames(b *tab, edit string) {
	b.t.Helper()
	b.eval(`import('/core.js').then((m) => {
		const r = m.routerData('');
		const src = new Map(r.srcs.map((i) => [i.n, i.name])), dst = new Map(r.dsts.map((i) => [i.n, i.name]));
		` + edit + `
		m.S.ws.onmessage({ data: JSON.stringify({ t: 'names', routerUid: r.uid, srcs: [...src], dsts: [...dst] }) });
		return true;
	})`)
}

const (
	srcCam2 = `[...src].find(([, name]) => name === 'CAM 2')[0]`
	dstDSM2 = `[...dst].find(([, name]) => name === 'DSM2')[0]`
	dstDSM1 = `[...dst].find(([, name]) => name === 'DSM1')[0]`
)

// confirmPage opens the main page with names and tally, on the desktop or the phone layout.
func confirmPage(t *testing.T, phone bool) (*tab, *App) {
	t.Helper()
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	stillPage{tab: b, url: srv.URL}.home(phone)
	b.waitFor("the names", `import('/core.js').then((m) => [...m.routerData('').dstBy.values()].some((i) => i.name === 'DSM1'))`)
	return b, a
}

// A picked source or destination shows the name that the router has now, in the boxes and in the Confirm. One that the
// router no longer has leaves the boxes with a note.
func TestChromePicksShowNewNames(t *testing.T) {
	b, _ := confirmPage(t, false)
	popTyped(b, "src", "CAM 2")
	b.eval(`document.getElementById('dst').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "DSM 1"})
	b.waitFor("the matches", `!document.getElementById('dst-menu').hidden`)
	b.eval(`document.getElementById('dst-add').click(); true`)
	popTyped(b, "dst", "DSM 2")
	routerRenames(b, `src.set(`+srcCam2+`, 'VTR Z'); dst.set(`+dstDSM1+`, 'NEW 1'); dst.set(`+dstDSM2+`, 'NEW 2');`)
	b.waitFor("the new names in the boxes", ``+boxText("src")+` === '14 VTR Z' && `+boxText("dst")+` === '4 NEW 2' && document.querySelector('#dst-chips .sode__lbl').textContent === '3 NEW 1'`)
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the Confirm with the new names", `/^Take Source 14 VTR Z to 2 destinations: 3 NEW 1 and 4 NEW 2\?/.test(document.getElementById('confirm-body').textContent)`)
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	routerRenames(b, `src.delete([...src].find(([, name]) => name === 'VTR Z')[0]);`)
	b.waitFor("the Source box is empty, with a note", `document.getElementById('src').value === '' && `+boxText("dst")+` === '4 NEW 2' && document.getElementById('result').textContent.includes('Not on the router now: 14 VTR Z.')`)
	b.check()
}

func TestChromePhonePicksShowNewNames(t *testing.T) {
	b, _ := confirmPage(t, true)
	phonePick(b)
	routerRenames(b, `src.set(`+srcCam2+`, 'VTR Z'); dst.set(`+dstDSM1+`, 'NEW 1');`)
	b.waitFor("the new names over the picks", `(() => { const t = document.getElementById('m-pin').textContent; return t.includes('14 VTR Z') && t.includes('3 NEW 1'); })()`)
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the sheet with the new names", `/^Take Source 14 VTR Z to Destination 3 NEW 1\?/.test(document.getElementById('m-sheet-body').textContent)`)
	b.check()
}

// phonePick picks CAM 2 and DSM1 on the phone and stops at Levels.
func phonePick(b *tab) {
	b.t.Helper()
	for _, s := range [][3]string{{"src", "CAM 2", "dst"}, {"dst", "DSM1", "lvl"}} {
		b.eval(`document.getElementById('m-` + s[0] + `').focus(); true`)
		b.call("Input.insertText", map[string]any{"text": s[1]})
		b.waitFor("matches", `!document.getElementById('m-matches').hidden`)
		b.eval(`document.getElementById('m-go').click(); true`)
		b.waitFor("step "+s[2], `document.getElementById('m-bar').dataset.step === '`+s[2]+`'`)
	}
}

// openConfirmOn picks CAM 2 to DSM1 and opens the Confirm, past its lockout.
func openConfirmOn(b *tab) {
	b.t.Helper()
	popTyped(b, "src", "CAM 2")
	popTyped(b, "dst", "DSM 1")
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the Confirm, past its lockout", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
}

// routerRoutes is JS that sends the page a tally: source src(level) on every level of destination name.
func routerRoutes(name, src string) string {
	return `(() => {
		const m = window.__core, r = m.routerData('');
		const n = [...r.dstBy.values()].find((i) => i.name === '` + name + `').n;
		m.S.ws.onmessage({ data: JSON.stringify({ t: 'tally', routerUid: r.uid, u: r.levels.map((l) => [n, l.ui, (` + src + `)(l.ui)]) }) });
		return true;
	})()`
}

const (
	srcVTRZ      = `[...window.__core.routerData('').srcBy.values()].find((i) => i.name === 'VTR Z').n`
	loadCore     = `import('/core.js').then((m) => { window.__core = m; return true; })`
	confirmState = `[document.querySelector('#confirm-ok .sode__key').textContent, document.getElementById('confirm-ok').disabled].join(' ')`
	confirmNow   = `document.querySelector('#confirm-body .sode-preview tbody tr td:nth-child(2)').textContent`
	stopRights   = `import('/plans.js').then((m) => { m.applyMyRights({ dsts: [] }); return true; })`
	freeRights   = `import('/plans.js').then((m) => { m.applyMyRights(null); return true; })`
	histCount    = `window.__core.S.hist.length`
)

// changedText is what the open Confirm in sel says about a changed route, or "".
func changedText(sel string) string {
	return `[...document.querySelectorAll('` + sel + ` .sode-changed:not([data-slot-off])')].map((n) => n.textContent).join('')`
}

// wantChanged checks the words of a change of dst from was to now, and that they are in view.
func wantChanged(b *tab, sel, dst, was, now string) {
	b.t.Helper()
	want := "The current route changed on " + dst + ": it was " + was + ", now it is " + now + "."
	if got := b.eval(changedText(sel)).(string); got != want {
		b.t.Errorf("the Confirm says %q, want %q", got, want)
	}
	if !b.eval(`(() => {
		const n = document.querySelector('` + sel + ` .sode-changed'), r = n.getBoundingClientRect(), p = document.querySelector('` + sel + `').getBoundingClientRect();
		return r.height > 0 && r.top >= p.top - 1 && r.bottom <= p.bottom + 1;
	})()`).(bool) {
		b.t.Error("the words of the change are out of view")
	}
}

// buttonSpots is JS for the place and the size of each button.
func buttonSpots(sels ...string) string {
	return `JSON.stringify(['` + strings.Join(sels, `','`) + `'].map((s) => { const r = document.querySelector(s).getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round); }))`
}

// The open Confirm shows what the router has now. A change that it shows gives a new letter and a new lockout, and a press
// that comes with the change sends nothing. A change that it does not show keeps the letter and the lockout.
func TestChromeLiveConfirm(t *testing.T) {
	b, a := confirmPage(t, false)
	b.eval(loadCore)
	b.eval(`window.__core.S.cfg.confirmEnter = true; true`)
	openConfirmOn(b)
	frames := `new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`

	letter := b.eval(confirmState).(string)
	was := b.eval(confirmNow).(string)
	spots := buttonSpots("#confirm-ok", "#confirm-cancel")
	at := b.eval(spots).(string)
	if h := evalNum(b, `document.querySelector('#confirm-body .sode-changed').getBoundingClientRect().height`); h < 10 {
		t.Errorf("the room for a change is %v px high before the change", h)
	}
	b.eval(routerRoutes("DSM2", `() => 40`))
	b.eval(frames)
	if got := b.eval(changedText("#confirm-body")).(string); got != "" {
		t.Errorf("a route on another destination says %q", got)
	}
	if got := b.eval(confirmState).(string); got != letter {
		t.Errorf("a route on another destination changed the Confirm from %q to %q", letter, got)
	}

	b.eval(routerRoutes("DSM1", `() => 40`) + `; document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })); true`)
	if got := b.eval(confirmState).(string); got == letter || got[2:] != "true" {
		t.Errorf("the Confirm after a change is %q, want a new letter and a lockout (before: %q)", got, letter)
	}
	want := b.eval(`window.__core.srcLabel(40)`).(string)
	if got := b.eval(confirmNow).(string); !strings.Contains(got, want) {
		t.Errorf("Currently says %q, want %q", got, want)
	}
	wantChanged(b, "#confirm-body", "3 DSM1", strings.TrimPrefix(was, "Currently"), want)
	if now := b.eval(spots).(string); now != at {
		t.Errorf("the words of the change moved a button: %s, then %s", at, now)
	}
	b.shot("changed")
	b.waitFor("the lockout ends", `!document.getElementById('confirm-ok').disabled`)
	b.eval(routerRoutes("DSM1", `() => 41`) + `; document.getElementById('confirm-ok').click(); true`)
	if b.eval(`document.getElementById('confirm').hidden`).(bool) {
		t.Error("a press with the change closed the Confirm")
	}

	// A frame draws it too, with no press.
	routerRenames(b, `src.set(`+srcCam2+`, 'VTR Z');`)
	b.waitFor("the new name", `document.getElementById('confirm-body').textContent.startsWith('Take Source 14 VTR Z to Destination 3 DSM1?')`)
	uid := routerUIDs(a)[0]
	dsm1 := int(evalNum(b, `[...window.__core.routerData('').dstBy.values()].find((i) => i.name === 'DSM1').n`))
	holdDst(a, uid, dsm1, swp08.KindProtect, true)
	b.waitFor("the Protect row", `document.querySelector('#confirm-body .sode-preview tbody tr').dataset.state === 'out'`)
	b.shot("protect")
	if n := evalNum(b, takeCount); n != 0 {
		t.Errorf("the page has %v History entries, want 0: a changed Confirm sent a take", n)
	}
	holdDst(a, uid, dsm1, swp08.KindProtect, false)
	// Rights that stop the take now show in the Confirm, and Take stays off.
	b.waitFor("the lockout ends", `!document.getElementById('confirm-ok').disabled`)
	b.eval(stopRights)
	b.waitFor("the words of the Rights", `document.getElementById('confirm-body').textContent.startsWith('Outside your Rights') && document.getElementById('confirm-body').textContent.endsWith('Esc to cancel.')`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 700))`)
	b.shot("rights")
	if !b.eval(`document.getElementById('confirm-ok').disabled`).(bool) {
		t.Error("Take is on outside the Rights")
	}
	b.eval(freeRights)
	b.waitFor("the lockout ends", `!document.getElementById('confirm-ok').disabled`)
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	b.waitFor("the next press takes", takeCount+` === 1`)

	// The Confirm of an Undo has no table, and says it too. The route that comes back takes the words away.
	b.waitFor("the route of the take", `window.__core.routerData('').tally.get(`+strconv.Itoa(dsm1)+`).get(1) !== 41`)
	b.eval(`document.activeElement.blur(); document.dispatchEvent(new KeyboardEvent('keydown', { key: 'z', ctrlKey: true, bubbles: true, cancelable: true })); true`)
	b.waitFor("the Confirm of the Undo", `!document.getElementById('confirm').hidden && document.getElementById('confirm-title').textContent === 'Confirm undo'`)
	b.eval(routerRoutes("DSM1", `() => 42`))
	b.waitFor("the change", changedText("#confirm-body")+` !== ''`)
	wantChanged(b, "#confirm-body", "3 DSM1", "14 VTR Z", b.eval(`window.__core.srcLabel(42)`).(string))
	b.shot("undo")
	b.eval(routerRoutes("DSM1", `() => `+srcVTRZ))
	b.waitFor("the route is as it was", changedText("#confirm-body")+` === ''`)
	b.check()
}

func TestChromePhoneLiveConfirm(t *testing.T) {
	b, _ := confirmPage(t, true)
	b.eval(loadCore)
	phonePick(b)
	b.eval(`document.getElementById('m-go').click(); true`)
	unlocked := `!document.getElementById('m-sheet').hidden && !document.getElementById('m-slide').classList.contains('sode__slide--locked')`
	slide := `document.getElementById('m-slide-handle').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true })); true`
	b.waitFor("the sheet, past its lockout", unlocked)
	was := strings.TrimPrefix(b.eval(`document.querySelector('#m-sheet-body .sode-preview tbody tr td:nth-child(2)').textContent`).(string), "Currently")
	spots := buttonSpots("#m-slide", "#m-sheet-cancel")
	b.eval(`Promise.all(document.getAnimations().filter((a) => a.effect.getTiming().iterations !== Infinity).map((a) => a.finished)).then(() => true)`)
	at := b.eval(spots).(string)
	b.eval(routerRoutes("DSM2", `() => 40`) + `; ` + routerRoutes("DSM1", `() => 41`) + `; ` + slide)
	if b.eval(unlocked).(bool) || b.eval(`document.getElementById('m-sheet').hidden`).(bool) {
		t.Error("a slide with the change did not start the lockout again")
	}
	want := b.eval(`window.__core.srcLabel(41)`).(string)
	if got := b.eval(`document.getElementById('m-sheet-body').textContent`).(string); !strings.Contains(got, want) {
		t.Errorf("the sheet says %q, want %q", got, want)
	}
	wantChanged(b, "#m-sheet-body", "3 DSM1", was, want)
	if now := b.eval(spots).(string); now != at {
		t.Errorf("the words of the change moved a button: %s, then %s", at, now)
	}
	b.shot("changed")
	b.waitFor("the lockout ends", unlocked)

	// A finger holds the slider past its end point while the sheet changes, then while it closes. The lift sends nothing.
	hold := func(then string) {
		b.eval(`(() => {
			const h = document.getElementById('m-slide-handle'), r = h.getBoundingClientRect();
			h.setPointerCapture = () => {};
			const at = (type, x) => h.dispatchEvent(new PointerEvent(type, { pointerId: 1, clientX: x, clientY: r.y + 5, bubbles: true }));
			at('pointerdown', r.x + 5);
			at('pointermove', 2000);
			` + then + `;
			at('pointerup', 2000);
			return true;
		})()`)
	}
	open := func() {
		b.eval(`document.getElementById('m-go').click(); true`)
		b.waitFor("the sheet, past its lockout", unlocked)
	}
	hold(routerRoutes("DSM1", `() => 42`) + `; window.__change = new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))`)
	if b.eval(unlocked).(bool) || b.eval(`document.getElementById('m-sheet').hidden`).(bool) {
		t.Error("a held slide with the change did not start the lockout again")
	}
	b.waitFor("the lockout ends", unlocked)
	for _, end := range []string{
		`document.getElementById('m-slide-handle').dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))`,
		`window.__core.emit('locking'); document.getElementById('m-sheet-cancel').click()`,
	} {
		hold(end)
		if !b.eval(`document.getElementById('m-sheet').hidden`).(bool) {
			t.Error("the sheet is open after its close")
		}
		open()
	}
	hold(`document.getElementById('m-slide-handle').dispatchEvent(new PointerEvent('pointercancel', { pointerId: 1, clientX: 2000 }))`)
	if b.eval(`document.getElementById('m-sheet').hidden`).(bool) {
		t.Error("a cancelled pointer took")
	}

	// Rights that stop the take now show in the sheet, and the slider stays locked.
	b.eval(stopRights)
	b.waitFor("the words of the Rights", `document.getElementById('m-sheet-body').textContent.startsWith('Outside your Rights')`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 700))`)
	b.eval(slide)
	if b.eval(unlocked).(bool) || b.eval(`document.getElementById('m-sheet').hidden`).(bool) {
		t.Error("the slider works outside the Rights")
	}
	b.eval(freeRights)
	b.waitFor("the slider unlocks again", unlocked)
	if n := evalNum(b, histCount); n != 0 {
		t.Errorf("the page has %v History entries, want 0", n)
	}
	b.eval(slide)
	b.waitFor("the next slide takes", histCount+` === 1`)
	b.check()
}

// The tie confirm page shows each change of the router as the take Confirm does, and its buttons stay in place.
func TestChromeTieLiveConfirm(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t, simNames(t, "src 11 From A", "dst 3 Stage Mon"))})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{{ID: "aaaaaaaaaaaaaaa1", Name: "TIE 1", From: config.Ref{Router: uids[0], N: 5}, To: config.Ref{Router: uids[1], N: 11}}}
	})
	b.open(srv.URL + "/")
	b.waitFor("Source box", `!!document.getElementById('src')`)
	b.eval(loadCore)
	boxPick(b, "src", simSrcName, "A.11 "+simSrcName)
	boxPick(b, "dst", "B4", "B.4 Stage Mon")
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the picker, past its lockout", `!!document.getElementById('tiepick-take') && !document.getElementById('tiepick').hidden && !document.getElementById('tiepick-take').disabled`)
	b.eval(`document.getElementById('tiepick-take').click(); true`)
	unlocked := `!!document.getElementById('tieconfirm-take') && !document.getElementById('tieconfirm').hidden && !document.getElementById('tieconfirm-take').disabled`
	b.waitFor("the tie confirm page, past its lockout", unlocked)
	spots := `JSON.stringify(['back', 'cancel', 'take'].map((id) => { const r = document.getElementById('tieconfirm-' + id).getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round); }))`
	letter := `document.querySelector('#tieconfirm-take .sode__key').textContent`
	before, first := b.eval(spots).(string), b.eval(letter).(string)
	b.eval(`(() => {
		const m = window.__core, r = m.routerData('` + uids[1] + `');
		m.S.ws.onmessage({ data: JSON.stringify({ t: 'tally', routerUid: r.uid, u: r.levels.map((l) => [3, l.ui, 40 + l.ui]) }) });
		document.getElementById('tieconfirm-take').click();
		return true;
	})()`)
	if b.eval(unlocked).(bool) || b.eval(`document.getElementById('tieconfirm').hidden`).(bool) || b.eval(letter).(string) == first {
		t.Error("a press with the change did not start the lockout again with a new letter")
	}
	b.waitFor("Currently shows the change", `document.querySelectorAll('#tieconfirm .sode-preview__srcs > div').length > 16`)
	if got := b.eval(changedText("#tieconfirm")).(string); !strings.HasPrefix(got, "The current route changed on B.4 Stage Mon") || !strings.HasSuffix(got, "sources.") {
		t.Errorf("the tie confirm page says %q, want the change on B.4 Stage Mon", got)
	}
	b.shot("changed")
	if after := b.eval(spots).(string); after != before {
		t.Errorf("the change moved a button: %s, then %s", before, after)
	}
	b.eval(stopRights)
	b.waitFor("the words of the Rights", `document.querySelector('.sode-tieconfirm__body').textContent.startsWith('Outside your Rights') && document.getElementById('tieconfirm-take').disabled`)
	b.eval(freeRights)

	// A Protect on the destination, then one on the tie line, shows as a left-out row. With no route left to send, Take
	// stays off past the lockout and the page says why. It comes back when the Protects go.
	protect := func(uid string, dst int, on bool) {
		u, _ := a.unit(uid)
		a.mu.Lock()
		for _, l := range a.r().levelsOf(uid).byUI {
			a.applyProtect(u, a.r(), swp08.Protect{Matrix: a.r().cfg.Routers[0].Matrix, Level: l.Wire, Dst: dst, Device: 77, Protected: on, Kind: swp08.KindProtect}, true)
		}
		a.mu.Unlock()
	}
	b.waitFor("the lockout ends", unlocked)
	row := `document.querySelector('#tieconfirm .sode-preview tbody tr[data-state="out"]')?.textContent || ''`
	stopped := `document.getElementById('tieconfirm-take').disabled && document.querySelector('#tieconfirm .sode__prompt').textContent.includes('Nothing to take')`
	// One held level leaves out the whole route (TestAPITieTakePartHeldRefusesTheWholeRoute).
	holdLevel(a, uids[1], 3, 2, true)
	b.waitFor("the Protect of one level", stopped)
	if got, want := b.eval(previewState("#tieconfirm")).(string), "out B.4 Stage Mon 17 "+partWhy; got != want {
		t.Errorf("the rows are %q, want %q", got, want)
	}
	holdLevel(a, uids[1], 3, 2, false)
	b.waitFor("Take comes back", unlocked)
	protect(uids[1], 3, true)
	b.waitFor("the Protect of the destination", `(`+row+`).includes('Protected by another system (device 77)') && `+stopped)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 900))`) // past the lockout
	if !b.eval(stopped).(bool) {
		t.Error("Take came back with its only route left out")
	}
	b.shot("protect")
	protect(uids[0], 5, true)
	b.waitFor("the Protect of the tie line", `(`+row+`).includes('TIE 1: Protected by another system (device 77)') && `+stopped)
	if after := b.eval(spots).(string); after != before {
		t.Errorf("a Protect moved a button: %s, then %s", before, after)
	}
	protect(uids[0], 5, false)
	protect(uids[1], 3, false)
	b.waitFor("Take comes back", unlocked)
	if after := b.eval(spots).(string); after != before {
		t.Errorf("the end of the Protects moved a button: %s, then %s", before, after)
	}

	// The router has a Router lock that the page does not know yet. The server refuses the take, and the result says why.
	u, _ := a.unit(uids[1])
	a.mu.Lock()
	u.router.protect[3] = map[int]protHold{}
	for _, l := range a.r().levelsOf(uids[1]).levels {
		u.router.protect[3][l.UI] = protHold{dev: 77, kind: swp08.KindRouterLock}
	}
	a.mu.Unlock()
	b.tieConfirm()
	b.waitFor("the result names the Router lock", `document.getElementById('result').textContent.includes('Take failed') && document.getElementById('result').textContent.includes('Router lock by another system (device 77)')`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 500))`) // the banner slides in
	b.shot("refused")
	for _, at := range []struct {
		uid      string
		dst, src int
	}{{uids[0], 5, simSrc}, {uids[1], 3, 11}} {
		u, _ := a.unit(at.uid)
		a.mu.Lock()
		got := u.router.tally[at.dst][1]
		a.mu.Unlock()
		if got == at.src {
			t.Errorf("the server switched Protected destination %d of router %s", at.dst, at.uid)
		}
	}
	b.check()
}
