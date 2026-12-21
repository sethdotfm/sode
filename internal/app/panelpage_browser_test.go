package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sethdotfm/sode/web"
)

func TestChromePanelOfflineAndFullWidth(t *testing.T) {
	b := startBrowser(t)
	sim, stopSim := startSimStoppable(t)

	a := simApp(t, sim)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	var down atomic.Bool
	h := a.Handler(web.FS)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() && strings.HasPrefix(r.URL.Path, "/api/v1/") {
			panic(http.ErrAbortHandler)
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Offline panel","rows":4,"cols":8,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},
		{"r":1,"c":2,"kind":"source","n":%d},
		{"r":1,"c":3,"kind":"current"},
		{"r":1,"c":4,"kind":"take"}],"settings":{"mode":"take","guard":"hold"}}`, simDst, simSrc))
	for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if strings.Contains(apiDo(a, "GET", "/api/v1/names", ana, nil).Body.String(), "DSM1") &&
			strings.Contains(apiDo(a, "GET", "/api/v1/tally", ana, nil).Body.String(), `"routes":[{`) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the app never read names and tally from swp08sim")
		}
	}
	b.open(srv.URL + "/panels/" + id)
	b.waitFor("PIN pad", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	b.waitFor("no Offline over the PIN pad", `document.getElementById('panel-offline').hidden`)
	b.padName("Ana")
	for _, d := range "1234" {
		b.eval(fmt.Sprintf(`document.querySelector('.sode-lock__key[data-key="%c"]').click()`, d))
	}
	b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]').click()`)

	cell := func(kind string) string { return fmt.Sprintf(`document.querySelector('.sode-panel__cell--%s')`, kind) }
	b.waitFor("destination named", cell("destination")+`?.querySelector('span')?.textContent === 'DSM1'`)
	b.waitFor("Current has no destination yet", cell("current")+`?.querySelector('small')?.textContent === 'Currently'`)
	b.eval(cell("destination") + `.click()`)
	b.waitFor("Current names the destination", cell("current")+`?.querySelector('small')?.textContent === 'DSM1 is currently:'`)

	b.waitFor("Take off, with the kit's faded look", cell("take")+`.disabled && Number(getComputedStyle(`+cell("take")+`).opacity) < 1`)
	b.eval(cell("source") + `.click()`)
	b.waitFor("Take pulses", cell("take")+`.classList.contains('sode-panel__take--armed')`)
	b.eval(cell("take") + `.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))`)
	b.waitFor("hold fill runs", `getComputedStyle(`+cell("take")+`, '::after').transitionDuration === '0.8s'`)
	b.eval(cell("take") + `.dispatchEvent(new PointerEvent('pointerup', { bubbles: true }))`)

	b.waitFor("full width at first", `getComputedStyle(document.querySelector('.sode-panels')).maxWidth === 'none'`)
	b.eval(`document.getElementById('panel-full').click()`)
	b.waitFor("capped", `getComputedStyle(document.querySelector('.sode-panels')).maxWidth !== 'none' && localStorage.getItem('sode-panel-full') === '0'`)
	b.eval(`document.getElementById('panel-full').click()`)
	b.waitFor("full width again", `getComputedStyle(document.querySelector('.sode-panels')).maxWidth === 'none'`)

	offline := `!document.getElementById('panel-offline').hidden && document.querySelector('.sode-panels').classList.contains('sode-panels--offline')`
	b.waitFor("not offline while all is up", `document.getElementById('panel-offline').hidden`)

	down.Store(true)
	b.waitFor("Offline when Sode is gone", offline+` && document.getElementById('panel-offline-detail').textContent === 'The Server link is down. Presses do nothing.'`)
	b.waitFor("the kit's scrim covers the grid", `(() => {
		const o = document.getElementById('panel-offline'), r = o.getBoundingClientRect(), g = document.getElementById('panel-grid').getBoundingClientRect();
		return o.classList.contains('bl-modal-backdrop') && getComputedStyle(o).backgroundColor !== 'rgba(0, 0, 0, 0)' && r.left <= g.left && r.top <= g.top && r.right >= g.right && r.bottom >= g.bottom;
	})()`)
	b.shot("offline-sode")
	down.Store(false)
	b.waitFor("Offline clears when Sode is back", `document.getElementById('panel-offline').hidden && !document.querySelector('.sode-panels').classList.contains('sode-panels--offline')`)

	stopSim()
	b.waitFor("Offline when the router is gone", offline+` && document.getElementById('panel-offline-detail').textContent === 'The Router link is down. Presses do nothing.'`)
	b.shot("offline-router")
	// The aborted requests are the point of the test; anything else is a real error.
	for _, e := range b.problems() {
		if !strings.Contains(e, "net::ERR_EMPTY_RESPONSE") {
			t.Errorf("page error: %s", e)
		}
	}
}
