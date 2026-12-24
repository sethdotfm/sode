package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// Overflow sweeps: each page family at a size that strains it, with no cut, overflowing or lost text or control.
// noClip checks the elements a test names; these checks take every shown element on the page.

// overflowJS lists each fault on the page as it shows now. An element counts when it has its own text or is a
// control. Its text must not pass its box sideways, end in an ellipsis, or pass an ancestor that clips. A control must
// not pass the window sideways unless a scroll box holds it. The page must not scroll sideways (WCAG 1.4.10). A scroll
// box scrolls only on the axes of its big scroll bar (bigscroll.js SCROLLERS, data-bigscroll). Past that, it cuts:
// a sideways bar can take the height of the row that it scrolls. The walk up the tree stops at the first scroll box,
// since a person can scroll to what is past it. With cutOK, a label that the kit cuts with an ellipsis is no fault
// while half of its text shows. That is the kit's rule for long text (llms.txt), for a narrow window.
const overflowJS = `((skip, cutOK) => {
	const tol = 0.5, vw = document.documentElement.clientWidth;
	const name = (e) => e.tagName.toLowerCase() + (e.id ? '#' + e.id : '') + [...e.classList].slice(0, 3).map((c) => '.' + c).join('')
		+ ' "' + (e.textContent || e.getAttribute('aria-label') || '').trim().replace(/\s+/g, ' ').slice(0, 24) + '"';
	const pad = (e) => {
		const r = e.getBoundingClientRect(), c = getComputedStyle(e);
		const n = (p) => parseFloat(c[p]) || 0;
		return { l: r.left + n('borderLeftWidth'), r: r.right - n('borderRightWidth'), t: r.top + n('borderTopWidth'), b: r.bottom - n('borderBottomWidth') };
	};
	const scrolls = (v) => v === 'auto' || v === 'scroll';
	// The kit's long-text rule: a label ends in an ellipsis and its tip (tooltip.js cutOff) gives it whole.
	const kitCut = (e) => cutOK && getComputedStyle(e).textOverflow === 'ellipsis' && e.clientWidth * 2 >= e.scrollWidth;
	const isScroller = (c) => scrolls(c.overflowX) || scrolls(c.overflowY);
	const shown = (e) => e.getClientRects().length && e.checkVisibility({ visibilityProperty: true });
	const ctl = 'button, a[href], input:not([type=hidden]), select, textarea, [role=button], [role=tab], [role=menuitem], [role=checkbox], [role=switch]';
	const out = [];
	// The Lock chip floats over a panel page (lock.css), so the header must clear it.
	const chip = [...document.querySelectorAll('.sode-lock__who')].find((c) => shown(c) && getComputedStyle(c).position === 'fixed');
	const k = chip?.getBoundingClientRect();
	// The page's own sideways scroll, named by the outermost elements past the window's right edge.
	if (document.documentElement.scrollWidth > vw + tol) {
		const past = [];
		for (const e of document.body.querySelectorAll('*')) {
			if (e.closest(skip) || !shown(e) || e.getBoundingClientRect().right <= vw + tol) continue;
			if (past.some((p) => p.contains(e))) continue;
			let inScroll = false;
			for (let a = e.parentElement; a && a !== document.body; a = a.parentElement) if (scrolls(getComputedStyle(a).overflowX)) inScroll = true;
			if (!inScroll) past.push(e);
		}
		out.push('the page scrolls sideways, ' + document.documentElement.scrollWidth + ' in ' + vw + ', past the edge: ' + past.slice(0, 6).map(name).join(', '));
	}
	for (const e of document.body.querySelectorAll('*')) {
		if (e.closest(skip)) continue;
		const own = [...e.childNodes].filter((n) => n.nodeType === 3 && n.textContent.trim());
		const isCtl = e.matches(ctl);
		const c = getComputedStyle(e);
		const scroller = isScroller(c);
		if (!own.length && !isCtl && !scroller) continue;
		if (!shown(e)) continue;
		const r = e.getBoundingClientRect();
		if (r.width === 0 && r.height === 0) continue;
		if (scroller) {
			const axis = e.dataset.bigscroll || '';
			if (e.scrollWidth > e.clientWidth + 1 && !axis.includes('x')) out.push(name(e) + ': scrolls sideways with no big scroll bar, ' + e.scrollWidth + ' in ' + e.clientWidth);
			if (e.scrollHeight > e.clientHeight + 1 && !axis.includes('y')) out.push(name(e) + ': cut top to bottom, ' + e.scrollHeight + ' in ' + e.clientHeight);
		}
		if (!own.length && !isCtl) continue;
		const field = e.matches('input, select, textarea') || kitCut(e);
		if (!field && !scroller && c.display !== 'inline' && c.overflowX !== 'visible' && e.scrollWidth > e.clientWidth + 1)
			out.push(name(e) + ': content ' + e.scrollWidth + ' wide in ' + e.clientWidth);
		if (!field && c.textOverflow === 'ellipsis' && e.scrollWidth > e.clientWidth) out.push(name(e) + ': cut with an ellipsis');
		const boxes = [];
		if (!field && !scroller && c.display !== 'inline' && c.overflowX !== 'visible') boxes.push([e, pad(e)]);
		let xScroll = false;
		for (let a = e.parentElement; a && a !== document.body; a = a.parentElement) {
			const s = getComputedStyle(a);
			if (scrolls(s.overflowX)) xScroll = true;
			if (isScroller(s)) break;
			if (s.overflowX !== 'visible' || s.overflowY !== 'visible') boxes.push([a, pad(a)]);
		}
		for (let a = e.parentElement; !xScroll && a && a !== document.body; a = a.parentElement) if (scrolls(getComputedStyle(a).overflowX)) xScroll = true;
		const lines = [];
		for (const n of own) {
			const rg = document.createRange();
			rg.selectNodeContents(n);
			lines.push(...[...rg.getClientRects()].filter((q) => q.width > 0));
		}
		if (isCtl) lines.push(r);
		const bad = new Set();
		for (const q of lines) for (const [a, p] of boxes) {
			if ((q === r && a === e) || kitCut(a)) continue;
			const m = (q.top + q.bottom) / 2;
			if (q.left < p.l - tol || q.right > p.r + tol || m < p.t || m > p.b) bad.add('past ' + name(a));
		}
		if (k && !chip.contains(e) && !e.contains(chip) && r.left < k.right - tol && r.right > k.left + tol && r.top < k.bottom - tol && r.bottom > k.top + tol)
			bad.add('under the Lock chip');
		if (isCtl && !xScroll && (r.left < -tol || r.right > vw + tol)) bad.add('off the window ' + r.left.toFixed(0) + '..' + r.right.toFixed(0) + ' of ' + vw);
		for (const w of bad) out.push(name(e) + ': ' + w);
	}
	return out;
})`

