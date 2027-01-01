package app

import (
	"fmt"
	"testing"
)

// settledJS is true when no animation or transition runs but the panel's own pulse.
const settledJS = `document.getAnimations().every((a) => a.playState !== 'running' || a.animationName === 'sode-panel-pulse')`

// Every cell has a frame: the idle Take gets a line as Clear has. Label cells (Info, Page Name) are not faded as a
// disabled control is (C2-38). A staged destination shows its present and its staged source at one size, on
// one center line, with the arrow out at the left.
func TestChromePanelCellLook(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	const look = `{"name":"Look panel","rows":2,"cols":4,%s"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},
		{"r":2,"c":1,"kind":"info"},{"r":2,"c":2,"kind":"pageName"},{"r":2,"c":3,"kind":"clear"},{"r":2,"c":4,"kind":"take"}]}`
	id := makePanel(t, a, ana, fmt.Sprintf(look, "", simDst, simSrc))
	waitNamesAndTally(t, a, ana)

	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.documentElement.dataset.sodeLock`)
	b.waitFor("the grid is drawn", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1' && `+settledJS)
	b.shot("idle")
	// An idle Take is off, with the kit's faded look for a button that is off.
	b.waitFor("the idle Take is off and faded", `(() => { const t = document.querySelector('.sode-panel__take'); return t.disabled && Number(getComputedStyle(t).opacity) < 1; })()`)
	b.waitFor("Info and Page Name are not faded", `['info', 'pageName'].every((k) => getComputedStyle(document.querySelector('.sode-panel__cell--' + k)).opacity === '1')`)

	b.eval(`document.querySelector('.sode-panel__cell--destination').click(); document.querySelector('.sode-panel__cell--source').click(); true`)
	b.waitFor("staged", `document.querySelector('.sode-panel__cell--destination').dataset.state === 'next'`)
	b.shot("staged")
	lines := func() {
		t.Helper()
		b.waitFor("the name and the present source have one center, and the staged source is in the strip at the bottom, with no line cut", `(() => {
			const c = document.querySelector('.sode-panel__cell--destination'), k = c.getBoundingClientRect();
			const mid = (e) => { const r = document.createRange(); r.selectNodeContents(e); const b = r.getBoundingClientRect(); return b.left + b.width / 2; };
			const now = c.querySelector(':scope > small'), strip = c.querySelector('.sode-tile__state'), say = strip.querySelector('.sode-tile__say'), s = strip.getBoundingClientRect();
			return Math.abs(mid(c.querySelector('.sode-panel__text')) - mid(now)) < 1 && say.textContent.startsWith('Staged: ') && say.scrollWidth <= say.clientWidth + 1 &&
				now.getBoundingClientRect().bottom <= s.top + 0.5 && k.bottom - s.bottom < 4 && s.left - k.left < 4 && k.right - s.right < 4; })()`)
	}
	lines()
	b.waitFor("the dashed ring of the viewed destination ends over its strip", `(() => {
		const c = document.querySelector('.sode-panel__cell--destination'), r = getComputedStyle(c, '::after');
		return getComputedStyle(c).outlineStyle === 'none' && r.outlineStyle === 'dashed' && Math.abs(parseFloat(r.bottom) - c.querySelector('.sode-tile__state').getBoundingClientRect().height) < 1; })()`)

	// A 16:9 cell caps its text by its height, with the same rule.
	b.open(srv.URL + "/panels/" + makePanel(t, a, ana, fmt.Sprintf(look, `"settings":{"cellShape":"16:9"},`, simDst, simSrc)))
	b.waitFor("the 16:9 grid is drawn", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1' && `+settledJS)
	b.eval(`document.querySelector('.sode-panel__cell--destination').click(); document.querySelector('.sode-panel__cell--source').click(); true`)
	b.waitFor("staged at 16:9", `document.querySelector('.sode-panel__cell--destination').dataset.state === 'next'`)
	b.shot("staged-16-9")
	lines()
	b.check()
}

