package app

import (
	"strings"
	"testing"
)

// The router reports source 65535 for a destination with nothing routed. The page says so in words, never as a number.
func TestChromeEmptyDestinationSaysNothing(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t, "SIM_EMPTY_DSTS=2"))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	sizeTo(b, 1280, 900)
	b.open(srv.URL + "/")
	b.waitFor("17 level picks", `document.documentElement.dataset.conn === 'up' && document.querySelectorAll('#lvl-pick > button').length === 17`)
	popTyped(b, "src", "11")
	popTyped(b, "dst", "DSM1")
	b.waitFor("the route now", `/\bnothing\b/.test(document.querySelector('.sode').innerText)`)
	noNumber := func(when string) {
		t.Helper()
		if text, _ := b.eval(`document.body.innerText`).(string); text == "" || strings.Contains(text, "6553") {
			t.Errorf("%s, the page shows the router's number for nothing:\n%s", when, text)
		}
	}
	noNumber("before the take")
	b.eval(`document.getElementById('patch').click(); true`)
	gridConfirm(b)
	b.waitFor("the take's result", `!!document.querySelector('.sode__banner')`)
	noNumber("after the take")
}
