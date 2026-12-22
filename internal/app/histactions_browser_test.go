package app

import (
	"fmt"
	"testing"
)

// History at 1920x1080 with an "Undo" row, an "Undo 3" stacked row and an "Undo all" Group. The three dots buttons
// share a left edge down the list. The Undo buttons share a right edge, also the Undo buttons of an open Group's takes.
func TestChromeHistoryActionsColumn(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	key := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, key)
	for _, body := range []string{
		`{"routes":[{"src":4,"dst":5,"levels":[1]},{"src":4,"dst":6,"levels":[1]}]}`,
		`{"routes":[{"src":10,"dst":2,"levels":[1]}]}`,
		`{"routes":[{"src":11,"dst":2,"levels":[1]}]}`,
		`{"routes":[{"src":12,"dst":2,"levels":[1]}]}`,
		`{"routes":[{"src":7,"dst":8,"levels":[1]}]}`,
	} {
		if rec := apiPost(a, "/api/v1/takes", key, body, nil); rec.Code != 200 {
			t.Fatalf("take %s: %d %s", body, rec.Code, rec.Body)
		}
	}
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	acts := `#history > tbody > .sode__hist-row:first-child .sode__hist-actions`
	b.waitFor("three rows: Undo, Undo 3 and Undo all", `[...document.querySelectorAll('`+acts+` > :nth-last-child(2)')].map((n) => n.textContent).join('|') === 'Undo|Undo 3|Undo all'`)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	b.eval(`[...document.querySelectorAll('#history > tbody > .sode__hist-row:first-child')].at(-1).querySelector('[aria-controls^="hist-folder-"]').click(); true`)
	b.waitFor("the Group is open", `document.querySelectorAll('#history .sode__hist-row--kid').length === 2`)
	b.eval(`document.getElementById('history').scrollIntoView({ block: 'start' }); true`)
	b.shot("history")
	b.sameLeft("the three dots down the list", acts+` > :last-child`)
	// Column heads over the rows' own columns (Status spans Before), hidden from the a11y tree and with no tab stop, and no row's levels scroll.
	if got := b.eval(`(() => { const h = document.querySelector('#history > thead'); const r = document.querySelector('#history > tbody > .sode__hist-row');
		if (!h || h.getAttribute('aria-hidden') !== 'true' || h.querySelector('[tabindex], button, a')) return 'no hidden head';
		const ths = [...h.querySelectorAll('th')], tds = [...r.children];
		let col = 0, off = 0;
		for (const th of ths) {
			const a = th.getBoundingClientRect(), first = tds[col].getBoundingClientRect(), last = tds[col + th.colSpan - 1].getBoundingClientRect();
			col += th.colSpan;
			if (Math.abs(a.left - first.left) > 1 || Math.abs(a.right - last.right) > 1) off++;
		}
		const scroll = [...document.querySelectorAll('#history .sode__hist-bar > .sode__bar')].filter((n) => n.scrollWidth > n.clientWidth || n.offsetHeight > n.clientHeight);
		return ths.length + ' heads over ' + col + ' columns, ' + off + ' off, ' + scroll.length + ' scroll'; })()`); got != "6 heads over 7 columns, 0 off, 0 scroll" {
		t.Errorf("History heads: %v", got)
	}
	undo := []string{acts + ` > :nth-last-child(2)`, `#history .sode__hist-row--kid .sode__hist-actions > :nth-last-child(2)`}
	xs := b.boxes(undo...)
	if len(xs) != 5 {
		t.Fatalf("%d Undo buttons, want 5", len(xs))
	}
	for _, x := range xs[1:] {
		if d := x.Right - xs[0].Right; d > layoutTol || d < -layoutTol {
			t.Errorf("%s ends at %.1f, the first Undo at %.1f", x.Name, x.Right, xs[0].Right)
		}
	}
	if t.Failed() {
		t.Log(fmt.Sprint(xs))
	}
	// The widest labels a row can have: "Undo all 12" of a partial Group and "Put TIE 1 back" of a hop row. The
	// column grows with its label, so neither is cut by the button's overflow.
	b.eval(`(() => { const u = [...document.querySelectorAll('` + undo[0] + `')].map((n) => n.querySelector('.bl-btn') || n); u[0].textContent = 'Undo all 12'; u[1].textContent = 'Put TIE 1 back'; return true; })()`)
	b.noClip("longest action labels", undo[0])
	b.check()
}
