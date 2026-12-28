package app

import (
	"fmt"
	"net/http"
	"testing"
)

// The level grids of History with two routers. The grids under Before have the size of the row's grid. A press on the
// row's grid puts the levels of that take in the Levels box. A press on a Before grid puts the levels that had that
// source. It changes no other box, stages nothing and sends nothing. The grid of another router than the Levels box is
// off, and its tip says why. It goes on when a destination of that router is in the box. Enter works as a press.
func TestChromeHistoryLevelGridsFillLevels(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t)})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	for _, u := range uids {
		waitRouterRead(t, a, ana, u, "DSM1")
	}
	take := func(uid string, src, dst int, levels string) {
		t.Helper()
		body := fmt.Sprintf(`{"routes":[{"src":{"router":%q,"n":%d},"dst":{"router":%q,"n":%d},"levels":[%s]}]}`, uid, src, uid, dst, levels)
		if rec := apiPost(a, "/api/v1/takes", ana, body, nil); rec.Code != http.StatusOK {
			t.Fatalf("take %d to %d: %d %s", src, dst, rec.Code, rec.Body)
		}
		routerTallyHas(t, a, ana, uid, dst, src)
	}
	// A.6 has two sources before the take of A.9 on levels 1 to 4. The takes by an API key do not stack with the page's.
	take(uids[0], 6, 5, "1,2")
	take(uids[1], 7, 8, "1,3")
	take(uids[0], 8, 5, "1,2,3,4")

	sizeTo(b, 1440, 1500) // the page does not scroll, so a press moves nothing
	b.open(srv.URL + "/")
	b.waitFor("the rows", `document.querySelectorAll('#history .sode__hist-bar .sode__bar-pick').length >= 2 && document.fonts.status === 'loaded'`)
	// The row of A.6 is a stack of its two takes, or the last take alone. Its details have the older sources.
	b.eval(`(() => { const r = [...document.querySelectorAll('#history .sode__hist-row')].find((x) => x.querySelector('.sode__hist-route').textContent.includes('A.6')); r.id = 'row-a'; r.querySelector('.sode__hist-toggle').click(); return true; })()`)
	b.waitFor("the open row", `document.querySelectorAll('#history .sode__hist-before .sode__bar-pick').length >= 2`)
	b.eval(`(() => { const rows = [...document.querySelectorAll('#history .sode__hist-row')];
		const row = (t) => rows.find((x) => x.querySelector('.sode__hist-route').textContent.includes(t)).querySelector('.sode__bar-pick');
		row('A.6').id = 'grid-a'; row('B.9').id = 'grid-b';
		[...document.querySelectorAll('.sode__hist-before .sode__bar-pick')].at(-1).id = 'grid-before'; return true; })()`)
	b.shot("open")
	b.sameHeight("the row's grid and the Before grids", "#grid-a", ".sode__hist-before .sode__bar-pick")
	b.sameHeight("their swatches", "#grid-a .sode-level:nth-child(3)", ".sode__hist-before .sode__bar .sode-level:nth-child(3)")

	const lvl = `document.getElementById('lvl').value`
	idle := func(what string) {
		t.Helper()
		if got := b.eval(`document.getElementById('src').value + document.getElementById('dst').value + (document.getElementById('grid-staged')?.hidden === false ? 'staged' : '') + (document.getElementById('confirm').hidden ? '' : 'confirm')`); got != "" {
			t.Errorf("%s also changed %v", what, got)
		}
	}
	rows := b.eval(`document.querySelectorAll('#history > tbody').length`)
	b.pressHoldsStill("History level grid", ".sode__boxes", "#grid-a", lvl+` === '1-4' && document.activeElement.id === 'lvl'`)
	idle("the row's grid")
	b.pressHoldsStill("Before level grid", ".sode__boxes", "#grid-before", lvl+` !== '1-4' && document.activeElement.id === 'lvl'`)
	idle("a Before grid")
	want := b.eval(`document.getElementById('grid-before').getAttribute('aria-label')`).(string)
	b.waitFor("the levels that the name of the Before grid says", `'`+want+`'.replaceAll('–', '-').includes(' ' + `+lvl+`.trim() + ' ')`)

	// Router B's grid: off while the Levels box has router A's levels.
	b.waitFor("the grid of router B says why it is off", `(() => { const g = document.getElementById('grid-b');
		return g.getAttribute('aria-disabled') === 'true' && g.dataset.sodeTip.includes('has the levels of router A') && g.dataset.sodeTip.includes('destination on router B'); })()`)
	was := b.eval(lvl)
	realClick(b, "#grid-b")
	b.eval(`new Promise((r) => setTimeout(() => r(true), 200))`)
	if got := b.eval(lvl); got != was {
		t.Errorf("a press on the grid of router B changed the Levels box from %v to %v", was, got)
	}
	popTyped(b, "dst", "B.4")
	b.waitFor("on with a destination of router B, and router A's grid is off", `document.getElementById('grid-b').getAttribute('aria-disabled') === 'false' && document.getElementById('grid-a').getAttribute('aria-disabled') === 'true'`)
	b.eval(`document.getElementById('grid-b').focus(); true`)
	b.key("Enter", "Enter", 13, "\r")
	b.waitFor("Enter puts the levels of the take on router B", lvl+` === '1,3'`)
	if got := b.eval(`document.querySelectorAll('#history > tbody').length`); got != rows {
		t.Errorf("History went from %v to %v rows, so a press sent something", rows, got)
	}
	b.check()
}
