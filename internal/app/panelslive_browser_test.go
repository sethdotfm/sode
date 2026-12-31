package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/web"
)

// A change that another page saves reaches an open /panels with no reload, and never moves the open panel.
func TestChromePanelsListLive(t *testing.T) {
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
	desk := makePanel(t, a, ana, `{"name":"Mid desk","rows":4,"cols":8}`)

	b.open(srv.URL + "/panels")
	b.waitFor("PIN pad", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	b.padName("Ana")
	for _, d := range "1234" {
		b.eval(`document.querySelector('.sode-lock__key[data-key="` + string(d) + `"]').click()`)
	}
	b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]').click()`)
	b.waitFor("Lock overlay gone", `!document.documentElement.hasAttribute('data-sode-lock')`)
	b.waitFor("one row", `document.querySelectorAll('.sode-ov__item').length === 1`)
	b.eval(`window.sameLoad = true`)
	open := `document.querySelector('.sode-ov__item[aria-current="true"]')?.dataset.id`
	title := `document.querySelector('.sode-ov__title')?.firstChild.textContent`

	// A new panel that sorts first comes in, and the open panel and its Open panel button are the same nodes.
	b.eval(`window.launch = document.querySelector('#panels-detail a[href]'); launch.focus()`)
	makePanel(t, a, ana, `{"name":"Alpha desk"}`)
	b.waitFor("the new panel shows", `document.querySelectorAll('.sode-ov__item').length === 2`)
	b.waitFor("the open panel stays, not redrawn", open+` === '`+desk+`' && launch.isConnected && document.activeElement === launch`)

	// A held press keeps the page as it is, so the click still counts.
	b.eval(`document.body.dispatchEvent(new PointerEvent('pointerdown', {bubbles: true}))`)
	put := func(body string) {
		t.Helper()
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+desk, ana, body); rec.Code != 200 {
			t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
		}
	}
	put(`{"name":"EVS 1","rows":2,"cols":3,"cells":[{"r":1,"c":1,"rs":1,"cs":1,"kind":"take"}]}`)
	b.eval(`new Promise((r) => setTimeout(r, 2600))`)
	if got := b.eval(title); got != "Mid desk" {
		t.Errorf("the page changed under a held press: %v", got)
	}
	b.eval(`document.body.dispatchEvent(new PointerEvent('pointerup', {bubbles: true}))`)
	b.waitFor("the new name", title+` === 'EVS 1'`)
	b.waitFor("the new layout", `document.querySelectorAll('#panels-detail .sode-ov__thumb i').length === 6`)
	b.waitFor("focus stays on Open panel", `document.activeElement?.textContent.includes('Open panel')`)

	// A deleted open panel says so. Another panel never takes its place, so no other Delete comes under the pointer.
	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+desk, ana, ""); rec.Code >= 300 {
		t.Fatalf("delete: %d", rec.Code)
	}
	b.waitFor("the deleted panel says so", `document.getElementById('panels-detail').textContent.includes('EVS 1 was deleted') && !document.querySelector('#panels-detail [data-act]')`)
	b.eval(`document.querySelector('.sode-ov__item').click()`)
	b.waitFor("another panel opens", title+` === 'Alpha desk'`)
	if b.eval(`window.sameLoad`) != true {
		t.Error("the page reloaded")
	}
	b.check()
}
