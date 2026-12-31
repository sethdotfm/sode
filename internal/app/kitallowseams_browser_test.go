package app

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The seams of the kit look allowances (ADR 0014 addendum). These checks cover the tall composer at each Density and
// one color for each level on every screen. They also cover the phone at a large Scale.

// composerFault names each fault of the main page's composer, or is empty. Source, Destination, Levels and Take have
// one top and the composer's tall height. No two level picks overlap, and no pick overlaps All levels, Take or Clear.
const composerFault = `(() => {
	const out = [];
	const r = (n) => n.getBoundingClientRect();
	const probe = document.createElement('i');
	probe.style.height = 'var(--sode-h-composer)';
	document.querySelector('.sode__boxes').append(probe);
	const tall = r(probe).height;
	probe.remove();
	const row = ['#src', '#dst', '#lvl', '#patch'].map((s) => [s, r(document.querySelector(s))]);
	const top = row[0][1].top;
	for (const [s, b] of row) {
		if (Math.abs(b.top - top) > 0.5) out.push(s + ' top ' + b.top + ', #src top ' + top);
		if (Math.abs(b.height - tall) > 0.5) out.push(s + ' is ' + b.height + ' px high, want ' + tall);
	}
	const meet = (a, b) => a.left < b.right - 0.5 && b.left < a.right - 0.5 && a.top < b.bottom - 0.5 && b.top < a.bottom - 0.5;
	const picks = [...document.querySelectorAll('#lvl-pick > button')].map((n) => [n.dataset.ui, r(n)]);
	for (const [i, [ui, p]] of picks.entries()) {
		for (const [vi, q] of picks.slice(i + 1)) if (meet(p, q)) out.push('picks ' + ui + ' and ' + vi + ' overlap');
		for (const s of ['#lvl-all', '#patch', '#clear-all']) if (meet(p, r(document.querySelector(s)))) out.push('pick ' + ui + ' overlaps ' + s);
	}
	return out.join('; ');
})()`

// The check uses Density 1 and 3, on a wide and a narrow window. The narrow one is 1440 px at Density 3, since at
// 1280 px its boxes are in two rows. Take and the Source, Destination and Levels boxes stay
// on one row. They have one top and one tall height. The level picks wrap with no overlap, also with Take and Clear.
func TestChromeSeamComposerAtEachDensity(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.DeviceDefaults.Density = "1" })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	const root = `document.documentElement`
	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/")
	b.waitFor("17 level picks", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	for _, d := range []string{"1", "3"} {
		b.eval(`import('./device.js').then((m) => { m.setPref('density', '` + d + `'); return true; })`)
		b.waitFor("Density "+d, root+`.dataset.density === '`+d+`'`)
		for _, w := range []int{1920, map[string]int{"1": 1280, "3": 1440}[d]} {
			at := fmt.Sprintf("Density %s at %d px", d, w)
			sizeTo(b, w, 1080)
			b.waitFor(at, fmt.Sprintf(`innerWidth === %d`, w))
			b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
			if got := b.eval(composerFault); got != "" {
				b.shot("composer-density-" + d)
				t.Errorf("%s: %v", at, got)
			}
			b.noClip(at+": the patch row's words", "#lvl-all", "#patch", "#clear-all")
		}
	}
	b.check()
}

// rgbOf is the color of a CSS color string in "rgb(r, g, b)" form, as getComputedStyle gives a plain color.
const rgbOf = `((c) => { const x = document.createElement('canvas').getContext('2d'); x.fillStyle = c; x.fillRect(0, 0, 1, 1); const [r, g, b] = x.getImageData(0, 0, 1, 1).data; return 'rgb(' + r + ', ' + g + ', ' + b + ')'; })`

