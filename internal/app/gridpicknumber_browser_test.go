package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pickNumbers gives each name on the grid that is too near its number. The number must be 2 px clear of the marks on the
// name's edges (inset shadows). It must not touch the name, the router number or a word under the name.
const pickNumbers = `(() => {
	const bad = [], shown = [];
	for (const n of document.querySelectorAll('.sode-gridpanel :is(.sode-gridpanel__src, .sode-gridpanel__dst)[data-n]:not([hidden])')) {
		const s = getComputedStyle(n), a = getComputedStyle(n, '::after'), r = n.getBoundingClientRect(), rim = parseFloat(s.borderLeftWidth);
		if (!r.width) continue;
		shown.push(n.dataset.n);
		const box = { left: r.left + rim + parseFloat(a.left), top: r.top + rim + parseFloat(a.top) };
		box.right = box.left + parseFloat(a.width);
		box.bottom = box.top + parseFloat(a.height);
		let left = 0, top = 0, bottom = 0;
		for (const m of s.boxShadow.matchAll(/(-?[\d.]+)px (-?[\d.]+)px [\d.]+px ([\d.]+)px inset/g)) {
			left = Math.max(left, Number(m[1]) + Number(m[3]));
			top = Math.max(top, Number(m[2]) + Number(m[3]));
			bottom = Math.max(bottom, Number(m[3]) - Number(m[2]));
		}
		const who = n.className + ' ' + n.dataset.n + ' ' + n.firstChild.textContent;
		if (box.left - r.left - rim < left + 2) bad.push(who + ': on the left mark, ' + (box.left - r.left - rim) + ' of ' + left);
		if (box.top - r.top - rim < top) bad.push(who + ': on the top mark, ' + (box.top - r.top - rim) + ' of ' + top);
		if (r.bottom - rim - box.bottom < bottom) bad.push(who + ': on the bottom mark, ' + (r.bottom - rim - box.bottom) + ' of ' + bottom);
		for (const part of [...n.childNodes].slice(0, 5)) {
			if (part.hidden || !part.textContent.trim()) continue;
			const range = document.createRange();
			range.selectNodeContents(part);
			for (const t of range.getClientRects()) {
				if (t.width && t.left < box.right && t.right > box.left && t.top < box.bottom - 1 && t.bottom > box.top + 1) bad.push(who + ': on "' + part.textContent + '" by ' + [Math.round(box.right - t.left), Math.round(box.bottom - t.top)]);
			}
		}
	}
	return shown.length + ' numbers' + (bad.length ? ': ' + bad.join('; ') : '');
})()`

