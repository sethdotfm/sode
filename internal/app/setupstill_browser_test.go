package app

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// On the wizard's Router step, scrolled to the end, Router salvo shows a row under the choice. A press on either choice
// moves nothing: the panel does not scroll, and the body keeps its place.
func TestChromeButtonsStayInPlaceSetupSalvo(t *testing.T) {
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
	next := `document.getElementById('setup-next')`
	stillWindow(b)
	b.open(srv.URL + "/")
	b.waitFor("Welcome", `document.getElementById('setup-title')?.textContent === 'Set up Sode'`)
	type_("setup-name", "Ada")
	type_("setup-pin", "2468")
	type_("setup-pin2", "2468")
	b.waitFor("Next", `!`+next+`.disabled`)
	b.eval(next + `.click(); true`)
	b.waitFor("Router, answered", `!!document.getElementById('setup-router') && /^Connected/.test(document.getElementById('setup-router-status').textContent) && document.fonts.status === 'loaded'`)
	const body = `document.getElementById('setup-body')`
	const end = body + `.scrollTop = ` + body + `.scrollHeight; true`
	if b.eval(end); b.eval(body+`.scrollTop`).(float64) == 0 {
		t.Fatal("the Router step does not scroll in this window")
	}
	b.eval(end)
	for _, mode := range []string{"native", "sequential", "native"} {
		was := b.eval(body + `.scrollTop`).(float64)
		for _, bad := range b.stillErr("#setup-dialog", `label[for="setup-fireMode-`+mode+`"]`, `document.getElementById('setup-fireMode-`+mode+`').checked`) {
			// The row under the choice hides and keeps its room (showSlot, core.js).
			if mode == "sequential" && strings.HasSuffix(bad, "disappeared") && (strings.Contains(bad, "#setup-group") || strings.Contains(bad, "#setup-protect")) {
				continue
			}
			t.Errorf("%s: %s", mode, bad)
		}
		if now := b.eval(body + `.scrollTop`).(float64); now != was {
			t.Errorf("%s: the body scrolled from %v to %v", mode, was, now)
		}
		if top := b.eval(`document.getElementById('setup-dialog').scrollTop`).(float64); top != 0 {
			t.Errorf("%s: the panel scrolled by %v px", mode, top)
		}
	}
	b.check()
}