// overflowSkip is what the sweeps leave out. Text for screen readers only is not shown. The Grid panel's grid scrolls
// on both axes by design, and it has its own checks. The Settings file path is cut at its start by design, so the
// file name shows. Drawings and code have no words.
const overflowSkip = `.bl-sr-only, .sode-gridpanel__frame, #settings-path code, svg, script, style, template`

// actionsJS is the name of every shown control, for a check that no action goes away at a small size.
const actionsJS = `((skip) => {
	const ctl = 'button, a[href], input:not([type=hidden]), select, textarea, [role=button], [role=tab], [role=menuitem]';
	const out = [];
	for (const e of document.body.querySelectorAll(ctl)) {
		if (e.closest(skip)) continue;
		if (!e.getClientRects().length || !e.checkVisibility({ visibilityProperty: true })) continue;
		const n = e.id || e.getAttribute('aria-label') || (e.textContent || '').trim().replace(/\s+/g, ' ').slice(0, 40);
		if (n) out.push(n);
	}
	return [...new Set(out)];
})`

// laidOut waits for the fonts and two frames, so a size or pref change has laid out.
func laidOut(b *tab) {
	b.eval(`document.fonts.ready.then(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true)))))`)
}

func overflowFaults(b *tab, cutOK bool) []string {
	b.t.Helper()
	raw, _ := json.Marshal(b.eval(overflowJS + "(`" + overflowSkip + "`, " + fmt.Sprint(cutOK) + ")"))
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		b.t.Fatalf("overflow faults: %v", err)
	}
	return out
}

