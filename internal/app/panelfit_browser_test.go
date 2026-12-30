package app

import (
	"fmt"
	"testing"
)

// panelFitSizes are the desktop windows a Buttons panel page must fill with no page scroll.
var panelFitSizes = [][2]int{{1920, 1080}, {2560, 1440}, {3840, 2160}}

// A Buttons panel page is full width when nothing is stored. The grid is never higher than the window. A wide panel
// fills the width. A square panel is as high as the window and centred. Cell text grows with the cell. A kiosk and a
// panel with no title bar are full width, also when Normal width is stored.
func TestChromePanelFullWidthFits(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	cells := fmt.Sprintf(`[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":2,"c":1,"kind":"take"}]`, simDst, simSrc)
	wide := makePanel(t, a, ana, `{"name":"Wide panel","rows":3,"cols":8,"cells":`+cells+`}`)
	square := makePanel(t, a, ana, `{"name":"Square panel","rows":4,"cols":4,"settings":{"cellShape":"square"},"cells":`+cells+`}`)
	kiosk := makePanel(t, a, ana, `{"name":"Kiosk panel","rows":4,"cols":4,"cells":`+cells+`,"settings":{"kiosk":true,"cellShape":"square"}}`)
	bare := makePanel(t, a, ana, `{"name":"Bare panel","rows":4,"cols":4,"cells":`+cells+`,"settings":{"titleBar":false,"cellShape":"square"}}`)
	waitNamesAndTally(t, a, ana)

	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/panels/" + wide)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.documentElement.dataset.sodeLock`)
	b.waitFor("the grid is drawn", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`)
	b.waitFor("nothing stored", `localStorage.getItem('sode-panel-full') === null`)

	settled := `document.getAnimations().every((a) => a.playState !== 'running' || a.animationName === 'sode-panel-pulse')`
	noScroll := `document.documentElement.scrollHeight <= innerHeight && document.documentElement.scrollWidth <= innerWidth`
	// The content box of the page, and the grid's box in it.
	frame := `(() => {
		const m = document.querySelector('.sode-panels'), c = getComputedStyle(m), r = m.getBoundingClientRect();
		const g = document.getElementById('panel-grid').getBoundingClientRect();
		return { l: r.left + parseFloat(c.paddingLeft), r: r.right - parseFloat(c.paddingRight), g };
	})()`
	textPx := `parseFloat(getComputedStyle(document.querySelector('.sode-panel__cell--destination .sode-panel__text')).fontSize)`

	var first float64
	for _, s := range panelFitSizes {
		sizeTo(b, s[0], s[1])
		at := fmt.Sprintf("wide panel at %dx%d", s[0], s[1])
		b.waitFor(at+": settled", settled)
		b.shot(fmt.Sprintf("wide-%dx%d", s[0], s[1]))
		b.waitFor(at+": full width by default", `!!document.querySelector('.sode-panels--full') && document.getElementById('panel-full').getAttribute('aria-pressed') === 'true'`)
		b.waitFor(at+": no page scroll", noScroll)
		b.waitFor(at+": the grid fills the page's width", `(() => { const f = `+frame+`; return Math.abs(f.g.left - f.l) < 1 && Math.abs(f.g.right - f.r) < 1; })()`)
		px, _ := b.eval(textPx).(float64)
		if first == 0 {
			first = px
		} else if px <= first {
			t.Errorf("%s: cell text is %.2f px, no larger than %.2f px at 1920x1080", at, px, first)
		}
	}

	b.open(srv.URL + "/panels/" + square)
	b.waitFor("the square grid is drawn", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`)
	for _, s := range panelFitSizes {
		sizeTo(b, s[0], s[1])
		at := fmt.Sprintf("square panel at %dx%d", s[0], s[1])
		b.waitFor(at+": settled", settled)
		b.shot(fmt.Sprintf("square-%dx%d", s[0], s[1]))
		b.waitFor(at+": no page scroll", noScroll)
		b.waitFor(at+": the grid is centred and narrower than the page", `(() => { const f = `+frame+`; return f.g.right - f.g.left < f.r - f.l - 10 && Math.abs((f.g.left - f.l) - (f.r - f.g.right)) < 1; })()`)
		b.waitFor(at+": the header's last button is at the window's end", `(() => { const f = `+frame+`; const n = [...document.querySelectorAll('.sode-panels__head button')].filter((x) => x.offsetParent).at(-1); return !!n && innerWidth - n.getBoundingClientRect().right < 20; })()`)
	}

	sizeTo(b, 1920, 1080)
	b.eval(`localStorage.setItem('sode-panel-full', '0'); true`)
	b.open(srv.URL + "/panels/" + square)
	b.waitFor("Normal width stored: capped", `!!document.querySelector('.sode-panel__cell') && !document.querySelector('.sode-panels--full') && getComputedStyle(document.querySelector('.sode-panels')).maxWidth !== 'none'`)
	b.waitFor("Normal width stored: no page scroll", noScroll)
	for _, p := range []struct{ what, id string }{{"kiosk", kiosk}, {"no title bar", bare}} {
		b.open(srv.URL + "/panels/" + p.id)
		b.waitFor(p.what+": drawn", `!!document.querySelector('.sode-panel__cell--destination span')`)
		b.waitFor(p.what+": full width with Normal width stored", `!!document.querySelector('.sode-panels--full') && getComputedStyle(document.querySelector('.sode-panels')).maxWidth === 'none'`)
		b.waitFor(p.what+": no page scroll", noScroll)
	}
	b.check()
}

