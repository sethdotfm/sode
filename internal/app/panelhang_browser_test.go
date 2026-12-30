package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sethdotfm/sode/web"
)

// Sode takes each request and never answers, as a machine that hangs does. No reset ends the page's reads, so their own
// time limit must.
func TestChromePanelOfflineWhenSodeHangs(t *testing.T) {
	b := startBrowser(t)
	b.patience = 30 * time.Second
	a := simApp(t, startSim(t))
	seamServer(t, a)
	var hang atomic.Pointer[chan struct{}]
	h := a.Handler(web.FS)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c := hang.Load(); c != nil && (strings.HasPrefix(r.URL.Path, "/api/v1/") || r.URL.Path == "/healthz") {
			select {
			case <-*c:
			case <-r.Context().Done():
				return
			}
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Hang","rows":2,"cols":2,"cells":[{"r":1,"c":1,"kind":"destination","n":%d}],"settings":{"askInstanceName":false}}`, simDst))
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the panel runs", `document.querySelector('.sode-panel__cell--destination')?.textContent.includes('DSM1') && document.getElementById('panel-offline').hidden`)

	c := make(chan struct{})
	hang.Store(&c)
	from := time.Now()
	b.waitFor("Offline while Sode hangs", `!document.getElementById('panel-offline').hidden && document.getElementById('panel-offline-detail').textContent === 'Sode does not answer. Presses send nothing, so the routes on the router stay as they are. This page connects again by itself. If it does not, tell your engineer.'`)
	if d := time.Since(from); d > 12*time.Second {
		t.Errorf("the page went Offline after %v", d)
	}
	hang.Store(nil)
	close(c)
	b.waitFor("Offline clears when Sode answers", `document.getElementById('panel-offline').hidden`)
	b.check()
}

// The names are large, so a slow link can need more than a read's limit for them. That alone is not Offline: the panel
// runs with numbers until the names come.
func TestChromePanelSlowNamesShowNoCover(t *testing.T) {
	b := startBrowser(t)
	b.patience = 20 * time.Second
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `window.covered = 0;
		setInterval(() => { const c = document.getElementById('panel-offline'); if (c && !c.hidden) window.covered++; }, 50);`})
	a := simApp(t, startSim(t))
	seamServer(t, a)
	h := a.Handler(web.FS)
	names := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/names" {
			select {
			case <-names:
			case <-r.Context().Done():
				return
			}
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Slow","rows":2,"cols":2,"cells":[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d}],"settings":{"askInstanceName":false}}`, simDst, simSrc))
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the panel runs with numbers", `document.querySelector('.sode-panel__cell--destination')?.textContent.includes('Destination ') && document.querySelector('.sode-panel__cell--source')?.disabled === false`)
	b.eval(`new Promise((ok) => setTimeout(() => ok(true), 8000))`)
	if n := b.eval(`covered`); n != 0.0 {
		t.Errorf("the cover showed (%v times) for a slow names read", n)
	}
	close(names)
	b.waitFor("the names", `document.querySelector('.sode-panel__cell--destination')?.textContent.includes('DSM1')`)
	b.check()
}
