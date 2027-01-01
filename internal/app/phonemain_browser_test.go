package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// phoneView is a phone screen, a Scale and the height that the keyboard leaves.
type phoneView struct {
	w, h, kbd int
	scale     string
	matches   int // whole matches in view while the person types
}

// The audit's three hard screens and the usual one. The keyboard takes 40% of the height.
var phoneViews = []phoneView{
	{320, 568, 341, "150", 2},
	{360, 640, 384, "130", 3},
	{390, 844, 506, "150", 4},
	{390, 844, 506, "100", 5},
}

func (v phoneView) String() string { return fmt.Sprintf("%dx%d at Scale %s", v.w, v.h, v.scale) }

func (b *tab) phoneSize(w, h int) {
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
}

func (b *tab) phoneTap(sel string) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`document.querySelector(%q).scrollIntoView({ block: 'nearest', behavior: 'instant' }); true`, sel))
	b.stillBoxes(sel)
	x, y := touchAt(b, fmt.Sprintf(`document.querySelector(%q)`, sel))
	b.phoneTapAt(x, y)
}

func (b *tab) phoneTapAt(x, y float64) {
	b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []map[string]any{{"x": x, "y": y}}})
	b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []map[string]any{}})
}

// phoneOpen shows the main page at v with the keyboard down.
func (b *tab) phoneOpen(v phoneView, url string) {
	b.t.Helper()
	b.phoneSize(v.w, v.h)
	b.open(url + "/")
	b.waitFor("the phone layout", `document.documentElement.dataset.blLayout === 'phone' && document.documentElement.dataset.conn === 'up' && document.fonts.status === 'loaded'`)
	b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); return true; })`, v.scale))
	b.waitFor("Scale "+v.scale, fmt.Sprintf(`document.documentElement.dataset.scale === '%s'`, v.scale))
}

// phoneType puts the focus in the field of step with a tap, brings the keyboard up and types.
func (b *tab) phoneType(v phoneView, step, text string) {
	b.t.Helper()
	b.waitFor("the "+step+" step", fmt.Sprintf(`document.getElementById('m-%s').offsetParent !== null`, step))
	b.phoneTap("#m-" + step)
	b.waitFor("focus in the field", fmt.Sprintf(`document.activeElement === document.getElementById('m-%s') && document.getElementById('mobile-view').classList.contains('sode-m--typing')`, step))
	b.phoneSize(v.w, v.kbd)
	if text != "" {
		b.call("Input.insertText", map[string]any{"text": text})
	}
}

// phoneInView: each control is whole in the window, and a tap at its centre finds it.
func phoneInView(sels ...string) string {
	js := `(() => { const bad = []; for (const s of [`
	for _, s := range sels {
		js += fmt.Sprintf("%q,", s)
	}
	return js + `]) {
		const e = document.querySelector(s), r = e?.getBoundingClientRect();
		if (!r || !r.width) { bad.push(s + ' is not shown'); continue; }
		const at = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
		if (r.left < -0.5 || r.top < -0.5 || r.right > innerWidth + 0.5 || r.bottom > innerHeight + 0.5) bad.push(s + ' is cut: ' + [r.left, r.top, r.right, r.bottom].map(Math.round) + ' in ' + innerWidth + 'x' + innerHeight);
		else if (!e.contains(at) && !at?.contains(e)) bad.push(s + ' is under ' + (at?.id || at?.className));
	} return bad.join('; '); })()`
}

// phoneMatches counts the matches that show whole in the match list and in the window.
const phoneMatches = `(() => {
	const box = document.getElementById('m-matches').getBoundingClientRect();
	return [...document.querySelectorAll('#m-matches [role="option"]')].filter((n) => { const r = n.getBoundingClientRect(); return r.height > 0 && r.top >= Math.max(0, box.top) - 0.5 && r.bottom <= Math.min(innerHeight, box.bottom) + 0.5; }).length;
})()`

// phoneTake makes one take through the sheet, so Last and Next hold it.
func (b *tab) phoneTake() {
	b.t.Helper()
	phonePick(b)
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the sheet, past its lockout", `!document.getElementById('m-sheet').hidden && !document.getElementById('m-slide').classList.contains('sode__slide--locked')`)
	b.eval(`document.getElementById('m-slide-handle').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true })); true`)
	b.waitFor("the take in History", `document.getElementById('m-sheet').hidden && !!document.querySelector('#m-last-chip:enabled') && !!document.querySelector('#m-recent-list li')`)
}

func phoneApp(t *testing.T, edit ...func(*config.Config)) (*tab, *App, string) {
	t.Helper()
	b := startBrowser(t)
	a := simApp(t, startSim(t), edit...)
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	return b, a, srv.URL
}

// With the keyboard up, the field, Next and Cancel are whole and matches show. The name and the two link icons stay.
func TestChromePhoneTypingFits(t *testing.T) {
	b, _, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	b.phoneTake()
	for _, v := range phoneViews {
		b.phoneOpen(v, url)
		b.waitFor("Last", `!!document.querySelector('#m-last-chip:enabled')`)
		b.phoneType(v, "src", "CAM")
		b.waitFor("the matches", `document.querySelectorAll('#m-matches [role="option"]').length > 5`)
		b.stillBoxes("#m-go")
		b.shot("typing-" + v.scale + fmt.Sprint(v.w))
		if bad := b.eval(phoneInView("#m-src", "#m-go", "#m-cancel", "#m-add", "#m-last-chip", "#m-next-chip")).(string); bad != "" {
			t.Errorf("%s: %s", v, bad)
		}
		if n := int(b.eval(phoneMatches).(float64)); n < v.matches {
			t.Errorf("%s: %d whole matches in view, want %d or more", v, n, v.matches)
		}
		if got := b.eval(`document.querySelector('.sode-m__head').innerText.replace(/\s+/g, ' ').trim()`).(string); got != "Sode Server Router" {
			t.Errorf("%s: the header says %q while a field has the focus", v, got)
		}
	}
	b.check()
}

// tapAgain is the second tap in one place, and a frame for its answer.
func (b *tab) tapAgain(x, y float64) {
	b.phoneTapAt(x, y)
	b.eval(pause)
}

const phoneNothingOpen = `document.getElementById('m-sheet').hidden && !document.querySelector('#m-user [aria-expanded="true"]') && !document.querySelector('.bl-modal-backdrop:not([hidden])')`

// The end of the typing brings Presets, History and the header back. A second quick tap in the same place meets one of
// their controls and must do nothing. A tap after that works.
func TestChromePhoneSecondTapMeetsNothing(t *testing.T) {
	b, _, url := phoneApp(t)
	v := phoneViews[3]
	b.phoneOpen(v, url)
	b.eval(`import('./device.js').then((m) => { m.setPref('stackGap', '0'); return true; })`)
	b.phoneTake()
	b.phoneTake()
	b.phoneOpen(v, url)
	// The second row: while a field has the focus, the steps so far are in the place of the first one.
	row := `document.querySelector('#m-recent-list > li:nth-child(2) .sode__hist-toggle')`
	b.waitFor("the rows of the takes", `!!`+row)
	b.stillBoxes("#m-recent")
	x, y := touchAt(b, row)

	for _, late := range []bool{false, true} { // late: the keyboard closes after the tap, as on a real phone
		b.phoneSize(v.w, v.h)
		b.phoneTap("#m-src")
		b.waitFor("typing", `document.getElementById('mobile-view').classList.contains('sode-m--typing')`)
		if late {
			b.phoneSize(v.w, v.kbd)
			b.eval(pause)
		}
		if hit := b.eval(fmt.Sprintf(`!!document.elementFromPoint(%g, %g)?.closest('button')`, x, y)).(bool); hit {
			t.Fatal("a button is under the first tap")
		}
		b.phoneTapAt(x, y)
		b.waitFor("the end of the typing", `!document.getElementById('mobile-view').classList.contains('sode-m--typing')`)
		if late {
			b.eval(`new Promise((r) => setTimeout(() => r(true), 300))`)
			b.phoneSize(v.w, v.h)
			b.waitFor("the keyboard is closed", fmt.Sprintf(`innerHeight === %d && document.getElementById('mobile-view').clientHeight > 800`, v.h))
		}
		b.tapAgain(x, y)
		if !b.eval(phoneNothingOpen + ` && ` + row + `.getAttribute('aria-expanded') === 'false'`).(bool) {
			t.Errorf("late %v: the second tap opened something", late)
		}
		b.eval(`new Promise((r) => setTimeout(() => r(true), 900))`)
	}
	b.phoneTapAt(x, y)
	b.waitFor("a later tap opens the row", row+`.getAttribute('aria-expanded') === 'true'`)
	b.check()
}

// Next, Cancel and a match each do their own job with one tap while a field has the focus. A second tap in the same
// place changes nothing more.
func TestChromePhoneTapWhileTyping(t *testing.T) {
	b, _, url := phoneApp(t)
	v := phoneViews[1]
	step := `document.getElementById('m-bar').dataset.step`
	b.phoneOpen(v, url)
	for _, c := range []struct{ name, sel, want string }{
		{"a match", `#m-matches [role="option"]`, "dst"},
		{"Next", "#m-go", "dst"},
		{"Cancel", "#m-cancel", "src"},
	} {
		b.phoneSize(v.w, v.h)
		b.phoneType(v, "src", "CAM")
		b.waitFor("matches", `document.querySelectorAll('#m-matches [role="option"]').length > 5`)
		b.eval(`document.getElementById('m-matches').scrollTop = 1e6; true`)
		b.stillBoxes("#m-matches")
		sel := c.sel
		if c.name == "a match" {
			b.eval(`[...document.querySelectorAll('#m-matches [role="option"]')].find((n) => n.getBoundingClientRect().top > document.getElementById('m-matches').getBoundingClientRect().top).id = 'tap-me'; true`)
			sel = "#tap-me"
		}
		x, y := touchAt(b, fmt.Sprintf(`document.querySelector(%q)`, sel))
		b.phoneTapAt(x, y)
		b.waitFor(c.name+" does its job", step+` === '`+c.want+`' && document.getElementById('m-src').value === ''`)
		if !b.eval(`document.getElementById('mobile-view').classList.contains('sode-m--typing')`).(bool) {
			t.Errorf("%s: the field lost the focus", c.name)
		}
		b.tapAgain(x, y)
		if got := b.eval(step).(string); got != c.want || !b.eval(phoneNothingOpen).(bool) {
			t.Errorf("%s: a second tap goes to step %s, want %s", c.name, got, c.want)
		}
		b.eval(`new Promise((r) => setTimeout(() => { document.getElementById('m-cancel').click(); document.activeElement.blur(); setTimeout(() => r(true), 500); }, 500))`)
	}
	b.check()
}