// The header is arranged as Home's: the Panels link, then the Lock bar, from the window's left edge. The names are in the
// middle of the window, in each width, and the row is on one center line.
func TestChromePanelTitleLine(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Title panel","rows":3,"cols":8,"cells":[{"r":1,"c":1,"kind":"destination","n":%d}]}`, simDst))
	waitNamesAndTally(t, a, ana)

	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.documentElement.dataset.sodeLock`)
	b.waitFor("the grid is drawn", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`)
	settled := `document.getAnimations().every((a) => a.playState !== 'running')`

	b.waitFor("full width", `!!document.querySelector('.sode-panels--full') && !!document.querySelector('.sode-lock__who')?.offsetWidth && `+settled)
	b.shot("full")
	b.sameMiddle("the title is on the chip's centre line", ".sode-lock__who-bar", "#panel-title")
	b.eval(`(() => { const i = document.getElementById('panel-device-name'); i.value = 'Desk'; i.dispatchEvent(new Event('input', { bubbles: true })); document.querySelector('#panel-device button').click(); return true; })()`)
	b.waitFor("the instance name shows", `!!document.querySelector('#panel-instance button') && `+settled)
	arranged := func(at string) {
		b.sameMiddle(at+": the row is on one center line", "#panel-title", "#panel-home a", ".sode-lock__who-bar", "#panel-full")
		b.waitFor(at+": one text size and one base line for the labels and names", `(() => {
			const all = ['.sode-panels__tag', '#panel-title', '#panel-instance strong', '.sode-lock__who-name'].map((s) => document.querySelector(s));
			const base = all.map((e) => { const m = document.createElement('span'); m.style.cssText = 'display:inline-block;width:0;height:0'; e.append(m); const y = m.getBoundingClientRect().bottom; m.remove(); return y; });
			return new Set(all.map((e) => getComputedStyle(e).fontSize)).size === 1 && Math.max(...base) - Math.min(...base) < 0.6; })()`)
		b.waitFor(at+": the names are in the middle of the window", `(() => { const l = document.querySelector('.sode-panels__tag').getBoundingClientRect().left, r = document.querySelector('#panel-instance svg').getBoundingClientRect().right; return Math.abs((l + r) / 2 - innerWidth / 2) < 4; })()`)
		x := b.boxes("#panel-home", ".sode-lock__who")
		if edge, gap := b.tokenPx("#panel-title", "--bl-space-5"), b.tokenPx("#panel-title", "--bl-space-3"); x[0].Left < edge-layoutTol || x[0].Left > edge+layoutTol || x[1].Left-x[0].Right > gap+layoutTol {
			t.Errorf("%s: the Panels link is at %.2f and the Lock bar at %.2f, want Home's %.2f and one gap of %.2f", at, x[0].Left, x[1].Left, edge, gap)
		}
	}
	arranged("Full width")

	b.eval(`document.getElementById('panel-full').click(); true`)
	b.waitFor("normal width", `!document.querySelector('.sode-panels--full') && `+settled)
	b.shot("normal")
	arranged("Normal width")
	sizeTo(b, 2560, 1440)
	b.waitFor("2560x1440", `innerWidth === 2560 && `+settled)
	arranged("2560x1440")
	b.check()
}

// contrastJS gives the lowest contrast of any text in a cell on the cell's fill. Each text's color is blended over
// the fill by its alpha and by the opacity of it and its parents, as on the screen. The canvas turns any CSS color
// (oklab from color-mix) into sRGB.
const contrastJS = `((sel) => {
	const c = document.createElement('canvas').getContext('2d', { willReadFrequently: true });
	const rgba = (v) => { c.clearRect(0, 0, 1, 1); c.fillStyle = v; c.fillRect(0, 0, 1, 1); const d = [...c.getImageData(0, 0, 1, 1).data]; return [d.slice(0, 3), d[3] / 255]; };
	const lum = (p) => { const [r, g, b] = p.map((x) => { x /= 255; return x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4; }); return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
	const cell = document.querySelector(sel);
	const [fill] = rgba(getComputedStyle(cell).backgroundColor);
	let low = Infinity;
	const texts = [...cell.querySelectorAll('.sode-panel__text')].filter((t) => t.getClientRects().length);
	for (const t of texts.length ? texts : [cell]) {
		let [ink, alpha] = rgba(getComputedStyle(t).color);
		for (let n = t; n && n !== cell.parentElement; n = n.parentElement) alpha *= Number(getComputedStyle(n).opacity);
		const seen = ink.map((x, i) => x * alpha + fill[i] * (1 - alpha));
		const a = lum(seen), b = lum(fill);
		low = Math.min(low, (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05));
	}
	return low;
})`

