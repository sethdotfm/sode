package app

import (
	"fmt"
	"testing"
)

// With no Instance name Sode cannot know which takes are of this page, so the Undo cell and u say what is missing.
func TestChromePanelUndoNeedsInstanceName(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"No name","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":2,"kind":"undo"}],"settings":{"mode":"take","askInstanceName":false}}`, simSrc))
	grid := makePanel(t, a, ana, `{"name":"No name grid","type":"grid","settings":{"mode":"take","levels":[1],"askInstanceName":false}}`)
	waitNamesAndTally(t, a, ana)
	undo := `document.querySelector('.sode-panel__cell--undo')`

	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `document.querySelector('.sode-lock').hidden`)
	b.waitFor("the cell says what is missing", undo+`?.disabled && `+undo+`.textContent === 'UndoNo Instance name' && `+undo+`.dataset.sodeTip === 'Undo needs an Instance name.'`)
	b.shot("cell")
	b.open(srv.URL + "/panels/" + id + "?instance=Desk")
	b.waitFor("a named page with no take", undo+`?.disabled && `+undo+`.textContent === 'Undo' && `+undo+`.dataset.sodeTip === 'Nothing to undo.'`)

	b.eval(`localStorage.removeItem('sode-panel-device'); true`)
	b.open(srv.URL + "/panels/" + grid)
	b.waitFor("the grid", gridXp(5, 2)+` !== null`)
	b.waitFor("no lock screen", `!document.querySelector('.sode-lock.is-on')`)
	realKey(b, "u", "KeyU", 85)
	b.waitFor("the status says what is missing", gridMessage+`.includes('Undo needs an Instance name')`)
	b.shot("grid")
	b.check()
}
