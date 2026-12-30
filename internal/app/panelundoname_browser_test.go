package app

import (
	"fmt"
	"testing"
)

// A page with no Instance name undoes its own takes by its instance ID. Two links with two names in one browser are two
// instances, so neither undoes the take of the other.
func TestChromePanelUndoNeedsNoInstanceName(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	const second = 5 // routed from itself at the start
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"No name","rows":2,"cols":5,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"destination","n":%d},{"r":1,"c":3,"kind":"source","n":%d},
		{"r":1,"c":4,"kind":"take"},{"r":1,"c":5,"kind":"undo"}],"settings":{"mode":"take","askInstanceName":false}}`, simDst, second, simSrc))
	grid := makePanel(t, a, ana, `{"name":"No name grid","type":"grid","settings":{"mode":"take","levels":[1],"askInstanceName":false}}`)
	waitNamesAndTally(t, a, ana)
	undo := `document.querySelector('.sode-panel__cell--undo')`
	takeBtn := `document.querySelector('.sode-panel__take')`
	press := func(sel string) { b.eval(`document.querySelectorAll('` + sel + `')[0].click()`) }
	ready := func(what string) {
		t.Helper()
		b.waitFor(what, `!!`+undo+` && !`+undo+`.disabled && `+undo+`.textContent === 'Undo'`)
	}
	nothing := func(what string) {
		t.Helper()
		b.waitFor(what, undo+`?.disabled && `+undo+`.textContent === 'Undo' && `+undo+`.dataset.sodeTip === 'Nothing to undo.'`)
	}
	take := func(i, dst int) {
		t.Helper()
		b.waitFor("the source name", `document.querySelector('.sode-panel__cell--source')?.textContent.includes('`+simSrcName+`')`)
		b.eval(fmt.Sprintf(`document.querySelectorAll('.sode-panel__cell--destination')[%d].click()`, i))
		press(".sode-panel__cell--source")
		b.waitFor("Take armed", `!`+takeBtn+`.disabled`)
		b.eval(takeBtn + `.click()`)
		waitRouted(t, a, ana, dst, simSrc)
	}
	url := srv.URL + "/panels/" + id

	b.open(url)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `document.querySelector('.sode-lock').hidden`)
	nothing("no take yet")
	take(0, simDst)
	ready("the page with no name can undo its take")
	b.shot("cell")
	b.open(url)
	ready("a reload is the same instance")

	b.open(url + "?instance=A")
	nothing("the link A is another instance")
	take(1, second)
	ready("A can undo its take")
	b.open(url + "?instance=B")
	nothing("B cannot undo the take of A")
	b.open(url + "?instance=A")
	ready("A still has its take")
	b.eval(undo + `.click()`)
	b.waitFor("the undo staged", undo+`.dataset.s === 'pending' && !`+takeBtn+`.disabled`)
	b.eval(takeBtn + `.click()`)
	waitRouted(t, a, ana, second, second)
	nothing("A has no take left, and the take of the page with no name is not its own")

	b.eval(`import('/panelsetup.js').then((m) => m.followAssign({ panel: '` + id + `', slug: '', instance: 'C', key: '' }))`)
	b.waitFor("the Assign put a new name in the address", `new URLSearchParams(location.search).get('instance') === 'C' && !!`+undo)
	if ids := b.eval(`Object.keys(JSON.parse(localStorage.getItem('sode-panel-instance-id'))).sort().join()`); ids != ",b,c" {
		t.Fatalf("the names with an ID are %v", ids)
	}

	b.open(srv.URL + "/panels/" + grid)
	b.waitFor("the grid", gridXp(5, 2)+` !== null`)
	b.waitFor("no lock screen", `!document.querySelector('.sode-lock.is-on')`)
	realKey(b, "u", "KeyU", 85)
	b.waitFor("the status of an Undo with nothing to undo", gridMessage+`.includes('Nothing to undo')`)
	b.check()
}
