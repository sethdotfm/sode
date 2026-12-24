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
	b.waitFor("Offline while Sode hangs", `!document.getElementById('panel-offline').hidden && document.getElementById('panel-offline-detail').textContent === 'The Server link is down. Presses do nothing.'`)
	if d := time.Since(from); d > 12*time.Second {
		t.Errorf("the page went Offline after %v", d)
	}
	hang.Store(nil)
	close(c)
	b.waitFor("Offline clears when Sode answers", `document.getElementById('panel-offline').hidden`)
	b.check()
}
