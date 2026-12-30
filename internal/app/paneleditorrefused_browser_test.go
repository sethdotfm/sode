package app

import (
	"fmt"
	"strings"
	"testing"
)

// shotLooks takes one picture in light, in dark and at Scale 150, then puts the look back.
func shotLooks(b *tab, name string) {
	b.t.Helper()
	media := func(scheme string) {
		b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": scheme}}})
		b.waitFor("the "+scheme+" theme", `getComputedStyle(document.body).colorScheme.includes('`+scheme+`') || document.documentElement.dataset.theme === '`+scheme+`'`)
	}
	media("light")
	b.waitFor("the theme change ends", `document.getAnimations().every((x) => x.playState !== 'running')`)
	b.shot(name + "-light")
	media("dark")
	b.waitFor("the theme change ends", `document.getAnimations().every((x) => x.playState !== 'running')`)
	b.shot(name + "-dark")
	b.eval(`window.blPrefs.set('scale', '150'); true`)
	b.shot(name + "-150")
	b.eval(`window.blPrefs.set('scale', '100'); true`)
	media("light")
}

// A save that cannot work names the cell and says what to do, before anything is sent. A refusal of the server shows
// in words for a person. Neither one moves the editor.
func TestChromeEditorSaveSaysWhy(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t)}, twoLevelRouterB)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Refused","rows":4,"cols":8,"pages":[
		{"id":"p1","enabled":true,"cells":[{"r":1,"c":1,"rs":1,"cs":1,"kind":"source","router":%[1]q,"n":10}]},
		{"id":"p2","enabled":true,"cells":[]}]}`, uids[0]))
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": holdPuts})
	b.open(srv.URL + "/panels/editor?panel=" + id)
	signInOnPad(b)
	b.waitFor("panel loaded", `!document.documentElement.dataset.sodeLock && document.getElementById('ed-name').value === 'Refused' && !!document.querySelector('.sode-ed__sq.has-cell')`)
	b.eval(`
		window.stat = () => document.getElementById('ed-status');
		window.said = () => stat().textContent;
		window.save = () => document.getElementById('ed-save');
		window.sq = (r, c) => document.querySelector('#ed-grid .sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]');
		window.row = (n) => document.querySelectorAll('#ed-pages .sode-pages__row')[n - 1];
		window.bodyTop = () => Math.round(document.querySelector('.sode-ed__body').getBoundingClientRect().top * 10);
		window.press = (key, init = {}) => { const g = document.getElementById('ed-grid'); g.focus(); g.dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, key, code: key, ...init })); };
		window.paste = (cells) => { const dt = new DataTransfer(); dt.setData('text/plain', JSON.stringify({ sode: 'sode-panel-cells', version: 1, panel: '', rows: 1, cols: 2, cells })); const g = document.getElementById('ed-grid'); g.focus(); g.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true })); };
		window.top0 = bodyTop(); true`)

	b.eval(`row(2).querySelector('[data-act="open"]').click(); press('ArrowDown'); press('ArrowDown');
		paste([{ r: 1, c: 1, rs: 1, cs: 1, kind: 'source', n: 7 }, { r: 1, c: 2, rs: 1, cs: 1, kind: 'source', n: 8, router: '` + uids[1] + `' }]); true`)
	b.waitFor("the paste says that a cell has no router", `said() === 'Pasted 2 cells. 1 cell has no router. Choose the item again before you save.' && stat().classList.contains('bl-hint')`)
	b.eval(`row(1).querySelector('[data-act="open"]').click(); true`)
	b.waitFor("Page 1 is open", `sq(1, 1).classList.contains('has-cell')`)
	b.pressHoldsStill("Editor, a save with a cell that has no router", ".sode-ed", "#ed-save", `stat().classList.contains('bl-note--error')`)
	b.waitFor("the note names the cell, and the editor selects it on its Page", `/^Not saved\. Page 2, row 2, column 1 \(.+\) has no router\. Choose its item again in Find\. Your changes are still here\.$/.test(said())
		&& sq(2, 1).classList.contains('is-sel') && document.activeElement.id === 'ed-grid' && document.getElementById('ed-state').textContent === 'Not saved'`)
	if got := b.eval(`window.puts + ' ' + (bodyTop() - top0)`); got != "0 0" {
		t.Errorf("saves sent and move of the editor's body: %v, want 0 0", got)
	}
	shotLooks(b, "no-router")

	b.eval(`press('Delete'); document.getElementById('ed-name').value = ' '; document.getElementById('ed-name').dispatchEvent(new Event('input', { bubbles: true })); save().click(); true`)
	b.waitFor("the server's refusal in the editor's words", `said() === 'Not saved. The panel has no name. Type a name. Your changes are still here.' && stat().classList.contains('bl-note--error') && bodyTop() === top0`)
	b.shot("no-name")
	b.eval(`document.getElementById('ed-name').value = 'Named'; document.getElementById('ed-name').dispatchEvent(new Event('input', { bubbles: true })); save().click(); true`)
	b.waitFor("the save works and the note goes", `document.getElementById('ed-state').textContent === 'Saved' && stat().hidden && bodyTop() === top0`)
	for _, e := range b.problems() {
		if !strings.Contains(e, "status of 400") {
			t.Errorf("page error: %s", e)
		}
	}
}
