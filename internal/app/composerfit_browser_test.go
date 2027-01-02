package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// composerFitJS gives the layout of the main page's composer ("row", "band", "two rows" or "stack") and each fault in
// it. No word in the composer is cut. The Last and Next chips are out of that rule: their names end in an ellipsis
// with the whole name in a tip (K15, base.css). All five have one width. The text of a box (its value, or its
// placeholder) fits its box. The level picks are never wider than the Levels box. They fill it before they get narrow,
// and scroll sideways only at their least width. The Grid button is at the left of the first box, or over it in one column. Parts that share a line have one top, and so do the box names over them. A level
// strip under a box keeps its shape. It has two rows and a tall first cell for an odd count. Its cells are square with
// room round the number. No two parts overlap, and the page does not scroll sideways. The composer holds
// no blank band wider than the kit's space-6 between its parts. No button is wider than its label and the kit's padding, but Take
// and Clear in one column.
const composerFitJS = `(() => {
	const out = [];
	const q = (s) => document.querySelector(s);
	const r = (n) => n.getBoundingClientRect();
	const shown = (e) => !!e && e.getClientRects().length > 0 && e.checkVisibility({ visibilityProperty: true, opacityProperty: true });
	const form = q('.sode__boxes');
	const name = (e) => e.tagName.toLowerCase() + (e.id ? '#' + e.id : '') + [...e.classList].slice(0, 2).map((c) => '.' + c).join('')
		+ ' "' + (e.textContent || e.getAttribute('aria-label') || '').trim().replace(/\s+/g, ' ').slice(0, 24) + '"';
	for (const e of form.querySelectorAll('*')) {
		if (e.closest('.sode__last, .sode__menu-pop, .bl-sr-only, svg') || !shown(e)) continue;
		if (![...e.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim())) continue;
		const c = getComputedStyle(e);
		if (c.overflowX !== 'visible' && e.scrollWidth > e.clientWidth + 1) out.push(name(e) + ': cut, ' + e.scrollWidth + ' in ' + e.clientWidth);
		else if (c.textOverflow === 'ellipsis' && e.scrollWidth > e.clientWidth) out.push(name(e) + ': cut with an ellipsis');
	}
	const ctx = document.createElement('canvas').getContext('2d');
	for (const id of ['src', 'dst', 'lvl']) {
		const i = q('#' + id);
		if (!shown(i)) continue;
		const c = getComputedStyle(i);
		const text = i.value || i.placeholder.trim();
		ctx.font = c.font;
		ctx.letterSpacing = c.letterSpacing;
		// Chrome's clientWidth of an input leaves out its padding, so the room comes from the box.
		const room = r(i).width - ['borderLeftWidth', 'borderRightWidth', 'paddingLeft', 'paddingRight'].reduce((m, p) => m + parseFloat(c[p]), 0);
		const need = ctx.measureText(text).width;
		if (need > room + 0.5) out.push('#' + id + ' "' + text + '" needs ' + need.toFixed(1) + ' px, has ' + room.toFixed(1));
	}
	const pick = q('#lvl-pick');
	if (shown(pick)) {
		const p = r(pick), l = r(q('#lvl')), last = r(pick.lastElementChild), rem = parseFloat(getComputedStyle(document.documentElement).fontSize);
		const full = parseFloat(getComputedStyle(pick).gridTemplateRows);
		if (Math.abs(p.left - l.left) > 0.5 || p.right > l.right + 0.5) out.push('the level picks are at ' + p.left.toFixed(1) + '-' + p.right.toFixed(1) + ', the Levels box at ' + l.left.toFixed(1) + '-' + l.right.toFixed(1));
		if (last.width < 1.5 * rem - 0.5) out.push('a level pick is ' + last.width.toFixed(1) + ' px wide, less than 1.5rem');
		if (last.width < full - 0.5 && last.right < p.right - 0.5) out.push('the level picks are narrow and do not fill their strip');
		if (pick.scrollWidth > pick.clientWidth + 1 && last.width > 1.5 * rem + 0.5) out.push('the level picks scroll sideways, ' + pick.scrollWidth + ' in ' + pick.clientWidth);
	}
	const slots = [...form.querySelectorAll('[data-last] .sode__last')].filter(shown).map((e) => r(e).width);
	if (slots.some((w) => Math.abs(w - slots[0]) > 0.5)) out.push('the slots of Last and Next are ' + slots.map((w) => w.toFixed(1)).join(', ') + ' px wide');
	const top = (s) => r(q(s)).top;
	const under = q('#src-under');
	const tall = r(q('#src')).height;
	const lvlBox = shown(q('#lvl')) ? '#lvl' : '#patch';
	const mode = Math.abs(top('#src') - top('#dst')) >= tall ? 'stack' : top(lvlBox) - top('#src') >= tall ? 'two rows'
		: shown(under) && r(under).width > r(q('.sode__box--src')).width + 1 ? 'band' : 'row';
	const lines = { row: [['#src', '#flip', '#dst', '#dst-add', '#lvl', '#clear-all', '#patch']], band: [['#src', '#flip', '#dst', '#dst-add', '#lvl', '#clear-all', '#patch']],
		'two rows': [['#src', '#flip', '#dst', '#dst-add'], ['#lvl', '#clear-all', '#patch']], stack: [['#dst', '#dst-add']] }[mode];
	for (const line of lines) for (const s of line) {
		if (shown(q(s)) && Math.abs(top(s) - top(line[0])) > 0.5) out.push(mode + ': ' + s + ' top ' + top(s).toFixed(1) + ', ' + line[0] + ' top ' + top(line[0]).toFixed(1));
	}
	if (mode !== 'stack') {
		const boxes = mode === 'two rows' ? '.sode__box--src, .sode__box--dst' : '.sode__box';
		const labels = [...form.querySelectorAll(':is(' + boxes + ') > .sode__box-head:not([aria-hidden]) > .sode__label')].filter(shown).map((l) => [l.textContent.trim(), r(l).top]);
		for (const [t, y] of labels) if (Math.abs(y - labels[0][1]) > 0.5) out.push(mode + ': label ' + t + ' top ' + y.toFixed(1) + ', ' + labels[0][0] + ' top ' + labels[0][1].toFixed(1));
	}
	{
		const g = r(q('#grid-open')), s = [r(q('#src')), r(q('#dst'))].sort((a, b) => a.left - b.left || a.top - b.top)[0];
		const beside = g.right < s.left && Math.abs(g.top - s.top) <= 0.5 && Math.abs(g.bottom - s.bottom) <= 0.5;
		if (!beside && !(g.bottom < s.top && Math.abs(g.left - s.left) <= 0.5)) out.push(mode + ': the Grid button is not at the left of the first box, nor over it');
	}
	if (mode === 'stack') {
		const alls = [...form.querySelectorAll('.sode__menu-all > .bl-btn')].filter(shown).map(r);
		if (alls.length === 2 && Math.abs(alls[0].right - alls[1].right) > 0.5) out.push('stack: the Show all buttons end at ' + alls[0].right.toFixed(1) + ' and ' + alls[1].right.toFixed(1));
	}
	{
		const [us, ud] = [q('#src-under'), q('.sode__under--dst')];
		if (shown(us) && shown(ud) && Math.abs(r(us).left - r(ud).left) > 1 && Math.abs(r(us).top - r(ud).top) > 0.5) out.push(mode + ': the routes under Source start at ' + r(us).top.toFixed(1) + ', under Destination at ' + r(ud).top.toFixed(1));
	}
	// A blank band across the whole composer: the space between the parts, top to bottom, is never over the kit's space-6.
	const tok = (v) => { const t = getComputedStyle(form).getPropertyValue(v).trim(); return parseFloat(t) * (t.endsWith('rem') ? parseFloat(getComputedStyle(document.documentElement).fontSize) : 1); };
	const space = tok('--bl-space-6');
	const spans = [...form.querySelectorAll('.sode__box-head:not([aria-hidden]) > .sode__label, [data-last], .sode__input, #flip, #dst-add, #patch, #clear-all, #lvl-pick, #lvl-all, .sode__menu-all > .bl-btn, .sode__box-router, .sode__under')]
		.filter(shown).map(r).sort((a, b) => a.top - b.top);
	let low = spans.length ? spans[0].bottom : 0;
	for (const b of spans) {
		if (b.top - low > space + 0.5) out.push(mode + ': a blank band of ' + (b.top - low).toFixed(1) + ' px over ' + b.top.toFixed(1) + ', more than space-6 (' + space + ' px)');
		low = Math.max(low, b.bottom);
	}
	// A button is never wider than its label and the kit's padding each side; in one column Take and Clear fill the line.
	const kitPad = parseFloat(getComputedStyle(q('#clear-all')).paddingLeft);
	const rg0 = document.createRange();
	for (const btn of form.querySelectorAll('.sode__menu-all > .bl-btn, .sode__box-router, #lvl-all, #patch, #clear-all')) {
		if (!shown(btn) || (mode === 'stack' && (btn.id === 'patch' || btn.id === 'clear-all'))) continue;
		rg0.selectNodeContents(btn);
		const ends = new Map();
		for (const b of rg0.getClientRects()) {
			const k = Math.round(b.top), e = ends.get(k) || [b.left, b.right];
			ends.set(k, [Math.min(e[0], b.left), Math.max(e[1], b.right)]);
		}
		// A label on two lines has less room than its one line: the button is as wide as that room.
		if (ends.size > 1) continue;
		const text = Math.max(0, ...[...ends.values()].map(([a, z]) => z - a));
		const c = getComputedStyle(btn);
		const need = Math.max(parseFloat(c.minWidth) || 0, text + 2 * Math.max(kitPad, parseFloat(c.paddingLeft)) + parseFloat(c.borderLeftWidth) + parseFloat(c.borderRightWidth));
		if (r(btn).width > need + 1) out.push(mode + ': ' + name(btn) + ' is ' + r(btn).width.toFixed(1) + ' px wide, its label and padding ' + need.toFixed(1));
	}
	const h = parseFloat(getComputedStyle(pick).getPropertyValue('--sode-pick-w')) || r(pick.firstElementChild).width;
	for (const bar of form.querySelectorAll('.sode__under .sode__bar:not(.sode__bar--all)')) {
		if (!shown(bar)) continue;
		const at = name(bar.closest('.sode__route') || bar);
		const cells = [...bar.children].filter(shown);
		const rc = cells.map(r);
		const n = cells.length, odd = n % 2 === 1;
		const side = rc[n - 1].width;
		const gap = parseFloat(getComputedStyle(bar).rowGap);
		const rows = new Set(rc.map((b) => Math.round(b.top))).size;
		const cols = new Set(rc.map((b) => Math.round(b.left))).size;
		if (rows !== 2 || cols !== Math.ceil(n / 2)) out.push(at + ': strip is ' + cols + ' by ' + rows + ', want ' + Math.ceil(n / 2) + ' by 2');
		for (const [k, b] of rc.entries()) {
			const high = odd && k === 0 ? 2 * side + gap : side;
			if (Math.abs(b.width - side) > 0.5 || Math.abs(b.height - high) > 0.5) { out.push(at + ': cell ' + (k + 1) + ' is ' + b.width.toFixed(1) + ' by ' + b.height.toFixed(1) + ', want ' + side.toFixed(1) + ' by ' + high.toFixed(1)); break; }
		}
		const rg = document.createRange();
		const widest = Math.max(...cells.map((c) => { rg.selectNodeContents(c.querySelector('.sode-level__num')); return r(rg).width; }));
		if (widest > side * 0.66) out.push(at + ': a number is ' + widest.toFixed(1) + ' px wide in a ' + side.toFixed(1) + ' px cell');
		if (bar.scrollWidth > bar.clientWidth + 1) out.push(at + ': strip scrolls sideways');
		const room = r(bar.closest('.sode__under'));
		if (rc.some((b) => b.right > room.right + 0.5)) out.push(at + ': strip runs past its column');
	}
	const parts = [...form.querySelectorAll('.sode__box-head:not([aria-hidden]) > .sode__label, [data-last] .sode__last, .sode__input, #flip, #dst-add, #patch, #clear-all, #lvl-all, #lvl-pick, .sode__menu-all > .bl-btn, .sode__box-router, #grid-open, .sode__under')].filter(shown);
	const meet = (a, b) => a.left < b.right - 0.5 && b.left < a.right - 0.5 && a.top < b.bottom - 0.5 && b.top < a.bottom - 0.5;
	for (const [k, a] of parts.entries()) for (const b of parts.slice(k + 1)) {
		if (!a.contains(b) && !b.contains(a) && meet(r(a), r(b))) out.push(name(a) + ' overlaps ' + name(b));
	}
	if (document.documentElement.scrollWidth > document.documentElement.clientWidth + 0.5) out.push('the page scrolls sideways');
	return { mode, faults: out };
})()`