// The line over the picks has the source and the destination, whole in width, with the keyboard up.
func TestChromePhoneLevelsShowTheRoute(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t, simNames(t, "src 1 WIRELESS CAMERA NORTH", "dst 9 DSM1", "dst 2 PRODUCTION GALLERY WALL")))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	for _, v := range phoneViews {
		b.phoneOpen(v, srv.URL)
		b.phoneType(v, "src", "WIRELESS")
		b.eval(`document.getElementById('m-go').click(); true`)
		b.waitFor("the Destination step", `document.getElementById('m-bar').dataset.step === 'dst'`)
		b.call("Input.insertText", map[string]any{"text": "PRODUCTION"})
		b.waitFor("the match", `!document.getElementById('m-matches').hidden`)
		b.eval(`document.getElementById('m-go').click(); true`)
		b.waitFor("the Levels step", `document.getElementById('m-bar').dataset.step === 'lvl'`)
		b.stillBoxes("#m-go")
		b.shot("lvl-" + v.scale + fmt.Sprint(v.w))
		if bad := b.eval(phoneInView("#m-pin .sode-chip--src", "#m-pin .sode-chip--dst", "#m-why", "#m-lvl", "#m-go", "#m-cancel")).(string); bad != "" {
			t.Errorf("%s: %s", v, bad)
		}
		w := b.eval(`(() => { const [s, d] = [...document.querySelectorAll('#m-pin .sode-chip')].map((n) => n.getBoundingClientRect()); return [s.width, d.width, Math.abs(s.top - d.top)]; })()`).([]any)
		if w[0].(float64) < 90 || w[1].(float64) < 90 || w[2].(float64) > 1 {
			t.Errorf("%s: the ends are %.0f and %.0f px wide, %.0f px apart in height", v, w[0], w[1], w[2])
		}
		b.phoneSize(v.w, v.h)
		b.waitFor("the full screen", fmt.Sprintf(`innerHeight === %d`, v.h))
		b.stillBoxes("#m-picks")
		// The narrowest pick, and any sideways scroll.
		p := b.eval(`(() => { const r = [...document.querySelectorAll('#m-picks .sode__lpick')].map((n) => n.getBoundingClientRect()); const box = document.getElementById('m-picker'); return [Math.min(...r.map((x) => x.width)), box.scrollWidth - box.clientWidth, document.documentElement.scrollWidth - innerWidth]; })()`).([]any)
		if p[0].(float64) < 44 || p[1].(float64) > 0 || p[2].(float64) > 0 {
			t.Errorf("%s: a pick is %.0f px wide, want 44 or more, with sideways scroll %v and %v", v, p[0], p[1], p[2])
		}
	}
	b.check()
}

