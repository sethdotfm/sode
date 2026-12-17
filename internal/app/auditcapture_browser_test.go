package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// Audit capture: PNGs of every page and state for a UI design review (audit/rubric.md). It runs only with
// SODE_AUDIT_DIR set, so CI skips it. Each group has its own browser, simulators and number block. A group that
// stops early renumbers nothing, and the index still lists what it reached.

type auditRow struct{ File, Page, State, View, Theme, How, Errs string }

type auditFrag struct {
	Block  int
	Group  string
	Rows   []auditRow
	Misses []string
	Done   bool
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
}

func auditDir(t *testing.T) string {
	dir := os.Getenv("SODE_AUDIT_DIR")
	if dir == "" {
		t.Skip("audit capture runs only with SODE_AUDIT_DIR set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runAudit(t *testing.T, dir string, block int, group string, fn func(au *audit)) {
	t.Run(group, func(st *testing.T) {
		au := &audit{t: st, dir: dir, frag: auditFrag{Block: block, Group: group}}
		old, _ := filepath.Glob(filepath.Join(dir, fmt.Sprintf("%d??-*.png", block/100)))
		for _, f := range old {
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

// start opens the group's browser. mouse gives Chrome a mouse (hover: hover), as a desktop user has.
func (au *audit) start(mouse bool) {
	if mouse {
		au.b = startBrowser(au.t, mouseFlags...)
	} else {
		au.b = startBrowser(au.t)
	}
	// Reduced motion: section jumps scroll at once and dialogs open without a half-drawn frame.
	au.b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	au.size(1920, 1080, false)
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

// settle waits for the fonts, two frames and the end of every finite animation (at most 1.5 s).
const auditSettle = `(async () => {
	await document.fonts.ready;
	const frame = () => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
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

// snapFull shoots the whole page when it scrolls.
func (au *audit) snapFull(page, state, how string, themes ...string) {
	au.shoot(page, state, how, true, themes)
}

func (au *audit) shoot(page, state, how string, full bool, themes []string) {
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
	for _, th := range themes {
		au.js(`import('./device.js').then((m) => { m.setPref('theme', '` + th + `'); return true; })`)
		au.wait("theme "+th, `document.documentElement.dataset.theme === '`+th+`'`)
		au.js(auditSettle)
		au.capture(page, state, how, th, full)
	}
	if themes[len(themes)-1] != "light" {
		au.js(`import('./device.js').then((m) => { m.setPref('theme', 'light'); return true; })`)
		au.wait("theme light", `document.documentElement.dataset.theme === 'light'`)
	}
}

var auditSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

func auditSlug(s string) string {
	s = strings.Trim(auditSlugRe.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 48 {
		s = strings.TrimRight(s[:48], "-")
	}
	return s
}

func (au *audit) capture(page, state, how, theme string, full bool) {
	params := map[string]any{"format": "png"}
	if full {
		if d, ok := au.js(`[innerWidth, innerHeight, Math.ceil(Math.max(document.documentElement.scrollHeight, document.body?.scrollHeight || 0))]`).([]any); ok && len(d) == 3 {
			w, h, sh := d[0].(float64), d[1].(float64), d[2].(float64)
			if sh > h+2 {
				params["captureBeyondViewport"] = true
				params["clip"] = map[string]any{"x": 0, "y": 0, "width": w, "height": min(sh, 16000), "scale": 1}
			}
		}
	}
	raw, err := au.b.send("Page.captureScreenshot", params)
	if err != "" {
		au.miss("screenshot failed: " + err)
		return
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
		return
	}
	p := au.b.problems()
	var errs string
	if len(p) > au.errs {
		errs = strings.Join(p[au.errs:], " | ")
		au.errs = len(p)
	}
	if full && params["clip"] != nil {
		how += " (full page)"
	}
	au.frag.Rows = append(au.frag.Rows, auditRow{File: name, Page: page, State: state, View: view, Theme: theme, How: how, Errs: errs})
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

// answerConfirm answers the churning-letter confirm after its lockout.
func (au *audit) answerConfirm() bool {
	if !au.wait("the confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`) {
		return false
	}
	au.js(`(() => { const k = /\((\w)\)/.exec(document.getElementById('confirm-ok').textContent)?.[1]?.toLowerCase();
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

// tabsIn shoots each tab of the tab bar in the element that the JS expression box gives, in order.
func (au *audit) tabsIn(box, page, prefix, how string) {
	list := `[...((` + box + `)?.querySelectorAll('[role="tab"]') || [])].filter((x) => x.getClientRects().length && !x.disabled)`
	n, _ := au.js(list + `.length`).(float64)
	if n == 0 {
		au.miss("no tabs in " + box)
	}
	for i := 0; i < int(n); i++ {
		label, _ := au.js(fmt.Sprintf(`(() => { const x = %s[%d]; x.click(); return x.textContent.trim(); })()`, list, i)).(string)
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
}

// auditMainReady is the main page with its router's names and every level pick.
const auditMainReady = `document.documentElement.dataset.conn === 'up' && document.querySelectorAll('#lvl-pick > button').length === 17`

func auditMain(au *audit) {
	t := au.t
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Presets = []config.Preset{
			{ID: "p-in", Name: "Studio In", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}},
			{ID: "p-out", Name: "Studio Out", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst+1)}},
		}
		c.Bookmarks = []config.Bookmark{
			{Key: "preset:global:p-in", Label: "Studio In"},
			{Key: "preset:global:p-out", Label: "Studio Out"},
			{Key: "preset:global:gone", Label: "Gone show"},
			{URL: "https://example.com/rundown", Label: "Rundown", NewTab: true},
		}
	})
	srv := seamServer(t, a)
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
			if au.answerConfirm() && au.wait("Success", `/Success/.test(document.getElementById('result').textContent)`) {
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
	if au.wait("Clear is on", `!!document.querySelector('#flip[data-sode-tip]') || !!document.querySelector('#patch-view [data-sode-tip]:not([disabled])')`) {
		hoverAt(au.b, `(document.querySelector('#flip[data-sode-tip]') || document.querySelector('#patch-view [data-sode-tip]:not([disabled])'))`)
		if au.wait("a tip", `(() => { const t = document.querySelector('body > .sode__tip'); return !!t && !t.hidden && t.getBoundingClientRect().width > 0; })()`) {
			au.snap("main", "tooltip", "mouse over a control with a tip")
		}
		au.park()
	}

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

	au.last = "bookmark editor"
	if au.click("#patch-view [data-presets] .sode__chipbtn") && au.wait("the bookmark editor", `!!document.getElementById('bm-dialog')?.offsetParent`) {
		au.snap("main", "bookmarks-editor", "edit button at the end of the Bookmarks strip")
		au.esc()
		if !au.wait("the bookmark editor closes", `!document.getElementById('bm-dialog')?.offsetParent`) {
			au.b.reload()
		}
	}

	au.last = "preset editor"
	au.js(`import('/presets.js').then((m) => (m.openPresets(), true))`)
	if au.wait("the preset editor", `[...document.querySelectorAll('button')].some((x) => x.offsetParent && x.textContent === 'Add from Patch Boxes…')`) {
		au.snap("main", "preset-editor", "presets.js openPresets() (Presets entry)")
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
	au.size(1920, 1080, false)
	au.pref("density", "3")
	if au.wait("Density 3", `document.documentElement.dataset.density === '3'`) {
		au.snap("main", "idle-density-3", "This browser's Density 3", "light")
	}
	au.pref("density", "")
}

// auditRouters has two routers and a tie line, then stops router B (Degraded) and router A (Lost link).
func auditRouters(au *audit) {
	t := au.t
	simA, stopA := startSimStoppable(t)
	simB, stopB := startSimStoppable(t, simNames(t, "src 11 From A", "dst 3 Stage Mon"))
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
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
	au.wait("each box shows its default router", `document.getElementById('src-router').textContent === 'Router A'`)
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
					if au.wait("Success via the tie line", `/Success/.test(document.getElementById('result').textContent)`) {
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
}

func auditSettings(au *audit) {
	t := au.t
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Users[0].Persistent = true
		bo := mkUser(t, "Bo", "5678")
		cy := mkUser(t, "Cy", "")
		c.Users = append(c.Users, bo, cy)
		c.Presets = []config.Preset{{ID: "p-in", Name: "Studio In", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}}}
	})
	srv := seamServer(t, a)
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
	for _, s := range secs {
		name := s.(string)
		au.js(`(() => { const s = document.querySelector('fieldset[data-section="` + name + `"]'); s.scrollIntoView({block: 'start'}); dispatchEvent(new Event('scroll')); return true; })()`)
		au.sleep(300)
		au.snap("settings", "section-"+name, "Settings, scrolled to the section")
	}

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
	au.size(1920, 1080, false)
	au.pref("density", "3")
	if au.wait("Density 3", `document.documentElement.dataset.density === '3'`) {
		au.js(look)
		au.snap("settings", "section-everyone-defaults-density-3", "This browser's Density 3", "light")
	}
	au.pref("density", "")
}

func auditPages(au *audit) {
	t := au.t
	sim := startSim(t)
	au.start(true)

	au.last = "wizard"
	w := seamServer(t, setupApp(t, func(c *config.Config) { c.Routers[0].Address = sim }))
	if au.open(w.URL+"/", `!document.getElementById('setup').hidden && document.getElementById('setup-title').textContent === 'Set up Sode'`) {
		au.snap("wizard", "step-1-user-empty", "fresh install, no users")
		typeIn := func(id, v string) {
			au.js(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + v + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
		}
		typeIn("setup-name", "Ada")
		typeIn("setup-pin", "2468")
		typeIn("setup-pin2", "2469")
		au.sleep(300)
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

	sim2 := startSim(t)
	a := simApp(t, sim2, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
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
	sim3 := startSim(t)
	a3 := simApp(t, sim3, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv3 := seamServer(t, a3)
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
}

// auditPanelSet makes the panels of the panel groups: a Buttons panel with every common cell, a Grid panel, and two
// more for the list.
func auditPanelSet(t *testing.T, a *App, key string) (buttons, grid string) {
	buttons = makePanel(t, a, key, fmt.Sprintf(`{"name":"Studio A","rows":4,"cols":8,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"destination","n":3},
		{"r":2,"c":1,"kind":"source","n":%d},{"r":2,"c":2,"kind":"source","n":4},{"r":2,"c":3,"kind":"source","n":5},
		{"r":1,"c":7,"kind":"clear"},{"r":1,"c":8,"kind":"take"}],"settings":{"mode":"take"}}`, simDst, simSrc))
	grid = makePanel(t, a, key, `{"name":"Studio grid","type":"grid","settings":{"mode":"take","levels":[1,2]}}`)
	makePanel(t, a, key, `{"name":"Two rows","rows":2,"cols":8}`)
	makePanel(t, a, key, `{"name":"EVS 1"}`)
	makePanel(t, a, key, `{"name":"EVS 2"}`)
	return buttons, grid
}

func auditPanels(au *audit) {
	t := au.t
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Users = append(c.Users, mkUser(t, "Bo", "5678"))
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	studio, _ := auditPanelSet(t, a, ana)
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
	au.size(1920, 1080, false)
	au.pref("density", "3")
	if au.wait("Density 3", `document.documentElement.dataset.density === '3'`) {
		au.snap("panels", "list-density-3", "This browser's Density 3", "light")
	}
	au.pref("density", "")
}

func auditEditor(au *audit) {
	t := au.t
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons, grid := auditPanelSet(t, a, ana)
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
		au.esc()
		au.sleep(300)
		au.snap("editor", "buttons-cell-selected", "then Esc")
		au.tabsIn(`document.getElementById('ed-side')`, "editor", "buttons", "Buttons panel, cell selected")
		pressSquare(au.b, 3, 5, false)
		au.sleep(300)
		au.snap("editor", "buttons-empty-square-selected", "an empty square pressed")
		menus(au, "editor", "buttons")
		au.last = "templates"
		if au.wait("Templates", `[...document.querySelectorAll('button')].some((x) => x.offsetParent && x.textContent.trim() === 'Templates')`) {
			au.js(`[...document.querySelectorAll('button')].find((x) => x.offsetParent && x.textContent.trim() === 'Templates').click(); true`)
			au.sleep(500)
			au.snap("editor", "buttons-templates", "Templates in the editor bar")
			au.esc()
			au.sleep(300)
		}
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
		au.js(`document.querySelector('#ed-sources-list li[data-id="7"]')?.click(); true`)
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
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons, grid := auditPanelSet(t, a, ana)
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
			au.size(1920, 1080, false)
			au.pref("density", "3")
			if au.wait("Density 3", `document.documentElement.dataset.density === '3'`) {
				au.snap("panel-grid", "routed-density-3", "This browser's Density 3", "light")
			}
			au.pref("density", "")
		}
	}
}

// auditPhone is the phone layout: a touch window of 390x844 with no mouse.
func auditPhone(au *audit) {
	t := au.t
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons, grid := auditPanelSet(t, a, ana)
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
		au.js(`document.getElementById('m-src')?.click(); true`)
		au.sleep(500)
		au.snap("main", "phone-compose-source", "Source step pressed", light...)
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
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role, c.Users[0].Persistent = config.RoleTrusted, true
		c.Users = append(c.Users, mkUser(t, "Bo", "567890"))
		withAdministrator(c)
	})
	srv := seamServer(t, a)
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
		au.snap("settings", "approval-approver-card", "another user (Bo) asks for a save")
		au.js(`location.hash = ''; true`)
		au.sleep(600)
		if v, _ := au.b.evalTry(`!!document.querySelector('[data-approval-card]')?.offsetParent`); v == true {
			au.snap("main", "approval-approver-card", "the card on the main page")
		}
	}
}

const auditNotReached = `
- Setup wait page ("Take control" while another browser runs the wizard): needs a second browser in the wizard; not captured.
- Main page multi-destination chips and the Destination box's router list menu (a touch hold on the router chip): not captured.
- Panel kiosk mode, Public and Both panels, keyed links and the ended-key note: not captured.
- Native fire mode (router salvos) and Broken presets banner: not captured.
- Panel editor art tool, icon library and template pickers: only reached where a tab shows them.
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
	fmt.Fprintf(&sb, "# Audit screenshots\n\nMade by `TestChromeAuditCapture` (internal/app/auditcapture_browser_test.go) against swp08sim. %d PNGs.\n\n", n)
	sb.WriteString("| File | Page | State | Viewport | Theme | How reached | Page errors |\n|---|---|---|---|---|---|---|\n")
	cell := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ") }
	for _, fr := range frags {
		for _, r := range fr.Rows {
			fmt.Fprintf(&sb, "| [%s](%s) | %s | %s | %s | %s | %s | %s |\n", r.File, r.File, cell(r.Page), cell(r.State), r.View, r.Theme, cell(r.How), cell(r.Errs))
		}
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
