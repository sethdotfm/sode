package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// The Grid popup, the Tie line picker and the dialogs of the phone layout, at two screens and three Scales.

// phoneFault gives what a person cannot read or reach in root, or "". mains are the selectors of its main actions. Each
// one is whole over the keyboard, and at least 44 px high.
const phoneFault = `((root, mains) => {
	if (!root) return 'not shown';
	const vv = document.documentElement.style, top = parseFloat(vv.getPropertyValue('--vvt')) || 0;
	const low = top + Math.min(innerHeight, parseFloat(vv.getPropertyValue('--vvh')) || innerHeight);
	const bad = [];
	const shown = (e) => e.getClientRects().length > 0 && e.checkVisibility({ visibilityProperty: true });
	const words = (e) => (e.getAttribute('aria-label') || e.textContent || e.placeholder || '').trim().replace(/\s+/g, ' ').slice(0, 40);
	for (const sel of mains) {
		const e = [...root.querySelectorAll(sel)].find(shown);
		if (!e) { bad.push(sel + ' does not show'); continue; }
		const r = e.getBoundingClientRect();
		if (r.height < 43.5) bad.push('"' + words(e) + '" is ' + r.height.toFixed(1) + ' px high');
		if (r.top < top - 0.5 || r.bottom > low + 0.5 || r.left < -0.5 || r.right > innerWidth + 0.5) bad.push('"' + words(e) + '" is out of view');
		const at = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
		if (at && !e.contains(at) && !at.contains(e)) bad.push('"' + words(e) + '" is covered');
	}
	// A line box is taller than its letters, so words can pass an edge by a few pixels.
	const slack = 3;
	const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
	for (let n; (n = walk.nextNode());) {
		const own = n.parentElement;
		if (!n.data.trim() || !shown(own) || own.closest('.bl-sr-only, option')) continue;
		if (/\((Enter|Esc|⏎)\)|\bEsc\b|\bEnter\b/.test(n.data) || own.closest('kbd')) bad.push('a key name: "' + n.data.trim().slice(0, 40) + '"');
		const g = document.createRange();
		g.selectNodeContents(n);
		const rects = [...g.getClientRects()];
		let x = true, y = true;
		for (let p = own; p && (x || y); p = p.parentElement) {
			const s = getComputedStyle(p), c = p.getBoundingClientRect();
			const clips = (o) => o === 'hidden' || o === 'clip', scrolls = (o) => o === 'auto' || o === 'scroll';
			const cut = rects.find((r) => (x && clips(s.overflowX) && (r.right > c.right + 1 || r.left < c.left - 1)) || (y && clips(s.overflowY) && (r.bottom > c.bottom + slack || r.top < c.top - slack)));
			// With the keyboard up on the smallest phone, the grid gives its room to the search boxes.
			if (scrolls(s.overflowY) && p.clientHeight < Math.min(40, p.scrollHeight) && !p.matches('[data-kbd] .sode-gridpanel__scroll')) { bad.push('"' + n.data.trim().slice(0, 40) + '" is in a box of ' + p.clientHeight + ' px'); break; }
			if (cut) { bad.push('"' + n.data.trim().slice(0, 40) + '" is cut off'); break; }
			if (scrolls(s.overflowX)) x = false;
			if (scrolls(s.overflowY)) y = false;
			if (p === root) {
				if (x && rects.some((r) => r.right > innerWidth + 1 || r.left < -1)) bad.push('"' + n.data.trim().slice(0, 40) + '" is off the screen');
				break;
			}
		}
	}
	for (const e of root.querySelectorAll('input[placeholder]')) {
		if (!shown(e) || e.value) continue;
		const s = getComputedStyle(e), c = document.createElement('canvas').getContext('2d');
		c.font = s.font;
		if (c.measureText(e.placeholder).width > e.clientWidth - parseFloat(s.paddingLeft) - parseFloat(s.paddingRight) + 1) bad.push('the placeholder "' + e.placeholder + '" is cut off');
	}
	return [...new Set(bad)].slice(0, 8).join('\n  ');
})`

type phoneDialogView struct {
	w, h  int
	scale string
}

func (v phoneDialogView) String() string { return fmt.Sprintf("%dx%d-%s", v.w, v.h, v.scale) }

var phoneDialogViews = []phoneDialogView{{390, 844, "100"}, {390, 844, "130"}, {390, 844, "150"}, {320, 568, "100"}, {320, 568, "130"}, {320, 568, "150"}}

// phoneDialogSize sets the screen and the Scale. The page keeps its state.
func (b *tab) phoneDialogSize(v phoneDialogView) {
	b.t.Helper()
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": v.h, "deviceScaleFactor": 2, "mobile": true})
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', '` + v.scale + `'); return true; })`)
	b.waitFor("the size "+v.String(), fmt.Sprintf(`innerWidth === %d && innerHeight === %d && parseFloat(getComputedStyle(document.documentElement).fontSize) === 16 * %s / 100`, v.w, v.h, v.scale))
	b.eval(`new Promise((r) => setTimeout(() => r(true), 250))`)
}

