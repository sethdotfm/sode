package app

import (
	"fmt"
	"testing"
)

// refusePuts answers each save of a panel with a refusal whose words are as long as a tie line's names make them.
const refusePuts = `{ const real = window.fetch;
	window.fetch = (url, o) => o?.method === 'PUT' && String(url).includes('/panels/')
		? Promise.resolve(new Response(JSON.stringify({ error: { code: 'conflict', message: 'Studio A to Stage B on TIE 12 is Reserved by panel Studio floor manager; one tie line' } }), { status: 409, headers: { 'Content-Type': 'application/json' } }))
		: real(url, o); }`

// A refused save says why, in room that is there from the start: in the editor and in the Live Editor's bar.
func TestChromeButtonsStayInPlaceRefusedSave(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons := makePanel(t, a, ana, `{"name":"Refused","rows":4,"cols":8,"cells":[{"r":1,"c":1,"kind":"take"}]}`)
	grid := makePanel(t, a, ana, `{"name":"Refused","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"},"settings":{"mode":"takeOnly","askInstanceName":false}}`)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": refusePuts})
	b.leave.Store(true) // each round leaves its refused edits
	signedIn := false
	open := func(id string, w, h int, scale string) {
		sizeTo(b, w, h)
		b.open(srv.URL + "/panels/editor?panel=" + id)
		if !signedIn {
			signInOnPad(b)
			signedIn = true
		}
		b.waitFor("panel loaded", `!document.documentElement.dataset.sodeLock && document.getElementById('ed-name')?.value === 'Refused' && document.getElementById('ed-state').textContent === 'Saved' && document.fonts.status === 'loaded'`)
		b.eval(`window.blPrefs.set('scale', '` + scale + `'); true`)
	}
	for _, s := range []struct {
		w, h  int
		scale string
	}{{1600, 900, "100"}, {1280, 720, "100"}, {1100, 720, "150"}, {800, 700, "150"}} {
		at := fmt.Sprintf("%d px, Scale %s", s.w, s.scale)
		open(buttons, s.w, s.h, s.scale)
		b.eval(`{ const n = document.getElementById('ed-name'); n.value = 'Refused two'; n.dispatchEvent(new Event('input', { bubbles: true })); } true`)
		b.pressHoldsStill("Editor, "+at, ".sode-ed", "#ed-save", `document.getElementById('ed-status').textContent.startsWith('Not saved. Panel Studio floor manager already Reserves') && document.getElementById('ed-status').classList.contains('bl-note--error')`)
		if got := b.eval(refusedInSight("#ed-status")); got != "" {
			t.Errorf("Editor, %s: %v", at, got)
		}
		b.shot(fmt.Sprintf("editor-%d-%s", s.w, s.scale))

		open(grid, s.w, s.h, s.scale)
		b.eval(`document.getElementById('ed-live').click(); true`)
		b.waitFor("the run", `!!document.querySelector('#ed-live-view .sode-gridpanel__xp')`)
		b.eval(`document.getElementById('ed-live-lists').click(); true`)
		b.waitFor("the lists", `document.getElementById('ed-live-drawer').getBoundingClientRect().width > 200 && !!document.getElementById('ed-sources-all')`)
		b.eval(`document.getElementById('ed-sources-all').click(); true`)
		b.waitFor("an unsaved edit", `!document.getElementById('ed-live-save').hidden`)
		b.pressHoldsStill("Live Editor, "+at, "#ed-live-view", "#ed-live-save", `document.getElementById('ed-live-state').textContent.startsWith('Not saved.')`)
		if got := b.eval(refusedInSight("#ed-live-state")); got != "" {
			t.Errorf("Live Editor, %s: %v", at, got)
		}
		b.shot(fmt.Sprintf("live-%d-%s", s.w, s.scale))
	}
}

// refusedInSight is what is wrong with the place of the refusal, or "".
func refusedInSight(sel string) string {
	return fmt.Sprintf(`(() => { const n = document.querySelector(%q), r = n.getBoundingClientRect(); return r.width && r.top >= 0 && r.bottom <= innerHeight && r.right <= innerWidth ? (n.scrollHeight > n.clientHeight + 1 && n.clientHeight ? 'the text is cut off' : '') : 'the text is out of the window'; })()`, sel)
}