// Take is off, and the line over the picks says why, before the press: a protected destination, a Router lock and a lost
// router. A route with one protected level is left out on all its levels. The server still decides.
func TestChromePhoneGoSaysWhyFirst(t *testing.T) {
	b := startBrowser(t)
	simB, stopB := startSimStoppable(t)
	a := simRoutersApp(t, []string{startSim(t), simB})
	srv := seamServer(t, a)
	key := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	for _, u := range uids {
		waitRouterRead(t, a, key, u, "CAM 2")
	}
	b.phoneOpen(phoneViews[3], srv.URL)
	phonePick(b)
	state := `[document.getElementById('m-go').classList.contains('bl-btn--commit'), document.getElementById('m-go').getAttribute('aria-disabled'), document.getElementById('m-why').textContent].join('|')`
	b.waitFor("Take is on", state+`.startsWith('true|false|Now ')`)
	hold := func(name string, on func(bool), words string) {
		t.Helper()
		on(true)
		b.waitFor(name+": Take is off and says "+words, state+` === `+fmt.Sprintf("%q", "false|true|"+words))
		b.shot(name)
		on(false)
		b.waitFor(name+" ends: Take is on", state+`.startsWith('true|false|Now ')`)
	}
	hold("protect", func(on bool) { holdDst(a, uids[0], 2, swp08.KindProtect, on) }, "Protected by device 77")
	hold("lock", func(on bool) { holdDst(a, uids[0], 2, swp08.KindRouterLock, on) }, "Router lock by device 77")
	hold("one level", func(on bool) { holdLevel(a, uids[0], 2, 5, on) }, "Protected by device 77")

	// A press opens no Confirm and no banner: nothing covers a pick. The reason, its help link and the composer are whole.
	const covered = `(() => { const box = document.getElementById('m-picker').getBoundingClientRect();
		return [...document.querySelectorAll('#m-picker button')].filter((n) => { const r = n.getBoundingClientRect(), y = r.top + r.height / 2;
			return r.width && y > box.top && y < box.bottom && !n.contains(document.elementFromPoint(r.left + r.width / 2, y)); }).map((n) => n.textContent.trim()).join(' '); })()`
	holdDst(a, uids[0], 2, swp08.KindProtect, true)
	b.waitFor("Take is off", state+`.startsWith('false|true|')`)
	explain := func(name string) {
		t.Helper()
		for _, v := range phoneViews {
			b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); return true; })`, v.scale))
			b.phoneSize(v.w, v.kbd)
			b.eval(`document.getElementById('m-lvl').focus(); true`)
			b.stillBoxes("#m-go")
			b.phoneTap("#m-go")
			// A press on Go takes the focus from the field, so the keyboard closes.
			b.waitFor("no focus in the field", `document.activeElement !== document.getElementById('m-lvl')`)
			b.phoneSize(v.w, v.h)
			b.stillBoxes("#m-go")
			b.shot(name + "-" + v.scale + fmt.Sprint(v.w))
			if b.eval(`document.getElementById('m-sheet').hidden && !document.querySelector('#m-result > *')`) != true {
				t.Errorf("%s, %s: a press on Go that is off opens a Confirm or a banner", name, v)
			}
			if bad := b.eval(phoneInView("#m-why", "#m-why-row .sode-fix-link", "#m-lvl", "#m-go")).(string); bad != "" {
				t.Errorf("%s, %s: %s", name, v, bad)
			}
			if bad := evalText(b, covered); bad != "" {
				t.Errorf("%s, %s: covered: %s", name, v, bad)
			}
			b.eval(`new Promise((r) => setTimeout(() => r(true), 500))`)
		}
		b.eval(`import('./device.js').then((m) => { m.setPref('scale', '100'); return true; })`)
		b.phoneSize(390, 844)
	}
	explain("protected")
	holdDst(a, uids[0], 2, swp08.KindProtect, false)

	stopB()
	b.waitFor("router B is down", `!document.getElementById('m-degraded').hidden`)
	b.waitFor("a take on A is not stopped", state+`.startsWith('true|false|')`)
	b.eval(`document.getElementById('m-cancel').click(); true`)
	b.eval(`document.getElementById('m-src').focus(); true`)
	for _, s := range []string{"CAM 2", "B.3"} {
		b.call("Input.insertText", map[string]any{"text": s})
		b.waitFor("matches", `!document.getElementById('m-matches').hidden`)
		b.eval(`document.getElementById('m-go').click(); true`)
	}
	b.waitFor("a take on B is stopped", state+` === 'false|true|Router B is down'`)
	explain("down")

	// Some of the destinations: Go stays on, and the line names the one that is left out.
	b.eval(`document.getElementById('m-cancel').click(); document.getElementById('m-src').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "CAM 2"})
	b.waitFor("matches", `!document.getElementById('m-matches').hidden`)
	b.eval(`document.getElementById('m-go').click(); true`)
	b.call("Input.insertText", map[string]any{"text": "A.3"})
	b.waitFor("matches", `!document.getElementById('m-matches').hidden`)
	b.eval(`document.getElementById('m-add').click(); true`)
	b.call("Input.insertText", map[string]any{"text": "A.4"})
	b.waitFor("matches", `!document.getElementById('m-matches').hidden`)
	b.eval(`document.getElementById('m-go').click(); true`)
	holdDst(a, uids[0], 2, swp08.KindProtect, true)
	b.waitFor("Take is on and names DSM1", state+` === 'true|false|A.3 DSM1 left out: Protected by device 77'`)
	b.check()
}

