package app

import (
	"fmt"
	"testing"
	"time"
)

// A second press on a staged source unstages it, but a double tap does not.
func TestChromePanelSourceUnstages(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Unstage","rows":1,"cols":3,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},
		{"r":1,"c":2,"kind":"source","n":%d},
		{"r":1,"c":3,"kind":"take"}]}`, simDst, simSrc))
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the first poll", `document.querySelector('.sode-panel__cell--destination .sode-panel__text')?.textContent === 'DSM1' && !document.querySelector('.sode-lock.is-on')`)
	b.eval(`document.querySelector('.sode-panel__cell--destination').click(); true`)
	const src = ".sode-panel__cell--source"
	state := func() any { return b.eval(`document.querySelector('` + src + `').dataset.s`) }
	pressTwice(b, src, 150*time.Millisecond)
	b.eval(`new Promise((ok) => setTimeout(() => ok(true), 600))`)
	if s := state(); s != "pending" {
		t.Errorf("after a double tap the source is %v, want pending", s)
	}
	b.eval(`document.querySelector('` + src + `').click(); true`)
	if s := state(); s != "idle" {
		t.Errorf("after a second press the source is %v, want idle", s)
	}
	pressTwice(b, src, 600*time.Millisecond)
	if s := state(); s != "idle" {
		t.Errorf("after two slow presses the source is %v, want idle", s)
	}
	b.check()
}
