package app

import (
	"fmt"
	"testing"
)

// A Buttons panel in the desktop layout, in a small window or at a large Scale. Each Destination cell still shows its name
// and the source that is on it. No text is cut through its letters.
func TestChromePanelSmallWindowKeepsTheSource(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Wall","rows":4,"cols":8,"cells":[{"r":2,"c":1,"kind":"destination","n":%d},{"r":2,"c":2,"kind":"destination","n":2},{"r":2,"c":4,"kind":"source","n":%d},{"r":1,"c":8,"kind":"take"}],"settings":{"mode":"take"}}`, simDst, simSrc))
	sizeTo(b, 768, 1024)
	b.open(srv.URL + "/panels/" + id)
	b.waitFor("the PIN pad or the panel", padShown+` || !!document.querySelector('.sode-panel__cell--destination small')`)
	if b.eval(padShown) == true {
		b.signInAna()
	}
	b.waitFor("the names", `[...document.querySelectorAll('.sode-panel__cell--destination')].length === 2 && document.querySelector('.sode-panel__cell--destination').textContent.includes('DSM')`)
	const cut = `[...document.querySelectorAll('.sode-panel__cell')].flatMap((c) => {
		const box = c.getBoundingClientRect(), says = c.classList.contains('sode-panel__cell--destination') && !c.querySelector('small:not([hidden])') ? [c.textContent + ': no source'] : [];
		const t = c.querySelector('.sode-panel__text'), s = c.querySelector('small:not([hidden])');
		if (t && s && s.getBoundingClientRect().top < t.getBoundingClientRect().bottom - 2) says.push(c.textContent + ': the lines touch');
		return [...says, ...[...c.querySelectorAll('.sode-panel__text, small')].filter((n) => n.getClientRects().length).filter((n) => { const r = n.getBoundingClientRect(); return r.top < box.top - 1 || r.bottom > box.bottom + 1 || r.left < box.left - 1 || r.right > box.right + 1; }).map((n) => n.textContent + ': cut')];
	}).join('; ')`
	for _, w := range []struct {
		w, h  int
		scale string
	}{{768, 1024, "100"}, {768, 1024, "150"}, {480, 800, "100"}, {320, 640, "100"}, {320, 640, "150"}} {
		sizeTo(b, w.w, w.h)
		b.eval(`import('./device.js').then((m) => { m.setPref('scale', '` + w.scale + `'); return true; })`)
		what := fmt.Sprintf("%d px at Scale %s", w.w, w.scale)
		b.waitFor(what+": each name and source whole", `document.documentElement.clientWidth <= `+fmt.Sprint(w.w)+` && (`+cut+`) === ''`)
		b.shot(fmt.Sprintf("%d-%s", w.w, w.scale))
	}
	b.check()
}
