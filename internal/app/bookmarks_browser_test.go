package app

import (
	"strconv"
	"testing"
)

// The editor's count shows only from 19 bookmarks. At 24 the add controls are off and a visible line says why.
func TestChromeBookmarksCount(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	srv := seamServer(t, simApp(t, sim))
	seed := func(n int) {
		b.eval(`localStorage.setItem('sode-bookmarks', JSON.stringify(Array.from({ length: ` + strconv.Itoa(n) + ` }, (_, i) => ({ url: 'https://example.com/' + i, label: 'Link ' + (i + 1) })))); window.sodeOld = true; location.reload(); true`)
		b.waitFor("the page again", `!window.sodeOld && !!document.querySelector('#patch-view [data-presets] .sode__presets-all')`)
		// The strip has no Edit now; the editor opens on its bus event.
		b.eval(`import('/core.js').then((m) => m.emit('bookmarkEditor')) && true`)
		b.waitFor("the editor", `!!document.getElementById('bm-dialog')?.offsetParent`)
	}
	const count = `document.getElementById('bm-count')`
	b.open(srv.URL + "/")
	b.waitFor("the page stamped its storage", `localStorage.getItem('sode-format') === '2'`)
	seed(18)
	b.waitFor("no count below 19", `document.querySelectorAll('#bm-list [data-i]').length === 18 && `+count+`.hidden && !`+count+`.offsetParent`)
	b.eval(`document.getElementById('bm-url').value = 'https://example.com/new'; document.getElementById('bm-add-url').click(); true`)
	b.waitFor("the count at 19", `!!`+count+`.offsetParent && `+count+`.textContent === '19 of 24 bookmarks in this list'`)
	if b.eval(`document.getElementById('bm-add-url').disabled || !!document.getElementById('bm-full').offsetParent`) != false {
		t.Error("the add controls are off below 24")
	}

	seed(24)
	b.waitFor("the count at 24", count+`.textContent === '24 of 24 bookmarks in this list'`)
	if b.eval(`['bm-add-row', 'bm-url', 'bm-url-name', 'bm-add-url'].every((id) => document.getElementById(id).disabled)`) != true {
		t.Error("the add controls are on at 24")
	}
	if b.eval(`!!document.getElementById('bm-full').offsetParent && document.getElementById('bm-add-url').getAttribute('aria-describedby') === 'bm-full'`) != true {
		t.Error("nothing says why the add controls are off")
	}
	b.check()
}
