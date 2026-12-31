package app

import (
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// "Taking" shows under the boxes from the Confirm to "Take failed" when the far router of a tie take does nothing. With
// another route that worked, it says how many failed. It does so from the tie confirm page and from the churning-letter confirm of a mixed take.
func TestChromeTieTakeShowsTaking(t *testing.T) {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 11 From A", "dst 3 Stage Mon"), "SIM_IGNORE_DSTS=3")
	a := simRoutersApp(t, []string{simA, simB})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	const tie = "aaaaaaaaaaaaaaa1"
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{{ID: tie, Name: "TIE 1", From: config.Ref{Router: uids[0], N: 5}, To: config.Ref{Router: uids[1], N: 11}}}
	})
	b.open(srv.URL + "/")
	b.waitFor("the names", `document.documentElement.dataset.conn === 'up' && import('/core.js').then((c) => c.routerData('').srcBy.size > 0)`)
	for _, mixed := range []bool{false, true} {
		confirm, ok, failed := "tieconfirm", "tieconfirm-take", "Take failed"
		b.waitFor("the boxes", `document.getElementById('clear-all').click() ?? document.getElementById('src').value === ''`)
		popTyped(b, "src", simSrcName)
		if mixed {
			confirm, ok, failed = "confirm", "confirm-ok", "Take partly failed (1 of 2)"
			popTyped(b, "dst", "DSM1")
			b.eval(`document.getElementById('dst-add').click(); true`)
		}
		popTyped(b, "dst", "B4")
		b.eval(`(() => { const t = document.getElementById('lvl'); t.value = '1'; t.dispatchEvent(new Event('input', {bubbles: true})); document.getElementById('patch').click(); return true; })()`)
		b.waitFor("the picker", `!document.getElementById('tiepick').hidden && !!document.querySelector('.sode-tiepick__choice[data-tie="`+tie+`"]')`)
		b.eval(`document.querySelector('.sode-tiepick__choice[data-tie="` + tie + `"] .sode-tiepick__wire').click(); true`)
		b.waitFor("Next", `!document.getElementById('tiepick-take').disabled`)
		b.eval(`document.getElementById('tiepick-take').click(); true`)
		b.waitFor("the confirm", `document.getElementById('`+confirm+`')?.hidden === false && document.getElementById('`+ok+`')?.disabled === false`)
		b.eval(`(() => {
			window.__said = [];
			const t0 = performance.now();
			const look = () => {
				// The end of the banner's entry: Chrome can draw it one frame before the entry starts.
				for (const x of document.querySelectorAll('.sode__banner')) x.getAnimations().forEach((a) => a.finish());
				const n = [...document.querySelectorAll('.sode__banner')].find((x) => { const r = x.getBoundingClientRect(); return r.height > 10 && r.top >= 0 && r.bottom <= innerHeight && x.checkVisibility({ visibilityProperty: true, opacityProperty: true }) && document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)?.closest('.sode__banner'); });
				const s = n?.querySelector('.sode__banner-title').textContent || 'nothing';
				if (window.__said.at(-1)?.s !== s) window.__said.push({ s, at: Math.round(performance.now() - t0) });
				if (!/failed/.test(s)) requestAnimationFrame(look);
			};
			document.getElementById('` + ok + `').click();
			look();
			return true;
		})()`)
		b.waitFor("Taking", `window.__said.some((x) => x.s === 'Taking')`)
		b.shot("taking-" + confirm)
		b.waitFor("a failure", `/failed/.test(window.__said.at(-1).s)`)
		if got := evalText(b, `window.__said.at(-1).s`); got != failed {
			t.Errorf("%s: the result says %q, want %q", confirm, got, failed)
		}
		said := evalText(b, `window.__said.map((x) => x.s + ' ' + x.at).join(', ')`)
		t.Logf("%s: %s", confirm, said)
		if evalText(b, `window.__said.filter((x, i, all) => x.s === 'nothing' && (all[i + 1]?.at ?? 1e9) - x.at > 400).map((x) => x.at).join()`) != "" || strings.Count(said, "Taking") != 1 {
			t.Errorf("%s: under the boxes: %s", confirm, said)
		}
	}
	b.check()
}
