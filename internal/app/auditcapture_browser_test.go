package app

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// Audit capture: PNGs of every page and state for a UI design review (audit/rubric.md). Each state also gets its
// accessibility tree and Tab order in .a11y/NNN.json, and the measures of what a person sees in .a11y/NNN.measures
// (auditMeasure). It runs only with SODE_AUDIT_DIR set: the browser shards skip
// it, and the audit-shots job in ci.yml runs it on pushes. Each group has its own browser, simulators and number block.
// A group that stops early renumbers nothing, and the index still lists what it reached. TestChromeAuditCompare (below) compares two such directories.
//
// Two runs on the same code must give the same files. auditInit seeds Math.random (the churning letter) and stops
// animations, transitions and the caret. Its norm puts fixed clock times, dates, ages, ports and keys in the shown
// text during each capture.

// The desktop window of the capture.
const auditW, auditH = 1440, 900

type auditRow struct{ File, Page, State, View, Theme, How, Errs, A11y string }

type auditFrag struct {
	Block  int
	Group  string
	Rows   []auditRow
	Misses []string
	Done   bool
}

// auditState is one .a11y/NNN.json: the tree and Tab order of one state, shared by its light and dark shots.
type auditState struct {
	Key        string   `json:"key"` // page|state|viewport, the same across runs
	Shots      []string `json:"shots"`
	Tree       *axNode  `json:"tree"`
	Tab        []string `json:"tab"`
	TabSkipped string   `json:"tabSkipped,omitempty"`
}

type axNode struct {
	Role   string    `json:"role"`
	Name   string    `json:"name,omitempty"`
	Value  string    `json:"value,omitempty"`
	States []string  `json:"states,omitempty"`
	Kids   []*axNode `json:"kids,omitempty"`
}

type audit struct {
	t      *testing.T
	b      *tab
	dir    string
	frag   auditFrag
	n      int
	w, h   int
	errs   int
	lockOK bool
	last   string
	// keep names why this state gets no Tab walk; snap clears it.
	keep  string
	ports map[string]string
	ids   map[string]string
	// theme is the script that sets a theme. The Docs have no device.js, so their group replaces it.
	theme func(th string) string
	nSim  int
	nSrv  int
}