type composerFit struct {
	Mode   string
	Faults []string
}

func readComposerFit(b *tab) composerFit {
	b.t.Helper()
	raw, _ := json.Marshal(b.eval(composerFitJS))
	var f composerFit
	if err := json.Unmarshal(raw, &f); err != nil {
		b.t.Fatalf("composer fit: %v", err)
	}
	return f
}

// composerFitSetup opens the main page after two takes, the second on levels 1-10, so each box head has Last or Next.
func composerFitSetup(t *testing.T, b *tab) *App {
	t.Helper()
	sim := startSim(t, "SIM_PROTECTS=4:1:99")
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/")
	b.waitFor("17 level picks", `document.documentElement.dataset.conn === 'up' && document.querySelectorAll('#lvl-pick > button').length === 17`)
	for _, r := range [][3]string{{"6", "DSM1", ""}, {"11", "DSM2", "1-10"}} {
		popTyped(b, "src", r[0])
		popTyped(b, "dst", r[1])
		if r[2] != "" {
			b.eval(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '` + r[2] + `'; t.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
		}
		b.eval(`document.getElementById('patch').click(); true`)
		gridConfirm(b)
		b.waitFor("the take's result", `!!document.querySelector('.sode__banner')`)
	}
	b.waitFor("Last in the Levels head", `!!document.querySelector('[data-last="lvl"] .sode__last')`)
	return a
}

// composerHeads waits for the boxes that give each head its most chips: Last and Next over Destination. It starts
// Keyboard mode, where each box keeps room for its key note.
func composerHeads(b *tab) {
	b.eval(`document.getElementById('clear-all').click(); true`)
	popTyped(b, "src", "11")
	popTyped(b, "dst", "DSM4")
	b.waitFor("Last and Next in the Destination head", `!!document.querySelector('[data-last="dst"] #next-dst:enabled') && !!document.querySelector('[data-last="dst"] #last-dst:enabled')`)
	b.eval(`document.getElementById('src').focus(); true`)
	realKeyMods(b, "K", "KeyK", 75, modAlt|modShift)
	b.waitFor("Keyboard mode", `document.documentElement.hasAttribute('data-keys-on')`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 2, "y": 2})
}

