package app

import (
	"fmt"
	"testing"
)

// An index Page, two multiviews that share a Source Page, reloads on each Page and a live update that deletes one.
func TestChromeMultiviewReload(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	body := func(desk string) string {
		return fmt.Sprintf(`{"name":"Producer","rows":2,"cols":4,"settings":{"mode":"take","multiview":true},"pages":[
			{"id":"index","name":"Index","cells":[{"r":1,"c":1,"kind":"goToPage","page":"m1"},{"r":1,"c":2,"kind":"goToPage","page":"m2"}]},
			{"id":"m1","name":"Wall","cells":[{"r":1,"c":1,"kind":"destination","n":%d,"page":"cams"},{"r":2,"c":1,"kind":"goToPage","page":"index"}]},
			%s{"id":"cams","name":"Cams","cells":[{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":3,"kind":"backToMultiview"},{"r":1,"c":4,"kind":"take"}]}]}`, simDst, desk, simSrc)
	}
	id := makePanel(t, a, ana, body(fmt.Sprintf(`{"id":"m2","name":"Desk","cells":[{"r":1,"c":1,"kind":"destination","n":%d,"page":"cams"},{"r":2,"c":1,"kind":"goToPage","page":"index"}]},`, simDst+1)))
	waitNamesAndTally(t, a, ana)
	page := `localStorage.getItem('sode-panel-page-` + id + `')`
	from := `localStorage.getItem('sode-panel-multiview-` + id + `')`
	press := func(r, c int) { b.eval(mvCell(r, c) + `.click(); true`) }
	on := func(what, want string) {
		t.Helper()
		b.waitFor(what, `!window.beforeReload && !document.querySelector('.sode-lock.is-on') && !!document.querySelector('.sode-panel__cell') && `+page+` === '`+want+`'`)
	}
	reload := func(what, want string) {
		t.Helper()
		b.eval(`window.beforeReload = true; location.reload(); true`)
		on(what, want)
	}
	// The pip ignores a press until the first poll has answered, which also brings the names.
	named := func(name string) {
		t.Helper()
		b.waitFor(name+" is on the pip", mvCell(1, 1)+`?.textContent.includes('`+name+`')`)
	}
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	on("the index is Page 1", "index")
	reload("a reload on the index stays", "index")
	press(1, 2)
	on("the index opens the Desk", "m2")
	reload("a reload on a Multiview Page stays", "m2")
	named("DSM2")
	if got := b.eval(from); got != nil {
		t.Errorf("a Multiview Page was kept with no pip press: %v", got)
	}

	press(1, 1)
	on("the pip opens the Source Page", "cams")
	reload("a reload on the Source Page opens the Desk again", "m2")
	reload("and a second reload stays there", "m2")
	named("DSM2")
	press(1, 1)
	press(1, 3)
	on("Back goes to the Desk", "m2")
	press(2, 1)
	press(1, 1)
	on("the index opens the Wall", "m1")
	press(1, 1)
	on("its pip opens the shared Source Page", "cams")
	b.waitFor("for the pip of the Wall", `document.getElementById('panel-status').textContent === 'Choose a source for DSM1.'`)
	press(1, 3)
	on("Back goes to the Wall", "m1")
	press(1, 1)
	b.eval(`localStorage.removeItem('sode-panel-multiview-` + id + `'); true`)
	reload("with none recorded, the first Multiview Page opens", "m1")

	press(2, 1)
	press(1, 2)
	named("DSM2")
	press(1, 1)
	on("the Source Page for the Desk", "cams")
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, body("")); rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	b.waitFor("refresh banner", `!document.getElementById('panel-update').hidden`)
	b.eval(`document.getElementById('panel-apply').click(); true`)
	on("the Desk and its pip are deleted, so the Wall shows", "m1")
	named("DSM1")
	press(1, 1)
	b.waitFor("its pip works", page+` === 'cams' && `+`document.getElementById('panel-status').textContent === 'Choose a source for DSM1.'`)
	b.check()
}