// phoneKeyboard is the on-screen keyboard as iOS shows it: the page keeps its height and the visual viewport loses px.
// mobile.js writes the same two marks.
func (b *tab) phoneKeyboard(px int) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`(() => { const d = document.documentElement, up = %d; d.toggleAttribute('data-kbd', up > 0); d.style.setProperty('--vvh', innerHeight - up + 'px'); return true; })()`, px))
	b.eval(`new Promise((r) => setTimeout(() => r(true), 150))`)
}

// touchDrag moves one finger from (x, y) to (x2, y2).
func (b *tab) touchDrag(x, y, x2, y2 float64) {
	b.t.Helper()
	at := func(kind string, pts ...map[string]any) {
		b.call("Input.dispatchTouchEvent", map[string]any{"type": kind, "touchPoints": append([]map[string]any{}, pts...)})
	}
	at("touchStart", map[string]any{"x": x, "y": y})
	for i := 1.0; i <= 8; i++ {
		time.Sleep(16 * time.Millisecond)
		at("touchMove", map[string]any{"x": x + (x2-x)*i/8, "y": y + (y2-y)*i/8})
	}
	at("touchEnd")
}

// phoneLook saves a picture and fails for each fault of phoneFault.
func (b *tab) phoneLook(what, root string, mains ...string) {
	b.t.Helper()
	b.shot(what)
	list, _ := json.Marshal(append([]string{}, mains...))
	if bad := evalText(b, phoneFault+`(document.querySelector('`+root+`'), `+string(list)+`)`); bad != "" {
		b.t.Errorf("%s:\n  %s", what, bad)
	}
}

// A router name has 16 characters at most.
const (
	phoneLongSrc = "SATELLITE RCVR W"
	phoneLongDst = "TRUCK MONITOR WM"
)

// phonePage is the phone layout on two simulated routers with 17 levels, long names and a Router lock. Seven tie lines go
// from router A to router B. protect signs Ana in with the Protect right.
func phonePage(t *testing.T, protect bool) (*tab, *App, string) {
	t.Helper()
	b := startBrowser(t)
	simA := startSim(t, "SIM_PROTECTS=12:0:0,1:2:9,3:1:112", simNames(t, "src 10 "+phoneLongSrc, "src 50 WMWM MACHINE WMW", "dst 1 TRANSMISSION 2", "dst 3 MONITOR WALL LFT"))
	names := []string{"dst 1 " + phoneLongDst, "dst 2 REPLAY 1", "dst 3 REPLAY 2"}
	var ties []config.TieLine
	for i := range 7 {
		names = append(names, fmt.Sprintf("src %d TIE FROM A %d", 11+i, i+1))
	}
	simB := startSim(t, simNames(t, names...))
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) {
		c.Routers[0].NameLength, c.Routers[1].NameLength = 16, 16
		if protect {
			c.Users[0].Role = config.RoleAdministrator
			c.Routers[0].ProtectDevice = 126
		}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], phoneLongDst)
	for i := range 7 {
		name := fmt.Sprintf("TIE %d", i+1)
		if i == 1 {
			name = "MACHINE ROOM TO TRUCK FIBER 2"
		}
		ties = append(ties, config.TieLine{ID: fmt.Sprintf("aaaaaaaaaaaaaaa%d", i+1), Name: name, From: config.Ref{Router: uids[0], N: 50 + i}, To: config.Ref{Router: uids[1], N: 11 + i}})
	}
	item := func(src int, dsts ...int) config.PresetItem {
		it := config.PresetItem{Src: config.Ref{Router: uids[0], N: src}}
		for _, d := range dsts {
			it.Dsts = append(it.Dsts, config.Ref{Router: uids[0], N: d})
		}
		return it
	}
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = ties
		c.Presets = []config.Preset{
			{ID: "p1", Name: "Evening show with every camera", Items: []config.PresetItem{item(12, 0), item(13, 2)}},
			{ID: "p2", Name: "Replay", Items: []config.PresetItem{item(8, 4)}},
		}
	})
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	p := stillPage{tab: b, url: srv.URL}
	if protect {
		p.home(false)
		b.eval(`document.getElementById('settings-open').click(); true`)
		signInSettings(b)
		b.eval(`document.getElementById('settings-exit').click(); true`)
		b.waitFor("the main page", `document.documentElement.dataset.view !== 'settings'`)
	}
	p.home(true)
	return b, a, srv.URL
}

// phoneDialogType types one step of the composer and presses Next. Several names add each one before the last.
func (b *tab) phoneDialogType(step string, names ...string) {
	b.t.Helper()
	for i, name := range names {
		b.waitFor("a match for "+name, `(() => { const t = document.getElementById('m-`+step+`'); t.focus(); t.value = '`+name+`'; t.dispatchEvent(new Event('input', { bubbles: true })); return document.querySelectorAll('#m-matches [role=option]').length > 0; })()`)
		if i < len(names)-1 {
			b.eval(`document.getElementById('m-add').click(); true`)
			continue
		}
		b.eval(`document.getElementById('m-go').click(); true`)
		b.waitFor("the next step", `document.getElementById('m-bar').dataset.step !== '`+step+`'`)
	}
}

