package app

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// A panel page shows its header when a read fails or gets no answer, and says why when Sode is lost.
func TestChromePanelPageNeverStaysBlank(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	var lost, hang atomic.Bool
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	h := srv.Config.Handler
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if lost.Load() && strings.HasPrefix(r.URL.Path, "/api/v1/panels/") {
			panic(http.ErrAbortHandler)
		}
		if hang.Load() && r.URL.Path == "/api/v1/tally" {
			select {
			case <-release:
			case <-r.Context().Done():
			}
			return
		}
		h.ServeHTTP(w, r)
	})
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons := makePanel(t, a, ana, `{"name":"Wall","rows":1,"cols":1,"cells":[{"r":1,"c":1,"kind":"take"}]}`)
	grid := makePanel(t, a, ana, `{"name":"Grid","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"}}`)
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)

	const shown = `getComputedStyle(document.querySelector('.sode-panels__head') || document.body).visibility === 'visible'`
	lost.Store(true)
	b.open(srv.URL + "/panels/" + buttons)
	b.waitFor("why the panel is not there", `document.getElementById('panels-note')?.textContent === 'Lost contact with Sode. Retrying.' && `+shown)
	b.shot("lost")
	lost.Store(false)
	b.waitFor("the panel after Sode is back", `document.querySelector('.sode-panel__cell--take') && !document.getElementById('panels-note').textContent && `+shown)

	hang.Store(true)
	b.open(srv.URL + "/panels/" + grid)
	b.waitFor("the header while a read hangs", `location.pathname === '/panels/`+grid+`' && document.querySelector('main:not([data-opening])') && `+shown)
}
