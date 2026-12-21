package app

import (
	"fmt"
	"math"
	"testing"
)

// The Levels box's Select All keeps one size when its words change to Select None, at every Scale and Density.
func TestChromeSelectAllKeepsItsSize(t *testing.T) {
	b := startBrowser(t)
	sim, _ := startSimStoppable(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("level picks", `document.querySelectorAll('#lvl-pick > button').length > 0`)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	size := `(() => { const r = document.getElementById('lvl-all').getBoundingClientRect(); return r.width.toFixed(2) + 'x' + r.height.toFixed(2); })()`
	words := `document.getElementById('lvl-all').innerText.replace(/\s+/g, ' ').trim()`
	for _, s := range []struct{ scale, density string }{{"100", "2"}, {"100", "1"}, {"100", "3"}, {"150", "2"}, {"150", "3"}, {"130", "1"}} {
		at := fmt.Sprintf("scale %s density %s", s.scale, s.density)
		b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); m.setPref('density', '%s'); return true; })`, s.scale, s.density))
		b.waitFor(at, fmt.Sprintf(`document.documentElement.dataset.density === '%s' && Math.abs(parseFloat(getComputedStyle(document.documentElement).fontSize) - %s * 0.16) < 0.05`, s.density, s.scale))
		b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))`)
		b.eval(`(() => { const a = document.getElementById('lvl-all'); if (a.innerText.includes('None')) a.click(); return true; })()`)
		b.waitFor(at+": Select All", words+` === 'Select All'`)
		all := b.eval(size)
		b.eval(`document.getElementById('lvl-all').click(); true`)
		b.waitFor(at+": Select None", words+` === 'Select None'`)
		if none := b.eval(size); none != all {
			t.Errorf("%s: Select None is %v, Select All is %v, want one size", at, none, all)
		}
		b.noClip(at+": Select None", "#lvl-all")
		if x := b.boxes("#lvl-all > span:last-child > span:first-child"); math.IsNaN(x[0].Left) {
			t.Errorf("%s: no word box", at)
		}
	}
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', ''); m.setPref('density', ''); return true; })`)
	b.check()
}
