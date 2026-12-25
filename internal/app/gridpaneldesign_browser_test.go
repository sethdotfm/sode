package app

import (
	"fmt"
	"math"
	"strconv"
	"testing"
)

// The Grid panel page at 1920 by 1080 against its sizes in gridpanel.css, which are the spec, and the design review's marks.
func TestChromeGridPanelDesign(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","settings":{"mode":"takeOnly","levels":[1,2]}}`)
	waitNamesAndTally(t, a, ana)

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/panels/" + id + "?instance=Desk")
	signInOnPad(b)
	b.waitFor("the grid", `!document.querySelector('.sode-lock.is-on') && !!`+gridXp(3, 3))

	near := func(what string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.5 {
			t.Errorf("%s: %.2f px, want %.2f", what, got, want)
		}
	}
	px := func(js string) float64 {
		t.Helper()
		v, ok := b.eval(js).(float64)
		if !ok {
			t.Fatalf("%s gave no number", js)
		}
		return v
	}
	font := func(sel string) float64 {
		t.Helper()
		return px(`parseFloat(getComputedStyle(document.querySelector('` + sel + `')).fontSize)`)
	}
	rem := px(`parseFloat(getComputedStyle(document.documentElement).fontSize)`)

	// The Grid's sizes (C2-44): crosspoints 4.5rem, the Destination bar 13rem wide, the Source bar 7rem high.
	probe := b.boxesAny(".sode-gridpanel__probe")
	near("the Destination bar's width", probe[0].Right-probe[0].Left, 13*rem)
	near("the Source bar's height", probe[0].height(), 7*rem)
	xp := b.boxesAny(".sode-gridpanel__probe-xp")
	near("a crosspoint", xp[0].Right-xp[0].Left, 4.5*rem)
	sm := b.tokenPx(".sode-gridpanel__deck", "--bl-text-sm")
	for _, sel := range []string{".sode-gridpanel__find-input", "#panel-levels .sode__box-head"} {
		near(sel+" text", font(sel), sm)
	}
	// A small button, a badge and a label have the kit's own size.
	xs := b.tokenPx(".sode-gridpanel__deck", "--bl-text-xs")
	for _, sel := range []string{"#panel-lvl-all", ".sode-gridpanel__chip", ".sode-gridpanel__label"} {
		near(sel+" text", font(sel), xs)
	}
	near("Take's text", font("#panel-take"), b.tokenPx(".sode-gridpanel__deck", "--bl-text-xl"))
	take := b.boxes("#panel-take")
	near("Take's width", take[0].Right-take[0].Left, 12*rem)
	pick := b.boxes("#panel-lvl-pick > .sode__pick:nth-child(2)")
	near("a level pick", pick[0].height(), 2.6*rem)
	if b.eval(`getComputedStyle(document.querySelector('#panel-lvl-pick > .sode__pick')).fontFamily === (() => { const p = document.createElement('i'); p.style.fontFamily = 'var(--bl-font-num)'; document.body.append(p); const f = getComputedStyle(p).fontFamily; p.remove(); return f; })()`) != true {
		t.Error("the level picks are not in the number font")
	}
	b.noClip("the deck's words are whole", "#panel-lvl-all", "#panel-clear", "#panel-take", ".sode-gridpanel__find-mode")

	// A staged crosspoint (C2-42) has a full 4 px ring in the strong text color and a wash. The pie of the staged
	// levels is inside it at full strength. Its row and its column have the band of the spec. It is a strip 30% of the
	// crosspoint wide, in the role color of a pick's wash at 55%.
	b.eval(gridXp(5, 3) + `.click(); true`)
	b.waitFor("one staged", gridXp(5, 3)+`.dataset.s === 'staged'`)
	b.waitFor("the staged ring is whole and strong, and the pie in it is not faded", `(() => {
		const x = `+gridXp(5, 3)+`, ring = getComputedStyle(x, '::before'), stage = getComputedStyle(x.querySelector('.sode-gridpanel__stage'));
		const p = document.createElement('i'); p.style.color = 'var(--bl-text-strong)'; x.append(p); const strong = getComputedStyle(p).color; p.remove();
		const g = ring.backgroundImage;
		return g.startsWith('radial-gradient') && g.includes(strong) && g.includes('4px') && ring.clipPath.startsWith('circle') && parseFloat(stage.opacity) === 1;
	})()`)
	b.waitFor("the staged row and column have bands, a crosspoint elsewhere has none", `(() => {
		const band = (x) => getComputedStyle(x, '::before').backgroundImage, size = (x) => getComputedStyle(x, '::before').backgroundSize;
		const role = (token) => { const p = document.createElement('i'); p.style.color = 'color-mix(in oklab, var(' + token + ') 55%, transparent)'; document.body.append(p); const c = getComputedStyle(p).color; p.remove(); return c; };
		const row = `+gridXp(8, 3)+`, col = `+gridXp(5, 6)+`, off = `+gridXp(8, 6)+`;
		return row.hasAttribute('data-staged-row') && !row.hasAttribute('data-staged-col') && band(row).includes(role('--bl-dest')) && size(row) === '100% 30%' &&
			col.hasAttribute('data-staged-col') && !col.hasAttribute('data-staged-row') && band(col).includes(role('--bl-source')) && size(col) === '30% 100%' &&
			!off.hasAttribute('data-staged-row') && !off.hasAttribute('data-staged-col') && band(off) === 'none';
	})()`)
	b.eval(`document.getElementById('panel-clear').click(); true`)
	b.waitFor("Clear drops the stage and its bands", `!document.querySelector('.sode-gridpanel__xp:is([data-s="staged"], [data-staged-row], [data-staged-col])')`)

	// The Destination bar (C2-43): the numbers are one column, apart from the names by --bl-space-3, so every name
	// starts at one x.
	gap3 := b.tokenPx(".sode-gridpanel__dst", "--bl-space-3")
	if got := b.eval(`(() => {
		const rows = [...document.querySelectorAll('.sode-gridpanel__side .sode-gridpanel__dst:not([hidden]), .sode-gridpanel__body .sode-gridpanel__dst:not([hidden])')].filter((n) => n.getClientRects().length && !n.hasAttribute('data-hide-text'));
		const lefts = rows.map((n) => { const r = document.createRange(); r.selectNodeContents(n.firstChild); return r.getBoundingClientRect().left; });
		const b = getComputedStyle(rows[0].querySelector('.sode-gridpanel__num'));
		return rows.length > 5 && Math.max(...lefts) - Math.min(...lefts) < 0.5 && b.textAlign === 'end' && Math.abs(parseFloat(b.marginInlineEnd) - ` + fmt.Sprint(gap3) + `) < 0.5;
	})()`); got != true {
		t.Error("the Destination bar's names do not start at one x past a number column with a --bl-space-3 gap")
	}

	// The names and their role bars have the kit's control corners, as the rest of the kit has. The crosspoints keep
	// square corners.
	corner := b.tokenPx(".sode-gridpanel__dst", "--bl-radius-control")
	for _, sel := range []string{".sode-gridpanel__top .sode-gridpanel__src", ".sode-gridpanel__side .sode-gridpanel__dst"} {
		near(sel+" corner", px(`parseFloat(getComputedStyle(document.querySelector('`+sel+`')).borderTopLeftRadius)`), corner)
	}
	near("a crosspoint's corner", px(`parseFloat(getComputedStyle(`+gridXp(3, 3)+`).borderTopLeftRadius) || 0`), 0)

	// The deck's stacks (C2-45). Each rule has the same room on its two sides. The Levels box and Select all are one
	// pick high, as the search boxes are. The Filter switch has no box of its own.
	bx := b.boxes("#panel-lvl", ".sode-gridpanel__rule--1", `.sode-gridpanel__find[data-kind="srcs"]`, ".sode-gridpanel__find-mode",
		".sode-gridpanel__rule--3", ".sode-gridpanel__msg", ".sode-gridpanel__rule--2", "#panel-clear")
	if len(bx) != 8 {
		t.Fatalf("the deck has %d of its 8 parts", len(bx))
	}
	for _, r := range []int{1, 4, 6} {
		near(bx[r].Name+": the room after it against the room before it", bx[r+1].Left-bx[r].Right, bx[r].Left-bx[r-1].Right)
	}
	near("the room before rule 3 against the room before rule 1", bx[4].Left-bx[3].Right, bx[1].Left-bx[0].Right)
	b.sameHeight("the Levels box, Select all, a pick and the search boxes are one pick high", "#panel-lvl", "#panel-lvl-all",
		"#panel-lvl-pick > .sode__pick:nth-child(2)", ".sode-gridpanel__find-input")
	if got := b.eval(`(() => { const c = getComputedStyle(document.querySelector('.sode-gridpanel__deck .sode-gridpanel__find-mode')); return c.borderTopWidth === '0px' && c.backgroundColor === 'rgba(0, 0, 0, 0)'; })()`); got != true {
		t.Error("the Filter switch still has a box")
	}

	// The result line (C2-48) leads with the count. It is the kit's alert at the kit's own size.
	b.eval(gridXp(5, 3) + `.click(); ` + gridXp(8, 6) + `.click(); document.getElementById('panel-take').click(); true`)
	b.waitFor("the result says what was taken", gridMessage+` === '2 routes taken'`)
	near("the result's text", font(".sode-gridpanel__res .bl-alert"), b.tokenPx(".sode-gridpanel__deck", "--bl-text-sm"))
	// The banner slides in (sode-banner-in), so its words pass the edge of the box until it stops. Its countdown bar
	// runs for seconds and moves nothing, so stillBoxes would wait it out; wait for the slide alone.
	b.waitFor("the result banner stops", `(() => {
		const r = document.querySelector('.sode-gridpanel__res');
		return !!r && r.getAnimations({ subtree: true }).every((a) => a.playState !== 'running' || a.animationName === 'sode-countdown');
	})()`)
	b.noClip("the result is whole", ".sode-gridpanel__res .bl-alert__title")

	// A protected row (C2-51; Rec B, 12, in the simulator) is a grey band of the patch field with its crosshairs drawn
	// again (O5). The row above is the bare field.
	gridShow(b, 3, 12)
	b.waitFor("the protected row is a grey band of the field", `(() => {
		const x = `+gridXp(3, 12)+`, c = getComputedStyle(x), open = getComputedStyle(`+gridXp(3, 11)+`);
		return x.getAttribute('aria-disabled') === 'true' && c.backgroundColor !== 'rgba(0, 0, 0, 0)' && c.backgroundImage.includes('linear-gradient') &&
			`+gridXp(3, 11)+`.getAttribute('aria-disabled') === 'false' && open.backgroundColor === 'rgba(0, 0, 0, 0)';
	})()`)

	// The key list (C2-53) reads as plain sentences. Its key column is at most 12rem, so a long key wraps and the
	// short rows keep their words near their keys.
	realKeyMods(b, "?", "Slash", 191, modShift)
	b.waitFor("the key list", `!document.getElementById('keys').hidden`)
	b.shot("keys")
	words := `[...document.querySelectorAll('#keys dd')].map((n) => n.textContent)`
	for _, w := range []string{
		"Go to the first source and destination",
		"Stage the route (or the Diagonal of the picks). Press again to take.",
		"Remove the Drawn line. Press again to clear the search, then the picks, then the staged routes",
		"Go to Home (not on a Kiosk panel)",
	} {
		if b.eval(words+`.includes(`+strconv.Quote(w)+`)`) != true {
			t.Errorf("the key list has no row %q", w)
		}
	}
	keyCol := b.boxes("#keys dt")
	near("the key column", keyCol[0].Right-keyCol[0].Left, 12*rem)
	// The list can be taller than the dialog and scroll, so each key is checked once it is scrolled into view.
	for i := range len(keyCol) {
		b.eval(fmt.Sprintf(`(() => { document.querySelector('[data-probe]')?.removeAttribute('data-probe'); const d = document.querySelectorAll('#keys dt')[%d]; d.setAttribute('data-probe', ''); d.scrollIntoView({ block: 'nearest' }); return true; })()`, i))
		if !b.noClip("the keys are whole", "#keys dt[data-probe]") {
			break
		}
	}
	b.eval(`document.querySelector('[data-probe]')?.removeAttribute('data-probe'); true`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc closes the key list", `document.getElementById('keys').hidden`)

	// At every width the Find and Filter words are beside the switch, never over it; a narrow window (960 px) keeps
	// them too.
	modeParts := []string{`.sode-gridpanel__deck .sode-gridpanel__find-side[data-side="find"]`, ".sode-gridpanel__deck .sode-gridpanel__find-mode > .bl-switch__input",
		`.sode-gridpanel__deck .sode-gridpanel__find-side[data-side="filter"]`}
	apart := func(what string) {
		t.Helper()
		x := b.boxes(modeParts...)
		if len(x) != 3 {
			t.Fatalf("%s: %d of the 3 mode parts show", what, len(x))
		}
		for i := 1; i < 3; i++ {
			if x[i].Left < x[i-1].Right-layoutTol {
				t.Errorf("%s: %s overlaps %s", what, x[i].Name, x[i-1].Name)
			}
		}
		mode := b.boxes(".sode-gridpanel__deck .sode-gridpanel__find-mode")[0]
		if x[0].Left < mode.Left-layoutTol || x[2].Right > mode.Right+layoutTol {
			t.Errorf("%s: the words are outside the switch's cell", what)
		}
	}
	apart("at 1920 px")
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 800, "deviceScaleFactor": 1, "mobile": false})
	b.waitFor("1280 px", `innerWidth === 1280`)
	apart("at 1280 px")
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1152, "height": 800, "deviceScaleFactor": 1, "mobile": false})
	b.waitFor("1152 px", `innerWidth === 1152`)
	apart("at 1152 px")
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 960, "height": 800, "deviceScaleFactor": 1, "mobile": false})
	b.waitFor("960 px", `innerWidth === 960`)
	b.shot("narrow")
	apart("at 960 px")
	b.waitFor("at 960 px the switch's cell is after the Source box and before Clear", `(() => {
		const r = document.querySelector('.sode-gridpanel__deck .sode-gridpanel__find-mode').getBoundingClientRect();
		const box = document.querySelector('.sode-gridpanel__deck .sode-gridpanel__find[data-kind="srcs"]').getBoundingClientRect();
		const clear = document.querySelector('.sode-gridpanel__deck .sode-gridpanel__clear').getBoundingClientRect();
		return r.left >= box.right - 0.5 && r.right <= clear.left + 0.5;
	})()`)

	b.check()
}