// phoneResult says why the found destination is not in view or its row cannot be pressed, or "".
const phoneResult = `(() => {
	const f = document.querySelector('#grid-pop .sode-gridpanel__scroll').getBoundingClientRect();
	const d = [...document.querySelectorAll('#grid-pop .sode-gridpanel__dst')].find((n) => n.textContent.replace(/\s+/g, ' ').includes('Zoom Return 2') && n.offsetParent);
	if (!d) return 'the result has no row';
	const r = d.getBoundingClientRect(), y = (r.top + r.bottom) / 2;
	if (r.top < f.top - 1 || r.bottom > f.bottom + 1) return 'the result is out of view: ' + [r.top, r.bottom, f.top, f.bottom].map(Math.round);
	if (document.elementFromPoint(r.left + r.width / 2, y)?.closest('.sode-gridpanel__dst') !== d) return 'the result is covered';
	if (!document.elementFromPoint(r.right + 20, y)?.closest('.sode-gridpanel__xp, .sode-gridpanel__field')) return 'no crosspoint of the result can be pressed';
	return '';
})()`

// phoneRows is how many whole rows of crosspoints the Grid popup shows.
const phoneRows = `(() => {
	const f = document.querySelector('#grid-pop .sode-gridpanel__scroll').getBoundingClientRect();
	const head = document.querySelector('#grid-pop .sode-gridpanel__probe').getBoundingClientRect().height;
	return Math.floor((f.height - head) / document.querySelector('#grid-pop .sode-gridpanel__probe-xp').getBoundingClientRect().width);
})()`

