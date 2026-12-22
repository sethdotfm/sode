package app

import (
	"fmt"
	"testing"
)

// The main page's Grid button is an icon at the left of the first box, as tall as the boxes, also when they are flipped.
// In one column it is over the first box. A mouse press opens the popup, and the button is in the same place after it closes. While a preset adds patches, only the bar has the button.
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
		const r = (id) => document.getElementById(id).getBoundingClientRect(), g = r('grid-open');
		const first = [r('src'), r('dst')].sort((a, b) => a.left - b.left || a.top - b.top)[0];
		const beside = Math.abs(g.top - first.top) <= 0.5 && Math.abs(g.bottom - first.bottom) <= 0.5 && first.left - g.right > 0 && first.left - g.right < 12;
		const over = g.bottom <= first.top && Math.abs(g.left - first.left) <= 0.5;
		const n = document.getElementById('grid-open');
		return n.textContent.trim() === '' && !!n.querySelector('use[href$="sode-grid"]') && n.getAttribute('aria-label') === 'Grid popup' && n.dataset.sodeTip.startsWith('Grid popup') &&
			g.width >= 24 && g.height >= 24 && g.left >= 0 && document.documentElement.scrollWidth <= innerWidth && (innerWidth < 560 ? over : beside);
	})()`
	for _, flipped := range []bool{true, false} {
		b.eval(`document.getElementById('flip').click(); true`)
		b.waitFor("the order", fmt.Sprintf(`document.documentElement.hasAttribute('data-flip') === %v`, flipped))
		for _, w := range []int{320, 460, 700, 1024, 1440} {
			size(w)
			b.waitFor(fmt.Sprintf("the Grid button at the first box, %d px, flipped %v", w, flipped), placed)
		}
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
