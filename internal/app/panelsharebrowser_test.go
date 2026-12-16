package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

func TestChromeShareModalPeople(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)

	a := simApp(t, sim)
	a.cfgMu.Lock()
	err := a.commit(func(cur *config.Config) error {
		cur.Users = append(cur.Users, mkUser(t, "Bo", "5678"))
		return nil
	}, commitOpts{})
	a.cfgMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	ana, bo := userKey(t, a, "Ana"), userKey(t, a, "Bo")
	id := makePanel(t, a, ana, `{"name":"Shared wall"}`)
	b.open(srv.URL + "/panels")

	b.waitFor("PIN pad", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	b.padName("Ana")
	for _, d := range "1234" {
		b.eval(`document.querySelector('.sode-lock__key[data-key="` + string(d) + `"]').click()`)
	}
	b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]').click()`)

	b.waitFor("Lock overlay gone", `!document.documentElement.hasAttribute('data-sode-lock')`)
	b.waitFor("Share button", `!!document.querySelector('[data-act="share"]')`)
	b.eval(`document.querySelector('[data-act="share"]').click()`)
	b.waitFor("modal with a People tab", `document.querySelector('.sode-ov__share #tab-people')?.getAttribute('aria-selected') === 'true'`)
	b.waitFor("the share tip is on Named users and Everyone, not on Only me", `(() => {
		const tip = (m) => document.querySelector('.sode-ov__share [data-mode="' + m + '"]').closest('[data-bl-tip]')?.dataset.blTip;
		return !tip('me') && tip('named') === 'Others can use the panel, not change it' && tip('everyone') === tip('named');
	})()`)
	b.waitFor("Save waits for a change", `document.querySelector('.sode-ov__share .bl-modal__footer .sode-btn--primary').disabled === true`)
	b.eval(`document.querySelector('.sode-ov__share [data-mode="named"]').click()`)
	b.waitFor("Bo in the picker and the owner left out", `[...document.querySelectorAll('.sode-ov__people .bl-check__label')].map(x => x.textContent).join() === 'Bo'`)
	b.shot("share-named")
	b.eval(`document.querySelector('.sode-ov__people input').click()`)
	b.eval(`document.querySelector('.sode-ov__share .bl-modal__footer .sode-btn--primary').click()`)
	b.waitFor("modal closed", `!document.querySelector('.sode-ov__share')`)
	b.waitFor("detail shows who it is shared with", `[...document.querySelectorAll('.sode-ov__kv dd')].some(d => d.textContent === 'Bo')`)

	// The server, not the page, says what Bo can do.
	p := apiBody(t, apiDo(a, "GET", "/api/v1/panels/"+id, bo, nil))
	if p["canEdit"] != false || p["name"] != "Shared wall" {
		t.Fatalf("Bo's view %v", p)
	}
	wantErr(t, apiSend(a, "PUT", "/api/v1/panels/"+id, bo, `{"name":"mine"}`), 403, "not_owner")

	b.eval(`document.querySelector('[data-act="share"]').click()`)
	b.waitFor("modal reopened on Named users", `document.querySelector('.sode-ov__people input')?.checked === true`)
	b.eval(`document.querySelector('.sode-ov__share [data-mode="me"]').click()`)
	b.eval(`document.querySelector('.sode-ov__share .bl-modal__footer .sode-btn--primary').click()`)
	b.waitFor("shared with only the owner, who reads it", `[...document.querySelectorAll('.sode-ov__kv dd')].some(d => d.textContent === 'Only you')`)
	if got := panelIDs(t, a, bo); got != "" {
		t.Fatalf("Bo still sees %q", got)
	}
	b.check()
}