// The Grid popup: Take and Clear are whole and in reach, and the search boxes and the level picks fit the screen. A
// name's Router lock is not cut, and a press on the grid moves no button.
func TestChromePhoneGridPopup(t *testing.T) {
	b, _, _ := phonePage(t, false)
	b.eval(`document.getElementById('m-grid').click(); true`)
	b.waitFor("the grid", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	const root = ".sode-gridpop__box"
	mains := []string{"#panel-take", "#panel-clear", ".sode-gridpop__close"}
	press := func(sel string) { b.eval(`document.querySelector('` + sel + `').click(); true`) }
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.phoneLook("grid-"+v.String(), root, mains...)
		rows, want := int(b.eval(phoneRows).(float64)), map[string]int{"390x844-100": 11, "320x568-100": 6}[v.String()]
		if rows < want {
			t.Errorf("%s shows %d rows of crosspoints, want %d", v, rows, want)
		}
		press(".sode-gridpop__search")
		b.phoneLook("grid-search-"+v.String(), root, append(mains, `#grid-pop [data-kind=srcs] input`, `#grid-pop [data-kind=dsts] input`)...)
		if w := b.eval(`document.querySelector('#grid-pop [data-kind=srcs] input').getBoundingClientRect().width / innerWidth`).(float64); w < 0.9 {
			t.Errorf("%s: a search box has %.2f of the width", v, w)
		}
		b.eval(`document.querySelector('#grid-pop [data-kind=dsts] input').focus(); true`)
		b.phoneKeyboard(map[int]int{844: 336, 568: 253}[v.h])
		b.eval(`(() => { const t = document.querySelector('#grid-pop [data-kind=dsts] input'); t.value = 'Zoom Return 2'; t.dispatchEvent(new Event('input', { bubbles: true })); return new Promise((r) => setTimeout(() => r(true), 200)); })()`)
		b.phoneLook("grid-search-kbd-"+v.String(), root, `#grid-pop [data-kind=dsts] input`)
		// The result is in view over the keyboard, with a crosspoint that a finger can press.
		if got := evalText(b, phoneResult); got != "" {
			t.Errorf("%s with the keyboard up: %s", v, got)
		}
		if n := b.eval(`(() => { const w = document.querySelector('#grid-pop [data-kind=dsts]'), i = w.querySelector('input'); return i.getBoundingClientRect().right - parseFloat(getComputedStyle(i).paddingRight) - w.querySelector('.sode-gridpanel__find-count').getBoundingClientRect().left; })()`).(float64); n > 0 {
			t.Errorf("%s: the count covers %v px of the typed name", v, n)
		}
		b.eval(`(() => { const t = document.querySelector('#grid-pop [data-kind=dsts] input'); t.value = ''; t.dispatchEvent(new Event('input', { bubbles: true })); t.blur(); return true; })()`)
		b.phoneKeyboard(0)
		press(".sode-gridpop .sode-gridpanel__lv")
		b.phoneLook("grid-levels-"+v.String(), root, append(mains, "#panel-lvl", "#panel-lvl-all")...)
		press(".sode-gridpop .sode-gridpanel__lv")
	}

	b.phoneDialogSize(phoneDialogViews[0])
	press(".sode-gridpop__search")
	b.eval(`(() => { const t = document.querySelector('#grid-pop [data-kind=dsts] input'); t.value = 'DSM'; t.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.phoneLook("grid-search-typed", root, append(mains, "#grid-pop [data-kind=dsts] .sode-gridpanel__find-step")...)
	b.eval(`(() => { const t = document.querySelector('#grid-pop [data-kind=dsts] input'); t.value = ''; t.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	press(".sode-gridpop__search")

	// A finger picks the result while the keyboard is up: the parts that come back must not move the press.
	b.phoneDialogSize(phoneDialogViews[5])
	press(".sode-gridpop__search")
	b.eval(`document.querySelector('#grid-pop [data-kind=dsts] input').focus(); true`)
	b.phoneKeyboard(253)
	b.eval(`(() => { const t = document.querySelector('#grid-pop [data-kind=dsts] input'); t.value = 'Zoom Return'; t.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.waitFor("the first result", `!!document.querySelector('#grid-pop [data-kind=dsts][data-counted]')`)
	tap(b, `document.querySelector('#grid-pop [data-kind=dsts] .sode-gridpanel__find-step[data-dir="1"]')`)
	b.waitFor("the next result is in view", phoneResult+` === ''`)
	b.eval(`(() => { const d = [...document.querySelectorAll('#grid-pop .sode-gridpanel__dst')].find((n) => n.textContent.replace(/\s+/g, ' ').includes('Zoom Return 2')); const r = d.getBoundingClientRect(); window.spot = document.elementFromPoint(r.right + 20, (r.top + r.bottom) / 2); return true; })()`)
	tap(b, `window.spot`)
	b.waitFor("the route to the result is staged", `/Zoom Return 2/.test([...document.querySelectorAll('#grid-pop .sode-gridpanel__dst')].filter((n) => /Staged/.test(n.textContent)).map((n) => n.textContent.replace(/\s+/g, ' ')).join())`)
	if n := b.eval(`document.querySelectorAll('#grid-pop .sode-gridpanel__xp[data-s="staged"]:not([hidden])').length`).(float64); n != 1 {
		t.Errorf("a press on the result staged %v routes, want 1", n)
	}
	b.phoneKeyboard(0)
	b.phoneLook("grid-search-picked", root, mains...)
	press("#panel-clear")
	b.eval(`(() => { const t = document.querySelector('#grid-pop [data-kind=dsts] input'); t.value = ''; t.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	press(".sode-gridpop__search")
	b.phoneDialogSize(phoneDialogViews[0])

	// Two staged routes, by a finger. The first one moves no button.
	gridShow(b, 1, 0)
	still := func(what string, act func(), until string) {
		t.Helper()
		b.eval(`document.querySelector('#grid-pop .sode-gridpanel__scroll').scrollTo(0, 0); true`)
		b.stillStart(root, "#panel-clear")
		act()
		b.waitFor(what, until)
		// The refusal takes the room of the last rows, so the grid stops drawing crosspoints below its edge.
		bad := slices.DeleteFunc(b.stillStop(`''`), func(m string) bool { return strings.Contains(m, " to ") && strings.HasSuffix(m, "disappeared") })
		if len(bad) > 0 {
			t.Errorf("%s: %s", what, strings.Join(bad, "\n  "))
		}
	}
	still("a route is staged", func() { tap(b, gridXp(1, 0)) }, `!document.getElementById('panel-take').disabled`)
	still("two routes are staged", func() { tap(b, gridXp(1, 2)) }, `document.getElementById('panel-take').textContent === 'Take 2'`)
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.phoneLook("grid-staged-"+v.String(), root, mains...)
		if got := evalText(b, `document.querySelector('.sode-gridpop__foot .sode-gridpanel__chip').innerText`); got != "2 staged" {
			t.Errorf("%s: the bar says %q", v, got)
		}
		// The widest numbers.
		b.eval(`(() => { const c = document.querySelector('.sode-gridpop__foot .sode-gridpanel__chip'); c.firstChild.data = '888 staged'; document.getElementById('panel-take').textContent = 'Take 888'; return true; })()`)
		b.phoneLook("grid-staged-888-"+v.String(), root, mains...)
		b.eval(`(() => { const c = document.querySelector('.sode-gridpop__foot .sode-gridpanel__chip'); c.firstChild.data = '2 staged'; document.getElementById('panel-take').textContent = 'Take 2'; return true; })()`)
	}
	b.phoneDialogSize(phoneDialogViews[0])
	// A press on a destination with a Router lock: the refusal names who holds it, whole.
	still("the refusal", func() { tap(b, gridXp(2, 1)) }, `document.querySelector('.sode-gridpop__note').innerText.includes('device 9')`)
	for _, v := range []phoneDialogView{phoneDialogViews[0], phoneDialogViews[3], phoneDialogViews[5]} {
		b.phoneDialogSize(v)
		tap(b, gridXp(1, 1))
		b.waitFor("the refusal", `document.querySelector('.sode-gridpop__note').innerText.includes('device 9')`)
		b.phoneLook("grid-refused-"+v.String(), root, mains...)
	}
	b.phoneDialogSize(phoneDialogViews[0])
	b.eval(`import('./device.js').then((m) => { m.setPref('theme', 'light'); m.setPref('density', '1'); return true; })`)
	b.phoneLook("grid-light-density-1", root, mains...)
	press("#panel-take")
	b.waitFor("the Confirm sheet", `!document.getElementById('m-sheet').hidden`)
	b.phoneLook("grid-confirm", "#m-sheet")
	b.check()
}

// A router with one level has no Levels box. The Grid popup of a phone still has Take and Clear.
func TestChromePhoneGridPopupOneLevel(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Routers[0].Levels, c.Routers[0].DefaultLevels = 1, "" })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	stillPage{tab: b, url: srv.URL}.home(true)
	b.eval(`document.getElementById('m-grid').click(); true`)
	b.waitFor("the grid", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	if b.eval(`!!document.querySelector('#grid-pop .sode-gridpanel__lv').offsetParent`).(bool) {
		t.Error("a router with one level shows the Levels button")
	}
	b.phoneLook("grid-one-level", ".sode-gridpop__box", "#panel-take", "#panel-clear")
	b.check()
}

// The Tie line picker: the steps are one under the other in one scroll, no word is cut and the main button is in view.
func TestChromePhoneTiePicker(t *testing.T) {
	b, _, _ := phonePage(t, true)
	mains := []string{"#tiepick-take", "#tiepick-cancel"}
	const root = "#tiepick-dialog"
	b.phoneDialogType("src", "SATELLITE")
	b.phoneDialogType("dst", "TRUCK", "REPLAY 1", "REPLAY 2")
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the picker", `document.getElementById('tiepick')?.hidden === false && document.querySelectorAll('.sode-tiepick__choice').length === 7`)
	b.waitFor("Review unlocks", `!document.getElementById('tiepick-take').disabled`)
	look := func(what string, v phoneDialogView, more ...string) {
		t.Helper()
		b.phoneLook(what+"-"+v.String(), root, append(mains, more...)...)
		if n := b.eval(`(() => { const e = document.querySelector('.sode-tiepick__body'); return e.scrollWidth - e.clientWidth; })()`).(float64); n > 1 {
			t.Errorf("%s-%s scrolls %v px sideways", what, v, n)
		}
	}
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.eval(`document.querySelector('.sode-tiepick__body').scrollTop = 0; true`)
		look("picker", v)
		b.eval(`document.getElementById('tiepick-split').scrollIntoView({ block: 'center' }); true`)
		look("picker-end", v, "#tiepick-oneoff", "#tiepick-split")
	}
	b.phoneDialogSize(phoneDialogViews[0])

	// A finger that starts on a tie line scrolls the steps.
	b.phoneDialogSize(phoneDialogViews[3])
	b.eval(`document.querySelector('.sode-tiepick__body').scrollTop = 0; true`)
	b.touchDrag(160, 300, 160, 120)
	b.waitFor("a finger scrolls the steps", `document.querySelector('.sode-tiepick__body').scrollTop > 60`)

	// A tap on the last tie line chooses it, and the Path box says so. The fling of the finger goes on after a script
	// scrolls, so let it end first: else the row moves away from the tap.
	b.stillBoxes(".sode-tiepick__choice")
	b.eval(`document.querySelectorAll('.sode-tiepick__choice')[6].scrollIntoView({ block: 'center' }); true`)
	b.stillBoxes(".sode-tiepick__choice")
	tap(b, `document.querySelectorAll('.sode-tiepick__choice')[6]`)
	b.waitFor("the last tie line is chosen", `document.querySelector('.sode-tiepick__sum').textContent.includes('TIE 7')`)
	// Protect the tie line, the one with the long name too.
	b.eval(`document.querySelectorAll('.sode-tiepick__choice')[1].click(); document.querySelector('.sode-tiepick__shield').click(); true`)
	b.waitFor("Protect is on", `document.querySelector('.sode-tiepick__shield').getAttribute('aria-pressed') === 'true'`)
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.eval(`document.querySelector('.sode-tiepick__shield').scrollIntoView({ block: 'center' }); true`)
		look("picker-protect", v, ".sode-tiepick__shield")
	}

	// Other route, with the keyboard up and with an answer that says no.
	b.phoneDialogSize(phoneDialogViews[0])
	b.eval(`document.getElementById('tiepick-oneoff').click(); true`)
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.eval(`(() => { const f = document.getElementById('tiepick-oneoff-from'); f.blur(); f.focus(); return true; })()`)
		b.phoneKeyboard(map[int]int{844: 336, 568: 253}[v.h])
		look("picker-other-kbd", v, "#tiepick-oneoff-from")
		b.phoneKeyboard(0)
	}
	b.phoneDialogSize(phoneDialogViews[0])
	b.eval(`document.getElementById('tiepick-oneoff-use').click(); true`)
	b.waitFor("the form says why", `document.getElementById('tiepick-oneoff-why').textContent !== ''`)
	b.eval(`document.getElementById('tiepick-oneoff-use').scrollIntoView({ block: 'center' }); true`)
	look("picker-other-no", phoneDialogViews[0], "#tiepick-oneoff-use")
	b.eval(`document.getElementById('tiepick-oneoff').click(); import('./device.js').then((m) => { m.setPref('theme', 'light'); return true; })`)
	look("picker-light", phoneDialogViews[0])

	// One tie line for each destination: three questions, then the confirm page with three routes.
	b.eval(`import('./device.js').then((m) => { m.setPref('theme', 'dark'); return true; })`)
	b.eval(`document.getElementById('tiepick-split').click(); true`)
	for i := range 3 {
		b.waitFor("the question of one destination", `document.getElementById('tiepick').hidden === false && document.getElementById('tiepick-split').hidden && !document.getElementById('tiepick-take').disabled`)
		if i == 0 {
			for _, v := range phoneDialogViews {
				b.phoneDialogSize(v)
				look("picker-each", v)
			}
			b.phoneDialogSize(phoneDialogViews[0])
		}
		b.eval(`document.getElementById('tiepick-take').click(); true`)
		if i < 2 {
			b.waitFor("the next question", `document.querySelector('#tiepick .sode-tiepick__count').textContent.includes('`+[]string{"B.3", "B.4"}[i]+`')`)
		}
	}
	b.waitFor("the confirm page", `document.getElementById('tieconfirm')?.hidden === false && !document.getElementById('tieconfirm-slide').classList.contains('sode__slide--locked')`)
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.eval(`document.querySelector('.sode-tieconfirm__body').scrollTop = 0; true`)
		b.phoneLook("confirm-"+v.String(), "#tieconfirm-dialog", "#tieconfirm-slide", "#tieconfirm-back", "#tieconfirm-cancel")
		b.eval(`(() => { const e = document.querySelector('.sode-tieconfirm__body'); e.scrollTop = e.scrollHeight; return true; })()`)
		b.phoneLook("confirm-end-"+v.String(), "#tieconfirm-dialog", "#tieconfirm-slide", "#tieconfirm-back", "#tieconfirm-cancel")
	}
	b.eval(`import('./device.js').then((m) => { m.setPref('theme', 'light'); return true; })`)
	b.phoneLook("confirm-light", "#tieconfirm-dialog", "#tieconfirm-slide")
	b.check()
}