// The Currently card is over the composer with the source first, one line for each source, and Protect beside it.
func TestChromePhoneCurrentlyCard(t *testing.T) {
	b, a, url := phoneApp(t, func(c *config.Config) { c.GuestRole, c.Routers[0].ProtectDevice = config.RoleTrusted, 126 })
	uid := routerUIDs(a)[0]
	v := phoneViews[3]
	b.phoneOpen(v, url)
	b.eval(`document.getElementById('m-src').focus(); document.getElementById('m-go').click(); true`)
	b.waitFor("the Destination step", `document.getElementById('m-bar').dataset.step === 'dst'`)
	b.call("Input.insertText", map[string]any{"text": "DSM1"})
	b.waitFor("matches", `!document.getElementById('m-matches').hidden`)
	b.eval(`document.getElementById('m-go').click(); true`)
	b.phoneSize(v.w, v.kbd)
	rows := `[...document.querySelectorAll('#m-now .sode-m__now-row')].map((r) => r.innerText.replace(/\s+/g, ' ').trim()).join('|')`
	b.waitFor("one line, all levels", `/^3 .* all levels$/.test(`+rows+`)`)
	b.stillBoxes("#m-now")
	if bad := b.eval(phoneInView("#m-now .sode-chip--src", "#m-now .sode-m__now-head button", "#m-src", "#m-go")).(string); bad != "" {
		t.Error(bad)
	}
	holdDst(a, uid, 2, swp08.KindRouterLock, true)
	b.waitFor("the Router lock in words", rows+`.includes('Router lock')`)
	b.phoneSize(v.w, v.h)
	b.shot("card")
	holdDst(a, uid, 2, swp08.KindRouterLock, false)
	b.waitFor("no Router lock", `!`+rows+`.includes('Router lock')`)
	b.eval(`document.activeElement.blur(); true`)
	b.waitFor("the whole page", `!document.getElementById('mobile-view').classList.contains('sode-m--typing')`)
	b.pressHoldsStill("Protect on the Currently card", "#mobile-view", "#m-now .sode-m__now-head button", `!document.getElementById('m-sheet').hidden`)
	b.check()
}