// composerStrips puts a source and the Protected DSM3 in the boxes, so their routes, level strips and Protect show.
func composerStrips(b *tab) {
	b.eval(`document.getElementById('clear-all').click(); true`)
	pickBoth(b)
	b.eval(`document.activeElement?.blur(); true`)
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 2, "y": 2})
}

// headChips names the chips in each box head, for the log.
const headChips = `['src', 'dst', 'lvl'].map((k) => k + ': ' + [...document.querySelectorAll('[data-last="' + k + '"] .sode__last')].map((c) => c.textContent.trim()).join(', ')).join(' | ')`

// setComposerPrefs sets Density and Scale and waits for the kit to apply them.
func setComposerPrefs(b *tab, density, scale string) {
	b.t.Helper()
	for _, p := range [][2]string{{"density", density}, {"scale", scale}} {
		b.eval(`import('./device.js').then((m) => { m.setPref('` + p[0] + `', '` + p[1] + `'); return true; })`)
		b.waitFor(p[0]+" "+p[1], `document.documentElement.dataset.`+p[0]+` === '`+p[1]+`'`)
	}
}

// The composer fits at every size: windows from 700 to 1920 px at Scale 100, 130 and 150 and Density 1, 2 and 3. Where
// a column has no room for a level strip, the strips go under the boxes ("band"). Where the boxes do not fit in a row,
// they stack. The check also looks 1 px each side of each width where the layout changes. So a narrow band of faults
// at the change does not go unseen.
func TestChromeComposerFitsEverySize(t *testing.T) {
	b := startBrowser(t)
	a := composerFitSetup(t, b)
	var widths []int
	for w := 700; w < 1920; w += 40 {
		widths = append(widths, w)
	}
	widths = append(widths, 1920)
	sweep := func(d, s, at string) {
		setComposerPrefs(b, d, s)
		fit := func(w int) composerFit {
			sizeTo(b, w, 1000)
			b.waitFor(fmt.Sprint(w, " px"), fmt.Sprintf(`innerWidth === %d`, w))
			laidOut(b)
			return readComposerFit(b)
		}
		report := func(w int, f composerFit) {
			if len(f.Faults) > 0 {
				t.Errorf("Density %s, Scale %s%s, %d px (%s): %d faults:\n  %s", d, s, at, w, f.Mode, len(f.Faults), strings.Join(f.Faults, "\n  "))
			}
		}
		prev := ""
		for k, w := range widths {
			f := fit(w)
			report(w, f)
			if prev != "" && f.Mode != prev {
				lo, hi := widths[k-1], w
				for hi-lo > 1 {
					mid := (lo + hi) / 2
					if fit(mid).Mode == prev {
						lo = mid
					} else {
						hi = mid
					}
				}
				report(lo, fit(lo))
				report(hi, fit(hi))
				t.Logf("Density %s, Scale %s%s: %s up to %d px, %s from %d px", d, s, at, prev, lo, f.Mode, hi)
				fit(w)
			}
			prev = f.Mode
		}
	}
	for _, st := range []struct {
		name string
		set  func(b *tab)
	}{{"strips", composerStrips}, {"heads", composerHeads}, {"two routers", func(b *tab) {
		// A second router puts a router button under each box, on the line of Show all where both fit.
		simB := startSim(t)
		if err := a.commit(func(c *config.Config) error {
			rc := c.DefaultRouter()
			rc.UID, rc.Prefix, rc.Title, rc.Address = "", "B", "Router B", simB
			c.Routers = append(c.Routers, rc)
			return nil
		}, commitOpts{}); err != nil {
			t.Fatal(err)
		}
		b.waitFor("the router buttons", `!!document.getElementById('dst-router').offsetParent && !!document.getElementById('src-router').offsetParent`)
		composerStrips(b)
	}}} {
		st.set(b)
		t.Logf("%s: %v", st.name, b.eval(headChips))
		for _, d := range []string{"1", "2", "3"} {
			for _, s := range []string{"100", "130", "150"} {
				sweep(d, s, ", "+st.name)
			}
		}
	}
	// Destination before Source moves the boxes and the strips, so a sample of the sizes is checked flipped too.
	composerStrips(b)
	b.eval(`document.getElementById('flip').click(); true`)
	b.waitFor("flipped", `document.documentElement.hasAttribute('data-flip')`)
	sweep("2", "130", ", strips, flipped")
	sweep("3", "100", ", strips, flipped")
	// A page that has made no take has empty slots, and the boxes stand where they do with chips. Here the chips are
	// taken out of the page, at a sample of the sizes.
	b.eval(`document.getElementById('flip').click(); true`)
	b.waitFor("not flipped", `!document.documentElement.hasAttribute('data-flip')`)
	for _, d := range []string{"1", "2", "3"} {
		for _, s := range []string{"100", "150"} {
			setComposerPrefs(b, d, s)
			for _, w := range []int{700, 900, 1100, 1340, 1920} {
				sizeTo(b, w, 1000)
				b.waitFor(fmt.Sprint(w, " px"), fmt.Sprintf(`innerWidth === %d`, w))
				laidOut(b)
				tops := `['src', 'dst', 'lvl'].map((id) => Math.round(document.getElementById(id).getBoundingClientRect().top)).join()`
				was := b.eval(tops)
				b.eval(`document.querySelectorAll('[data-last]').forEach((e) => e.replaceChildren()); true`)
				laidOut(b)
				if got := b.eval(tops); got != was {
					t.Errorf("Density %s, Scale %s, %d px: with no chips the boxes are at %v, with chips at %v", d, s, w, got, was)
				}
				if f := readComposerFit(b); len(f.Faults) > 0 {
					t.Errorf("Density %s, Scale %s, no chips, %d px (%s): %d faults:\n  %s", d, s, w, f.Mode, len(f.Faults), strings.Join(f.Faults, "\n  "))
				}
			}
		}
	}
	b.check()
}