// The number of a press preview on a picked name is clear of the marks on the name's edge and of the name. The rule is
// one for a panel page, the Grid popup and the Live Editor.
func TestChromeGridPickNumber(t *testing.T) {
	b := startBrowser(t)
	names := filepath.Join(t.TempDir(), "names")
	if err := os.WriteFile(names, []byte("dst 3 Studio 4 very long monitor name\nsrc 3 Truck 4 long name\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sim := startSim(t, "SIM_NAMES_FILE="+names)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, gridBody(t, `{"name":"Numbers","type":"grid","settings":{"mode":"take","levels":[1]},
		"sources":{"members":"all","items":{"2":{"pinned":true}}},"destinations":{"members":"all","items":{"2":{"pinned":true}}}}`))

	scr := func(sel string) string { return `document.querySelector('.sode-gridpanel ` + sel + `:not([hidden])')` }
	click := func(sel, mods string) {
		b.eval(scr(sel) + `.dispatchEvent(new MouseEvent('click', { bubbles: true, ` + mods + ` })); true`)
	}
	ok := func(at string) {
		b.t.Helper()
		b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
		b.shot(at)
		got := b.eval(pickNumbers).(string)
		if strings.Contains(got, ":") || strings.HasPrefix(got, "0 ") {
			t.Errorf("%s: %s", at, got)
		}
	}
	// A staged route on destination 5, then sources and destinations 0 to 11 picked and a crosspoint under the pointer.
	preview := func(at string) {
		b.t.Helper()
		b.waitFor("the grid at "+at, `!!`+scr(`.sode-gridpanel__xp[data-src="1"][data-dst="5"]`)+` && document.fonts.status === 'loaded' && !!`+scr(`.sode-gridpanel__dst[data-dst="3"]`)+`?.textContent.startsWith('Studio 4')`)
		b.eval(scr(`.sode-gridpanel__xp[data-src="1"][data-dst="5"]`) + `.click(); true`)
		b.waitFor("destination 5 is staged at "+at, scr(`.sode-gridpanel__dst[data-dst="5"]`)+`.textContent.includes('Staged')`)
		for _, k := range []string{"src", "dst"} {
			click(`.sode-gridpanel__`+k+`[data-`+k+`="0"]`, "")
			b.eval(`document.querySelector('.sode-gridpanel__scroll').scrollTo(0, 0); true`)
			for n := 1; n <= 11; n++ {
				b.eval(fmt.Sprintf(`%s?.dispatchEvent(new MouseEvent('click', { bubbles: true, ctrlKey: true })); true`, scr(fmt.Sprintf(`.sode-gridpanel__%s[data-%s="%d"]`, k, k, n))))
			}
		}
		b.eval(`(() => {
			const xp = ` + scr(`.sode-gridpanel__xp[data-src="0"][data-dst="0"]`) + `, r = xp.getBoundingClientRect();
			xp.dispatchEvent(new PointerEvent('pointermove', { bubbles: true, clientX: r.left + r.width / 2, clientY: r.top + r.height / 2 }));
			return true;
		})()`)
		b.waitFor("the preview has numbers at "+at, scr(`.sode-gridpanel__dst[data-n="1"][data-picked]`)+` !== null`)
	}
	view := func(w, h int, phone bool, density, scale string) {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 2, "mobile": phone})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": phone, "maxTouchPoints": 5})
		b.open(srv.URL + "/")
		b.eval(fmt.Sprintf(`localStorage.setItem('sode-density', '%s'); localStorage.setItem('sode-scale', '%s'); true`, density, scale))
	}
	for _, c := range [][2]string{{"2", "100"}, {"1", "100"}, {"3", "100"}, {"2", "150"}} {
		at := "density-" + c[0] + "-scale-" + c[1]
		view(1440, 1200, false, c[0], c[1])
		b.open(srv.URL + "/panels/" + id + "?instance=Desk")
		b.waitFor("the page or its lock at "+at, `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent || !!`+scr(`.sode-gridpanel__xp`))
		if b.eval(`!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`).(bool) {
			signInOnPad(b)
		}
		preview("page-" + at)
		ok("page-" + at)
		b.open(srv.URL + "/")
		b.waitFor("the main page at "+at, `document.querySelectorAll('#lvl-pick > button').length === 17`)
		b.eval(`document.getElementById('grid-open').click(); true`)
		preview("popup-" + at)
		ok("popup-" + at)
	}

	view(1440, 1200, false, "2", "100")
	b.open(srv.URL + "/panels/editor?panel=" + id)
	b.waitFor("the editor", `document.getElementById('ed-state')?.textContent === 'Saved'`)
	b.eval(`document.getElementById('ed-live').click(); true`)
	preview("live-editor")
	ok("live-editor")

	// The phone previews a drawn line only while a finger is on the glass, so the numbers are put on the names here.
	for _, scale := range []string{"100", "150"} {
		view(390, 844, true, "2", scale)
		b.open(srv.URL + "/panels/" + id + "?instance=Desk")
		b.waitFor("the phone grid at "+scale, `document.documentElement.dataset.layout === 'phone' && !!`+scr(`.sode-gridpanel__dst[data-dst="3"]`))
		b.eval(`document.querySelectorAll('.sode-gridpanel :is(.sode-gridpanel__src, .sode-gridpanel__dst):not([hidden])').forEach((n, k) => (n.dataset.n = k % 2 ? '12' : '3')); true`)
		ok("phone-" + scale)
	}
	b.check()
}