// The armed Take, a staged destination and a pending source read through the pulse, in light and dark (C2-34).
// A failed take keeps its mark and words on their own line until the next press on that destination (C2-35).
func TestChromePanelArmedContrastAndFailedTake(t *testing.T) {
	const dead = 7 // the simulator ACKs a connect here and does nothing
	t.Setenv("SIM_IGNORE_DSTS", fmt.Sprint(dead))
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"State panel","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"destination","n":%d},
		{"r":1,"c":3,"kind":"source","n":%d},{"r":1,"c":4,"kind":"take"}]}`, simDst, dead, simSrc))
	waitNamesAndTally(t, a, ana)

	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.documentElement.dataset.sodeLock`)
	b.waitFor("the grid is drawn", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1'`)

	dst := `.sode-panel__cell--destination:nth-child(1)`
	deadCell := `.sode-panel__cell--destination:nth-child(2)`
	b.eval(`document.querySelector('` + dst + `').click(); document.querySelector('.sode-panel__cell--source').click(); true`)
	b.waitFor("staged and armed", `document.querySelector('.sode-panel__take--armed') && document.querySelector('`+dst+`').dataset.s === 'staged' && document.querySelector('.sode-panel__cell--source').dataset.s === 'pending'`)
	for _, theme := range []string{"light", "dark"} {
		b.eval(`document.documentElement.dataset.theme = '` + theme + `'; true`)
		for _, pulse := range []string{"0", "1"} {
			b.eval(`{ const g = document.getElementById('panel-grid'); g.style.animation = 'none'; g.style.setProperty('--pulse', '` + pulse + `'); } true`)
			b.waitFor("colors settled", `document.getAnimations().every((a) => a.playState !== 'running')`)
			if theme == "light" && pulse == "1" {
				b.shot("armed-light")
			}
			for _, c := range []struct{ what, sel string }{{"armed Take", ".sode-panel__take"}, {"staged destination", dst}, {"pending source", ".sode-panel__cell--source"}} {
				r, _ := b.eval(contrastJS + `('` + c.sel + `')`).(float64)
				// Pulse 0 is the floor of the swell and 1 its deep peak (panels.css --panel-pulse-floor and
				// --panel-pulse-deep). All text, small text too, holds WCAG AA at both ends.
				const want = 4.5
				t.Logf("%s, %s theme, pulse %s: %.2f:1", c.what, theme, pulse, r)
				if r < want {
					t.Errorf("%s, %s theme, pulse %s: contrast %.2f:1, want at least %g:1", c.what, theme, pulse, r, want)
				}
			}
		}
	}
	b.eval(`{ const g = document.getElementById('panel-grid'); g.style.animation = ''; g.style.removeProperty('--pulse'); document.documentElement.dataset.theme = 'light'; } true`)

	// Unstage the first route, then stage one to the destination that never changes.
	b.eval(`document.querySelector('` + dst + `').click(); true`)
	b.waitFor("unstaged", `document.querySelector('`+dst+`').dataset.s !== 'staged'`)
	b.eval(`document.querySelector('` + deadCell + `').click(); document.querySelector('.sode-panel__cell--source').click(); true`)
	b.waitFor("armed", `!!document.querySelector('.sode-panel__take--armed')`)
	b.eval(`document.querySelector('.sode-panel__take').click(); true`)
	failed := `document.querySelector('` + deadCell + `').dataset.result === 'failed'`
	b.waitFor("the take fails", failed)
	b.waitFor("the failure has words on a line of its own", `(() => {
		const r = document.querySelector('`+deadCell+` .sode-panel__result--failed');
		return !!r && r.parentElement.matches('.sode-panel__cell') && r.textContent.trim().startsWith('Failed') && !document.querySelector('`+deadCell+` span > .bl-icon');
	})()`)
	b.eval(`window.failedAt = performance.now(); true`)
	b.waitFor("3 s later", `performance.now() - window.failedAt > 3000`)
	b.shot("failed")
	b.waitFor("the failure stays", failed+` && !!document.querySelector('`+deadCell+` .sode-panel__result--failed')`)
	b.eval(`document.querySelector('` + dst + `').click(); true`)
	b.waitFor("a press on another destination keeps it", `document.querySelector('`+dst+`').dataset.s === 'view' && `+failed)
	b.eval(`document.querySelector('` + deadCell + `').click(); true`)
	b.waitFor("a press on it clears it", `document.querySelector('`+deadCell+`').dataset.result === '' && !document.querySelector('.sode-panel__result--failed')`)
	b.check()
}
