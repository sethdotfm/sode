package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

const (
	layoutTie1 = "aaaaaaaaaaaaaaa1"
	layoutTie2 = "aaaaaaaaaaaaaaa2"
)

// tiePickerPage opens Home at 1920x1080 with two tie lines from router A to router B, and presses Take for
// A.11 to B.4 on level 1. The picker opens. protect: Ana signs in with the Protect right first.
func tiePickerPage(t *testing.T, protect bool) *tab {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 11 From A", "src 12 Also From A", "dst 3 Stage Mon"))
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) {
		if protect {
			c.Users[0].Role = config.RoleAdministrator
			c.Routers[0].ProtectDevice = 126 // router A only
		}
	})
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
	if protect {
		b.waitFor("the Settings button", `!!document.getElementById('settings-open')`)
		b.eval(`document.getElementById('settings-open').click(); true`)
		signInSettings(b)
		b.eval(`document.getElementById('settings-exit').click(); true`)
		b.waitFor("main page", `document.documentElement.dataset.view !== 'settings'`)
	}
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
// filled badge that every row keeps room for. Only the chosen row of the step with the keys has the cursor. The ends are
// the standard chips.
func TestChromeTiePickerLayout(t *testing.T) {
	b := tiePickerPage(t, false)
	// The list glides only when the selection moves; on open it is in place.
	b.waitFor("the chosen row is in the middle of its list and level with the source", `(() => {
		const mid = (n) => { const r = n.getBoundingClientRect(); return r.top + r.height / 2; };
		const row = document.querySelector('.sode-tiepick__choice[aria-selected="true"]');
		const list = row.closest('.sode-tiepick__choices');
		const src = document.querySelector('.sode-tiepick__end--src');
		return Math.abs(mid(row) - mid(list)) <= 2 && Math.abs(mid(row) - mid(src)) <= 2; })()`)
	b.waitFor("the cable has a wire into the step and one out of it", `[...document.querySelectorAll('.sode-tiepick__cable')].filter((p) => (p.getAttribute('d') || '').startsWith('M')).length === 2`)
	b.shot("picker")

	// The cursor is the one cursor look (sodeparts.css): a bar and a wash, two background layers or more; a state bar alone is one.
	if got := b.eval(`[...document.querySelectorAll('.sode-tiepick__choice')].map((r) => r.getAttribute('aria-selected') + ':' + (getComputedStyle(r).backgroundImage.split('linear-gradient').length > 2)).sort().join(' ')`); got != "false:false true:true" {
		t.Errorf("the cursor marks are %v, want the cursor on the chosen row only", got)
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
	if got := b.eval(`document.querySelector('.sode-tiepick__choice .sode-tiepick__wire').dataset.sodeTip || ''`); got == "" {
		t.Error("the dot has no tip")
	}
	b.waitFor("routers named as on the buttons, and the button says Review", `(() => { const t = document.getElementById('tiepick').textContent;
		return t.includes('Step 1: Router A to Router B') && t.includes('Source on Router A') && document.getElementById('tiepick-take').textContent.startsWith('Review'); })()`)
	b.check()
}

// Review opens the tie confirm page at the width of the picker and the height of its plan, no taller than the picker.
// Enter does nothing there, Esc goes back with the choice and its Protect kept, and the churning letter sends.
func TestChromeTiePickerConfirmBack(t *testing.T) {
	b := tiePickerPage(t, true)
	shield := `document.querySelector('.sode-tiepick__shield[data-tie="` + layoutTie2 + `"]')`
	size := `(() => { const r = document.querySelector('#tiepick:not([hidden]) > .bl-modal, #tieconfirm:not([hidden]) > .bl-modal').getBoundingClientRect(); return Math.round(r.width) + 'x' + Math.round(r.height); })()`
	b.eval(`document.querySelector('.sode-tiepick__choice[data-tie="` + layoutTie2 + `"] .sode-tiepick__wire').click(); true`)
	b.waitFor("TIE 2 is chosen and Review unlocks", `document.querySelector('.sode-tiepick__choice[data-tie="`+layoutTie2+`"]').getAttribute('aria-selected') === 'true' && !document.getElementById('tiepick-take').disabled`)
	b.eval(`document.getElementById('tiepick-dialog').dispatchEvent(new KeyboardEvent('keydown', {key: 'p', code: 'KeyP', bubbles: true, cancelable: true})); true`)
	b.waitFor("P asks for the Protect of TIE 2", shield+`?.getAttribute('aria-pressed') === 'true' && !document.getElementById('tiepick-take').disabled`)
	pickSize := b.eval(size)
	b.eval(`document.getElementById('tiepick-take').click(); true`)
	b.waitFor("the tie confirm page names TIE 2", `document.getElementById('tieconfirm')?.hidden === false && document.getElementById('tiepick').hidden && document.getElementById('tieconfirm').textContent.includes('TIE 2')
		&& document.getElementById('tieconfirm').textContent.includes('Protect after the take')`)
	// The blank under the prompt is the body's padding and no more.
	conf := b.eval(`(() => { const m = document.querySelector('#tieconfirm > .bl-modal'), r = m.getBoundingClientRect();
		const body = m.querySelector('.sode-tieconfirm__body'), last = body.lastElementChild.getBoundingClientRect();
		return Math.round(r.width) + 'x' + Math.round(r.height) + ' ' + (body.getBoundingClientRect().bottom - last.bottom < 48 ? 'fits' : 'blank'); })()`).(string)
	var pw, ph, cw, ch int
	var fits string
	fmt.Sscanf(pickSize.(string), "%dx%d", &pw, &ph)
	fmt.Sscanf(conf, "%dx%d %s", &cw, &ch, &fits)
	if cw != pw || ch > ph || fits != "fits" {
		t.Errorf("the tie confirm page is %v, want the picker's width and at most its height (%v), with no blank under the prompt", conf, pickSize)
	}
	b.waitFor("the letter unlocks", `!document.getElementById('tieconfirm-take').disabled`)
	b.eval(`document.getElementById('tieconfirm-dialog').dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', bubbles: true, cancelable: true})); true`)
	b.waitFor("Enter does nothing", `document.getElementById('tieconfirm').hidden === false && !/routes? taken/.test(document.getElementById('result').textContent)`)
	b.shot("confirm")
	b.eval(`document.getElementById('tieconfirm-dialog').dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true})); true`)
	b.waitFor("Esc goes back to the picker with TIE 2 and its Protect kept", `document.getElementById('tieconfirm').hidden && document.getElementById('tiepick').hidden === false
		&& document.querySelector('.sode-tiepick__choice[data-tie="`+layoutTie2+`"]')?.getAttribute('aria-selected') === 'true' && `+shield+`?.getAttribute('aria-pressed') === 'true'`)
	if got := b.eval(size); got != pickSize {
		t.Errorf("the picker after Back is %v, want %v", got, pickSize)
	}
	// The Protect belongs to the step: it follows the selection to TIE 1 and back.
	key := func(k string) {
		b.eval(`document.getElementById('tiepick-dialog').dispatchEvent(new KeyboardEvent('keydown', {key: '` + k + `', bubbles: true, cancelable: true})); true`)
	}
	shield1 := `document.querySelector('.sode-tiepick__shield[data-tie="` + layoutTie1 + `"]')`
	key("k")
	b.waitFor("the Protect moves to TIE 1", shield1+`?.getAttribute('aria-pressed') === 'true'`)
	key("j")
	b.waitFor("the Protect comes back to TIE 2", shield+`?.getAttribute('aria-pressed') === 'true'`)
	b.waitFor("Review unlocks again", `!document.getElementById('tiepick-take').disabled`)
	b.eval(`document.getElementById('tiepick-take').click(); true`)
	b.tieConfirm()
	b.waitFor("the result says that it was taken via TIE 2", `(() => { const t = document.getElementById('result').textContent; return /routes? taken/.test(t) && t.includes('Via TIE 2') && t.includes('then Protect TIE 2'); })()`)
	b.check()
}