func shownActions(b *tab) []string {
	b.t.Helper()
	raw, _ := json.Marshal(b.eval(actionsJS + "(`" + overflowSkip + "`)"))
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		b.t.Fatalf("shown actions: %v", err)
	}
	return out
}

// overflowPage is one page family and the expression that says it is ready.
type overflowPage struct {
	name, url, ready string
	then             func(b *tab) // brings the page to the state to check, or nil
}

// mainReady is the main page with every level pick and the two takes in History.
const mainReady = `document.documentElement.dataset.conn === 'up' && document.querySelectorAll('#lvl-pick > button').length === 17 && document.querySelectorAll('#history .sode__hist-actions').length >= 2`

// overflowSetup starts a simulator and an app with prefs, and signs Ana in. It makes two takes for History, a Buttons
// panel and a Grid panel. It gives the server URL and the page families.
func overflowSetup(t *testing.T, b *tab, prefs func(c *config.Config)) (string, []overflowPage) {
	t.Helper()
	// DSM3 (0-based 4) has another system's Protect, so its badge shows beside the level strips.
	sim := startSim(t, "SIM_PROTECTS=4:1:99")
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		prefs(c)
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Desk buttons","acts":"public","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"take"}],"settings":{"mode":"take"}}`, simDst, simSrc))
	grid := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","settings":{"mode":"take","levels":[1,2]}}`)
	for _, r := range [][2]int{{simSrc, simDst}, {5, 3}} {
		if rec := apiPost(a, "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":%d,"dst":%d,"levels":[1]}]}`, r[0], r[1]), nil); rec.Code != 200 {
			t.Fatalf("take %v: %d %s", r, rec.Code, rec.Body)
		}
	}
	b.open(srv.URL + "/panels/editor?new")
	signInOnPad(b)
	b.waitFor("signed in", `!document.documentElement.dataset.sodeLock && !!document.getElementById('ed-save')`)
	return srv.URL, []overflowPage{
		{"main page and History", "/", mainReady, nil},
		{"main page with routes and a Protect", "/", mainReady, pickBoth},
		{"Settings", "/#settings", `document.documentElement.dataset.view === 'settings' && document.getElementById('account-login').hidden`, nil},
		{"Communication Log", "/log", `document.querySelectorAll('.sode-log tbody tr, .sode-log__row').length > 0`, nil},
		{"panels page", "/panels", `!!document.getElementById('panels-new') && !!document.querySelector('.sode-ov__item')`, nil},
		{"public directory", "/panels/public", `document.querySelectorAll('.sode-pub__tile').length === 1`, nil},
		{"Buttons panel", "/panels/" + buttons + "?instance=Desk", `document.title === 'Desk buttons' && document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`, nil},
		{"Grid panel", "/panels/" + grid + "?instance=Desk", `document.title === 'Studio grid' && !!` + gridXp(3, 3), nil},
	}
}

// pickBoth puts a source and the Protected DSM3 in their boxes, so the routes, level strips and Protect badge under
// them show.
func pickBoth(b *tab) {
	pick := func(id, text string) {
		b.waitFor(id+" match list", `(() => { const t = document.getElementById('`+id+`'); t.focus(); t.value = '`+text+`'; t.dispatchEvent(new Event('input', { bubbles: true })); return !!document.getElementById('`+id+`-opt-0'); })()`)
		b.eval(`document.getElementById('` + id + `').dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', code: 'Tab', bubbles: true, cancelable: true })); true`)
		b.waitFor(id+" picked", `document.activeElement.id !== '`+id+`'`)
	}
	pick("src", simSrcName)
	pick("dst", "DSM3")
	b.waitFor("routes under both boxes and the Protect", `!!document.querySelector('#src-under .sode__bar') && !!document.querySelector('#dst-under .sode__hold')`)
}

