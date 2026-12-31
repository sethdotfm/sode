package app

import (
	"fmt"
	"math"
	"strconv"
	"testing"
)

// The Levels box's All levels keeps one size when its words change to No levels, at every Scale and Density.
func TestChromeSelectAllKeepsItsSize(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/")
	b.waitFor("level picks", `document.querySelectorAll('#lvl-pick > button').length > 0`)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	size := `(() => { const r = document.getElementById('lvl-all').getBoundingClientRect(); return r.width.toFixed(2) + 'x' + r.height.toFixed(2); })()`
	words := `document.getElementById('lvl-all').innerText.replace(/\s+/g, ' ').trim()`
	for _, scale := range []string{"100", "130", "150"} {
		for _, density := range []string{"1", "2", "3"} {
			at := fmt.Sprintf("scale %s density %s", scale, density)
			setComposerPrefs(b, density, scale)
			px, _ := strconv.ParseFloat(scale, 64)
			rootIs(b, at, px*0.16)
			laidOut(b)
			b.eval(`(() => { const a = document.getElementById('lvl-all'); if (a.innerText.includes('No')) a.click(); return true; })()`)
			b.waitFor(at+": All levels", words+` === 'All levels'`)
			all := b.eval(size)
			b.eval(`document.getElementById('lvl-all').click(); true`)
			b.waitFor(at+": No levels", words+` === 'No levels'`)
			if none := b.eval(size); none != all {
				t.Errorf("%s: No levels is %v, All levels is %v, want one size", at, none, all)
			}
			b.noClip(at+": No levels", "#lvl-all")
			if x := b.boxes("#lvl-all > span:last-child > span:first-child"); math.IsNaN(x[0].Left) {
				t.Errorf("%s: no word box", at)
			}
		}
	}
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', ''); m.setPref('density', ''); return true; })`)
	b.check()
}