// One level has one color on every screen. A new color from Settings shows on the main page's pick and on a History
// slot. It also shows on the Grid popup's pie, and on a Grid panel's pick and pie.
func TestChromeSeamOneLevelColorEverywhere(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	grid := makePanel(t, a, ana, `{"name":"Studio grid","type":"grid","settings":{"mode":"take","levels":[1,2]}}`)
	sizeTo(b, 1920, 1080)
	const hex, want = "#12ab34", "rgb(18, 171, 52)"

	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	field := `document.querySelector('#cfg-colors input[aria-label="Position 2 color"]')`
	b.waitFor("the Position 2 color box", `!!`+field)
	b.eval(`(() => { const f = ` + field + `; f.value = '` + hex + `'; f.dispatchEvent(new Event('input', { bubbles: true })); f.dispatchEvent(new Event('change', { bubbles: true })); })(); true`)
	b.waitFor("the Settings slot shows the new color", `[...document.querySelectorAll('#cfg-colors .sode__slot > .sode-level__mark')].some((n) => `+rgbOf+`(getComputedStyle(n).backgroundColor) === '`+want+`')`)
	b.eval(`document.getElementById('settings-save').click(); true`)
	b.waitFor("the review", `!!document.getElementById('review')?.offsetParent`)
	b.eval(`document.getElementById('review-save').click(); true`)
	b.waitFor("saved or the PIN recheck", `!!document.getElementById('recheck-pin')?.offsetParent || (!/Unsaved|Saving/.test(document.getElementById('settings-path').textContent) && !document.getElementById('review')?.offsetParent)`)
	if b.eval(`!!document.getElementById('recheck-pin')?.offsetParent`) == true {
		b.eval(`document.getElementById('recheck-pin').value = '1234'; document.getElementById('recheck-go').click(); true`)
	}
	b.waitFor("saved", `!/Unsaved|Saving/.test(document.getElementById('settings-path').textContent) && document.getElementById('settings-err').hidden`)
	if got := a.r().cfg.LevelColors; len(got) < 2 || got[1] != hex {
		t.Fatalf("level colors after the save: %v, want position 2 %s", got, hex)
	}

	// A route on level 2 only, so the History row has a slot for level 2 and the pie has only level 2's slice.
	if rec := apiPost(a, "/api/v1/takes", ana, `{"routes":[{"src":5,"dst":3,"levels":[2]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	b.eval(`location.hash = ''; true`)
	b.waitFor("the main page", `document.documentElement.dataset.view !== 'settings' && document.querySelectorAll('#lvl-pick > button').length === 17`)
	color := func(what, sel string) {
		t.Helper()
		b.waitFor(what+" is "+want, `(() => { const n = document.querySelector('`+sel+`'); return !!n && `+rgbOf+`(getComputedStyle(n).backgroundColor) === '`+want+`'; })()`)
	}
	pie := func(what string) {
		t.Helper()
		b.waitFor(what+" has a slice in "+want, `(() => { const n = `+gridXp(5, 3)+`?.querySelector('.sode-gridpanel__pie'); return !!n && getComputedStyle(n).backgroundImage.includes('`+want+`'); })()`)
	}
	color("the main page's level 2 pick", `#lvl-pick > button[data-ui="2"] > .sode-level__mark`)
	b.waitFor("a History slot for level 2", `[...document.querySelectorAll('#history .sode__slot--on')].some((s) => s.textContent.trim() === '2')`)
	if got := b.eval(`(() => { const s = [...document.querySelectorAll('#history .sode__slot--on')].find((s) => s.textContent.trim() === '2'); return ` + rgbOf + `(getComputedStyle(s.querySelector('.sode-level__mark')).backgroundColor); })()`); got != want {
		t.Errorf("the History slot for level 2 is %v, want %s", got, want)
	}
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("the Grid popup", `!document.getElementById('grid-pop').hidden && !!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	gridShow(b, 5, 3)
	pie("the Grid popup's pie")
	b.eval(`document.querySelector('#grid-pop .sode-gridpop__close').click(); true`)

	b.open(srv.URL + "/panels/" + grid + "?instance=Desk")
	// Settings signed this browser in, so the panel can open with no PIN pad.
	b.waitFor("the PIN pad or the Grid panel", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent || !!`+gridXp(3, 3))
	if b.eval(`!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`) == true {
		signInOnPad(b)
	}
	b.waitFor("the Grid panel", `!document.documentElement.dataset.sodeLock && !!`+gridXp(3, 3))
	color("the Grid panel's level 2 pick", `#panel-lvl-pick > button[data-ui="2"] > .sode-level__mark`)
	gridShow(b, 5, 3)
	pie("the Grid panel's pie")
	b.check()
}

// offEdge names each shown element of the page that is past the left or right edge of the viewport, and whether the
// page scrolls sideways. A visually hidden label (clipped to one px on purpose) shows nothing, so it does not count.
const offEdge = `(() => {
	const out = [];
	const de = document.documentElement;
	if (de.scrollWidth > de.clientWidth) out.push('the page scrolls sideways: ' + de.scrollWidth + ' > ' + de.clientWidth);
	const w = de.clientWidth;
	for (const n of document.body.querySelectorAll('*')) {
		const r = n.getBoundingClientRect();
		if (r.width < 1 || r.height < 1 || !n.checkVisibility({ visibilityProperty: true, opacityProperty: true })) continue;
		if (r.left >= -0.5 && r.right <= w + 0.5) continue;
		const cs = getComputedStyle(n);
		if (cs.position === 'absolute' && (cs.clipPath !== 'none' || cs.clip !== 'auto') && r.width <= 1.5) continue;
		out.push((n.id ? '#' + n.id : n.tagName.toLowerCase() + '.' + [...n.classList].join('.')) + ' ' + Math.round(r.left) + '..' + Math.round(r.right));
		if (out.length > 12) break;
	}
	return out.join('; ');
})()`

// underPhone names each shown element of the desktop page that the phone view draws over, or is empty. The phone view
// is fixed over the window and has no fill of its own. So a desktop part that still shows (an alert) shows through it
// and covers its words. The window frame (.sode__frame) has no box of its own to show.
const underPhone = `(() => {
	const phone = document.getElementById('mobile-view');
	const shows = (n) => n !== phone && !n.contains(phone) && !phone.contains(n) && !n.classList.contains('sode__frame') && n.checkVisibility() && n.getBoundingClientRect().width > 0 && n.getBoundingClientRect().height > 0;
	return [...document.body.querySelectorAll('*')].filter((n) => shows(n) && !(n.parentElement && shows(n.parentElement)))
		.map((n) => 'under the phone view: ' + (n.id ? '#' + n.id : n.className)).join('; ');
})()`

// The phone layout at 390 px and Scale 150 cuts nothing off the main page (WCAG 1.4.10 Reflow). The page does not
// scroll sideways and no element is past the viewport's edge. No desktop part shows through the phone view. The check
// runs at rest with a History card. It runs again at each step of a route: Source and Destination with their match
// lists, and Levels with the level picker. The level picker also cuts nothing off at Scale 130 on 360 px. Where the
// row has room (Scale 100 on 360, 390 and 430 px), All levels stays beside the picks and does not go under them.
func TestChromeSeamPhoneReflowAtScale150(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.DeviceDefaults.Scale = "150" })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	if rec := apiPost(a, "/api/v1/takes", ana, `{"routes":[{"src":5,"dst":2,"levels":[1]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/")
	b.waitFor("the phone layout", `document.documentElement.dataset.blLayout === 'phone' && document.documentElement.dataset.conn === 'up' && !!document.getElementById('m-src').offsetParent`)
	rootIs(b, "Scale 150 on the phone", 24)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	b.waitFor("a History card", `!!document.querySelector('#m-recent .sode-m__recent-row')?.offsetParent`)
	var faults []string
	check := func(when string) {
		t.Helper()
		b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
		if got := b.eval(offEdge + ` + ' ' + ` + underPhone); strings.TrimSpace(got.(string)) != "" {
			faults = append(faults, when+": "+got.(string))
			b.shot("phone-390-scale-150-" + strings.ReplaceAll(when, " ", "-"))
		}
	}
	check("at rest")
	step := func(id, text string) {
		t.Helper()
		b.waitFor(id+" match for "+text, `(() => { const t = document.getElementById('`+id+`'); t.focus(); t.value = '`+text+`'; t.dispatchEvent(new Event('input', {bubbles: true}));
			return document.querySelectorAll('#m-matches li').length > 0; })()`)
	}
	step("m-src", simSrcName)
	check("Source with its match list")
	b.eval(`document.getElementById('m-go').click(); true`)
	step("m-dst", "DSM1")
	check("Destination with its match list")
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the Levels step", `document.getElementById('m-bar').dataset.step === 'lvl'`)
	b.eval(`document.getElementById('m-lvl').focus(); true`)
	b.waitFor("the level picker", `!document.getElementById('m-picker').hidden && document.querySelectorAll('#m-picks .sode__lpick').length === 17`)
	check("Levels with the level picker")
	b.shot("phone-390-scale-150-levels")
	if len(faults) > 0 {
		t.Errorf("the phone at 390 px, Scale 150 cuts content off: %s", strings.Join(faults, " | "))
	}
	if w := b.eval(`innerWidth`).(float64); math.Abs(w-390) > 0.5 {
		t.Errorf("the viewport is %v px wide, want 390", w)
	}
	phoneAt := func(scale string, w int, px float64) {
		t.Helper()
		b.eval(`import('./device.js').then((m) => { m.setPref('scale', '` + scale + `'); return true; })`)
		rootIs(b, "Scale "+scale, px)
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": 844, "deviceScaleFactor": 1, "mobile": true})
		b.waitFor(fmt.Sprintf("%d px", w), fmt.Sprintf(`innerWidth === %d`, w))
	}
	faults = nil
	phoneAt("130", 360, 20.8)
	check("Levels with the level picker at 360 px, Scale 130")
	if len(faults) > 0 {
		t.Errorf("the phone at 360 px, Scale 130 cuts content off: %s", strings.Join(faults, " | "))
	}
	for _, w := range []int{360, 390, 430} {
		phoneAt("100", w, 16)
		b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
		if got := b.eval(`(() => {
			const k = document.getElementById('m-picks').getBoundingClientRect(), a = document.getElementById('m-all').getBoundingClientRect();
			return a.top >= k.bottom - 0.5 && a.right <= innerWidth && document.getElementById('m-all').contains(document.elementFromPoint((a.left + a.right) / 2, (a.top + a.bottom) / 2)) ? '' : 'picks ' + JSON.stringify(k) + ', All levels ' + JSON.stringify(a);
		})()`).(string); got != "" {
			t.Errorf("at %d px, Scale 100, All levels is not whole under the picks: %s", w, got)
			b.shot(fmt.Sprintf("phone-%d-scale-100-levels", w))
		}
	}
	b.check()
}
