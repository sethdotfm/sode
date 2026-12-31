package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// The wizard says that a simple PIN is easy to guess and still accepts it. The Access step says who can make takes with
// no sign-in. Neither text moves a button.
func TestChromeButtonsStayInPlaceSetupSafe(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := setupApp(t, func(c *config.Config) { c.Routers[0].Address = sim })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	type_ := func(id, text string) {
		b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + text + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	}
	const next = `document.getElementById('setup-next')`
	const places = `[...document.querySelectorAll('#setup-dialog button, #setup-dialog input')].map((n) => { const r = n.getBoundingClientRect(); return [n.id, r.x, r.y, r.width, r.height].join(); }).join(' ')`
	const note = `document.getElementById('setup-pin-simple')`
	stillWindow(b)
	b.open(srv.URL + "/")
	b.waitFor("Welcome", `document.getElementById('setup-title')?.textContent === 'Set up Sode' && document.fonts.status === 'loaded'`)
	b.waitFor("no PIN warning yet", `getComputedStyle(`+note+`).visibility === 'hidden'`)
	type_("setup-name", "Ada")
	was := b.eval(places)
	type_("setup-pin", "1111")
	b.waitFor("the PIN warning, in words", `getComputedStyle(`+note+`).visibility === 'visible' && `+note+`.textContent === 'This PIN is easy to guess. You can still use it.' && document.getElementById(document.getElementById('setup-pin').getAttribute('aria-describedby'))?.matches('[role=status]')`)
	if now := b.eval(places); now != was {
		t.Errorf("the PIN warning moved a control: %v, was %v", now, was)
	}
	type_("setup-pin", "2468")
	b.waitFor("no warning for a different PIN", `getComputedStyle(`+note+`).visibility === 'hidden'`)
	type_("setup-pin", "4321")
	type_("setup-pin2", "4321")
	b.waitFor("Next is on with a simple PIN", `!`+next+`.disabled && getComputedStyle(`+note+`).visibility === 'visible'`)
	b.eval(next + `.click(); true`)
	b.waitFor("Router", `!!document.getElementById('setup-router')`)
	b.eval(next + `.click(); true`)

	says := func(text string) {
		b.waitFor(text, `document.getElementById('setup-who')?.textContent === '`+text+`'`)
	}
	says("With Standard access, each person who can open Sode can make takes with no sign-in, but not across routers.")
	for _, p := range []struct{ key, text string }{
		{"secured", "With Secured access, nobody can make takes with no sign-in."},
		{"open", "With Open access, each person who can open Sode can make takes with no sign-in, and so can other apps without a key."},
	} {
		for _, bad := range b.stillErr("#setup-dialog", `.sode-setup__sheet input[value="`+p.key+`"]`, `document.querySelector('.sode-setup__sheet input[value="`+p.key+`"]').checked`) {
			t.Errorf("%s: %s", p.key, bad)
		}
		says(p.text)
		b.waitFor("the focus stays on the choice, which the sentence describes", `document.activeElement?.value === '`+p.key+`' && document.activeElement.getAttribute('aria-describedby') === 'setup-who'`)
	}
	b.eval(next + `.click(); true`)
	b.waitFor("Finish accepts the simple PIN", `document.getElementById('setup-title').textContent === 'Sode is set up'`)
	b.check()
}
