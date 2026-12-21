package app

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/web"
)

// /log, /panels and the panel editor show the main page's Lost link banner and offline window state (.sode__frame)
// when the Sode server stops. On /log the Load older
// and Download buttons stay off while the link is down, and the header starts below the banner. All comes back
// when Sode answers again.
func TestChromeLostLinkOnEveryPage(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})

	// The page's Sode: the same address each time it starts, as a restarted Sode has. seamServer runs the app.
	addr := strings.TrimPrefix(srv.URL, "http://")
	srv.Close()
	up, down := restartable(t, b, a, addr)
	base := "http://" + addr

	const banner = `!document.getElementById('conn-down').hidden && document.querySelector('#conn-down .sode__down-title')?.textContent === 'Lost link: the Server link is down'
		&& document.documentElement.dataset.conn === 'down' && document.querySelector('.sode__frame')?.classList.contains('bl-state-offline')`
	const noBanner = `document.getElementById('conn-down').hidden && document.documentElement.dataset.conn === 'up' && document.querySelector('.sode__frame')?.className === 'sode__frame'`
	const buttons = `['log-older', 'log-download-rows', 'log-download-full'].map((id) => document.getElementById(id).disabled)`

	b.open(base + "/log")
	b.waitFor("/log runs with no banner and its buttons on", noBanner+` && `+buttons+`.join() === 'false,false,false'`)
	down()
	b.waitFor("/log shows the Lost link banner and its buttons are off", banner+` && `+buttons+`.join() === 'true,true,true'`)
	b.waitFor("the header starts below the banner", `document.querySelector('.sode-log__head').getBoundingClientRect().top >= document.getElementById('conn-down').getBoundingClientRect().bottom`)
	b.shot("log")
	up()
	b.waitFor("/log goes back with no banner and its buttons on", noBanner+` && `+buttons+`.join() === 'false,false,false'`)

	b.open(base + "/panels")
	signInOnPad(b)
	b.waitFor("/panels runs with no banner", `!document.documentElement.dataset.sodeLock && !!document.getElementById('panels-new') && `+noBanner)
	down()
	b.waitFor("/panels shows the Lost link banner", banner)
	b.waitFor("the /panels header starts below the banner", `document.querySelector('.sode-panels__head').getBoundingClientRect().top >= document.getElementById('conn-down').getBoundingClientRect().bottom`)
	up()
	b.waitFor("/panels goes back with no banner", noBanner)

	b.open(base + "/panels/editor")
	b.waitFor("the panel editor runs with no banner", `!document.documentElement.dataset.sodeLock && !!document.getElementById('ed-save') && `+noBanner)
	down()
	b.waitFor("the panel editor shows the Lost link banner and the offline window state", banner)
	up()
	b.waitFor("the panel editor goes back with no banner", noBanner)

	// A phone: the banner takes at most a quarter of the screen and the page does not scroll sideways. The phone keeps
	// native scroll bars, so nothing here draws one.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 375, "height": 812, "deviceScaleFactor": 1, "mobile": true})
	const phone = `(() => {
		const h = document.getElementById('conn-down').getBoundingClientRect().height;
		return h > 0 && h <= innerHeight / 4 && document.documentElement.scrollWidth <= innerWidth;
	})()`
	b.open(base + "/log")
	b.waitFor("the phone /log runs with no banner", noBanner)
	down()
	b.waitFor("the phone /log banner is at most a quarter of the screen, with no sideways scroll", banner+` && `+phone)
	b.shot("log-phone")
	up()
	b.open(base + "/panels")
	b.waitFor("the phone /panels runs with no banner", `!document.documentElement.dataset.sodeLock && !!document.getElementById('panels-new') && `+noBanner)
	down()
	b.waitFor("the phone /panels banner is at most a quarter of the screen, with no sideways scroll", banner+` && `+phone)

	// The refused connections while Sode is down are the point of the test; anything else is a real error. /panels
	// registers the service worker (swreg.js), and its scope holds /log. Thus a later page open starts the browser's
	// own update check of sw.js a short time after the load. When down() comes first, that check fails with the text
	// below. The page itself sees no error.
	const swUpdateFailed = "An unknown error occurred when fetching the script"
	for _, e := range b.problems() {
		if !strings.Contains(e, "ERR_CONNECTION_REFUSED") && !strings.Contains(e, "WebSocket") && !strings.Contains(e, "/ws") && !strings.Contains(e, swUpdateFailed) {
			t.Errorf("page error: %s", e)
		}
	}
}

// restartable gives up and down for a Sode at addr. up starts it. down stops it as cmd/sode stops on a stop signal:
// Shutdown lets each reply that has started come to its end. An abrupt close cut the body of a reply that was on its
// way, such as the panel editor's read of names. The page then logged ERR_INCOMPLETE_CHUNKED_ENCODING, which a Sode
// that stops never gives. A hijacked socket outlives both, so the page drops its own (keepSockets); its next try finds
// no Sode.
func restartable(t *testing.T, b *tab, a *App, addr string) (up, down func()) {
	t.Helper()
	var live *httptest.Server
	up = func() {
		l, err := net.Listen("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		live = &httptest.Server{Listener: l, Config: &http.Server{Handler: a.Handler(web.FS)}}
		live.Start()
	}
	down = func() {
		// The same time limit as cmd/sode. Nothing that these pages open holds a reply open.
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = live.Config.Shutdown(ctx)
		live.CloseClientConnections()
		live.Close()
		b.eval(`(window.sodeSockets || []).forEach((s) => s.close()); true`)
	}
	up()
	t.Cleanup(func() { live.CloseClientConnections(); live.Close() })
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": keepSockets})
	return up, down
}