// A History row is one line of levels, one of the person and one of the route. The head has Undo, and a tap opens the actions of a
// row. The filters are behind one button that says when a filter is on.
func TestChromePhoneHistoryRowOpens(t *testing.T) {
	b, _, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	b.phoneTake()
	b.stillBoxes("#m-recent-list")
	h := b.eval(`document.querySelector('.sode-m__recent-row').getBoundingClientRect().height`).(float64)
	if h > 112 {
		t.Errorf("a closed row is %.0f px high, want 112 or less", h)
	}
	if bad := b.eval(phoneInView("#m-undo", "#m-filters")).(string); bad != "" {
		t.Error(bad)
	}
	if b.eval(`!!document.querySelector('.sode-m__recent [data-search-src]').offsetParent`).(bool) {
		t.Error("the filter boxes show before a tap on Filters")
	}
	b.phoneTap(".sode-m__recent-levels")
	b.waitFor("the actions of the row", `[...document.querySelectorAll('.sode-m__recent-acts button')].map((n) => n.textContent).join() === 'Undo,Redo'`)
	b.phoneTap(".sode-m__recent-acts button")
	b.waitFor("Undo asks in the Confirm sheet", `!document.getElementById('m-sheet').hidden`)
	b.eval(`document.getElementById('m-sheet-cancel').click(); true`)
	b.waitFor("the sheet closes", `document.getElementById('m-sheet').hidden`)
	b.phoneTap("#m-filters")
	b.waitFor("the filter boxes", `!!document.querySelector('.sode-m__recent [data-search-src]').offsetParent`)
	b.eval(`(() => { const i = document.querySelector('.sode-m__recent [data-search-src]'); i.focus(); return true; })()`)
	b.call("Input.insertText", map[string]any{"text": "CAM 2"})
	b.waitFor("the list of the box", `!!document.querySelector('.sode-m__recent [data-search] [role="option"]')?.offsetParent`)
	b.eval(`document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })); true`)
	b.phoneTap("#m-filters")
	b.waitFor("the folded button says that a filter is on", `!document.querySelector('.sode-m__recent [data-search-src]').offsetParent && document.getElementById('m-filters').textContent === 'Filters on'`)
	b.check()
}