// The other dialogs that a phone opens: no word is cut, no key name shows, and each main button is in view.
func TestChromePhoneDialogs(t *testing.T) {
	b, _, _ := phonePage(t, true)
	run := func(js string) { b.eval(js + `; true`) }
	mod := func(file, call string) string {
		return `import('./` + file + `').then((m) => { m.` + call + `; return true; })`
	}
	for _, c := range []struct {
		what, open, root, shut string
		mains                  []string
	}{
		{"presets", mod("presetdialog.js", "openPresets()"), "#presets [role=dialog]", `document.querySelector('#presets-close, #presets .sode-foot .bl-btn--outline').click()`, []string{"#presets-take", "#presets-save", "#presets-close"}},
		{"palette", mod("palette.js", "openPalette()"), "#palette-dialog", mod("palette.js", "closePalette()"), nil},
		{"protect", mod("protectpick.js", "openProtectPick()"), "#protpick [role=dialog]", `document.querySelector('#protpick .bl-btn--outline').click()`, []string{"#protpick-go"}},
		{"filters", `document.querySelector('.sode-m [data-filters]').click()`, "#filters-dialog", `document.getElementById('filters-dialog').dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))`, nil},
	} {
		b.phoneDialogSize(phoneDialogViews[0])
		run(c.open)
		b.waitFor(c.what+" opens", `!!document.querySelector('`+c.root+`')?.offsetParent`)
		for _, v := range phoneDialogViews {
			b.phoneDialogSize(v)
			b.phoneLook(c.what+"-"+v.String(), c.root, c.mains...)
		}
		run(c.shut)
		b.waitFor(c.what+" closes", `!document.querySelector('`+c.root+`')?.offsetParent`)
	}
	// One preset: its routes, and the actions that the footer has on a large screen.
	b.phoneDialogSize(phoneDialogViews[0])
	run(mod("presetdialog.js", "openPresets()"))
	b.waitFor("the presets", `document.querySelectorAll('#presets-list [role=option]').length === 2 && !!document.getElementById('presets-list').offsetParent`)
	run(`document.querySelector('#presets-list [role=option]').click()`)
	b.waitFor("the preset", `!!document.getElementById('presets-name').offsetParent`)
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		run(`document.querySelector('#presets .bl-modal__body').scrollTop = 0`)
		b.phoneLook("preset-"+v.String(), "#presets [role=dialog]", "#presets-take", "#presets-save", "#presets-close")
		run(`document.getElementById('presets-delete').scrollIntoView({ block: 'center' })`)
		b.phoneLook("preset-end-"+v.String(), "#presets [role=dialog]", "#presets-take", "#presets-delete")
	}
	b.phoneDialogSize(phoneDialogViews[0])
	run(`document.getElementById('presets-close').click()`)

	// The Grid popup while it adds to a preset: Done is in the bar, with the count of its rows.
	run(mod("presetadd.js", "presetAdd.start({ label: 'Evening show with every camera', rows: () => [], add: () => ({ ok: true, rows: 1, text: 'Added 1 row' }), onDone() {} })"))
	run(`document.getElementById('m-grid').click()`)
	b.waitFor("the grid", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.phoneLook("grid-adding-"+v.String(), ".sode-gridpop__box", ".sode-gridpop__done", ".sode-gridpop__close")
	}
	run(`document.querySelector('.sode-gridpop__done').click()`)
	b.waitFor("the grid closes", `!document.querySelector('.sode-gridpop__box').offsetParent`)

	b.phoneDialogSize(phoneDialogViews[0])
	run(`document.querySelector('#m-routers .bl-status, #m-routers button').click()`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 300))`)
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.phoneLook("routers-"+v.String(), ".sode-m__head > .sode-statusinfo")
		if w := evalText(b, `[...document.querySelectorAll('.sode-m__head > .sode-statusinfo, .sode-m__head .sode-routerlist')].filter((n) => n.scrollWidth > n.clientWidth + 1).map((n) => n.className + ' ' + n.scrollWidth + '>' + n.clientWidth).join(', ')`); w != "" {
			t.Errorf("%s: the router list is wider than its box: %s", v, w)
		}
	}
	b.phoneDialogSize(phoneDialogViews[0])
	run(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))`)
	b.phoneDialogType("src", "SATELLITE")
	b.phoneDialogType("dst", "PGM")
	run(`document.getElementById('m-save').click()`)
	b.waitFor("Save as preset", `!!document.getElementById('preset-save-go')?.offsetParent || !!document.querySelector('#preset-save .sode-foot')?.offsetParent`)
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.phoneLook("presetsave-"+v.String(), "#preset-save [role=dialog]", "#preset-save-cancel", "#preset-save-go")
		b.phoneKeyboard(map[int]int{844: 336, 568: 253}[v.h])
		b.phoneLook("presetsave-kbd-"+v.String(), "#preset-save [role=dialog]", "#preset-save-cancel", "#preset-save-go")
		b.phoneKeyboard(0)
	}
	run(`document.getElementById('preset-save-cancel').click()`)
	b.check()
}