// The check shows on a source only when a change lands on the viewed destination, in the cell's corner. It goes by itself,
// and it moves nothing.
func TestChromePanelLandedCheck(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Check panel","rows":2,"cols":4,"settings":{"mode":"instant","askInstanceName":false},"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"source","n":%d},
		{"r":2,"c":1,"cs":2,"kind":"source","n":%d,"caption":"Long camera name on more lines"}]}`, simDst, simDst, simSrc, simSrc))
	waitNamesAndTally(t, a, ana)

	sizeTo(b, 1300, 800)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.documentElement.dataset.sodeLock`)
	b.waitFor("the grid is drawn", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1' && `+settledJS)
	b.eval(`document.querySelector('.sode-panel__cell--destination').click(); true`)
	b.waitFor("the current source is green, with no check, since nothing changed", `document.querySelectorAll('.sode-panel__cell--source')[0].dataset.s === 'current' && !document.querySelector('[data-landed]')`)

	const names = `JSON.stringify([...document.querySelectorAll('.sode-panel__cell--source > .sode-panel__text, .sode-panel__cell--destination span .sode-panel__text')].map((n) => { const r = n.getBoundingClientRect(); return [r.x, r.y]; }))`
	b.eval(`window.names = ` + names + `;
		new MutationObserver(() => { const on = !!document.querySelector('[data-landed]'); if (on && !window.t0) window.t0 = performance.now(); if (!on && window.t0 && !window.t1) window.t1 = performance.now(); })
			.observe(document.getElementById('panel-grid'), { attributes: true, subtree: true, attributeFilter: ['data-landed'] });
		document.querySelectorAll('.sode-panel__cell--source')[1].click(); true`)
	b.waitFor("the check shows on the destination and both cells of the new source, and on no other source", `document.querySelectorAll('.sode-panel__cell--source[data-s="current"][data-landed]').length === 2 && document.querySelectorAll('.sode-panel__cell--source[data-landed]').length === 2 && document.querySelector('.sode-panel__cell--destination[data-landed] > .sode-panel__mark')?.getAttribute('aria-label') === 'Connected' && `+settledJS)
	b.shot("landed")
	b.waitFor("the check is small, in the lower corner and clear of the name", `document.querySelectorAll('[data-landed]').length === 3 && [...document.querySelectorAll('[data-landed]')].every((c) => {
		const m = c.querySelector('.sode-panel__mark'), r = m.getBoundingClientRect(), k = c.getBoundingClientRect(), n = c.querySelector('.sode-panel__text').getBoundingClientRect();
		return getComputedStyle(m).opacity === '1' && r.width <= k.width / 5 && r.right <= k.right && r.top >= n.bottom && r.bottom <= k.bottom; }) && `+names+` === window.names`)
	b.waitFor("the check goes by itself", `!!window.t1 && `+settledJS+` && document.querySelectorAll('.sode-panel__mark').length === 4 && [...document.querySelectorAll('.sode-panel__mark')].every((m) => getComputedStyle(m).opacity === '0')`)
	if ms, _ := b.eval(`window.t1 - window.t0`).(float64); ms < 4900 || ms > 7000 {
		t.Errorf("the check showed for %.0f ms, want 5000", ms)
	}
	b.waitFor("the source stays green and no name moved", `document.querySelectorAll('.sode-panel__cell--source[data-s="current"]').length === 2 && `+names+` === window.names`)
	b.shot("cleared")
	b.waitFor("the current source says so in words, and no other source does", `document.querySelectorAll('.sode-panel__cell--source').length === 3 && [...document.querySelectorAll('.sode-panel__cell--source')].every((c) => { const w = c.querySelector('.sode-tile__say'); return (c.dataset.s === 'current') === (w?.textContent === 'Showing here' && getComputedStyle(w).visibility === 'visible'); })`)
	b.check()
}