// Six presets show whole at 390 px with a target of 44 px, and a tap opens the Confirm slider.
func TestChromePhonePresetsShow(t *testing.T) {
	b, a, url := phoneApp(t, func(c *config.Config) {
		c.GuestRole = config.RoleTrusted
		for i := range 8 {
			c.Presets = append(c.Presets, config.Preset{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("Preset %d", i+1), Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst+i)}})
		}
	})
	whole := `[...document.querySelectorAll('#m-thread [data-preset-key]')].filter((n) => { const r = n.getBoundingClientRect(), box = n.parentElement.getBoundingClientRect(); return r.height >= 43.5 && r.left >= box.left - 0.5 && r.right <= box.right + 0.5 && r.bottom < document.getElementById('m-bar').getBoundingClientRect().top; }).length`
	for _, v := range []struct {
		phoneView
		want int
	}{{phoneViews[3], 6}, {phoneView{320, 568, 0, "100", 0}, 6}, {phoneViews[0], 1}} {
		b.phoneOpen(v.phoneView, url)
		if a.hist.Len() == 0 {
			otherRow(b, a, 9)
		}
		b.waitFor("the presets", `document.querySelectorAll('#m-thread [data-preset-key]').length === 8`)
		b.stillBoxes("#m-thread")
		if n := int(b.eval(whole).(float64)); n < v.want {
			t.Errorf("%s: %d whole presets, want %d", v, n, v.want)
		}
		if bad := b.eval(phoneInView("#m-undo", "#m-filters", "#m-recent-list .sode__hist-time", "#m-recent-list .sode-m__recent-levels", "#m-recent-list .sode-chip--src", "#m-recent-list .sode-chip--dst")).(string); bad != "" {
			t.Errorf("%s: no History row shows: %s", v, bad)
		}
		b.shot("presets-" + v.scale + fmt.Sprint(v.w))
	}
	b.phoneTap("#m-thread [data-preset-key]")
	b.waitFor("the Confirm slider", `!document.getElementById('m-sheet').hidden && !!document.getElementById('m-slide').offsetParent`)
	b.check()
}

