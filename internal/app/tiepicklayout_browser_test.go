package app

import (
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

const (
	layoutTie1 = "aaaaaaaaaaaaaaa1"
	layoutTie2 = "aaaaaaaaaaaaaaa2"
)

// tiePickerPage opens Home at 1920x1080 with two tie lines from router A to router B, and presses Take for
// A.11 to B.4 on level 1. The picker opens.
func tiePickerPage(t *testing.T) *tab {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 11 From A", "src 12 Also From A", "dst 3 Stage Mon"))
	a := simRoutersApp(t, []string{simA, simB})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{
			{ID: layoutTie1, Name: "TIE 1", From: config.Ref{Router: uids[0], N: 5}, To: config.Ref{Router: uids[1], N: 11}},
			{ID: layoutTie2, Name: "TIE 2", From: config.Ref{Router: uids[0], N: 6}, To: config.Ref{Router: uids[1], N: 12}},
		}
	})

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Source box", `!!document.getElementById('src')`)
	pick := func(id, text, want string) {
		b.waitFor(id+" match for "+text, `(() => { const t = document.getElementById('`+id+`'); t.focus(); t.value = '`+text+`'; t.dispatchEvent(new Event('input', {bubbles: true}));
			return (document.getElementById('`+id+`-opt-0')?.textContent || '').replace(/\s/g, '') === '`+strings.ReplaceAll(want, " ", "")+`'; })()`)
		b.eval(`document.getElementById('` + id + `').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
		b.waitFor(id+" picked", `document.activeElement.id !== '`+id+`'`)
	}
	pick("src", simSrcName, "A.11 "+simSrcName)
	pick("dst", "B4", "B.4 Stage Mon")
	b.eval(`(() => { const t = document.getElementById('lvl'); t.value = '1'; t.dispatchEvent(new Event('input', {bubbles: true})); document.getElementById('patch').click(); return true; })()`)
	b.waitFor("the picker with TIE 1 as Best", `!document.getElementById('tiepick').hidden && !!document.querySelector('.sode-tiepick__choice--best[data-tie="`+layoutTie1+`"]')`)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	return b
}

// The chosen row sits in the middle of its list, level with the source, and the cable runs through it. Best is a
// filled badge that every row keeps room for. The ends are the standard chips.
func TestChromeTiePickerLayout(t *testing.T) {
	b := tiePickerPage(t)
	// The list glides only when the selection moves; on open it is in place.
	b.waitFor("the chosen row is in the middle of its list and level with the source", `(() => {
		const mid = (n) => { const r = n.getBoundingClientRect(); return r.top + r.height / 2; };
		const row = document.querySelector('.sode-tiepick__choice[aria-selected="true"]');
		const list = row.closest('.sode-tiepick__choices');
		const src = document.querySelector('.sode-tiepick__end--src');
		return Math.abs(mid(row) - mid(list)) <= 2 && Math.abs(mid(row) - mid(src)) <= 2; })()`)
	b.waitFor("the cable has a wire into the step and one out of it", `[...document.querySelectorAll('.sode-tiepick__cable')].filter((p) => (p.getAttribute('d') || '').startsWith('M')).length === 2`)
	b.shot("picker")

	if got := b.eval(`getComputedStyle(document.querySelector('.sode-tiepick__choice--best')).outlineStyle`); got != "none" {
		t.Errorf("the Best choice has a %v outline, want the badge only", got)
	}
	if got := b.eval(`(() => { const s = getComputedStyle(document.querySelector('.sode-tiepick__choice--best .sode-tiepick__best')); return s.backgroundColor !== 'rgba(0, 0, 0, 0)' && s.visibility === 'visible'; })()`); got != true {
		t.Error("the Best badge is not filled and shown")
	}
	if got := b.eval(`(() => { const a = [...document.querySelectorAll('.sode-tiepick__choice')].map((r) => r.querySelector('.sode-tiepick__best').getBoundingClientRect().width); return a.length === 2 && a[0] > 0 && a[0] === a[1]; })()`); got != true {
		t.Error("a row that is not the best does not keep the room of the Best badge")
	}
	if got := b.eval(`!!document.querySelector('.sode-tiepick__end--src .sode__end.sode__end--src') && !!document.querySelector('.sode-tiepick__end--dst .sode__end.sode__end--dst')`); got != true {
		t.Error("the ends are not the standard source and destination chips")
	}
	if got := b.eval(`document.querySelector('.sode-tiepick__choice .sode-tiepick__wire').dataset.pbTip || ''`); got == "" {
		t.Error("the dot has no tip")
	}
	b.waitFor("routers named as on the buttons, and the button says Review", `(() => { const t = document.getElementById('tiepick').textContent;
		return t.includes('Step 1: Router A to Router B') && t.includes('Source on Router A') && document.getElementById('tiepick-take').textContent.startsWith('Review'); })()`)
	b.check()
}

// Review opens the tie confirm page at the size of the picker. Enter does nothing there, Esc goes back with the choice
// kept, and the churning letter sends.
func TestChromeTiePickerConfirmBack(t *testing.T) {
	b := tiePickerPage(t)
	size := `(() => { const r = document.querySelector('#tiepick:not([hidden]) > .pb-modal, #tieconfirm:not([hidden]) > .pb-modal').getBoundingClientRect(); return Math.round(r.width) + 'x' + Math.round(r.height); })()`
	b.eval(`document.querySelector('.sode-tiepick__choice[data-tie="` + layoutTie2 + `"] .sode-tiepick__wire').click(); true`)
	b.waitFor("TIE 2 is chosen and Review unlocks", `document.querySelector('.sode-tiepick__choice[data-tie="`+layoutTie2+`"]').getAttribute('aria-selected') === 'true' && !document.getElementById('tiepick-take').disabled`)
	pickSize := b.eval(size)
	b.eval(`document.getElementById('tiepick-take').click(); true`)
	b.waitFor("the tie confirm page names TIE 2", `document.getElementById('tieconfirm')?.hidden === false && document.getElementById('tiepick').hidden && document.getElementById('tieconfirm').textContent.includes('TIE 2')`)
	if got := b.eval(size); got != pickSize {
		t.Errorf("the tie confirm page is %v, want the size of the picker, %v", got, pickSize)
	}
	b.waitFor("the letter unlocks", `!document.getElementById('tieconfirm-take').disabled`)
	b.eval(`document.getElementById('tieconfirm-dialog').dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', bubbles: true, cancelable: true})); true`)
	b.waitFor("Enter does nothing", `document.getElementById('tieconfirm').hidden === false && !document.getElementById('result').textContent.includes('Success')`)
	b.shot("confirm")
	b.eval(`document.getElementById('tieconfirm-dialog').dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true})); true`)
	b.waitFor("Esc goes back to the picker with TIE 2 kept", `document.getElementById('tieconfirm').hidden && document.getElementById('tiepick').hidden === false
		&& document.querySelector('.sode-tiepick__choice[data-tie="`+layoutTie2+`"]')?.getAttribute('aria-selected') === 'true'`)
	if got := b.eval(size); got != pickSize {
		t.Errorf("the picker after Back is %v, want %v", got, pickSize)
	}
	b.waitFor("Review unlocks again", `!document.getElementById('tiepick-take').disabled`)
	b.eval(`document.getElementById('tiepick-take').click(); true`)
	b.tieConfirm()
	b.waitFor("the result says Success via TIE 2", `(() => { const t = document.getElementById('result').textContent; return t.includes('Success') && t.includes('Via TIE 2'); })()`)
	b.check()
}