func auditDir(t *testing.T) string {
	dir := os.Getenv("SODE_AUDIT_DIR")
	if dir == "" {
		t.Skip("audit capture runs only with SODE_AUDIT_DIR set")
	}
	if err := os.MkdirAll(filepath.Join(dir, ".a11y"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runAudit(t *testing.T, dir string, block int, group string, fn func(au *audit)) {
	t.Run(group, func(st *testing.T) {
		au := &audit{t: st, dir: dir, frag: auditFrag{Block: block, Group: group}, ports: map[string]string{"1": "1"}, ids: map[string]string{}, theme: auditTheme}
		old, _ := filepath.Glob(filepath.Join(dir, fmt.Sprintf("%d??-*.png", block/100)))
		a11y, _ := filepath.Glob(filepath.Join(dir, ".a11y", fmt.Sprintf("%d??.json", block/100)))
		measures, _ := filepath.Glob(filepath.Join(dir, ".a11y", fmt.Sprintf("%d??.measures", block/100)))
		for _, f := range append(append(old, a11y...), measures...) {
			_ = os.Remove(f)
		}
		defer au.save()
		fn(au)
		au.frag.Done = true
	})
}

func (au *audit) save() {
	if !au.frag.Done {
		au.frag.Misses = append(au.frag.Misses, fmt.Sprintf("group %s stopped after %q (a hard wait failed, see the test log); its later states were not captured", au.frag.Group, au.last))
	}
	data, _ := json.MarshalIndent(au.frag, "", "  ")
	_ = os.WriteFile(filepath.Join(au.dir, fmt.Sprintf(".audit-%d.json", au.frag.Block)), data, 0o644)
}

// The ports change on each run, so the shown text gets fixed ones in start order. Simulators get 8910 and up, and
// Sode's servers get 8080 and up.
func (au *audit) port(addr string, base int, n *int) {
	p := addr[strings.LastIndexByte(addr, ':')+1:]
	if au.ports[p] == "" {
		au.ports[p] = strconv.Itoa(base + *n)
		*n++
	}
}

func (au *audit) sim(env ...string) string {
	a := startSim(au.t, env...)
	au.port(a, 8910, &au.nSim)
	return a
}

func (au *audit) simStoppable(env ...string) (string, func()) {
	a, stop := startSimStoppable(au.t, env...)
	au.port(a, 8910, &au.nSim)
	return a, stop
}

func (au *audit) serve(a *App) *httptest.Server {
	s := seamServer(au.t, a)
	au.port(s.URL, 8080, &au.nSrv)
	return s
}

// auditInit runs in each new document. The seed makes the churning letter and every other Math.random the same
// on each run. The style sheet is adopted, so it is not in the DOM or the accessibility tree.
const auditInit = `(() => {
	let seed = 0x2545f491;
	Math.random = () => {
		seed = (seed + 0x6d2b79f5) | 0;
		let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
		t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
	const css = new CSSStyleSheet();
	css.replaceSync('*, *::before, *::after { transition-duration: 0s !important; transition-delay: 0s !important; animation-duration: 0s !important; animation-delay: 0s !important; animation-iteration-count: 1 !important; caret-color: transparent !important; scroll-behavior: auto !important; }');
	document.adoptedStyleSheets = [...document.adoptedStyleSheets, css];
	const A = { map: { ports: {}, ids: {} }, undo: [] };
	// A time is followed by no digit and by no ":" with a digit, so "22:54: no record" is a time.
	const rules = [
		[/(?<![\d.])(127\.0\.0\.1|localhost|\[::1\]):(\d{1,5})(?!\d)/g, (m, h, p) => h + ':' + (A.map.ports[p] || 'PORT')],
		[/\bp-[0-9a-f]{8}\b/g, (m) => A.map.ids[m] || 'p-00000000'],
		[/\b(sode_|key=|setup=)[A-Za-z0-9_-]{8,}/g, '$1KEY'],
		[/\b(install=)[0-9a-f]{8,}/g, '$1UID'],
		[/\/(?:private\/)?(?:var\/folders|tmp)\/[^\s"]*\/([^/\s"]+)/g, '/data/$1'],
		[/\b\d{4}-\d{2}-\d{2}/g, '2026-01-01'],
		[/\b\d{1,2}:\d{2}(?= left\b)/g, '2:00'],
		[/(?<![\d.:])\d{1,2}:\d{2}:\d{2}(?!\d|:\d)/g, '12:00:00'],
		[/(?<![\d.:])\d{1,2}:\d{2}(?!\d|:\d)/g, '12:00'],
		[/(12:00:00)\.\d+/g, '$1.000'],
		[/(12:00(?::00)?)\s?[AP]M\b/g, '$1 PM'],
		[/(?<![\d-])\d{2}-\d{2}(?= 12:00)/g, '01-01'],
		[/\b(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) \d{1,2}\b/g, 'Jan 1'],
		[/\b(up|seen|Changed|in|more than) \d+ (h|min|s)( \d+ (min|s))?\b/g, '$1 1 min'],
		[/(?<![\w.])\d+ (h|min|s)( \d+ (min|s))?(?= ago\b)/g, '1 min'],
		[/\b(in|last|held) \d+(?:\.\d+)? ms\b/g, '$1 1 ms'],
		[/\b\d+(?:\.\d+)?%(?= up| of the time)/g, '99.9%'],
		[/\b\d+(?= in the log\b)/g, '100'],
	];
	const fix = (s) => rules.reduce((x, [re, to]) => x.replace(re, to), s);
	A.text = (s) => fix(String(s || '').replace(/\s+/g, ' ').trim());
	// The page can draw again between norm and a read of the tree, so the reader fixes the tree's strings too.
	A.fixAll = (list) => list.map(fix);
	A.norm = (map) => {
		A.restore();
		A.map = map;
		const set = (node, key, v) => {
			const nv = fix(v);
			if (nv === v) return null;
			A.undo.push([node, key, v]);
			return nv;
		};
		const texts = (root) => {
			if (root.nodeType === Node.TEXT_NODE) {
				const v = set(root, 'data', root.data);
				if (v !== null) root.data = v;
				return;
			}
			const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
			for (let n = w.nextNode(); n; n = w.nextNode()) {
				const v = set(n, 'data', n.data);
				if (v !== null) n.data = v;
			}
		};
		texts(document.documentElement);
		// A countdown or clock can draw again before the capture. The observer runs before the next paint.
		A.obs = new MutationObserver((recs) => {
			for (const r of recs) {
				if (r.type === 'characterData') texts(r.target);
				else for (const n of r.addedNodes) texts(n);
			}
		});
		A.obs.observe(document.documentElement, { subtree: true, childList: true, characterData: true });
		const attrs = ['aria-label', 'title', 'data-sode-tip', 'placeholder'];
		for (const e of document.querySelectorAll(attrs.map((a) => '[' + a + ']').join(',')))
			for (const a of attrs) {
				if (!e.hasAttribute(a)) continue;
				const v = set(e, '@' + a, e.getAttribute(a));
				if (v !== null) e.setAttribute(a, v);
			}
		for (const i of document.querySelectorAll('input:not([type=password]):not([type=file]), textarea')) {
			const v = set(i, 'value', i.value);
			if (v !== null) i.value = v;
		}
		// A QR code holds a random key and install UID.
		for (const q of document.querySelectorAll('.sode__qr')) {
			A.undo.push([q, '@style', q.getAttribute('style')]);
			q.style.visibility = 'hidden';
		}
		return true;
	};
	A.restore = () => {
		A.obs?.disconnect();
		A.obs = null;
		// The newest entry of a node holds the page's own latest text.
		const done = new Map();
		for (const [n, k, v] of A.undo.reverse()) {
			if (done.get(n)?.has(k)) continue;
			done.set(n, (done.get(n) || new Set()).add(k));
			if (k[0] !== '@') n[k] = v;
			else if (v === null) n.removeAttribute(k.slice(1));
			else n.setAttribute(k.slice(1), v);
		}
		A.undo = [];
		return true;
	};
	const shown = (m) => !m.hidden && m.getClientRects().length > 0 && m.getBoundingClientRect().height > 0 && getComputedStyle(m).visibility !== 'hidden';
	A.tabRisk = () => {
		const a = document.activeElement;
		const box = a && (a.tagName === 'TEXTAREA' || (a.tagName === 'INPUT' && !['checkbox', 'radio', 'button', 'submit', 'range', 'color'].includes(a.type)));
		if (box && a.value) return 'text in the focused box, where Tab takes a match';
		const open = [...document.querySelectorAll('[role="menu"], [id$="-menu"], #m-matches, body > .sode__tip, .sode-ed__menu')].find(shown);
		if (open) return 'an open menu, match list or tip (' + (open.id || open.className) + '), which Tab closes or moves';
		return '';
	};
	const ROLE = { A: 'link', BUTTON: 'button', SELECT: 'combobox', TEXTAREA: 'textbox', SUMMARY: 'button' };
	const INPUT = { checkbox: 'checkbox', radio: 'radio', range: 'slider', number: 'spinbutton', search: 'searchbox', button: 'button', submit: 'button', color: 'color' };
	const describe = (e) => {
		const role = e.getAttribute('role') || ROLE[e.tagName] || (e.tagName === 'INPUT' ? INPUT[e.type] || 'textbox' : e.tagName.toLowerCase());
		const by = (e.getAttribute('aria-labelledby') || '').split(/\s+/).map((id) => document.getElementById(id)?.textContent || '').join(' ');
		const own = ['INPUT', 'SELECT', 'TEXTAREA'].includes(e.tagName) ? '' : e.textContent;
		const name = A.text(e.getAttribute('aria-label') || by.trim() || e.labels?.[0]?.textContent || own || e.title || e.placeholder || '');
		return role + ' "' + name.slice(0, 80) + '"';
	};
	// The shield is a box that a real mouse press focuses after the walk. Then the next script focus is not
	// :focus-visible, as before the walk, and shows no focus tip. Its events stop here, before the page's own
	// listeners (this script runs first).
	for (const ty of ['pointerdown', 'pointerup', 'mousedown', 'mouseup', 'click', 'focus', 'blur', 'focusin', 'focusout', 'pointerover', 'pointerout', 'pointerenter', 'pointerleave', 'mouseover', 'mouseout', 'pointermove', 'mousemove'])
		window.addEventListener(ty, (e) => A.shield && e.target === A.shield && e.stopImmediatePropagation(), true);
	const scrollers = () => [...document.querySelectorAll('*')].filter((e) => e.scrollHeight > e.clientHeight || e.scrollWidth > e.clientWidth);
	const host = () => document.querySelector('dialog:modal') || document.body;
	A.tabStart = () => {
		const f = document.activeElement;
		A.saved = { sc: scrollers().map((e) => [e, e.scrollTop, e.scrollLeft]), x: scrollX, y: scrollY, focus: f, visible: !!f?.matches(':focus-visible') };
		A.seen = new WeakSet();
		A.skips = [];
		const s = document.createElement('span');
		s.tabIndex = -1;
		host().prepend(s);
		s.focus({ preventScroll: true });
		A.starter = s;
		return document.activeElement === s;
	};
	A.tabStep = () => {
		const e = document.activeElement;
		if (!e || e === document.body || e === A.starter) return '';
		if (A.seen.has(e)) return null;
		A.seen.add(e);
		if (A.skips.includes(e)) return 'skip';
		// A windowed list draws rows as the focus moves, so the count of its stops changes from run to run. Its rows
		// are one stop, and Tab goes on after the list.
		const row = e.closest('li[data-id]');
		if (row) {
			const list = row.parentElement;
			const s = document.createElement('span');
			s.tabIndex = 0;
			list.after(s);
			A.skips.push(s);
			s.focus({ preventScroll: true });
			return 'list "' + A.text(list.getAttribute('aria-label') || list.id) + '" rows';
		}
		return describe(e);
	};
	// tabEnd gives true when the caller must press the shield at (2, 2) and then call tabBack.
	A.tabEnd = () => {
		A.starter?.remove();
		for (const x of A.skips) x.remove();
		document.activeElement?.blur?.();
		if (A.saved.visible) return A.tabBack() && false;
		const b = document.createElement('div');
		b.tabIndex = -1;
		b.style.cssText = 'position: fixed; left: 0; top: 0; width: 4px; height: 4px; opacity: 0; z-index: 2147483647; margin: 0; padding: 0; border: 0';
		A.shield = b;
		host().append(b);
		return true;
	};
	A.tabBack = () => {
		A.shield?.remove();
		A.shield = null;
		const s = A.saved;
		if (s.focus && s.focus !== document.body && s.focus.isConnected) s.focus.focus({ preventScroll: true });
		else document.activeElement?.blur?.();
		scrollTo(s.x, s.y);
		for (const [e, t, l] of s.sc) {
			e.scrollTop = t;
			e.scrollLeft = l;
		}
		return true;
	};
	window.__audit = A;
})()`

// start opens the group's browser. mouse gives Chrome a mouse (hover: hover), as a desktop user has.
func (au *audit) start(mouse bool) {
	if mouse {
		au.b = startBrowser(au.t, mouseFlags...)
	} else {
		au.b = startBrowser(au.t)
	}
	// Reduced motion: section jumps scroll at once and dialogs open without a half-drawn frame.
	au.b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	// The time zone and language of the machine must not show in the shots.
	au.b.call("Emulation.setTimezoneOverride", map[string]any{"timezoneId": "UTC"})
	au.b.call("Emulation.setLocaleOverride", map[string]any{"locale": "en-US"})
	au.b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": auditInit})
	au.b.call("Accessibility.enable", nil)
	au.desk()
}

func (au *audit) desk() { au.size(auditW, auditH, false) }

func auditTheme(th string) string {
	return `import('./device.js').then((m) => { m.setPref('theme', '` + th + `'); return true; })`
}

func (au *audit) size(w, h int, phone bool) {
	au.w, au.h = w, h
	au.b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": phone})
	au.b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": phone, "maxTouchPoints": 5})
	if v, _ := au.b.evalTry(`location.href`); v != nil && v != "about:blank" {
		au.wait(fmt.Sprintf("a %dx%d window", w, h), fmt.Sprintf(`innerWidth === %d`, w))
	}
}

func (au *audit) miss(msg string) {
	au.frag.Misses = append(au.frag.Misses, au.frag.Group+", "+au.last+": "+msg)
}

// wait is waitFor that records a miss instead of failing the group.
func (au *audit) wait(what, expr string) bool {
	var last string
	for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); time.Sleep(60 * time.Millisecond) {
		v, exc := au.b.evalTry(expr)
		if exc == "" && truthy(v) {
			return true
		}
		last = exc
	}
	if last != "" {
		au.miss("timed out waiting for " + what + " (" + firstLine(last) + ")")
	} else {
		au.miss("timed out waiting for " + what)
	}
	return false
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func (au *audit) js(expr string) any {
	v, exc := au.b.evalTry(expr)
	if exc != "" {
		au.miss("script failed: " + firstLine(exc))
	}
	return v
}

// unfocus is for a state where a box gets or loses the focus at a time that changes from run to run.
func (au *audit) unfocus() {
	au.sleep(300)
	au.js(`document.activeElement?.blur(); true`)
}

func (au *audit) sleep(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

func (au *audit) open(url, ready string) bool {
	au.last = "open " + url
	au.b.open(url)
	au.sleep(150)
	return au.wait("the page at "+url, `document.readyState === 'complete' && `+ready)
}

func (au *audit) pref(name, v string) {
	au.js(`import('./device.js').then((m) => { m.setPref('` + name + `', '` + v + `'); return true; })`)
}

const auditLocked = `(document.documentElement.hasAttribute('data-sode-lock') || !!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent)`

// settle waits for the fonts, two frames and the end of every finite animation. Each wait has a cap. A frame
// never comes while Chrome does not draw the page, and an evaluate with no answer stops the group.
const auditSettle = `(async () => {
	const cap = (p, ms) => Promise.race([p, new Promise((r) => setTimeout(r, ms))]);
	await cap(document.fonts.ready, 3000);
	const frame = () => cap(new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))), 500);
	await frame();
	const end = performance.now() + 1500;
	const busy = () => document.getAnimations().some((a) => a.playState === 'running' && a.effect?.getComputedTiming().iterations !== Infinity);
	while (performance.now() < end && busy()) await new Promise((r) => setTimeout(r, 50));
	await frame();
	return true;
})()`

func (au *audit) snap(page, state, how string, themes ...string) {
	au.shoot(page, state, how, false, themes)
}

// snapFull shoots the whole page. A page that does not scroll gets no shot, since its plain shot is the same.
func (au *audit) snapFull(page, state, how string, themes ...string) {
	au.shoot(page, state, how, true, themes)
}

// noTab is snap for a state that a Tab walk would change (a hover tip, a drag); why goes into the a11y file.
func (au *audit) noTab(why, page, state, how string, themes ...string) {
	au.keep = why
	au.shoot(page, state, how, false, themes)
}

func (au *audit) shoot(page, state, how string, full bool, themes []string) {
	keep := au.keep
	au.keep = ""
	au.last = page + " " + state
	if len(themes) == 0 {
		themes = []string{"light", "dark"}
	}
	if !au.lockOK {
		if v, _ := au.b.evalTry(auditLocked); v == true {
			au.miss("the lock screen shows instead; not captured")
			return
		}
	}
	var clip map[string]any
	if full {
		if clip = au.fullClip(); clip == nil {
			au.t.Logf("%s %s: the page does not scroll, so no full-page shot", page, state)
			return
		}
		how += " (full page)"
	}
	norm, _ := json.Marshal(map[string]any{"ports": au.ports, "ids": au.ids})
	view := fmt.Sprintf("%dx%d", au.w, au.h)
	st := &auditState{Key: page + "|" + state + "|" + view}
	first := len(au.frag.Rows)
	measures := map[string]any{}
	for _, th := range themes {
		au.js(au.theme(th))
		au.wait("theme "+th, `document.documentElement.dataset.theme === '`+th+`'`)
		au.js(auditSettle)
		au.js(`window.__audit?.norm(` + string(norm) + `)`)
		if f := au.capture(page, state, how, th, clip); f != "" {
			st.Shots = append(st.Shots, f)
		}
		measures[th] = au.js(auditMeasure)
		if st.Tree == nil {
			st.Tree = au.axTree()
			au.fixTree(st.Tree)
		}
		au.js(`window.__audit?.restore()`)
	}
	if themes[len(themes)-1] != "light" {
		au.js(au.theme("light"))
		au.wait("theme light", `document.documentElement.dataset.theme === 'light'`)
		au.js(auditSettle)
	}
	if len(st.Shots) == 0 {
		return
	}
	st.Tab, st.TabSkipped = au.tabOrder(keep)
	num := st.Shots[0][:strings.IndexByte(st.Shots[0], '-')]
	data, _ := json.MarshalIndent(st, "", " ")
	if err := os.WriteFile(filepath.Join(au.dir, ".a11y", num+".json"), data, 0o644); err != nil {
		au.miss("write a11y: " + err.Error())
		return
	}
	m, _ := json.MarshalIndent(measures, "", " ")
	if err := os.WriteFile(filepath.Join(au.dir, ".a11y", num+".measures"), m, 0o644); err != nil {
		au.miss("write measures: " + err.Error())
	}
	for i := first; i < len(au.frag.Rows); i++ {
		au.frag.Rows[i].A11y = ".a11y/" + num + ".json"
	}
}

func (au *audit) fullClip() map[string]any {
	d, ok := au.js(`[innerWidth, innerHeight, Math.ceil(Math.max(document.documentElement.scrollHeight, document.body?.scrollHeight || 0))]`).([]any)
	if !ok || len(d) != 3 {
		return nil
	}
	w, h, sh := d[0].(float64), d[1].(float64), d[2].(float64)
	if sh <= h+2 {
		return nil
	}
	return map[string]any{"x": 0, "y": 0, "width": w, "height": min(sh, 16000), "scale": 1}
}

var auditSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

func auditSlug(s string) string {
	s = strings.Trim(auditSlugRe.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 48 {
		s = strings.TrimRight(s[:48], "-")
	}
	return s
}

func (au *audit) capture(page, state, how, theme string, clip map[string]any) string {
	params := map[string]any{"format": "png"}
	if clip != nil {
		params["captureBeyondViewport"] = true
		params["clip"] = clip
	}
	raw, err := au.b.send("Page.captureScreenshot", params)
	if err != "" {
		au.miss("screenshot failed: " + err)
		return ""
	}
	var r struct{ Data []byte }
	_ = json.Unmarshal(raw, &r)
	view := fmt.Sprintf("%dx%d", au.w, au.h)
	name := fmt.Sprintf("%03d-%s-%s-%s-%s.png", au.frag.Block+au.n, auditSlug(page), auditSlug(state), view, theme)
	if au.n >= 99 {
		au.miss("more than 99 shots in this group; numbers run into the next block")
	}
	au.n++
	if e := os.WriteFile(filepath.Join(au.dir, name), r.Data, 0o644); e != nil {
		au.miss("write " + name + ": " + e.Error())
		return ""
	}
	p := au.b.problems()
	var errs string
	if len(p) > au.errs {
		errs = strings.Join(p[au.errs:], " | ")
		au.errs = len(p)
	}
	au.frag.Rows = append(au.frag.Rows, auditRow{File: name, Page: page, State: state, View: view, Theme: theme, How: how, Errs: errs})
	return name
}

// axKeep are the CDP properties that say what a control does or is; the rest are layout facts.
var axKeep = map[string]bool{"disabled": true, "pressed": true, "checked": true, "expanded": true, "focused": true,
	"selected": true, "required": true, "invalid": true, "readonly": true, "modal": true, "focusable": true,
	"level": true, "multiselectable": true, "haspopup": true}

// axTree reads the accessibility tree. Ignored nodes and nameless generic boxes give their children to their parent.
func (au *audit) axTree() *axNode {
	raw, err := au.b.send("Accessibility.getFullAXTree", map[string]any{})
	if err != "" {
		au.miss("accessibility tree: " + err)
		return nil
	}
	type val struct{ Value any }
	var r struct {
		Nodes []struct {
			NodeID     string `json:"nodeId"`
			Ignored    bool
			Role       *val
			Name       *val
			Value      *val
			Properties []struct {
				Name  string
				Value val
			}
			ChildIDs []string `json:"childIds"`
		}
	}
	if e := json.Unmarshal(raw, &r); e != nil || len(r.Nodes) == 0 {
		au.miss("accessibility tree: no nodes")
		return nil
	}
	idx := map[string]int{}
	for i, n := range r.Nodes {
		idx[n.NodeID] = i
	}
	str := func(v *val) string {
		if v == nil || v.Value == nil {
			return ""
		}
		return strings.Join(strings.Fields(fmt.Sprint(v.Value)), " ")
	}
	var walk func(i int) []*axNode
	walk = func(i int) []*axNode {
		n := r.Nodes[i]
		var kids []*axNode
		for _, c := range n.ChildIDs {
			if j, ok := idx[c]; ok {
				kids = append(kids, walk(j)...)
			}
		}
		role := str(n.Role)
		if n.Ignored || role == "InlineTextBox" {
			return kids
		}
		x := &axNode{Role: role, Name: str(n.Name), Value: str(n.Value), Kids: kids}
		for _, p := range n.Properties {
			if !axKeep[p.Name] {
				continue
			}
			switch v := p.Value.Value.(type) {
			case bool:
				if v {
					x.States = append(x.States, p.Name)
				}
			case nil:
			default:
				if s := fmt.Sprint(v); s != "false" && s != "" {
					x.States = append(x.States, p.Name+"="+s)
				}
			}
		}
		sort.Strings(x.States)
		if (role == "generic" || role == "none" || role == "presentation") && x.Name == "" && len(x.States) == 0 {
			return kids
		}
		return []*axNode{x}
	}
	top := walk(0)
	if len(top) == 1 {
		return top[0]
	}
	return &axNode{Role: "RootWebArea", Kids: top}
}

// tabOrder presses Tab from the start of the page (or of a modal dialog). It stops when the focus comes back round,
// leaves the page or makes 200 stops. Then it puts the focus and the scroll back.
func (au *audit) tabOrder(keep string) ([]string, string) {
	if keep != "" {
		return nil, keep
	}
	if v, _ := au.b.evalTry(`window.__audit?.tabRisk()`); v != "" {
		s, _ := v.(string)
		if v == nil {
			s = "the page has no audit script"
		}
		return nil, s
	}
	if v, _ := au.b.evalTry(`window.__audit.tabStart()`); v != true {
		au.js(`window.__audit.tabEnd()`)
		return nil, "no start point for Tab"
	}
	out := []string{}
	for i := 0; i < 200; i++ {
		realKey(au.b, "Tab", "Tab", 9)
		v, _ := au.b.evalTry(`window.__audit.tabStep()`)
		s, ok := v.(string)
		if !ok || s == "" {
			break
		}
		if s != "skip" {
			out = append(out, s)
		}
	}
	if au.js(`window.__audit.tabEnd()`) == true {
		for _, ty := range []string{"mousePressed", "mouseReleased"} {
			au.b.call("Input.dispatchMouseEvent", map[string]any{"type": ty, "x": 2, "y": 2, "button": "left", "buttons": 1, "clickCount": 1})
		}
		au.js(`window.__audit.tabBack()`)
		au.park()
	}
	var left any
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(60 * time.Millisecond) {
		if left, _ = au.b.evalTry(`window.__audit.tabRisk()`); left == "" {
			break
		}
	}
	if left != "" && left != nil {
		au.miss(fmt.Sprintf("the Tab walk left the page changed: %v", left))
	}
	return out, ""
}

// pad signs in on the shown PIN pad. A held Lock hides the name box, and padName skips it.
func (au *audit) pad(name, pin string) bool {
	if !au.wait("the PIN pad", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`) {
		return false
	}
	au.b.padName(name)
	for _, d := range pin {
		au.js(fmt.Sprintf(`document.querySelector('.sode-lock__key[data-key="%c"]').click(); true`, d))
	}
	au.js(`document.querySelector('.sode-lock__key[data-key="enter"]')?.offsetParent && document.querySelector('.sode-lock__key[data-key="enter"]').click(); true`)
	return au.wait("signed in", `!document.documentElement.hasAttribute('data-sode-lock') && !document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
}

// pick types text into a patch box and takes the best match with Tab.
func (au *audit) pick(id, text string) bool {
	q, _ := json.Marshal(text)
	ok := au.wait(id+" lists "+text, `(() => { const t = document.getElementById('`+id+`'); t.focus(); t.value = `+string(q)+`; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('`+id+`-opt-0'); })()`)
	au.js(`document.getElementById('` + id + `').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
	return ok && au.wait(id+" picked", `document.activeElement?.id !== '`+id+`'`)
}

func (au *audit) esc() { realKey(au.b, "Escape", "Escape", 27) }

// park moves the mouse to the window's bottom right, where no control shows a hover look.
func (au *audit) park() {
	au.b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": au.w - 2, "y": au.h - 2})
}

func (au *audit) click(sel string) bool {
	q, _ := json.Marshal(sel)
	if !au.wait(sel+" shown", `!!document.querySelector(`+string(q)+`)?.getClientRects().length`) {
		return false
	}
	au.js(`document.querySelector(` + string(q) + `).click(); true`)
	return true
}

// mouseClick is a real press and release at the middle of the element that expr gives.
func (au *audit) mouseClick(expr string) bool {
	r, ok := au.js(`(() => { const r = (` + expr + `).getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`).([]any)
	if !ok || len(r) != 2 {
		return false
	}
	for _, ty := range []string{"mousePressed", "mouseReleased"} {
		au.b.call("Input.dispatchMouseEvent", map[string]any{"type": ty, "x": r[0], "y": r[1], "button": "left", "buttons": map[bool]int{true: 1}[ty == "mousePressed"], "clickCount": 1})
	}
	return true
}

// tip moves the mouse over the element that expr gives and shoots its tip.
func (au *audit) tip(expr, page, state, how string) {
	au.last = page + " " + state
	if !au.wait("the control with a tip", `!!(`+expr+`)?.getClientRects().length`) {
		return
	}
	au.js(`(` + expr + `).scrollIntoView({block: 'center'}); true`)
	hoverAt(au.b, `(`+expr+`)`)
	if au.wait("a tip", `(() => { const t = document.querySelector('body > .sode__tip'); return !!t && !t.hidden && t.getBoundingClientRect().width > 0; })()`) {
		au.noTab("a hover tip, which the Tab walk would replace", page, state, how, "light")
	}
	au.park()
}

// answerConfirm answers the churning-letter confirm after its lockout.
func (au *audit) answerConfirm() bool {
	if !au.wait("the confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`) {
		return false
	}
	au.js(`(() => { const k = /^\w$/.exec(document.querySelector('#confirm-ok .sode__key')?.textContent)?.[0]?.toLowerCase();
		if (k) document.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true })); else document.getElementById('confirm-ok').click(); return true; })()`)
	return au.wait("the confirm closes", `document.getElementById('confirm').hidden`)
}

// gridAt scrolls the open grid so crosspoint (src, dst) is near the top left, then returns its node expression.
func (au *audit) gridAt(scope string, src, dst int) string {
	au.js(fmt.Sprintf(`(() => {
		const sc = document.querySelector('%s .sode-gridpanel__scroll');
		const xp = document.querySelector('%s .sode-gridpanel__probe-xp').getBoundingClientRect().width;
		sc.scrollLeft = Math.max(0, %d - 3) * xp;
		sc.scrollTop = Math.max(0, %d - 3) * xp;
		return true;
	})()`, scope, scope, src, dst))
	au.js(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
	x := fmt.Sprintf(`document.querySelector('%s .sode-gridpanel__xp[data-src="%d"][data-dst="%d"]:not([hidden])')`, scope, src, dst)
	au.wait(fmt.Sprintf("crosspoint %d, %d drawn", src, dst), x+` !== null`)
	return x
}

// tabsIn shoots each tab of the tab bar in the element that the JS expression box gives, in order. The tab that is
// open at the start is skipped: the shot before this one shows it.
func (au *audit) tabsIn(box, page, prefix, how string) {
	list := `[...((` + box + `)?.querySelectorAll('[role="tab"]') || [])].filter((x) => x.getClientRects().length && !x.disabled)`
	labels, _ := au.js(list + `.filter((x) => x.getAttribute('aria-selected') !== 'true').map((x) => x.textContent.trim())`).([]any)
	if n, _ := au.js(list + `.length`).(float64); n == 0 {
		au.miss("no tabs in " + box)
	}
	for _, l := range labels {
		label, _ := l.(string)
		q, _ := json.Marshal(label)
		au.js(`(() => { const x = ` + list + `.find((x) => x.textContent.trim() === ` + string(q) + `); x?.click(); return true; })()`)
		au.sleep(250)
		au.snap(page, prefix+"-tab-"+label, how+", "+label+" tab")
	}
}

func auditTakes(t *testing.T, a *App, key string, routes ...[2]int) {
	for _, r := range routes {
		if rec := apiPost(a, "/api/v1/takes", key, fmt.Sprintf(`{"routes":[{"src":%d,"dst":%d,"levels":[1]}]}`, r[0], r[1]), nil); rec.Code != 200 {
			t.Errorf("take %v: %d %s", r, rec.Code, rec.Body)
		}
	}
}

func TestChromeAuditCapture(t *testing.T) {
	dir := auditDir(t)
	defer writeAuditIndex(t, dir)
	runAudit(t, dir, 100, "main", auditMain)
	runAudit(t, dir, 200, "routers", auditRouters)
	runAudit(t, dir, 300, "settings", auditSettings)
	runAudit(t, dir, 400, "pages", auditPages)
	runAudit(t, dir, 500, "panels", auditPanels)
	runAudit(t, dir, 600, "editor", auditEditor)
	runAudit(t, dir, 700, "panelrun", auditPanelRun)
	runAudit(t, dir, 800, "phone", auditPhone)
	runAudit(t, dir, 900, "approval", auditApproval)
	runAuditMore(t, dir)
}

// auditMainReady is the main page with its router's names and every level pick.
const auditMainReady = `document.documentElement.dataset.conn === 'up' && document.querySelectorAll('#lvl-pick > button').length === 17`

func auditMain(au *audit) {
	t := au.t
	sim := au.sim()
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Presets = []config.Preset{
			{ID: "p-in", Name: "Studio In", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}},
			{ID: "p-out", Name: "Studio Out", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst+1)}},
		}
	})
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	au.start(true)

	au.open(srv.URL+"/", auditMainReady)
	au.park()
	au.snap("main", "idle-empty-history", "fresh load, signed out, no takes yet")

	auditTakes(t, a, ana, [2]int{5, 8}, [2]int{6, 9}, [2]int{7, 10}, [2]int{12, 11})
	au.wait("History rows", `document.querySelectorAll('#history > tbody').length >= 4`)
	au.snap("main", "idle-history-rows", "four takes over REST, then idle")

	au.last = "source menu"
	au.js(`(() => { const t = document.getElementById('src'); t.focus(); t.value = 'Zo'; t.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	if au.wait("the Source match list", `!document.getElementById('src-menu').hidden`) {
		au.snap("main", "source-menu-open", "typed Zo in Source")
	}
	au.js(`(() => { const t = document.getElementById('src'); t.value = ''; t.dispatchEvent(new Event('input', {bubbles: true})); t.blur(); return true; })()`)

	// The Grid popup first, while the boxes are empty.
	au.last = "grid popup"
	if au.click("#grid-open") && au.wait("the Grid popup", `!document.getElementById('grid-pop').hidden && !!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`) {
		au.snap("main", "grid-popup", "Grid button")
		au.js(au.gridAt("#grid-pop", 4, 6) + `?.click(); true`)
		au.js(au.gridAt("#grid-pop", 5, 7) + `?.click(); true`)
		au.wait("two staged", `document.querySelectorAll('#grid-pop .sode-gridpanel__xp[data-s="staged"]').length >= 2`)
		au.snap("main", "grid-popup-staged", "Grid popup, two crosspoints pressed")
		au.js(`document.querySelector('#grid-pop .sode-gridpop__close').click(); true`)
		if au.wait("the staged list", `document.getElementById('grid-pop').hidden && document.querySelectorAll('#grid-staged-list li').length >= 2`) {
			au.snap("main", "staged-list", "two routes staged from the Grid popup, popup closed")
		}
		au.js(`document.getElementById('clear-all').click(); true`)
		au.wait("Clear empties the staged list", `document.querySelectorAll('#grid-staged-list li').length === 0`)
	}

	au.last = "multi destination"
	if au.pick("src", simSrcName) {
		add := func(n string) bool {
			return au.wait("Destination lists "+n, `(() => { const t = document.getElementById('dst'); t.focus(); t.value = '`+n+`'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('dst-opt-0'); })()`) &&
				au.click("#dst-add")
		}
		if add("4") && au.wait("one chip", `document.querySelectorAll('#dst-chips .sode__dst-chip').length === 1`) &&
			add("5") && au.wait("two chips", `document.querySelectorAll('#dst-chips .sode__dst-chip').length === 2`) {
			au.js(`document.activeElement?.blur(); true`)
			au.park()
			au.snap("main", "multi-destination-chips", "Source Zoom 1, then 4 and 5 added with the + button")
		}
		au.js(`document.getElementById('clear-all').click(); document.activeElement?.blur(); true`)
		au.wait("Clear empties the boxes", `!document.getElementById('src').value && !document.querySelector('#dst-chips .sode__dst-chip')`)
	}

	au.last = "typed route"
	if au.pick("src", simSrcName) && au.pick("dst", "DSM1") {
		au.wait("Currently on", `document.getElementById('dst-under').textContent.includes('Currently on')`)
		au.park()
		au.snap("main", "route-currently-on", "Source Zoom 1 and Destination DSM1 typed")
		au.js(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '1-2'; t.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
		au.snap("main", "levels-typed", "Levels 1-2 typed")
		au.js(`document.getElementById('patch').click(); true`)
		if au.wait("the confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`) {
			au.snap("main", "confirm-dialog", "Take, churning-letter confirm open")
			if au.answerConfirm() && au.wait("Success", `/routes? taken/.test(document.getElementById('result').textContent)`) {
				au.snap("main", "take-success", "confirm answered with its letter")
			}
		}
	}

	au.last = "take failure"
	// simProtect takes the wire number: wire 6 is destination 7.
	simProtect(t, sim, true, 6, 99, 17)
	au.js(`window.auditPrev = document.getElementById('result').textContent; true`)
	if au.pick("src", simSrcName) && au.pick("dst", "7") {
		if au.wait("the Protect badge", `[...document.querySelectorAll('#dst-under .bl-badge')].some((n) => /Protect/.test(n.textContent))`) {
			au.snap("main", "route-protected-by-other", "destination 7 Protected by device 99 on the simulator")
		}
		au.js(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '1'; t.dispatchEvent(new Event('input', {bubbles: true})); document.getElementById('patch').click(); return true; })()`)
		au.sleep(800)
		if v, _ := au.b.evalTry(`!document.getElementById('confirm').hidden`); v == true {
			au.wait("the confirm unlocks", `!document.getElementById('confirm-ok').disabled`)
			au.snap("main", "confirm-protected", "Take on a Protected destination")
			au.answerConfirm()
		}
		if au.wait("a new result", `document.getElementById('result').textContent !== window.auditPrev && document.getElementById('result').textContent !== ''`) {
			au.sleep(500)
			au.snap("main", "take-failure", "Take on a Protected destination")
		}
	}
	au.js(`document.getElementById('clear-all').click(); true`)

	au.last = "history row open"
	au.js(`document.querySelector('#history > tbody .sode__hist-toggle')?.click(); true`)
	if au.wait("an open History row", `!!document.querySelector('#history .sode__hist-before')`) {
		au.snap("main", "history-row-open", "first History row's toggle")
	}

	au.last = "filters"
	if au.click("[data-filters]") && au.wait("Filters", `!document.getElementById('filters').hidden`) {
		au.snap("main", "history-filters-dialog", "History Filters button")
		au.js(`document.getElementById('flt-done').click(); true`)
		au.wait("Filters closes", `document.getElementById('filters').hidden`)
	}
	au.js(`(() => { const i = document.querySelector('#history-search [data-search-src]'); i.focus(); i.value = 'Zoom'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	au.sleep(400)
	au.snap("main", "history-search-typed", "typed Zoom in Filter by Source")
	au.js(`document.querySelector('#history-search [data-search-clear]').click(); document.activeElement.blur(); true`)

	au.last = "keys dialog"
	au.js(`document.activeElement?.blur(); document.body.dispatchEvent(new KeyboardEvent('keydown', { key: '?', code: 'Slash', shiftKey: true, bubbles: true, cancelable: true })); true`)
	if au.wait("the keys dialog", `!document.getElementById('keys').hidden`) {
		au.snap("main", "keys-dialog", "? key")
		au.js(`document.getElementById('keys-close').click(); true`)
	}

	au.last = "palette"
	au.js(`(() => { const t = document.getElementById('src'); t.value = ''; t.dispatchEvent(new Event('input', {bubbles: true})); t.focus(); t.dispatchEvent(new KeyboardEvent('keydown', { key: '>', shiftKey: true, bubbles: true, cancelable: true })); return true; })()`)
	if au.wait("the Palette", `!document.getElementById('palette').hidden`) {
		au.snap("main", "palette", "> in the empty Source box")
		for i := 0; i < 2; i++ {
			au.js(`document.querySelector('.sode-palette__q')?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })); true`)
		}
	}
	au.js(`document.activeElement?.blur(); true`)

	au.last = "tooltip"
	au.unfocus()
	if au.wait("Clear is on", `!!document.querySelector('#flip[data-sode-tip]') || !!document.querySelector('#patch-view [data-sode-tip]:not([disabled])')`) {
		hoverAt(au.b, `(document.querySelector('#flip[data-sode-tip]') || document.querySelector('#patch-view [data-sode-tip]:not([disabled])'))`)
		if au.wait("a tip", `(() => { const t = document.querySelector('body > .sode__tip'); return !!t && !t.hidden && t.getBoundingClientRect().width > 0; })()`) {
			au.noTab("a hover tip, which the Tab walk would replace", "main", "tooltip", "mouse over a control with a tip")
		}
		au.park()
	}
	au.tip(`document.getElementById('grid-open')`, "main", "tooltip-grid-button", "mouse over the Grid button")

	au.last = "sign in"
	if au.wait("Sign in on the chip", `!!document.getElementById('lock-chip-signin')?.offsetParent`) {
		realClick(au.b, "#lock-chip-signin")
		if au.wait("the sign-in pad", `document.activeElement?.id === 'lock-name'`) {
			au.lockOK = true
			au.snap("main", "sign-in-pad", "Sign in on the Lock chip")
			au.lockOK = false
			typeNameThenPin(au.b)
			au.wait("signed in", `!document.documentElement.hasAttribute('data-sode-lock')`)
			au.park()
			au.snap("main", "signed-in", "signed in as Ana (Administrator)")
			realClick(au.b, "#lock-chip-more")
			if au.wait("the chip menu", `[...document.querySelectorAll('.sode-lock__who .bl-menu, .sode-lock__who [role="menu"]')].some((m) => !m.hidden && m.getClientRects().length)`) {
				au.snap("main", "lock-chip-menu", "chevron on the Lock chip")
			}
			au.esc()
			au.park()
		}
	}

	au.last = "presets dialog"
	au.js(`import('/presetdialog.js').then((m) => (m.openPresets(), true))`)
	if au.wait("the Presets dialog", `!!document.getElementById('presets-search')?.offsetParent`) {
		au.snap("main", "presets-dialog", "presetdialog.js openPresets() (More)")
	}
	au.open(srv.URL+"/", auditMainReady)

	au.last = "lock"
	realKeyMods(au.b, "l", "KeyL", 76, modCtrl)
	if au.wait("the Lock", `document.documentElement.hasAttribute('data-sode-lock')`) {
		au.lockOK = true
		au.snap("main", "locked", "Ctrl+L while signed in")
		au.lockOK = false
		au.pad("Ana", "1234")
	}

	au.last = "big"
	au.size(3840, 2160, false)
	au.park()
	au.snap("main", "idle-history-rows", "3840x2160 window", "light")
	au.desk()
	au.pref("density", "3")
	if au.wait("Density 3", `document.documentElement.dataset.density === '3'`) {
		au.snap("main", "idle-density-3", "This browser's Density 3", "light")
	}
	au.pref("density", "")

	// Last, since the new preset and its chip change the Presets strip of every shot after it.
	au.last = "broken preset"
	uid := a.r().cfg.Routers[0].UID
	gone := config.Ref{Router: uid, N: 2, Name: "GONE 3"}
	lifeCommit(t, a, func(c *config.Config) {
		c.Presets = append(config.ClonePresets(c.Presets), config.Preset{ID: "p-broken", Name: "Broken show", Items: []config.PresetItem{{
			Src: config.Ref{Router: uid, N: 0}, Dsts: []config.Ref{{Router: uid, N: 1}, gone}}},
			Broken: []config.Missing{{Kind: config.MissingDestination, Ref: gone}}})
	})
	chip := `[...document.querySelectorAll('#patch-view [data-presets] .sode__set')].find((c) => c.textContent.includes('Broken show'))`
	if au.wait("the Broken show chip", `!!`+chip) {
		au.js(chip + `.click(); true`)
		if au.wait("the confirm", `!document.getElementById('confirm').hidden`) {
			au.js(`document.getElementById('confirm-cancel').click(); true`)
			if au.wait("the Broken banner", `document.querySelector('#patch-view [data-broken]')?.hidden === false`) {
				au.park()
				au.snap("main", "broken-preset-banner", "a preset with a Broken destination fired from its preset chip, then Cancel")
			}
		}
	}
}

// auditRouters has two routers and a tie line, then stops router B (Degraded) and router A (Lost link).
func auditRouters(au *audit) {
	t := au.t
	simA, stopA := au.simStoppable()
	simB, stopB := au.simStoppable(simNames(t, "src 11 From A", "dst 3 Stage Mon"))
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{
			{ID: "aaaaaaaaaaaaaaa1", Name: "TIE 1", From: config.Ref{Router: uids[0], N: 5}, To: config.Ref{Router: uids[1], N: 11}},
			{ID: "aaaaaaaaaaaaaaa2", Name: "TIE 2", From: config.Ref{Router: uids[0], N: 6}, To: config.Ref{Router: uids[1], N: 12}},
		}
	})
	simProtect(t, simA, true, 7, 99, 17)
	au.start(true)

	au.open(srv.URL+"/", `document.documentElement.dataset.conn === 'up' && !!document.getElementById('src')`)
	au.wait("each box shows its default router", `document.getElementById('src-router').innerText === 'Router A'`)
	au.park()
	au.snap("main", "two-routers-idle", "two simulators, router chips on the boxes")

	au.last = "tie picker"
	if au.pick("src", simSrcName) && au.pick("dst", "B4") {
		au.snap("main", "two-routers-route-b", "A.11 to B.4 typed")
		au.js(`(() => { const t = document.getElementById('lvl'); t.value = '1'; t.dispatchEvent(new Event('input', {bubbles: true})); document.getElementById('patch').click(); return true; })()`)
		if au.wait("the Tie line picker", `!document.getElementById('tiepick').hidden && !!document.querySelector('.sode-tiepick__choice')`) {
			au.snap("main", "tie-picker", "Take on a route across routers")
			au.js(`document.querySelector('.sode-tiepick__choice .sode-tiepick__wire').click(); true`)
			if au.wait("Take on", `!document.getElementById('tiepick-take').disabled`) {
				au.snap("main", "tie-picker-chosen", "a press on a tie line's wire")
				au.js(`document.getElementById('tiepick-take').click(); true`)
				if au.wait("the tie confirm", `document.getElementById('tieconfirm')?.hidden === false && !document.getElementById('tieconfirm-take').disabled`) {
					au.snap("main", "tie-confirm", "Take in the Tie line picker")
					au.js(`(() => { const k = document.querySelector('#tieconfirm .sode__key').textContent.toLowerCase();
						document.getElementById('tieconfirm-dialog').dispatchEvent(new KeyboardEvent('keydown', {key: k, bubbles: true, cancelable: true})); return true; })()`)
					if au.wait("Success via the tie line", `/routes? taken/.test(document.getElementById('result').textContent)`) {
						au.snap("main", "tie-take-success", "tie confirm answered")
					}
				}
			}
		}
	}

	au.last = "settings routers"
	au.open(srv.URL+"/#settings", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(au.b)
	section := func(name string) bool {
		ok := au.js(`(() => { const s = document.querySelector('fieldset[data-section="`+name+`"]'); if (!s) return false; s.scrollIntoView({block: 'start'}); dispatchEvent(new Event('scroll')); return true; })()`) == true
		au.sleep(300)
		return ok
	}
	if section("routers") {
		au.snap("settings", "routers-list-two", "Settings > Routers with two routers")
		pickRouter(au.b, uids[1])
		section("routers")
		au.snap("settings", "router-b-detail", "router B picked in the list")
	}
	if section("tie-lines") {
		au.snap("settings", "tie-lines", "Settings > Tie lines, two tie lines")
		if au.wait("Add tie line", `[...document.querySelectorAll('fieldset[data-section="tie-lines"] button')].some((x) => x.offsetParent && /Add tie line/.test(x.textContent))`) {
			au.js(`[...document.querySelectorAll('fieldset[data-section="tie-lines"] button')].find((x) => x.offsetParent && /Add tie line/.test(x.textContent)).click(); true`)
			au.sleep(400)
			au.snap("settings", "tie-line-editor", "Add tie line")
			au.esc()
		}
	}
	if section("protects") {
		au.wait("the Protects list", `document.querySelector('fieldset[data-section="protects"]').textContent.includes('7') || true`)
		au.snap("settings", "protects-router-lock", "Settings > Protects, destination A.8 Protected by device 99 on the simulator")
	}

	au.last = "degraded"
	stopB()
	au.open(srv.URL+"/", `!!document.getElementById('src')`)
	if au.wait("Degraded", `!document.getElementById('conn-degraded').hidden`) {
		au.park()
		au.snap("main", "degraded-router-b-down", "router B's simulator stopped")
	}
	au.open(srv.URL+"/log", `document.querySelectorAll('#log-rows tr').length > 0`)
	au.wait("router B's link row", `[...document.querySelectorAll('#log-rows tr')].some((r) => r.textContent.includes('Router B down'))`)
	au.snap("log", "router-b-down", "router B's simulator stopped")

	au.last = "lost link"
	stopA()
	au.open(srv.URL+"/", `!!document.getElementById('src')`)
	if au.wait("Lost link", `!document.getElementById('conn-down').hidden`) {
		au.sleep(500)
		au.park()
		au.snap("main", "lost-link-routers-down", "both simulators stopped")
	}

	// The router list shows only with three or more routers; with two a press swaps the router.
	au.last = "router list menu"
	sims := []string{au.sim(), au.sim(), au.sim()}
	a3 := simRoutersApp(t, sims, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv3 := au.serve(a3)
	k3 := userKey(t, a3, "Ana")
	for _, uid := range routerUIDs(a3) {
		waitRouterRead(t, a3, k3, uid, "DSM1")
	}
	menu := `[...document.querySelectorAll('.sode__router-menu')].find((m) => !m.hidden)`
	if au.open(srv3.URL+"/", `document.documentElement.dataset.conn === 'up' && document.getElementById('dst-router')?.innerText.startsWith('Router A')`) &&
		au.mouseClick(`document.getElementById('dst-router')`) && au.wait("the list of the routers", menu+`?.querySelectorAll('[role="menuitemradio"]').length === 3`) {
		au.snap("main", "destination-router-list", "three routers, a press and release on the Destination box's router button")
	}
}

func auditSettings(au *audit) {
	t := au.t
	sim := au.sim()
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Users[0].Persistent = true
		bo := mkUser(t, "Bo", "5678")
		cy := mkUser(t, "Cy", "")
		c.Users = append(c.Users, bo, cy)
		c.Presets = []config.Preset{{ID: "p-in", Name: "Studio In", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}}}
	})
	srv := au.serve(a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	au.start(true)

	au.open(srv.URL+"/#settings", `document.documentElement.dataset.view === 'settings'`)
	au.park()
	au.snap("settings", "signed-out", "/#settings before sign-in")
	signInSettings(au.b)
	au.js(`scrollTo(0, 0); true`)
	au.park()
	au.snapFull("settings", "all-sections", "signed in as Administrator")

	secs, _ := au.js(`[...document.querySelectorAll('#settings-view fieldset[data-section]')].filter((s) => !s.hidden && s.getClientRects().length).map((s) => s.dataset.section)`).([]any)
	if len(secs) < 14 {
		au.miss(fmt.Sprintf("only %d Settings sections shown: %v", len(secs), secs))
	}
	// The last sections cannot scroll to the top, so they share one view and one shot.
	go2 := func(name string) float64 {
		y, _ := au.js(`(() => { const s = document.querySelector('fieldset[data-section="` + name + `"]'); s.scrollIntoView({block: 'start'}); dispatchEvent(new Event('scroll')); return scrollY; })()`).(float64)
		return y
	}
	var groups [][]string
	lastY := -1.0
	for _, s := range secs {
		name := s.(string)
		y := go2(name)
		if len(groups) > 0 && y == lastY {
			groups[len(groups)-1] = append(groups[len(groups)-1], name)
		} else {
			groups = append(groups, []string{name})
		}
		lastY = y
	}
	for _, g := range groups {
		go2(g[0])
		au.sleep(300)
		if len(g) == 1 {
			au.snap("settings", "section-"+g[0], "Settings, scrolled to the section")
		} else {
			au.snap("settings", "section-"+g[0]+"-to-end", "Settings, scrolled to the end: "+strings.Join(g, ", "))
		}
	}

	au.tip(`document.querySelector('#settings-view [data-sode-tip]:not([disabled])')`, "settings", "tooltip", "mouse over the first control in Settings with a tip")

	au.last = "search"
	au.js(`scrollTo(0, 0); document.getElementById('settings-find').focus(); true`)
	au.b.call("Input.insertText", map[string]any{"text": "level"})
	if au.wait("search results", `!document.getElementById('settings-found').hidden`) {
		au.snap("settings", "search-dropdown", "typed level in Search settings")
	}
	au.js(`(() => { const i = document.getElementById('settings-find'); i.value = ''; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	au.b.call("Input.insertText", map[string]any{"text": "zzqx"})
	if au.wait("No match", `!document.getElementById('settings-find-none').hidden`) {
		au.snap("settings", "search-no-match", "typed zzqx in Search settings")
	}
	au.js(`(() => { const i = document.getElementById('settings-find'); i.value = ''; i.dispatchEvent(new Event('input', {bubbles: true})); i.blur(); return true; })()`)

	dialog := func(state, open, shown, how string) {
		au.last = state
		au.js(`document.getElementById('` + open + `')?.scrollIntoView({block: 'center'}); true`)
		if au.click("#"+open) && au.wait(state, shown) {
			au.snap("settings", state, how)
		}
		au.esc()
		au.sleep(300)
		if v, _ := au.b.evalTry(shown); v == true {
			au.js(`[...document.querySelectorAll('.bl-modal button')].find((x) => x.offsetParent && /^(Cancel|Close|Done)$/.test(x.textContent.trim()))?.click(); true`)
			au.sleep(300)
		}
	}
	dialog("users-dialog", "users-manage", `!!document.querySelector('.sode__users-dlg')?.offsetParent`, "Manage users")
	dialog("profile-dialog", "account-profile", `!!document.querySelector('.sode__profiles-dlg')?.offsetParent`, "My profile")
	dialog("change-pin-dialog", "account-pin", `!!document.querySelector('.sode-lock__pin-dlg')?.offsetParent`, "Change PIN")
	dialog("api-clients-dialog", "account-clients", `!!document.getElementById('myclient-name')?.offsetParent`, "My API clients")
	au.last = "export import"
	au.js(`document.getElementById('xi-open')?.scrollIntoView({block: 'center'}); true`)
	if au.click("#xi-open") && au.wait("Export & Import", `!!document.querySelector('.sode__xi')?.offsetParent`) {
		// The Export button gets its size from a later answer.
		au.wait("export size", `/\d B|kB|MB/.test(document.querySelector('.sode__xi')?.textContent || '')`)
		au.snap("settings", "export-import-dialog", "Export & Import")
		if au.click("#tab-xi-import-tab") {
			au.sleep(300)
			au.snap("settings", "export-import-import-tab", "Export & Import, Import tab")
		}
		au.esc()
		au.sleep(300)
		au.js(`[...document.querySelectorAll('.bl-modal button')].find((x) => x.offsetParent && /^(Cancel|Close|Done)$/.test(x.textContent.trim()))?.click(); true`)
	}

	au.last = "unsaved and review"
	au.js(`(() => { const i = document.getElementById('cfg-lockout'); i.scrollIntoView({block: 'center'}); i.value = '900'; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	au.sleep(300)
	au.snap("settings", "unsaved-edit", "Confirm lockout changed to 900, not saved")
	au.js(`document.getElementById('settings-save').click(); true`)
	if au.wait("the save review", `!!document.getElementById('review-save')?.offsetParent`) {
		au.snap("settings", "save-review", "Save with one edit")
		au.js(`document.getElementById('review-save').click(); true`)
		au.sleep(600)
		if v, _ := au.b.evalTry(`!!document.getElementById('recheck-pin')?.offsetParent`); v == true {
			au.snap("settings", "pin-recheck", "Save in the review")
		}
		au.esc()
	}
	au.open(srv.URL+"/#settings", `document.documentElement.dataset.view === 'settings' && document.getElementById('account-login').hidden`)

	au.last = "big"
	look := `(() => { const s = document.querySelector('fieldset[data-section="everyone-defaults"]'); s.scrollIntoView({block: 'start'}); dispatchEvent(new Event('scroll')); return true; })()`
	au.size(3840, 2160, false)
	au.js(look)
	au.park()
	au.snap("settings", "section-everyone-defaults", "3840x2160 window", "light")
	au.desk()
	au.pref("density", "3")
	if au.wait("Density 3", `document.documentElement.dataset.density === '3'`) {
		au.js(look)
		au.snap("settings", "section-everyone-defaults-density-3", "This browser's Density 3", "light")
	}
	au.pref("density", "")
}

func auditPages(au *audit) {
	t := au.t
	sim := au.sim()
	au.start(true)

	au.last = "setup wait"
	sa := setupApp(t)
	sw := au.serve(sa)
	if r := dialPeer(t, sa).ask("setupClaim", 1, nil); r["ok"] != true {
		au.miss(fmt.Sprintf("the other browser's setup claim: %v", r))
	} else if au.open(sw.URL+"/", `!!document.getElementById('setup-take')?.offsetParent`) {
		au.park()
		au.snap("wizard", "setup-wait", "another browser runs setup (a socket peer's setupClaim)")
		au.tip(`document.getElementById('setup-take')`, "wizard", "setup-wait-tooltip", "mouse over Take control")
	}

	au.last = "wizard"
	w := au.serve(setupApp(t, func(c *config.Config) { c.Routers[0].Address = sim }))
	if au.open(w.URL+"/", `!document.getElementById('setup').hidden && document.getElementById('setup-title').textContent === 'Set up Sode'`) {
		au.snap("wizard", "step-1-user-empty", "fresh install, no users")
		typeIn := func(id, v string) {
			au.js(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + v + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
		}
		typeIn("setup-name", "Ada")
		typeIn("setup-pin", "2468")
		typeIn("setup-pin2", "2469")
		au.sleep(300)
		au.unfocus()
		au.snap("wizard", "step-1-pins-differ", "name, then two PINs that differ")
		typeIn("setup-pin2", "2468")
		next := `document.getElementById('setup-next')`
		for step := 2; step <= 4; step++ {
			if !au.wait("Next on", `!`+next+`.disabled`) {
				break
			}
			au.js(next + `.click(); true`)
			au.sleep(400)
			if step == 2 {
				au.wait("the router answers", `/^Connected:/.test(document.getElementById('setup-router-status')?.textContent || '')`)
			}
			au.js(`document.activeElement?.blur(); true`)
			au.snap("wizard", fmt.Sprintf("step-%d", step), fmt.Sprintf("Next %d times", step-1))
		}
	}

	sim2 := au.sim()
	a := simApp(t, sim2, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	auditTakes(t, a, ana, [2]int{5, 8}, [2]int{6, 9})

	au.last = "log"
	if au.open(srv.URL+"/log", `document.querySelectorAll('#log-rows tr').length > 0`) {
		au.park()
		au.snap("log", "rows", "/log after two takes")
		au.snapFull("log", "rows-full", "/log after two takes")
	}

	au.last = "notfound"
	if au.open(srv.URL+"/no-such-page", `!!document.body.textContent.trim()`) {
		au.snap("notfound", "unknown-path", "/no-such-page")
	}

	au.last = "panels empty"
	if au.open(srv.URL+"/panels", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`) {
		au.lockOK = true
		au.snap("panels", "pin-pad", "/panels before sign-in")
		au.lockOK = false
		if au.pad("Ana", "1234") && au.wait("the panels page", `!!document.getElementById('panels-new')`) {
			au.sleep(300)
			au.snap("panels", "empty", "no panels yet")
		}
	}
	au.last = "unknown panel"
	if au.open(srv.URL+"/panels/nosuchpanel", `!!document.body.textContent.trim()`) {
		au.sleep(1000)
		au.lockOK = true
		au.snap("panel", "unknown-id", "/panels/nosuchpanel")
		au.lockOK = false
	}

	// A fresh Sode whose server can stop and start on one address. Its first server closes before any page holds a
	// stream on it, since Close waits for open streams.
	au.last = "server lost link"
	sim3 := au.sim()
	a3 := simApp(t, sim3, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv3 := au.serve(a3)
	waitNamesAndTally(t, a3, userKey(t, a3, "Ana"))
	auditTakes(t, a3, userKey(t, a3, "Ana"), [2]int{5, 8})
	addr := strings.TrimPrefix(srv3.URL, "http://")
	srv3.Close()
	up, down := restartable(t, au.b, a3, addr)
	base := "http://" + addr
	if au.open(base+"/", auditMainReady) {
		down()
		if au.wait("Lost link: the Server link", `!document.getElementById('conn-down').hidden && document.documentElement.dataset.conn === 'down'`) {
			au.sleep(500)
			au.park()
			au.snap("main", "lost-link-server-down", "Sode's server stopped under the page")
		}
		up()
	}
	if au.open(base+"/log", `document.querySelectorAll('#log-rows tr').length > 0`) {
		down()
		if au.wait("Lost link on /log", `!document.getElementById('conn-down').hidden`) {
			au.sleep(500)
			au.snap("log", "lost-link-server-down", "Sode's server stopped under the page")
		}
		up()
	}

	// Native fire mode: a take of two routes goes as one router salvo (docs/agents/salvos.md).
	au.last = "native fire"
	simN := au.sim()
	an := simApp(t, simN, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Routers[0].FireMode = "native"
	})
	srvN := au.serve(an)
	kn := userKey(t, an, "Ana")
	waitNamesAndTally(t, an, kn)
	if rec := apiPost(an, "/api/v1/takes", kn, `{"routes":[{"src":5,"dst":8,"levels":[1]},{"src":6,"dst":9,"levels":[1]}]}`, nil); rec.Code != 200 {
		au.miss(fmt.Sprintf("native take: %d %s", rec.Code, rec.Body))
	}
	if au.open(srvN.URL+"/log", `[...document.querySelectorAll('#log-rows tr')].some((r) => /salvo/i.test(r.textContent))`) {
		au.park()
		au.snap("log", "native-fire-salvo-rows", "/log after a take of two routes in native fire mode")
	}
	if au.open(srvN.URL+"/#settings", `document.documentElement.dataset.view === 'settings'`) {
		signInSettings(au.b)
		au.js(`(() => { const s = document.querySelector('fieldset[data-section="routers"]'); s.scrollIntoView({block: 'start'}); dispatchEvent(new Event('scroll')); return true; })()`)
		au.sleep(300)
		au.park()
		au.snap("settings", "section-routers-native-fire", "Settings > Routers with Multi destination set to native fire mode")
	}
}

// auditPanelSet makes the panels of the panel groups: a Buttons panel with every common cell, a Grid panel, and two
// more for the list.
func auditPanelSet(au *audit, a *App, key string) (buttons, grid string) {
	t := au.t
	buttons = au.panel(makePanel(t, a, key, fmt.Sprintf(`{"name":"Studio A","rows":4,"cols":8,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"destination","n":3},
		{"r":2,"c":1,"kind":"source","n":%d},{"r":2,"c":2,"kind":"source","n":4},{"r":2,"c":3,"kind":"source","n":5},
		{"r":1,"c":7,"kind":"clear"},{"r":1,"c":8,"kind":"take"}],"settings":{"mode":"take"}}`, simDst, simSrc)))
	grid = au.panel(makePanel(t, a, key, `{"name":"Studio grid","type":"grid","settings":{"mode":"take","levels":[1,2]}}`))
	au.panel(makePanel(t, a, key, `{"name":"Two rows","rows":2,"cols":8}`))
	au.panel(makePanel(t, a, key, `{"name":"EVS 1"}`))
	au.panel(makePanel(t, a, key, `{"name":"EVS 2"}`))
	return buttons, grid
}

func auditPanels(au *audit) {
	t := au.t
	sim := au.sim()
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Users = append(c.Users, mkUser(t, "Bo", "5678"))
	})
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	studio, _ := auditPanelSet(au, a, ana)
	for _, d := range []string{"Desk", "Lobby tablet"} {
		drop, _, _, err := a.mon.openStream(studio, d, "", streamWho{addr: "127.0.0.1", signIn: "user", user: idOf(a, "Ana")}, func() {})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(drop)
	}
	au.start(true)

	ready := `!document.documentElement.hasAttribute('data-sode-lock') && document.querySelectorAll('.sode-ov__item').length >= 5`
	au.open(srv.URL+"/panels", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	au.pad("Ana", "1234")
	au.wait("the panel list", ready)
	au.park()
	au.snap("panels", "list", "/panels signed in, five panels")

	row := `document.querySelector('.sode-ov__item[data-id="` + studio + `"]')`
	au.js(row + `?.click(); true`)
	if au.wait("the detail with Open now", `document.querySelectorAll('#panels-open .sode-ov__inst').length >= 2`) {
		au.park()
		au.snap("panels", "detail-open-now", "row Studio A, two pages open")
	}
	au.tip(`[...document.querySelectorAll('[data-sode-tip]')].find((x) => x.getClientRects().length && !x.disabled && !x.closest('header'))`, "panels", "tooltip", "mouse over the first control on /panels with a tip")

	act := func(kind, state, shown, how string, tabs string) {
		au.last = state
		au.js(row + `?.click(); true`)
		au.sleep(200)
		if !au.click(`[data-act="` + kind + `"]`) {
			return
		}
		if !au.wait(state, shown) {
			return
		}
		au.sleep(200)
		au.snap("panels", state, how)
		if tabs != "" {
			au.tabsIn(tabs, "panels", state, how)
		}
		au.esc()
		au.sleep(300)
		if v, _ := au.b.evalTry(shown); v == true {
			au.js(`[...document.querySelectorAll('.bl-modal button')].find((x) => x.offsetParent && /^(Cancel|Close|Done)$/.test(x.textContent.trim()))?.click(); true`)
			au.sleep(300)
		}
	}
	act("share", "share-dialog", `!!document.querySelector('.sode-ov__share')?.offsetParent`, "Share on Studio A", `document.querySelector('.sode-ov__share')`)
	act("push", "push-dialog", `!!document.getElementById('panel-push')?.offsetParent`, "Push to panels on Studio A", `document.getElementById('panel-push')?.closest('.bl-modal, dialog, [role="dialog"]')`)
	act("assign", "assign-dialog", `[...document.querySelectorAll('.bl-modal, dialog')].some((m) => m.offsetParent && /Assign/.test(m.textContent))`, "Assign to on Studio A", "")

	au.last = "delete armed"
	au.js(row + `?.click(); true`)
	if au.click(`[data-act="delete"]`) {
		au.sleep(200)
		au.snap("panels", "delete-armed", "Delete pressed once")
		au.js(row + `?.click(); true`)
	}

	au.last = "new panel"
	if au.click("#panels-new") {
		au.sleep(500)
		au.snap("panels", "new-panel", "New panel")
		au.esc()
		if v, _ := au.b.evalTry(`location.pathname`); v != "/panels" {
			au.open(srv.URL+"/panels", ready)
		}
	}

	au.last = "find no match"
	au.js(`(() => { const i = document.getElementById('panels-find'); i.focus(); i.value = 'zzz'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	if au.wait("no match", `!!document.querySelector('.sode-ov__empty')`) {
		au.park()
		au.snap("panels", "find-no-match", "typed zzz in Find")
	}
	au.js(`document.querySelector('.sode-ov__empty [data-clear-find]')?.click(); document.activeElement?.blur(); true`)

	au.last = "big"
	au.size(3840, 2160, false)
	au.park()
	au.snap("panels", "list", "3840x2160 window", "light")
	au.desk()
	au.pref("density", "3")
	if au.wait("Density 3", `document.documentElement.dataset.density === '3'`) {
		au.snap("panels", "list-density-3", "This browser's Density 3", "light")
	}
	au.pref("density", "")
}

// edMenuAway puts the editor's smart menu away with a press in the sidebar, which keeps the selection.
func (au *audit) edMenuAway() bool {
	au.js(`document.getElementById('ed-side').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true })); true`)
	return au.wait("the cell menu goes", `document.querySelector('.sode-ed__menu')?.hidden !== false`)
}

func auditEditor(au *audit) {
	t := au.t
	sim := au.sim()
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons, grid := auditPanelSet(au, a, ana)
	au.start(true)

	ready := `!document.documentElement.hasAttribute('data-sode-lock') && !!document.getElementById('ed-save')`
	au.open(srv.URL+"/panels/editor?panel="+buttons, `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	au.pad("Ana", "1234")
	if au.wait("the Buttons editor", ready+` && document.querySelectorAll('.sode-ed__sq').length > 0`) {
		au.park()
		au.snap("editor", "buttons-open", "editor of a Buttons panel")
		pressSquare(au.b, 1, 1, false)
		au.sleep(300)
		au.snap("editor", "buttons-cell-menu", "a Destination cell pressed, its menu open")
		au.edMenuAway()
		au.sleep(300)
		au.snap("editor", "buttons-cell-selected", "then a press in the sidebar, which puts the menu away")
		au.tabsIn(`document.getElementById('ed-side')`, "editor", "buttons", "Buttons panel, cell selected")
		pressSquare(au.b, 3, 5, false)
		au.sleep(300)
		au.edMenuAway()
		au.snap("editor", "buttons-empty-square-selected", "an empty square pressed, then a press in the sidebar")
		menus(au, "editor", "buttons")
		au.last = "templates"
		if au.wait("Templates", `[...document.querySelectorAll('button')].some((x) => x.offsetParent && x.textContent.trim() === 'Templates')`) {
			au.js(`[...document.querySelectorAll('button')].find((x) => x.offsetParent && x.textContent.trim() === 'Templates').click(); true`)
			au.sleep(500)
			au.snap("editor", "buttons-templates", "Templates in the editor bar")
			au.esc()
			au.sleep(300)
		}

		au.last = "art tool"
		au.js(`window.auditTool = () => document.querySelector('.sode-arttool');
			window.auditToolItem = () => auditTool()?.parentElement.querySelector(':scope > .bl-menu__item');
			true`)
		pressSquare(au.b, 2, 1, false)
		pressSquare(au.b, 2, 3, true)
		if au.wait("three cells with the menu", `document.querySelectorAll('.sode-ed__sq.is-sel').length === 3 && !document.querySelector('.sode-ed__menu').hidden && !!auditToolItem()`) {
			au.js(`(() => { const i = auditToolItem(); i.focus(); i.dispatchEvent(new KeyboardEvent('keydown', { key: i.parentElement.dataset.subSide === 'left' ? 'ArrowLeft' : 'ArrowRight', bubbles: true, cancelable: true })); return true; })()`)
			if au.wait("the Artwork flyout", `getComputedStyle(auditTool()).display !== 'none' && document.activeElement === auditTool().querySelector('input[type=search]')`) {
				au.snap("editor", "buttons-art-tool", "three Source cells selected, Artwork in the cell menu")
			}
			au.js(`document.activeElement?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })); true`)
			au.wait("the flyout closes", `document.activeElement === document.getElementById('ed-grid')`)
		}

		au.last = "icon library"
		pressSquare(au.b, 2, 1, false)
		au.edMenuAway()
		if au.wait("the Cell tab", `document.querySelector('#ed-side .bl-tab[aria-selected="true"]')?.textContent === 'Cell'`) {
			au.js(`[...document.querySelectorAll('#panel-ed-cell .bl-btn')].find((x) => x.textContent === 'Choose icon')?.click(); true`)
			if au.wait("the icon picker", `!!document.getElementById('ed-lib-open')?.offsetParent`) {
				au.sleep(300)
				au.snap("editor", "buttons-choose-icon", "a Source cell, Choose icon in the Cell tab")
				au.js(`document.getElementById('ed-lib-open').click(); true`)
				if au.wait("the Icon library", `document.getElementById('ed-lib-dialog')?.hidden === false`) {
					au.sleep(300)
					au.unfocus()
					au.snap("editor", "buttons-icon-library", "Choose icon, then the Icon library button")
					au.js(`document.getElementById('ed-lib-close').click(); true`)
					au.wait("the Icon library closes", `document.getElementById('ed-lib-dialog').hidden`)
				}
			}
		}
		au.wait("the art tool and icon library changed nothing", `document.getElementById('ed-state').textContent === 'Saved'`)
	}

	au.last = "live editor"
	if au.click("#ed-live") && au.wait("the Live Editor", `!!document.getElementById('ed-live-back')?.offsetParent`) {
		au.sleep(500)
		au.park()
		au.snap("editor", "buttons-live-editor", "Live Editor on the Buttons panel")
		au.js(`document.getElementById('ed-live-back').click(); true`)
	}

	au.last = "grid editor"
	if au.open(srv.URL+"/panels/editor?panel="+grid, ready) {
		au.wait("the Sources list", `!!document.getElementById('ed-sources-list') || !!document.querySelector('[id^="tab-ed"]')`)
		au.sleep(500)
		au.park()
		au.snap("editor", "grid-open", "editor of a Grid panel")
		// data-id is the wire number, one less than the number shown.
		au.js(`document.querySelector('#ed-sources-list li[data-id="6"]')?.click(); true`)
		au.sleep(300)
		au.snap("editor", "grid-source-selected", "source 7 pressed in the Sources list")
		au.tabsIn(`document.getElementById('ed-side')`, "editor", "grid", "Grid panel, source 7 selected")
		menus(au, "editor", "grid")
		if au.click("#ed-live") && au.wait("the Live Editor", `!!document.getElementById('ed-live-back')?.offsetParent`) {
			au.sleep(800)
			au.park()
			au.snap("editor", "grid-live-editor", "Live Editor on the Grid panel")
			au.js(`document.getElementById('ed-live-back').click(); true`)
		}
	}

	au.last = "new panel editor"
	if au.open(srv.URL+"/panels/editor?new", ready) {
		au.sleep(400)
		au.park()
		au.snap("editor", "new-panel", "/panels/editor?new")
	}
}

// menus opens each shown menu button of the page's toolbar, one at a time.
func menus(au *audit, page, prefix string) {
	n, _ := au.js(`[...document.querySelectorAll('[aria-haspopup="menu"], [aria-haspopup="true"]')].filter((x) => x.getClientRects().length && !x.disabled).length`).(float64)
	for i := 0; i < int(n) && i < 8; i++ {
		label, _ := au.js(fmt.Sprintf(`(() => { const x = [...document.querySelectorAll('[aria-haspopup="menu"], [aria-haspopup="true"]')].filter((x) => x.getClientRects().length && !x.disabled)[%d]; if (!x) return ''; x.click(); return x.getAttribute('aria-label') || x.textContent.trim(); })()`, i)).(string)
		au.sleep(300)
		if v, _ := au.b.evalTry(`[...document.querySelectorAll('[role="menu"], .bl-menu')].some((m) => !m.hidden && m.getClientRects().length && m.getBoundingClientRect().height > 0)`); v == true {
			au.snap(page, prefix+"-menu-"+label, "menu button "+label)
		}
		au.esc()
		au.js(`document.body.click(); true`)
		au.sleep(200)
	}
}

func auditPanelRun(au *audit) {
	t := au.t
	sim := au.sim()
	// Trusted, since a Public or Both panel and a panel key need it.
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleTrusted })
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons, grid := auditPanelSet(au, a, ana)
	au.start(true)

	au.last = "buttons panel"
	au.open(srv.URL+"/panels/"+buttons+"?instance=Desk", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	au.lockOK = true
	au.snap("panel-buttons", "pin-pad", "Buttons panel before sign-in")
	au.lockOK = false
	au.pad("Ana", "1234")
	cell := func(kind string, i int) string {
		return fmt.Sprintf(`document.querySelectorAll('.sode-panel__cell--%s')[%d]`, kind, i)
	}
	if au.wait("named cells", cell("destination", 0)+`?.querySelector('span')?.textContent === 'DSM1'`) {
		au.park()
		au.snap("panel-buttons", "idle", "signed in, nothing staged")
		au.js(cell("destination", 0) + `.click(); true`)
		au.sleep(200)
		au.snap("panel-buttons", "destination-picked", "a Destination cell pressed")
		au.js(cell("source", 0) + `.click(); true`)
		au.wait("Take armed", `!document.querySelector('.sode-panel__cell--take').disabled`)
		au.sleep(200)
		au.snap("panel-buttons", "staged", "then a Source cell")
		au.js(`document.querySelector('.sode-panel__cell--take').click(); true`)
		if au.wait("routed", cell("destination", 0)+`?.dataset.result === 'connected'`) {
			au.snap("panel-buttons", "routed", "then Take")
		}
	}

	au.last = "grid panel"
	gready := `!document.documentElement.hasAttribute('data-sode-lock') && document.getElementById('panel-title')?.textContent === 'Studio grid' && !!document.querySelector('.sode-gridpanel__xp:not([hidden])')`
	if au.open(srv.URL+"/panels/"+grid+"?instance=Desk", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent || (`+gready+`)`) {
		if v, _ := au.b.evalTry(auditLocked); v == true {
			au.pad("Ana", "1234")
		}
		if au.wait("the Grid", gready) {
			au.park()
			au.snap("panel-grid", "idle", "signed in, nothing staged")
			// The unscrolled view, as the main-branch reference shots (ref-main-grid-*) have it.
			au.js(gridXp(12, 4) + `?.click(); true`)
			au.js(gridXp(13, 5) + `?.click(); true`)
			au.wait("two staged", `document.querySelectorAll('.sode-gridpanel__xp[data-s="staged"]').length >= 2`)
			au.park()
			au.snap("panel-grid", "staged", "two crosspoints pressed")
			au.js(`document.getElementById('panel-take').click(); true`)
			if au.wait("the take confirm", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`) {
				au.snap("panel-grid", "confirm", "Take with two routes staged")
				au.answerConfirm()
				au.wait("routed", `!document.querySelector('.sode-gridpanel__xp[data-s="staged"]')`)
				au.sleep(500)
				au.snap("panel-grid", "routed", "confirm answered")
			}
			au.size(3840, 2160, false)
			au.park()
			au.snap("panel-grid", "routed", "3840x2160 window", "light")
			au.desk()
			au.pref("density", "3")
			if au.wait("Density 3", `document.documentElement.dataset.density === '3'`) {
				au.snap("panel-grid", "routed-density-3", "This browser's Density 3", "light")
			}
			au.pref("density", "")
		}
	}

	cells := fmt.Sprintf(`"cells":[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"take"}],"settings":{"mode":"take"}`, simDst, simSrc)
	named := `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`

	au.last = "public panel"
	pub := au.panel(makePanel(t, a, ana, `{"name":"Lobby","acts":"public",`+cells+`}`))
	if au.open(srv.URL+"/panels/"+pub+"?instance=Lobby", `document.getElementById('panel-title')?.textContent === 'Lobby' && `+named) {
		au.park()
		au.snap("panel-public", "idle", "a Public panel by its plain address: no sign-in")
	}

	au.last = "both panel"
	both := au.panel(makePanel(t, a, ana, `{"name":"Wall","acts":"both",`+cells+`}`))
	secret, _ := mintKey(t, a, ana, both)
	if au.open(srv.URL+"/panels/"+both+"?instance=Lobby#key="+strings.TrimPrefix(secret, keyPrefix), `document.getElementById('panel-title')?.textContent === 'Wall' && `+named) {
		au.park()
		au.snap("panel-both", "keyed-link", "a Both panel by its keyed link")
	}

	au.last = "kiosk panel"
	kiosk := au.panel(makePanel(t, a, ana, `{"name":"Wall kiosk","acts":"api",`+cells+`}`))
	_, body := mintKey(t, a, ana, kiosk)
	link, _ := body["link"].(string)
	if au.open(srv.URL+"/"+link+"&kiosk=1", `document.getElementById('panel-title')?.textContent === 'Wall kiosk' && document.documentElement.hasAttribute('data-sode-kiosk') && `+named) {
		au.park()
		au.snap("panel-kiosk", "keyed-link-kiosk", "an API panel by its keyed link with kiosk=1")
		mintKey(t, a, ana, kiosk)
		if au.wait("the ended-key note", `!!document.getElementById('panels-note')?.textContent.includes('rotated or revoked')`) {
			au.snap("panel-kiosk", "ended-key-note", "then a new key for the same instance over REST")
		}
	}
}

// auditPhone is the phone layout: a touch window of 390x844 with no mouse.
func auditPhone(au *audit) {
	t := au.t
	sim := au.sim()
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := au.serve(a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons, grid := auditPanelSet(au, a, ana)
	auditTakes(t, a, ana, [2]int{5, 8}, [2]int{6, 9})
	au.start(false)
	au.size(390, 844, true)
	phone := `document.documentElement.dataset.blLayout === 'phone'`
	light := []string{"light"}

	au.open(srv.URL+"/", `document.documentElement.dataset.conn === 'up'`)
	if v, _ := au.b.evalTry(phone); v != true {
		au.pref("layout", "phone")
	}
	if au.wait("the phone layout", phone+` && !!document.querySelector('#m-recent .sode-m__recent-row')?.offsetParent`) {
		au.snap("main", "phone-idle", "390x844 touch window", light...)
		au.snapFull("main", "phone-idle-full", "390x844 touch window", light...)
		au.last = "phone source step"
		au.js(`(() => { const t = document.getElementById('m-src'); t.focus(); t.value = 'Zo'; t.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
		if au.wait("the phone's matches", `document.getElementById('m-matches')?.hidden === false && !!document.querySelector('#m-matches li')`) {
			au.snap("main", "phone-source-matches", "typed Zo in the Source step", light...)
			au.js(`document.querySelector('#m-matches li').click(); true`)
			if au.wait("the Destination step", `document.getElementById('m-dst')?.hidden === false`) {
				au.snap("main", "phone-destination-step", "then a press on the first match", light...)
			}
		}
		au.js(`document.getElementById('m-cancel')?.click(); document.activeElement?.blur(); true`)
	}

	au.last = "phone settings"
	au.open(srv.URL+"/#settings", `document.documentElement.dataset.view === 'settings'`)
	au.wait("the phone layout", phone)
	au.snap("settings", "phone-list", "Settings on the phone", light...)
	if au.wait("Sign in", `!document.getElementById('account-login').hidden`) {
		au.js(`document.getElementById('account-login').click(); true`)
		if au.pad("Ana", "1234") {
			au.sleep(400)
			au.js(`scrollTo(0, 0); true`)
			au.snap("settings", "phone-list-signed-in", "signed in", light...)
			au.js(`document.querySelector('#settings-toc .sode__toc-sec:not([hidden])')?.click(); true`)
			au.sleep(400)
			au.snap("settings", "phone-first-section", "first entry of the list", light...)
		}
	}

	au.last = "phone panels"
	if au.open(srv.URL+"/panels", `!document.documentElement.hasAttribute('data-sode-lock') || !!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`) {
		if v, _ := au.b.evalTry(auditLocked); v == true {
			au.pad("Ana", "1234")
		}
		if au.wait("the list", `document.querySelectorAll('.sode-ov__item').length >= 5`) {
			au.snap("panels", "phone-list", "/panels on the phone", light...)
		}
	}
	au.last = "phone buttons panel"
	if au.open(srv.URL+"/panels/"+buttons+"?instance=Phone", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent || !!document.querySelector('.sode-panel__cell')`) {
		if v, _ := au.b.evalTry(auditLocked); v == true {
			au.pad("Ana", "1234")
		}
		if au.wait("named cells", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`) {
			au.snap("panel-buttons", "phone-idle", "Buttons panel on the phone", light...)
		}
	}
	au.last = "phone grid panel"
	if au.open(srv.URL+"/panels/"+grid+"?instance=Phone", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent || !!document.querySelector('.sode-gridpanel__xp:not([hidden])')`) {
		if v, _ := au.b.evalTry(auditLocked); v == true {
			au.pad("Ana", "1234")
		}
		if au.wait("the Grid", `!!document.querySelector('.sode-gridpanel__xp:not([hidden])')`) {
			au.sleep(400)
			au.snap("panel-grid", "phone-idle", "Grid panel on the phone", light...)
		}
	}
}

// auditApproval is a Trusted user's save that needs an Administrator's approval, and the approver's card.
func auditApproval(au *audit) {
	t := au.t
	sim := au.sim()
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role, c.Users[0].Persistent = config.RoleTrusted, true
		c.Users = append(c.Users, mkUser(t, "Bo", "567890"))
		withAdministrator(c)
	})
	srv := au.serve(a)
	approver(t, a, "Ada", "2468")
	au.start(true)

	au.open(srv.URL+"/#settings", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(au.b)
	au.js(`const i = document.getElementById('cfg-lockout'); i.value = '900'; i.dispatchEvent(new Event('input', { bubbles: true }));
		document.getElementById('settings-save').click(); true`)
	if au.wait("review", `!!document.getElementById('review-save')?.offsetParent`) {
		au.js(`document.getElementById('review-save').click(); true`)
		if au.wait("Request approval offered", `!!document.getElementById('approval-request')?.offsetParent && !document.getElementById('approval-request').disabled`) {
			au.snap("settings", "approval-needed", "a Trusted user's Save")
			au.js(`document.getElementById('approval-request').click(); true`)
			if au.wait("Waiting for approval", `!!document.getElementById('approval-waiting')?.offsetParent`) {
				au.snap("settings", "approval-waiting-card", "Request approval")
			}
		}
	}

	au.last = "approver card"
	bo := dialPeer(t, a)
	bo.signIn("Bo", "567890")
	asked(t, bo.askSave(7, map[string]any{"hiddenDsts": "Studio B"}))
	if au.wait("approver card", `!!document.querySelector('[data-approval-card]')?.offsetParent`) {
		au.unfocus()
		au.snap("settings", "approval-approver-card", "another user (Bo) asks for a save")
		// The unsaved edit makes the first Home key warn and the second discard it. A navigation would stop on
		// the page's beforeunload prompt instead.
		home := `document.documentElement.dataset.view !== 'settings'`
		for i := 0; i < 3; i++ {
			if v, _ := au.b.evalTry(home); v == true {
				break
			}
			au.js(`document.activeElement?.blur(); true`)
			realKeyMods(au.b, "H", "KeyH", 72, modAlt|modShift)
			au.sleep(500)
		}
		if au.wait("the card on the main page", home+` && !!document.querySelector('[data-approval-card]')?.offsetParent`) {
			au.park()
			au.snap("main", "approval-approver-card", "the card on the main page")
		}
	}
}

const auditNotReached = `
- Panel editor template pickers: only reached where the editor bar shows them.
`

func writeAuditIndex(t *testing.T, dir string) {
	files, _ := filepath.Glob(filepath.Join(dir, ".audit-*.json"))
	var frags []auditFrag
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var fr auditFrag
		if json.Unmarshal(data, &fr) == nil {
			frags = append(frags, fr)
		}
	}
	sort.Slice(frags, func(i, j int) bool { return frags[i].Block < frags[j].Block })
	var sb strings.Builder
	n := 0
	for _, fr := range frags {
		n += len(fr.Rows)
	}
	fmt.Fprintf(&sb, "# Audit screenshots\n\nMade by `TestChromeAuditCapture` (internal/app/auditcapture_browser_test.go) against swp08sim. %d PNGs. "+
		"Clock times, dates, ages, ports and keys in the shown text are fixed values, so two runs match. "+
		"Each state's accessibility tree and Tab order is in the A11y file; `TestChromeAuditCompare` compares two runs. "+
		"Beside it, the .measures file has the box, font and colors of each visible control and text, for each theme. "+
		"Page errors are in [errors.md](errors.md), since they change from run to run.\n\n", n)
	sb.WriteString("| File | Page | State | Viewport | Theme | How reached | A11y |\n|---|---|---|---|---|---|---|\n")
	cell := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ") }
	var errs strings.Builder
	errs.WriteString("# Page errors\n\nConsole errors and failed loads seen at each shot. Ports and panel IDs are replaced. Which ones show depends on timing.\n\n| File | Page errors |\n|---|---|\n")
	port, id := regexp.MustCompile(`(127\.0\.0\.1|localhost):\d+`), regexp.MustCompile(`\bp-[0-9a-f]{8}\b`)
	for _, fr := range frags {
		for _, r := range fr.Rows {
			a11y := ""
			if r.A11y != "" {
				a11y = fmt.Sprintf("[%s](%s)", strings.TrimPrefix(r.A11y, ".a11y/"), r.A11y)
			}
			fmt.Fprintf(&sb, "| [%s](%s) | %s | %s | %s | %s | %s | %s |\n", r.File, r.File, cell(r.Page), cell(r.State), r.View, r.Theme, cell(r.How), a11y)
			if r.Errs != "" {
				e := id.ReplaceAllString(port.ReplaceAllString(r.Errs, "$1:PORT"), "p-ID")
				fmt.Fprintf(&errs, "| [%s](%s) | %s |\n", r.File, r.File, cell(e))
			}
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "errors.md"), []byte(errs.String()), 0o644); err != nil {
		t.Error(err)
	}
	if refs, _ := filepath.Glob(filepath.Join(dir, "ref-main-grid-*.png")); len(refs) > 0 {
		sb.WriteString("\n## Reference: Grid panel on origin/main (before the kit move)\n\nMade by a throwaway test in a scratch worktree of origin/main, same panel and presses as the panel-grid rows (idle, crosspoints 12/4 and 13/5 staged, then routed), 1920x1080.\n\n")
		for _, r := range refs {
			fmt.Fprintf(&sb, "- [%s](%s)\n", filepath.Base(r), filepath.Base(r))
		}
	}
	sb.WriteString("\n## Not reached\n\nStates the capture tried and missed:\n\n")
	missed := false
	for _, fr := range frags {
		for _, m := range fr.Misses {
			fmt.Fprintf(&sb, "- %s\n", m)
			missed = true
		}
	}
	if !missed {
		sb.WriteString("- None.\n")
	}
	sb.WriteString("\nStates the capture does not try:\n" + auditNotReached)
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(sb.String()), 0o644); err != nil {
		t.Error(err)
	}
}

// TestChromeAuditCompare compares the capture in SODE_AUDIT_DIR with the one in SODE_AUDIT_BASE, state by state.
// A changed role, state, nesting or Tab stop fails; added words are a warning (audit/spec.md section 4). Pixel
// changes are facts for the reviewer, never a failure. It writes compare.md into SODE_AUDIT_DIR.
func TestChromeAuditCompare(t *testing.T) {
	base, dir := os.Getenv("SODE_AUDIT_BASE"), os.Getenv("SODE_AUDIT_DIR")
	if base == "" || dir == "" {
		t.Skip("audit compare runs only with SODE_AUDIT_BASE and SODE_AUDIT_DIR set")
	}
	was, now := loadAuditStates(t, base), loadAuditStates(t, dir)
	keys := map[string]bool{}
	for k := range was {
		keys[k] = true
	}
	for k := range now {
		keys[k] = true
	}
	order := make([]string, 0, len(keys))
	for k := range keys {
		order = append(order, k)
	}
	sort.Strings(order)
	wasPNG, nowPNG := auditShotFiles(base), auditShotFiles(dir)
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Audit compare\n\nBase %s, new %s.\n\n", base, dir)
	fails, warns, same := 0, 0, 0
	for _, k := range order {
		x, y := was[k], now[k]
		var bad, warn, px []string
		switch {
		case y == nil:
			bad = append(bad, "state not captured in the new run")
		case x == nil:
			warn = append(warn, "new state, not in the base")
		default:
			bad, warn = compareAuditState(x, y)
		}
		for _, th := range []string{"light", "dark"} {
			a, b := wasPNG[k+"|"+th], nowPNG[k+"|"+th]
			if a == "" || b == "" {
				continue
			}
			if d := pngDiff(filepath.Join(base, a), filepath.Join(dir, b)); d != "" {
				px = append(px, th+": "+d)
			}
		}
		if len(bad)+len(warn)+len(px) == 0 {
			same++
			continue
		}
		fmt.Fprintf(&sb, "## %s\n\n", k)
		for _, s := range bad {
			fmt.Fprintf(&sb, "- FAIL %s\n", s)
		}
		for _, s := range warn {
			fmt.Fprintf(&sb, "- warn %s\n", s)
		}
		for _, s := range px {
			fmt.Fprintf(&sb, "- pixels %s\n", s)
		}
		sb.WriteString("\n")
		if len(bad) > 0 {
			fails++
			if len(bad) > 6 {
				bad = append(bad[:6], fmt.Sprintf("and %d more", len(bad)-6))
			}
			t.Errorf("%s:\n  %s", k, strings.Join(bad, "\n  "))
		}
		if len(warn) > 0 {
			warns++
			t.Logf("%s (warning):\n  %s", k, strings.Join(warn, "\n  "))
		}
		for _, s := range px {
			t.Logf("%s: pixels %s", k, s)
		}
	}
	fmt.Fprintf(&sb, "%d states: %d unchanged, %d with failures, %d with warnings.\n", len(order), same, fails, warns)
	t.Logf("%d states: %d unchanged, %d with failures, %d with warnings (compare.md)", len(order), same, fails, warns)
	if err := os.WriteFile(filepath.Join(dir, "compare.md"), []byte(sb.String()), 0o644); err != nil {
		t.Error(err)
	}
}

func loadAuditStates(t *testing.T, dir string) map[string]*auditState {
	files, _ := filepath.Glob(filepath.Join(dir, ".a11y", "*.json"))
	if len(files) == 0 {
		t.Fatalf("no .a11y/*.json in %s", dir)
	}
	out := map[string]*auditState{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var st auditState
		if err := json.Unmarshal(data, &st); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if out[st.Key] != nil {
			t.Fatalf("%s: state %s is in two files", f, st.Key)
		}
		out[st.Key] = &st
	}
	return out
}

// auditShotFiles maps page|state|viewport|theme to its PNG, from the group files.
func auditShotFiles(dir string) map[string]string {
	out := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(dir, ".audit-*.json"))
	for _, f := range files {
		var fr auditFrag
		if data, err := os.ReadFile(f); err == nil && json.Unmarshal(data, &fr) == nil {
			for _, r := range fr.Rows {
				out[r.Page+"|"+r.State+"|"+r.View+"|"+r.Theme] = r.File
			}
		}
	}
	return out
}

// colorFar is a change of more than 2 in a channel. Chrome's raster can change a channel by 1 from run to run on
// curves and text edges.
func colorFar(a, b color.RGBA) bool {
	d := func(x, y uint8) bool { return int(x)-int(y) > 2 || int(y)-int(x) > 2 }
	return d(a.R, b.R) || d(a.G, b.G) || d(a.B, b.B) || d(a.A, b.A)
}

// pngDiff gives the count and box of the pixels that differ, or "" when none do.
func pngDiff(a, b string) string {
	x, y := loadPNG(a), loadPNG(b)
	if x == nil || y == nil {
		return "cannot read"
	}
	if x.Bounds() != y.Bounds() {
		return fmt.Sprintf("size %v, was %v", y.Bounds().Size(), x.Bounds().Size())
	}
	n, box := 0, image.Rectangle{}
	bd := x.Bounds()
	for j := bd.Min.Y; j < bd.Max.Y; j++ {
		for i := bd.Min.X; i < bd.Max.X; i++ {
			if colorFar(x.RGBAAt(i, j), y.RGBAAt(i, j)) {
				n++
				box = box.Union(image.Rect(i, j, i+1, j+1))
			}
		}
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("%d differ in %v", n, box)
}

func loadPNG(p string) *image.RGBA {
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		return nil
	}
	if r, ok := im.(*image.RGBA); ok {
		return r
	}
	r := image.NewRGBA(im.Bounds())
	draw.Draw(r, r.Bounds(), im, im.Bounds().Min, draw.Src)
	return r
}

// axLine is one node of a flat tree: text nodes become the text of their parent.
type axLine struct {
	Key, Name, Value, Text, States string
}

func axFlat(n *axNode, parent string, out *[]axLine) {
	if n == nil {
		return
	}
	i := len(*out)
	*out = append(*out, axLine{Key: parent + "> " + n.Role, Name: n.Name, Value: n.Value, States: strings.Join(n.States, " ")})
	var text []string
	for _, k := range n.Kids {
		if k.Role == "StaticText" {
			text = append(text, k.Name)
			continue
		}
		axFlat(k, (*out)[i].Key+" ", out)
	}
	(*out)[i].Text = strings.Join(text, " ")
}

// addedWords is true when now holds every word of was, in order: words were only added.
func addedWords(was, now string) bool {
	// Case is style (text-transform shows in names), so it does not count.
	w, n := strings.Fields(strings.ToLower(was)), strings.Fields(strings.ToLower(now))
	j := 0
	for _, x := range n {
		if j < len(w) && x == w[j] {
			j++
		}
	}
	return j == len(w)
}

// lcs pairs the items of a and b that eq matches, in order. It gives the pairs as index pairs.
func lcs(na, nb int, eq func(i, j int) bool) [][2]int {
	tbl := make([][]int32, na+1)
	for i := range tbl {
		tbl[i] = make([]int32, nb+1)
	}
	for i := na - 1; i >= 0; i-- {
		for j := nb - 1; j >= 0; j-- {
			if eq(i, j) {
				tbl[i][j] = tbl[i+1][j+1] + 1
			} else {
				tbl[i][j] = max(tbl[i+1][j], tbl[i][j+1])
			}
		}
	}
	var out [][2]int
	for i, j := 0, 0; i < na && j < nb; {
		switch {
		case eq(i, j) && tbl[i][j] == tbl[i+1][j+1]+1:
			out = append(out, [2]int{i, j})
			i++
			j++
		case tbl[i+1][j] >= tbl[i][j+1]:
			i++
		default:
			j++
		}
	}
	return out
}

// textChange sorts one text change: added words warn, any other change fails.
func textChange(what, was, now string, bad, warn *[]string) {
	if was == now {
		return
	}
	msg := fmt.Sprintf("%s %q, was %q", what, now, was)
	if addedWords(was, now) {
		*warn = append(*warn, msg)
	} else {
		*bad = append(*bad, msg)
	}
}

// A textOnly node can come with added words and no control, so an extra one is a warning.
var textOnly = map[string]bool{"paragraph": true, "StaticText": true, "LabelText": true, "note": true, "status": true, "strong": true, "emphasis": true}

func compareAuditState(x, y *auditState) (bad, warn []string) {
	if x.Tree == nil || y.Tree == nil {
		return []string{"no accessibility tree in one of the runs"}, nil
	}
	var a, b []axLine
	axFlat(x.Tree, "", &a)
	axFlat(y.Tree, "", &b)
	pairs := lcs(len(a), len(b), func(i, j int) bool { return a[i].Key == b[j].Key })
	ai, bi := 0, 0
	gone := func(l axLine, sign string) {
		role := l.Key[strings.LastIndex(l.Key, "> ")+2:]
		label := l.Name
		if label == "" {
			label = l.Text
		}
		msg := fmt.Sprintf("%s %s %q %s", sign, short(l.Key), label, l.States)
		if textOnly[role] && !strings.Contains(l.States, "focusable") && sign == "extra" {
			warn = append(warn, msg)
		} else {
			bad = append(bad, msg)
		}
	}
	for _, p := range append(pairs, [2]int{len(a), len(b)}) {
		for ; ai < p[0]; ai++ {
			gone(a[ai], "missing")
		}
		for ; bi < p[1]; bi++ {
			gone(b[bi], "extra")
		}
		if p[0] == len(a) {
			break
		}
		o, n := a[p[0]], b[p[1]]
		if o.States != n.States {
			bad = append(bad, fmt.Sprintf("%s %q states [%s], was [%s]", short(n.Key), n.Name, n.States, o.States))
		}
		textChange(short(n.Key)+" name", o.Name, n.Name, &bad, &warn)
		textChange(short(n.Key)+" value", o.Value, n.Value, &bad, &warn)
		textChange(short(n.Key)+" text", o.Text, n.Text, &bad, &warn)
		ai, bi = p[0]+1, p[1]+1
	}

	switch {
	case x.TabSkipped != "" || y.TabSkipped != "":
		if x.TabSkipped != y.TabSkipped {
			bad = append(bad, fmt.Sprintf("Tab walk skipped %q, was %q", y.TabSkipped, x.TabSkipped))
		}
	default:
		role := func(s string) string { return s[:strings.IndexByte(s+" ", ' ')] }
		name := func(s string) string { return strings.Trim(s[strings.IndexByte(s+" ", ' ')+1:], `"`) }
		tp := lcs(len(x.Tab), len(y.Tab), func(i, j int) bool {
			return role(x.Tab[i]) == role(y.Tab[j]) && addedWords(name(x.Tab[i]), name(y.Tab[j]))
		})
		ti, tj := 0, 0
		for _, p := range append(tp, [2]int{len(x.Tab), len(y.Tab)}) {
			for ; ti < p[0]; ti++ {
				bad = append(bad, fmt.Sprintf("Tab stop %d missing: %s", ti+1, x.Tab[ti]))
			}
			for ; tj < p[1]; tj++ {
				bad = append(bad, fmt.Sprintf("Tab stop %d extra: %s", tj+1, y.Tab[tj]))
			}
			if p[0] == len(x.Tab) {
				break
			}
			if x.Tab[p[0]] != y.Tab[p[1]] {
				warn = append(warn, fmt.Sprintf("Tab stop %d %s, was %s", p[1]+1, y.Tab[p[1]], x.Tab[p[0]]))
			}
			ti, tj = p[0]+1, p[1]+1
		}
	}
	return bad, warn
}

// short is the end of a role path, enough to find the node in a report.
func short(key string) string {
	p := strings.Split(key, " > ")
	if len(p) > 3 {
		p = p[len(p)-3:]
	}
	return strings.Join(p, " > ")
}

// panel gives a fixed shown name to a panel ID, in the order the group makes them.
func (au *audit) panel(id string) string {
	if au.ids[id] == "" {
		au.ids[id] = fmt.Sprintf("p-%08d", len(au.ids)+1)
	}
	return id
}

// fixTree puts the tree's names and values through the page's norm rules.
func (au *audit) fixTree(root *axNode) {
	var all []*string
	var walk func(n *axNode)
	walk = func(n *axNode) {
		all = append(all, &n.Name, &n.Value)
		for _, k := range n.Kids {
			walk(k)
		}
	}
	if root == nil {
		return
	}
	walk(root)
	list := make([]string, len(all))
	for i, p := range all {
		list[i] = *p
	}
	q, _ := json.Marshal(list)
	got, ok := au.js(`window.__audit.fixAll(` + string(q) + `)`).([]any)
	if !ok || len(got) != len(all) {
		au.miss("could not fix the tree's text")
		return
	}
	for i, p := range all {
		*p, _ = got[i].(string)
	}
}