// With each link down and the keyboard up, the failure is one line with its help link, and the field and Next are whole.
func TestChromePhoneLostLinkWhileTyping(t *testing.T) {
	b := startBrowser(t)
	simA, stopA := startSimStoppable(t)
	simB, stopB := startSimStoppable(t)
	a := simRoutersApp(t, []string{simA, simB})
	srv := seamServer(t, a)
	for _, u := range routerUIDs(a) {
		waitRouterRead(t, a, userKey(t, a, "Ana"), u, "CAM 2")
	}
	look := func(name, box, words string) {
		t.Helper()
		for _, v := range phoneViews {
			b.phoneSize(v.w, v.h)
			b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); return true; })`, v.scale))
			b.phoneType(v, "src", "CAM")
			b.waitFor("matches", `!document.getElementById('m-matches').hidden`)
			b.stillBoxes("#m-go")
			b.shot(name + "-" + v.scale + fmt.Sprint(v.w))
			if bad := b.eval(phoneInView("#m-src", "#m-go", "#m-cancel", box+" .sode-fix-link", "#m-matches [aria-selected=true]")).(string); bad != "" {
				t.Errorf("%s, %s: %s", name, v, bad)
			}
			if h := b.eval(fmt.Sprintf(`document.querySelector(%q).offsetHeight`, box)).(float64); h > 60 {
				t.Errorf("%s, %s: the banner is %.0f px high while a field has the focus", name, v, h)
			}
			if got := b.eval(fmt.Sprintf(`document.querySelector(%q).innerText`, box)).(string); !strings.Contains(got, words) {
				t.Errorf("%s, %s: the banner says %q", name, v, got)
			}
			b.eval(`document.getElementById('m-cancel').click(); document.activeElement.blur(); true`)
			b.eval(pause)
		}
	}
	b.phoneOpen(phoneViews[3], srv.URL)
	stopB()
	b.waitFor("one router is down", `!document.getElementById('m-degraded').hidden`)
	look("one", "#m-degraded", "Router B is down")
	head := b.eval(`document.querySelector('.sode-m__head').offsetHeight`).(float64)
	stopA()
	b.waitFor("each router is down", `!document.getElementById('m-down').hidden`)
	look("all", "#m-down", "Lost link")
	if h := b.eval(`document.querySelector('.sode-m__head').offsetHeight`).(float64); h != head {
		t.Errorf("the header is %.0f px high, then %.0f", head, h)
	}
	b.check()
}

// The header says who is signed in, with Lock and Sign out, and offers Sign in to a Guest.
func TestChromePhoneHeaderUser(t *testing.T) {
	b, _, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	b.waitFor("Sign in", `document.getElementById('m-user').innerText.trim() === 'Sign in'`)
	b.phoneTap("#m-user button")
	signInOnPad(b)
	b.waitFor("the name", `document.getElementById('m-user').querySelector('button').innerText.trim() === 'Ana' && !document.documentElement.hasAttribute('data-sode-lock')`)
	b.phoneTap("#m-user button")
	b.waitFor("the menu", `[...document.querySelectorAll('#m-user [role="menuitem"]')].filter((n) => n.offsetParent).map((n) => n.textContent).join() === 'Lock,Sign out'`)
	if bad := b.eval(phoneInView(`#m-user [data-item="lock"]`, `#m-user [data-item="signout"]`)).(string); bad != "" {
		t.Error(bad)
	}
	b.phoneTap(`#m-user [data-item="signout"]`)
	b.waitFor("signed out", `document.getElementById('m-user').innerText.trim() === 'Sign in'`)
	b.check()
}