// The sign-in pad of a phone.
func TestChromePhoneSignInPad(t *testing.T) {
	b, _, _ := phonePage(t, false)
	b.eval(`document.getElementById('m-settings').click(); true`)
	b.waitFor("Sign in shown", `!document.getElementById('account-login').hidden`)
	b.eval(`document.getElementById('account-login').click(); true`)
	b.waitFor("the pad", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	b.padName("Ana")
	for _, v := range phoneDialogViews {
		b.phoneDialogSize(v)
		b.phoneLook("pad-"+v.String(), ".sode-lock", `.sode-lock__key[data-key="1"]`, `.sode-lock__key[data-key="enter"]`)
	}
	b.check()
}

// The states where the answer is no, and Protect with picks: the reason is whole and the main actions are in view.
func TestChromePhoneRefusals(t *testing.T) {
	b, a, _ := phonePage(t, true)
	views := []phoneDialogView{phoneDialogViews[0], phoneDialogViews[2], phoneDialogViews[3], phoneDialogViews[5]}
	each := func(what, root, show string, mains ...string) {
		t.Helper()
		for _, v := range views {
			b.phoneDialogSize(v)
			b.eval(`document.querySelector('` + show + `').scrollIntoView({ block: 'center' }); true`)
			b.phoneLook(what+"-"+v.String(), root, mains...)
		}
		b.phoneDialogSize(phoneDialogViews[0])
	}
	settle := func() { b.eval(`new Promise((r) => setTimeout(() => r(true), 200))`) }

	// No tie line goes from B to A.
	b.phoneDialogType("src", "TIE FROM A 3")
	b.phoneDialogType("dst", "PGM")
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the picker says that no path is usable", `!!document.querySelector('#tiepick .bl-alert--error')?.offsetParent`)
	if b.eval(`document.getElementById('tiepick-take').disabled`) != true {
		t.Error("the main button works with no usable path")
	}
	each("no-path", "#tiepick-dialog", "#tiepick .bl-alert--error", "#tiepick-cancel")
	b.eval(`document.getElementById('tiepick-cancel').click(); true`)
	b.waitFor("the picker closes", `document.getElementById('tiepick').hidden`)
	b.eval(`document.getElementById('m-cancel').click(); true`)

	// Another user moves the tie line, and the page does not hear of it before its take.
	b.phoneDialogType("src", "SATELLITE")
	b.phoneDialogType("dst", "TRUCK")
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the picker", `document.getElementById('tiepick').hidden === false && document.querySelectorAll('.sode-tiepick__choice').length === 7 && !document.getElementById('tiepick-take').disabled`)
	b.eval(`(() => {
		const send = WebSocket.prototype.send;
		window.sodeDrop = true;
		window.sodeDropped = 0;
		WebSocket.prototype.send = function (d) {
			if (window.sodeDrop && String(d).includes('"t":"tiePlan"')) { window.sodeDropped++; return; }
			return send.call(this, d);
		};
		return true;
	})()`)
	ana, uids := userKey(t, a, "Ana"), routerUIDs(a)
	body := fmt.Sprintf(`{"routes":[{"src":{"router":%q,"n":7},"dst":{"router":%q,"n":50},"levels":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17]}]}`, uids[0], uids[0])
	if rec := apiPost(a, "/api/v1/takes", ana, body, nil); rec.Code != http.StatusOK {
		t.Fatalf("move TIE 1: %d %s", rec.Code, rec.Body)
	}
	b.waitFor("the page's plan is dropped", `window.sodeDropped > 0`)
	b.eval(`window.sodeDrop = false; document.getElementById('tiepick-take').click(); true`)
	b.waitFor("the tie confirm", `document.getElementById('tieconfirm')?.hidden === false && !document.getElementById('tieconfirm-slide').classList.contains('sode__slide--locked')`)
	b.eval(`document.getElementById('tieconfirm-handle').dispatchEvent(new KeyboardEvent('keydown', { key: 'End', bubbles: true, cancelable: true })); true`)
	b.waitFor("the picker opens again with a mark", `document.getElementById('tiepick').hidden === false && !!document.querySelector('.sode-tiepick__mark')`)
	b.waitFor("Review unlocks", `!document.getElementById('tiepick-take').disabled`)
	settle()
	if b.eval(`!!document.querySelector('#tiepick .sode-tiepick__why')`) != true {
		t.Error("the picker does not say why it opened again")
	} else {
		each("refused-top", "#tiepick-dialog", "#tiepick .sode-tiepick__why", "#tiepick-take", "#tiepick-cancel")
	}
	each("refused", "#tiepick-dialog", "#tiepick .sode-tiepick__mark", "#tiepick-take", "#tiepick-cancel")
	b.eval(`document.getElementById('tiepick-cancel').click(); true`)
	b.waitFor("the picker closes", `document.getElementById('tiepick').hidden`)
	settle()
	b.shot("refused-after")

	// Protect with one pick, then with a mix of a free and a protected destination, then the Confirm of it.
	open := func(n int) {
		b.eval(`import('./protectpick.js').then((m) => { m.openProtectPick(); return true; })`)
		b.waitFor("Protect opens", `!!document.querySelector('#protpick [role=dialog]')?.offsetParent`)
		b.eval(fmt.Sprintf(`(() => { for (let i = 0; i < %d; i++) [...document.querySelectorAll('#protpick .sode-protpick__row:not([aria-disabled])')][i].click(); return true; })()`, n))
	}
	place := `[...document.querySelectorAll('#protpick .bl-btn--outline, #protpick-go')].map((n) => { const r = n.getBoundingClientRect(); return [r.left, r.top, r.width, r.height].map(Math.round); }).join(' ')`
	open(0)
	free := evalText(b, place)
	b.eval(`document.querySelector('#protpick .bl-btn--outline').click(); true`)
	open(1)
	b.waitFor("one pick", `document.getElementById('protpick-go').textContent === 'Protect 1'`)
	if got := evalText(b, place); got != free {
		t.Errorf("a pick moved Cancel or Protect: %s, then %s", free, got)
	}
	each("protect-one", "#protpick [role=dialog]", "#protpick-go", "#protpick .bl-btn--outline")
	b.eval(`document.getElementById('protpick-go').click(); true`)
	b.waitFor("the Confirm", `!document.getElementById('m-sheet').hidden`)
	settle()
	for _, v := range views {
		b.phoneDialogSize(v)
		b.phoneLook("protect-confirm-"+v.String(), "#m-sheet", "#m-slide")
	}
	b.phoneDialogSize(phoneDialogViews[0])
	b.waitFor("the slider unlocks", `!document.getElementById('m-slide').classList.contains('sode__slide--locked')`)
	b.waitFor("the Protect goes", `(() => { document.getElementById('m-slide-handle').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true })); return document.getElementById('m-sheet').hidden; })()`)
	settle()
	open(3)
	b.waitFor("a mix of picks", `/^Protect 2$/.test(document.getElementById('protpick-go').textContent) && /^Free 1$/.test([...document.querySelectorAll('#protpick .sode-foot button')].filter((n) => n.offsetParent).map((n) => n.textContent).find((x) => x.startsWith('Free')) || '')`)
	if got := evalText(b, place); got != free {
		t.Errorf("a mix of picks moved Cancel or Protect: %s, then %s", free, got)
	}
	each("protect-mix", "#protpick [role=dialog]", "#protpick-go", "#protpick .bl-btn--outline", "#protpick-go")
	b.check()
}
