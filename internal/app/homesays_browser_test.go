package app

import (
	"fmt"
	"math"
	"testing"

	"github.com/sethdotfm/sode/internal/swp08"
)

// Browser checks of what Home says before, during and after a take. Take gives the number of routes in each place:
// Home, the Confirm, the Presets dialog and the slider of the phone. The width of each button does not change.
func TestChromeTakeCountsRoutes(t *testing.T) {
	b, a := presetsDialogApp(t)
	b.eval(loadCore)
	word := func(id string) string {
		return fmt.Sprintf(`document.getElementById('%s').firstChild.textContent.trim()`, id)
	}
	width := func(id string) float64 { x := b.boxes("#" + id)[0]; return math.Round((x.Right-x.Left)*10) / 10 }
	one := width("patch")
	popTyped(b, "src", "CAM 2")
	for _, d := range []string{"DSM 1", "DSM 2"} {
		popTyped(b, "dst", d)
		b.eval(`document.getElementById('dst-add').click(); true`)
	}
	popTyped(b, "dst", "DSM 3")
	b.waitFor("Home counts the chips and the box", word("patch")+` === 'Take 3'`)
	if w := width("patch"); w != one {
		t.Errorf("Take is %v px wide with a count and %v px without", w, one)
	}
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the Confirm counts them", `!document.getElementById('confirm').hidden && `+word("confirm-ok")+` === 'Take 3'`)
	b.shot("confirm")
	wide := width("confirm-ok")
	holdDst(a, routerUIDs(a)[0], simDst, swp08.KindProtect, true)
	b.waitFor("a protected destination does not count", word("confirm-ok")+` === 'Take 2' && `+word("patch")+` === 'Take 2'`)
	if w := width("confirm-ok"); w != wide {
		t.Errorf("the Take of the Confirm is %v px wide with 2 routes and %v px with 3", w, wide)
	}
	for _, id := range []string{"patch", "confirm-ok"} {
		b.eval(fmt.Sprintf(`(() => { const n = document.getElementById('%s').firstChild; n.textContent = 'Take 999'; return true; })()`, id))
	}
	if p, c := width("patch"), width("confirm-ok"); p != one || c != wide {
		t.Errorf("no room for Take 999: Home %v px, want %v. Confirm %v px, want %v", p, one, c, wide)
	}
	b.eval(`document.getElementById('confirm-cancel').click(); true`)

	openPresetsMore(b)
	b.waitFor("a preset of one route", presetsName+` === 'Studio' && `+word("presets-take")+` === 'Take'`)
	narrow := width("presets-take")
	b.eval(`document.querySelector('#presets-list [data-ref="global:p2"]').click(); true`)
	b.waitFor("the preset counts its routes", presetsName+` === 'Wall' && `+word("presets-take")+` === 'Take 2'`)
	b.shot("presets")
	if w := width("presets-take"); w != narrow {
		t.Errorf("Take in the Presets dialog is %v px wide with a count and %v px without", w, narrow)
	}
	b.check()
}

func TestChromePhoneSliderCountsRoutes(t *testing.T) {
	b, _, url := phoneApp(t)
	for _, v := range []phoneView{phoneViews[0], phoneViews[3]} {
		b.phoneOpen(v, url)
		b.eval(`(async () => {
			const c = await import('/core.js'), h = await import('/presets.js'), p = await import('/plans.js');
			h.boxHost().confirm(p.patchPlan(c.srcItem(10), Array.from({ length: 12 }, (_, i) => c.dstItem(i)), [1]));
			return true;
		})()`)
		b.waitFor("the slider counts the routes", `!document.getElementById('m-sheet').hidden && document.getElementById('m-slide-label').textContent === 'Slide to take 12' && document.getElementById('m-slide-handle').getAttribute('aria-label') === 'Slide to take 12'`)
		b.shot("slider-" + v.scale)
		if over := b.eval(`(() => { const l = document.getElementById('m-slide-label').getBoundingClientRect(), h = document.getElementById('m-slide-handle').getBoundingClientRect(), s = document.getElementById('m-slide').getBoundingClientRect(); return l.left < h.right - 1 || l.right > s.right || l.height > s.height; })()`); over != false {
			t.Errorf("%s: the words of the slider do not fit", v)
		}
	}
	b.check()
}

// With the Server link down, Enter says that nothing was sent and names the link that is down. Each block of routes says
// that they are the last known ones, until the link is back. The same words head the routes on both sides.
func TestChromeHomeSaysServerLinkDown(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	stillPage{tab: b, url: srv.URL}.home(false)
	popTyped(b, "src", simSrcName)
	popTyped(b, "dst", "DSM 1")
	heads := func(root string) string {
		return `[...document.querySelectorAll('` + root + ` .sode__under-head')].map((n) => [...n.querySelectorAll('span')].map((x) => x.textContent).join(' / ')).join('|')`
	}
	b.waitFor("one heading on each side", heads("#src-under")+` === 'Currently on 1 destination' && `+heads("#dst-under")+` === 'Currently on 3 DSM1'`)
	b.eval(loadCore)
	// The next sockets do not open until the page has its own WebSocket back.
	b.eval(`(() => { window.__ws = WebSocket; window.WebSocket = class { close() {} }; const { ws } = window.__core.S; ws.onmessage = null; ws.onclose(); return true; })()`)
	b.waitFor("the routes are the last known ones", heads("#src-under")+` === 'Currently on 1 destination / Last known' && `+heads("#dst-under")+` === 'Currently on 3 DSM1 / Last known'`)
	b.eval(`document.getElementById('lvl').focus(); true`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("nothing was sent", `document.getElementById('result').textContent.includes('This browser is not connected to Sode. Nothing was sent. The boxes keep the route.')`)
	b.shot("down")
	b.waitFor("the page tries again", `!!window.__core.S.ws`)
	b.eval(`window.WebSocket = window.__ws; window.__core.S.ws.onclose(); true`)
	b.waitFor("the link is back", heads("#dst-under")+` === 'Currently on 3 DSM1'`)
	b.check()
}
