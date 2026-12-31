package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/web"
)

func TestChromePanelsListKeys(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	ana := userKey(t, a, "Ana")
	makePanel(t, a, ana, `{"name":"Alpha desk"}`)
	makePanel(t, a, ana, `{"name":"Studio B"}`)
	wall := makePanel(t, a, ana, `{"name":"Studio Wall"}`)

	b.open(srv.URL + "/panels")
	b.waitFor("PIN pad", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	b.padName("Ana")
	for _, d := range "1234" {
		b.eval(`document.querySelector('.sode-lock__key[data-key="` + string(d) + `"]').click()`)
	}
	b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]').click()`)
	b.waitFor("Lock overlay gone", `!document.documentElement.hasAttribute('data-sode-lock')`)
	b.waitFor("rows", `document.querySelectorAll('.sode-ov__item').length === 3`)

	key := func(target, k, code string, ctrl bool) {
		c := "false"
		if ctrl {
			c = "true"
		}
		b.eval(`(` + target + `).dispatchEvent(new KeyboardEvent('keydown', {key: '` + k + `', code: '` + code + `', ctrlKey: ` + c + `, bubbles: true, cancelable: true}))`)
	}
	find := `document.getElementById('panels-find')`
	cur := `document.querySelector('.sode-ov__item[aria-current="true"]')?.dataset.id`

	// "stdw" is a subsequence of Studio Wall only, and the highlight lands on it.
	b.eval(`(() => { const f = ` + find + `; f.focus(); f.value = 'stdw'; f.dispatchEvent(new Event('input', {bubbles: true})); })()`)
	b.waitFor("fuzzy match", `document.querySelectorAll('.sode-ov__item').length === 1 && `+cur+` === '`+wall+`'`)
	b.eval(`(() => { const f = ` + find + `; f.value = 'studio'; f.dispatchEvent(new Event('input', {bubbles: true})); })()`)
	b.waitFor("two studios", `document.querySelectorAll('.sode-ov__item').length === 2`)
	first, _ := b.eval(cur).(string)
	// The highlight stayed on Studio Wall, the last row, so K moves up first and J back.
	key(find, "k", "KeyK", true)
	b.waitFor("Ctrl+K moves up", cur+` !== '`+first+`'`)
	key(find, "j", "KeyJ", true)
	b.waitFor("Ctrl+J moves down", cur+` === '`+first+`'`)
	key(find, "Enter", "Enter", false)
	b.waitFor("Enter focuses Open panel", `document.activeElement?.textContent.includes('Open panel')`)
	sizeTo(b, 1440, 900)
	b.waitFor("three rows of three equal columns: Open panel, Edit, Share, then the ways to give the panel to others, then Delete alone at the right", `(() => {
		const rows = [...document.querySelectorAll('#panels-detail .sode-ov__acts-row')].map((x) => [...x.children]);
		const words = rows.map((x) => x.map((n) => n.textContent.trim()).join()).join('|');
		const at = (n) => { const q = n.getBoundingClientRect(); return [Math.round(q.left), Math.round(q.width)].join(); };
		return words === 'Open panel,Edit,Share|Push to panels,Send a copy,Assign to|Delete' && at(rows[0][0]) === at(rows[1][0]) && at(rows[0][1]) === at(rows[1][1]) && at(rows[0][2]) === at(rows[1][2]) && at(rows[2][0]) === at(rows[0][2]); })()`)
	b.waitFor("no panel has a property to filter on, so there is no filter row", `document.getElementById('panels-chips').getClientRects().length === 0`)
	b.shot("actions")
	b.waitFor("the tips of Open panel and Edit give their keys, and the buttons show no key cap", `(() => {
		const [launch, edit] = document.querySelectorAll('#panels-detail a[href]');
		return /^Open panel \(.*Enter\)$/.test(launch?.dataset.sodeTip) && /^Edit \(.*e\)$/i.test(edit?.dataset.sodeTip) && !document.querySelector('#panels-detail kbd'); })()`)

	b.eval(`document.activeElement.blur()`)
	key(`document.body`, "e", "KeyE", true)
	b.waitFor("Ctrl+E opens the editor", `location.pathname.startsWith('/panels/editor')`)
	b.open(srv.URL + "/panels")
	b.waitFor("rows again", `document.querySelectorAll('.sode-ov__item').length === 3`)
	b.eval(`document.querySelector('.sode-ov__item').click()`)
	b.waitFor("selected", `!!`+cur)
	want, _ := b.eval(cur).(string)
	key(`document.body`, "Enter", "Enter", true)
	b.waitFor("Ctrl+Enter launches", `location.pathname === '/panels/`+want+`'`)
	b.check()
}
