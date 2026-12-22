package app

import "testing"

// The main page's Grid button is in the title's row over Source, clear of Take, at each width. A mouse press opens the
// popup, and the button is in the same place after it closes. While a preset adds patches, only the bar has the button.
func TestChromeGridButtonHome(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	size := func(w int) {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	}
	size(1440)
	b.open(srv.URL + "/")
	b.waitFor("17 level picks", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	if n := b.eval(`document.querySelectorAll('#home-bar .sode-bar__grid').length`).(float64); n != 0 {
		t.Fatal("the header still has a Grid button")
	}

	placed := `(() => {
		const r = (n) => n.getBoundingClientRect(), g = document.getElementById('grid-open'), b = r(g), s = r(document.getElementById('src')), k = r(document.getElementById('patch'));
		const m = document.createRange();
		m.selectNodeContents(document.querySelector('.sode__mark'));
		const w = m.getBoundingClientRect(), apart = (x, y) => x.right <= y.left || y.right <= x.left || x.bottom <= y.top || y.bottom <= x.top;
		return g.textContent === 'Grid' && !!g.querySelector('use[href$="sode-grid"]') && b.height >= 40 && b.width >= 80 &&
			Math.abs(b.left - s.left) <= 1 && b.bottom < s.top && b.right <= innerWidth && apart(b, w) && k.top - b.bottom > 40;
	})()`
	for _, w := range []int{320, 460, 700, 1024, 1440} {
		size(w)
		b.waitFor("the Grid button is over Source, clear of the title and Take", placed)
	}
	settle(b)

	rect := `(() => { const r = document.getElementById('grid-open').getBoundingClientRect(); return JSON.stringify([r.left, r.top, r.width, r.height]); })()`
	before := b.eval(rect)
	p := b.eval(`(() => { document.getElementById('src').focus(); const r = document.getElementById('grid-open').getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`).([]any)
	mouse := func(ty string) {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": ty, "x": p[0], "y": p[1], "button": "left", "buttons": 1, "clickCount": 1})
	}
	mouse("mouseMoved")
	mouse("mousePressed")
	if got := b.eval(rect); got != before {
		t.Fatalf("the press moved the button: %v, want %v", got, before)
	}
	if id := b.eval(`document.activeElement.id`); id != "src" {
		t.Fatalf("the press moved the focus to %v", id)
	}
	mouse("mouseReleased")
	b.waitFor("the popup", `!document.getElementById('grid-pop').hidden && !!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc closes it, with the focus in Source", `document.getElementById('grid-pop').hidden && document.activeElement.id === 'src'`)
	if got := b.eval(rect); got != before {
		t.Fatalf("the button moved: %v, want %v", got, before)
	}

	b.eval(`document.documentElement.dataset.sodePick = 'boxes'; true`)
	if got := b.eval(`getComputedStyle(document.getElementById('grid-open')).visibility`); got != "hidden" {
		t.Fatalf("the Grid button shows under the pick bar, which has its own: %v", got)
	}
	if got := b.eval(rect); got != before {
		t.Fatalf("the hidden button's place changed: %v, want %v", got, before)
	}
	b.check()
}
