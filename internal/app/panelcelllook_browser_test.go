package app

import (
	"fmt"
	"testing"
)

// settledJS is true when no animation or transition runs but the panel's own pulse.
const settledJS = `document.getAnimations().every((a) => a.playState !== 'running' || a.animationName === 'sode-panel-pulse')`

// Every cell has a frame: the idle Take gets a line as Clear has. Label cells (Info, Page Name) are not faded as a
// disabled control is (C2-38). A staged destination strikes through its present source and shows the staged one at
// text-sm (C2-40).
func TestChromePanelCellLook(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Look panel","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},
		{"r":2,"c":1,"kind":"info"},{"r":2,"c":2,"kind":"pageName"},{"r":2,"c":3,"kind":"clear"},{"r":2,"c":4,"kind":"take"}]}`, simDst, simSrc))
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
	b.waitFor("staged", `!!document.querySelector('.sode-panel__staged')`)
	b.shot("staged")
	b.waitFor("the present source is struck through", `getComputedStyle(document.querySelector('.sode-panel__cell--destination small.sode-panel__text')).textDecorationLine === 'line-through'`)
	// The cell text grows with the cell, so the staged line is text-sm or more, and smaller than the name.
	sm := b.tokenPx(".sode-panel__staged", "--bl-text-sm")
	got, _ := b.eval(`parseFloat(getComputedStyle(document.querySelector('.sode-panel__staged')).fontSize)`).(float64)
	name, _ := b.eval(`parseFloat(getComputedStyle(document.querySelector('.sode-panel__cell--destination span .sode-panel__text')).fontSize)`).(float64)
	if got < sm-layoutTol || got >= name {
		t.Errorf("the staged line is %.2f px, want text-sm (%.2f) or more and less than the name (%.2f)", got, sm, name)
	}
	b.check()
}

// The current source's check is large, clears the name, stays in the cell, and does not move the name.
func TestChromePanelCurrentCheckIsLarge(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Check panel","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},
		{"r":1,"c":3,"cs":2,"kind":"source","n":%d},
		{"r":2,"c":1,"kind":"source","n":%d,"caption":"Long camera name on three lines"},{"r":2,"c":4,"kind":"take"}]}`, simDst, simDst, simDst, simDst))
	waitNamesAndTally(t, a, ana)

	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.documentElement.dataset.sodeLock`)
	b.waitFor("the grid is drawn", `document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1' && `+settledJS)
	const tops = `[...document.querySelectorAll('.sode-panel__cell--source > .sode-panel__text')].map((n) => n.getBoundingClientRect().top)`
	b.eval(`window.nameTops = ` + tops + `; document.querySelector('.sode-panel__cell--destination').click(); true`)
	b.waitFor("three checks show", `document.querySelectorAll('.sode-panel__mark').length === 3 && `+settledJS)
	b.shot("check")
	b.waitFor("the names did not move", tops+`.every((y, i) => Math.abs(y - window.nameTops[i]) < 1)`)
	const clear = `[...document.querySelectorAll('.sode-panel__mark')].every((m) => {
		const r = m.getBoundingClientRect(), c = m.parentElement.getBoundingClientRect(), n = m.parentElement.querySelector('.sode-panel__text').getBoundingClientRect();
		return r.height > 0 && r.top >= n.bottom - 1 && r.bottom <= c.bottom + 1; })`
	b.waitFor("each check is under its name and in its cell", clear)
	b.waitFor("the check is a quarter of the cell or more", `(() => { const m = document.querySelector('.sode-panel__mark'); return m.getBoundingClientRect().height >= m.parentElement.clientHeight / 4; })()`)
	sizeTo(b, 390, 844)
	b.waitFor("the checks clear the names on a phone", clear+` && `+settledJS)
	b.shot("check-phone")
	b.check()
}
