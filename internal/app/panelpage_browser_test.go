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
	b.waitFor("Offline when Sode is gone", offline+` && document.getElementById('panel-offline-detail').textContent === 'Sode does not answer. Presses send nothing, so the routes on the router stay as they are. This page connects again by itself. If it does not, tell your engineer.'`)
	b.waitFor("the kit's scrim covers the grid", `(() => {
		const o = document.getElementById('panel-offline'), r = o.getBoundingClientRect(), g = document.getElementById('panel-grid').getBoundingClientRect();
		return o.classList.contains('bl-modal-backdrop') && getComputedStyle(o).backgroundColor !== 'rgba(0, 0, 0, 0)' && r.left <= g.left && r.top <= g.top && r.right >= g.right && r.bottom >= g.bottom;
	})()`)
	b.shot("offline-sode")
	for _, v := range []struct {
		w, h  int
		scale string
	}{{320, 568, "150"}, {568, 320, "150"}, {390, 844, "130"}} {
		b.phoneSize(v.w, v.h)
		b.eval(`import('/device.js').then((m) => { m.setPref('scale', '` + v.scale + `'); return new Promise((r) => setTimeout(() => r(true), 400)); })`)
		b.shot(fmt.Sprintf("offline-%dx%d-%s", v.w, v.h, v.scale))
		if bad := b.eval(`(() => {
			const o = document.getElementById('panel-offline'), out = [], box = o.firstElementChild.getBoundingClientRect();
			if (box.top < 0 || box.bottom > innerHeight) out.push('the box is past the window');
			for (const n of o.querySelectorAll('.bl-badge, #panel-offline-detail')) {
				o.scrollTop = 0;
				n.scrollIntoView({ block: 'start' });
				const top = n.getBoundingClientRect();
				n.scrollIntoView({ block: 'end' });
				const end = n.getBoundingClientRect();
				if (top.top < -0.5 || end.bottom > innerHeight + 0.5 || end.left < 0 || end.right > innerWidth || n.scrollWidth > n.clientWidth + 1) out.push([n.className, top.top, end.bottom, end.left, end.right].join(' '));
			}
			return out.join('; ');
		})()`).(string); bad != "" {
			t.Errorf("%dx%d at Scale %s cuts the Offline message: %s", v.w, v.h, v.scale, bad)
		}
	}
	b.waitFor("the phone keeps its own bar", `![...document.querySelectorAll('.sode-panel__offline > .sode-bigscroll')].some((n) => n.getClientRects().length)`)
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": false})
	sizeTo(b, 900, 220)
	b.eval(`import('/device.js').then((m) => { m.setPref('layout', 'desktop'); m.setPref('scale', '150'); return true; })`)
	b.waitFor("the message has a big scroll bar", `(() => {
		const r = document.querySelector('.sode-panel__offline > .sode-bigscroll')?.getBoundingClientRect(), n = document.querySelector('.sode-panel__offline-box').getBoundingClientRect();
		return !!r && r.width > 20 && r.height > 0 && r.left >= n.left && r.right <= n.right && r.top >= n.top && r.bottom <= n.bottom;
	})()`)
	b.shot("offline-short")
	b.eval(`import('/device.js').then((m) => { m.setPref('layout', 'auto'); m.setPref('scale', '100'); return true; })`)
	b.call("Emulation.clearDeviceMetricsOverride", nil)
	down.Store(false)
	b.waitFor("Offline clears when Sode is back", `document.getElementById('panel-offline').hidden && !document.querySelector('.sode-panels').classList.contains('sode-panels--offline')`)

	stopSim()
	b.waitFor("Offline when the router is gone", offline+` && document.getElementById('panel-offline-detail').textContent === 'Sode cannot reach the router. Presses send nothing, so the routes on the router stay as they are. Sode connects again by itself. If it does not, tell your engineer.'`)
	b.shot("offline-router")
	// The aborted requests are the point of the test; anything else is a real error.
	for _, e := range b.problems() {
		if !strings.Contains(e, "net::ERR_EMPTY_RESPONSE") {
			t.Errorf("page error: %s", e)
		}
	}
}