func openOverflowPage(b *tab, base string, p overflowPage) {
	b.t.Helper()
	b.open(base + p.url)
	b.waitFor(p.name, `!document.documentElement.dataset.sodeLock && `+p.ready)
	if p.then != nil {
		p.then(b)
	}
	laidOut(b)
}

func reportFaults(t *testing.T, b *tab, at string, cutOK bool) {
	t.Helper()
	if n := len(shownActions(b)); n < 3 {
		t.Errorf("%s: only %d controls show, so the sweep checks next to nothing", at, n)
	}
	if f := overflowFaults(b, cutOK); len(f) > 0 {
		b.shot("overflow")
		t.Errorf("%s: %d cut or overflowing:\n  %s", at, len(f), strings.Join(f, "\n  "))
	}
}

// At Density 3, at 1920x1080 and at 3840x2160, every page family shows its words and controls whole.
func TestChromeOverflowDensity3(t *testing.T) {
	b := startBrowser(t)
	const root = `document.documentElement`
	base, pages := overflowSetup(t, b, func(c *config.Config) { c.DeviceDefaults.Density = "3" })
	for _, p := range pages {
		for _, s := range [][2]int{{1920, 1080}, {3840, 2160}} {
			sizeTo(b, s[0], s[1])
			openOverflowPage(b, base, p)
			b.waitFor(p.name+" at Density 3", root+`.dataset.density === '3'`)
			reportFaults(t, b, fmt.Sprintf("%s at Density 3, %dx%d", p.name, s[0], s[1]), false)
		}
	}
	b.check()
}

// stackHides holds the controls that go by design when the main page stacks its boxes (desktop.css). The arrow flips
// Source and Destination, but one column has no order to flip. "Destination before source" in Settings stays.
var stackHides = map[string]bool{"flip": true}

// At 320 px wide and Scale 150 on the desktop layout, every page family reflows (WCAG 1.4.10). No word or control is
// cut or past the window. Each control that shows at 1440 px also shows here.
func TestChromeOverflowNarrowScale150(t *testing.T) {
	b := startBrowser(t)
	const root = `document.documentElement`
	base, pages := overflowSetup(t, b, func(c *config.Config) { c.DeviceDefaults.Scale = "150" })
	for _, p := range pages {
		sizeTo(b, 1440, 900)
		openOverflowPage(b, base, p)
		wide := shownActions(b)
		sizeTo(b, 320, 800)
		b.waitFor(p.name+" at 320 px, Scale 150, desktop layout", fmt.Sprintf(`innerWidth === 320 && %s.dataset.layout === 'desktop' && Math.abs(parseFloat(getComputedStyle(%s).fontSize) - 24) < 0.05`, root, root))
		laidOut(b)
		reportFaults(t, b, p.name+" at 320 px, Scale 150", true)
		// The Grid's frame is out of the sweep (overflowSkip), so it is checked here: the stacked deck leaves it room.
		if p.name == "Grid panel" {
			if h := b.eval(`document.querySelector('.sode-gridpanel__frame').clientHeight`); h.(float64) < 200 {
				t.Errorf("Grid panel at 320 px, Scale 150: the grid is %v px high, want room for a few rows", h)
			}
		}
		narrow := map[string]bool{}
		for _, n := range shownActions(b) {
			narrow[n] = true
		}
		var gone []string
		for _, n := range wide {
			if !narrow[n] && !stackHides[n] {
				gone = append(gone, n)
			}
		}
		if len(gone) > 0 {
			t.Errorf("%s at 320 px, Scale 150: shown at 1440 px but not here: %s", p.name, strings.Join(gone, ", "))
		}
	}
	b.check()
}
