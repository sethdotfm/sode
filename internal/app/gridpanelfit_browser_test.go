package app

import (
	"fmt"
	"strings"
	"testing"
)

// gridDeckParts are the parts of a Grid panel page's deck that must never overlap one another or the grid.
var gridDeckParts = []string{
	".sode-gridpanel__name", ".sode-gridpanel__tools", ".sode-gridpanel__headrow > .sode__conn", "#panel-levels .sode__box-head", "#panel-lvl",
	"#panel-lvl-pick", "#panel-lvl-all", `.sode-gridpanel__find[data-kind="srcs"]`, `.sode-gridpanel__find[data-kind="dsts"]`,
	".sode-gridpanel__find-mode", ".sode-gridpanel__msg", ".sode-gridpanel__note", "#panel-clear", "#panel-take", ".sode-gridpanel__scroll",
}

// gridOverlaps names each pair of shown deck parts that overlap by more than half a pixel, and each part that
// is cut by the window.
var gridOverlaps = `(() => {
	const sels = ` + "`" + `SELS` + "`" + `.split('|');
	const parts = sels.flatMap((s) => [...document.querySelectorAll(s)].filter((n) => n.getClientRects().length).map((n) => ({ s, r: n.getBoundingClientRect() })));
	const out = [];
	for (let i = 0; i < parts.length; i++) {
		const a = parts[i].r;
		if (a.left < -0.5 || a.top < -0.5 || a.right > innerWidth + 0.5) out.push(parts[i].s + ' is cut by the window');
		for (let j = i + 1; j < parts.length; j++) {
			const b = parts[j].r;
			if (parts[i].s === parts[j].s) continue;
			const w = Math.min(a.right, b.right) - Math.max(a.left, b.left), h = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
			if (w > 0.5 && h > 0.5) out.push(parts[i].s + ' over ' + parts[j].s);
		}
	}
	return out.join('; ');
})()`

// The Grid panel page follows the viewer's scale and density (owner, 2026-12-15). At scale 100 and density 2 it
// has the old patch field's sizes (O5): 4.05rem crosspoints and an 11.7 by 6.3rem corner. It fits 2500 by 750 with no page scroll.
// At scale 150 and density 3 it can scroll, but no part overlaps another or is cut.
func TestChromeGridPanelFitsTheViewersScale(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","settings":{"mode":"take","levels":[1,2]}}`)
	waitNamesAndTally(t, a, ana)
	overlaps := strings.Replace(gridOverlaps, "SELS", strings.Join(gridDeckParts, "|"), 1)
	wholeWords := []string{"#panel-lvl-all", "#panel-clear", "#panel-take", ".sode-gridpanel__find-mode", ".sode-gridpanel__name", "#panel-levels .sode__box-head"}

	sizeTo(b, 2500, 750)
	b.open(srv.URL + "/panels/" + id + "?instance=Desk")
	signInOnPad(b)
	b.waitFor("the grid", `!document.querySelector('.sode-lock.is-on') && !document.documentElement.dataset.sodeLock && !!`+gridXp(3, 3))
	b.waitFor("settled", `document.getAnimations().every((a) => a.playState !== 'running' || a.animationName === 'sode-panel-pulse')`)
	// Sode's prefs (device.js setPref) drive the kit's prefs.js, which sets the root size. Nothing else writes it, so
	// the root px proves the Grid follows the viewer's scale.
	b.eval(`import('./device.js').then((m) => { m.setPref('density', '2'); m.setPref('scale', '100'); return true; })`)
	b.waitFor("scale 100 and density 2", `getComputedStyle(document.documentElement).fontSize === '16px' && document.documentElement.dataset.density === '2'`)
	b.eval(gridXp(3, 3) + `.click(); true`)
	b.waitFor("one route staged", `document.getElementById('panel-take').textContent === 'Take'`)
	b.waitFor("the Grid's sizes: 4.05rem crosspoints, an 11.7 by 6.3rem corner", `(() => {
		const xp = document.querySelector('.sode-gridpanel__probe-xp').getBoundingClientRect(), c = document.querySelector('.sode-gridpanel__probe').getBoundingClientRect();
		return Math.abs(xp.width - 64.8) < 0.5 && Math.abs(c.width - 187.2) < 0.5 && Math.abs(c.height - 100.8) < 0.5;
	})()`)
	b.waitFor("2500x750: no page scroll, and the grid shows rows", `document.documentElement.scrollHeight <= innerHeight && document.documentElement.scrollWidth <= innerWidth &&
		document.querySelector('.sode-gridpanel__scroll').getBoundingClientRect().height >= 100.8 + 3 * 64.8 && document.querySelector('.sode-gridpanel__scroll').getBoundingClientRect().bottom <= innerHeight + 0.5`)
	if o := b.eval(overlaps); o != "" {
		t.Errorf("2500x750 at scale 100: %v", o)
	}
	b.noClip("2500x750 at scale 100: the deck's words are whole", wholeWords...)
	b.shot("fit-2500x750")

	for _, s := range []struct {
		w, h           int
		scale, density string
	}{{3840, 2160, "150", "2"}, {3840, 2160, "150", "3"}, {2500, 750, "150", "3"}, {1920, 1080, "100", "3"}} {
		at := fmt.Sprintf("%dx%d at scale %s density %s", s.w, s.h, s.scale, s.density)
		sizeTo(b, s.w, s.h)
		b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); m.setPref('density', '%s'); return true; })`, s.scale, s.density))
		b.waitFor(at, fmt.Sprintf(`innerWidth === %d && document.documentElement.dataset.density === '%s' && Math.abs(parseFloat(getComputedStyle(document.documentElement).fontSize) - %s * 0.16) < 0.05`, s.w, s.density, s.scale))
		b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))`)
		if o := b.eval(overlaps); o != "" {
			t.Errorf("%s: %v", at, o)
		}
		b.noClip(at+": the deck's words are whole", wholeWords...)
		b.shot(fmt.Sprintf("fit-%dx%d-%s-%s", s.w, s.h, s.scale, s.density))
	}
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', ''); m.setPref('density', ''); return true; })`)
	b.check()
}