// The Confirm sheet's Cancel is a finger's size. The Filters dialog keeps no blank room for the copy's row: that row
// takes the place of the set's row, and nothing under them moves.
func TestChromePhoneDialogRoom(t *testing.T) {
	b, _, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	phonePick(b)
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the sheet", `!document.getElementById('m-sheet').hidden`)
	if h := b.eval(`document.getElementById('m-sheet-cancel').offsetHeight`).(float64); h < 44 {
		t.Errorf("Cancel is %.0f px high, want 44 or more", h)
	}
	b.eval(`document.getElementById('m-sheet-cancel').click(); document.activeElement.blur(); true`)
	b.waitFor("Filters", `!!document.getElementById('m-filters').offsetParent`)
	b.eval(`document.getElementById('m-filters').click(); document.querySelector('#m-recent [data-filters]').click(); true`)
	b.waitFor("the dialog", `!!document.getElementById('flt-set-saveas').offsetParent`)
	b.stillBoxes("#filters-dialog")
	gap := `document.getElementById('flt-sode').closest('fieldset').getBoundingClientRect().top - document.getElementById('flt-set-del').getBoundingClientRect().bottom`
	if g := b.eval(gap).(float64); g > 100 {
		t.Errorf("%.0f px of blank room over Show", g)
	}
	y := `document.getElementById('flt-sode').getBoundingClientRect().top`
	was := b.eval(y)
	b.eval(`document.getElementById('flt-set-saveas').click(); true`)
	b.waitFor("the copy's row", `!document.getElementById('flt-set-name-row').hasAttribute('data-slot-off')`)
	b.stillBoxes("#filters-dialog")
	b.shot("copy")
	if bad := b.eval(phoneInView("#flt-set-name", "#flt-set-name-ok", "#flt-set-name-cancel")).(string); bad != "" {
		t.Error(bad)
	}
	if now := b.eval(y); now != was {
		t.Errorf("Show moved from %v to %v", was, now)
	}
	b.check()
}
