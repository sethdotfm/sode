package app

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// /log, /panels and the panel editor show the main page's Lost link banner (panelsbar.js) and offline window state
// (.sode__frame) when the Sode server stops. The header starts below the banner, and the router node has the main
// page's name for the router. On /log the Load older and Download buttons stay off while the link is down. All comes
// back when Sode answers again.
func TestChromeLostLinkOnEveryPage(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Routers[0].Title = "Studio North" })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	sizeTo(b, 1920, 1080)

	// The page's Sode: the same address each time it starts, as a restarted Sode has. seamServer runs the app.
	addr := strings.TrimPrefix(srv.URL, "http://")
	srv.Close()
	up, down := restartable(t, b, a, addr)
	base := "http://" + addr

	const banner = `!document.getElementById('conn-down').hidden && document.querySelector('#conn-down .sode__down-title')?.textContent === 'Lost link: the Server link is down'
		&& document.documentElement.dataset.conn === 'down' && document.querySelector('.sode__frame')?.classList.contains('bl-state-offline')`
	const noBanner = `document.getElementById('conn-down').hidden && document.documentElement.dataset.conn === 'up' && document.querySelector('.sode__frame')?.className === 'sode__frame'`
	const logButtons = `['log-older', 'log-download-rows', 'log-download-full'].map((id) => document.getElementById(id).disabled).join()`
	// The router node's words without its address, and what routerName gives for the page's first router.
	const nodeName = `(() => { const n = document.querySelectorAll('#conn-down .sode__down-node')[2]?.querySelector('.sode__down-name'); return n ? [...n.childNodes].filter((x) => x.nodeType === 3).map((x) => x.textContent).join('').trim() : ''; })()`
	const ruleName = `Promise.all([import('./core.js'), import('./routerlinkrules.js')]).then(([c, r]) => r.routerName(c.routerData('')))`
	// The banner names the router from the hello, so the link goes down only after it.
	const hello = ruleName + `.then((n) => n.includes('Studio North'))`
	name := func(page string) string {
		t.Helper()
		got, _ := b.eval(nodeName).(string)
		want, _ := b.eval(ruleName).(string)
		if got == "" || got != want {
			t.Errorf("%s: the router node says %q, routerName gives %q", page, got, want)
		}
		return got
	}

	b.open(base + "/")
	b.waitFor("the main page has the hello", `document.documentElement.dataset.conn === 'up' && `+hello)
	down()
	b.waitFor("the main page shows the banner", banner+` && !!document.querySelectorAll('#conn-down .sode__down-node')[2]`)
	home := name("main page")
	if !strings.Contains(home, "Studio North") {
		t.Errorf("main page: the router node %q does not have the Router title", home)
	}
	up()

	// ready is true once the page is signed in. on and off are what the page's own controls show with the link up and down.
	type page struct{ what, path, head, ready, on, off string }
	pages := []page{
		{"/log", "/log", ".sode-log__head", `true`, logButtons + ` === 'false,false,false'`, logButtons + ` === 'true,true,true'`},
		{"/panels", "/panels", ".sode-panels__head", `!!document.getElementById('panels-new')`, `true`, `true`},
		{"the panel editor", "/panels/editor", ".sode-panels__head", `!!document.getElementById('ed-save')`, `true`, `true`},
	}
	for i, p := range pages {
		b.open(base + p.path)
		if i == 1 {
			signInOnPad(b)
		}
		runs := `!document.documentElement.dataset.sodeLock && ` + p.ready + ` && ` + noBanner + ` && ` + p.on
		b.waitFor(p.what+" runs with no banner", runs+` && `+hello)
		down()
		b.waitFor(p.what+" shows the Lost link banner and the offline window state", banner+` && `+p.off)
		b.waitFor("the header starts below the banner on "+p.what, `document.querySelector('`+p.head+`').getBoundingClientRect().top >= document.getElementById('conn-down').getBoundingClientRect().bottom - 0.5`)
		b.shot("lost" + strings.ReplaceAll(p.path, "/", "-"))
		if got := name(p.what); got != home {
			t.Errorf("%s: the router node %q, the main page has %q", p.what, got, home)
		}
		up()
		b.waitFor(p.what+" goes back with no banner", runs)
	}

	// A phone: the banner takes at most a quarter of the screen and the page does not scroll sideways. The phone keeps
	// native scroll bars, so nothing here draws one.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 375, "height": 812, "deviceScaleFactor": 1, "mobile": true})
	const phone = `(() => {
		const h = document.getElementById('conn-down').getBoundingClientRect().height;
		return h > 0 && h <= innerHeight / 4 && document.documentElement.scrollWidth <= innerWidth;
	})()`
	for i, p := range pages {
		if i > 0 {
			up()
		}
		b.open(base + p.path)
		b.waitFor("the phone "+p.what+" runs with no banner", `!document.documentElement.dataset.sodeLock && `+p.ready+` && `+noBanner)
		down()
		b.waitFor("the phone "+p.what+" banner is at most a quarter of the screen, with no sideways scroll", banner+` && `+phone)
		b.shot("lost-phone" + strings.ReplaceAll(p.path, "/", "-"))
	}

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

// holdReads lets a test hold the page's reads: hold is true when none is open, and free lets the held ones go.
const holdReads = `{ const f = window.fetch; let open = 0, held = null, go = null;
  window.sodeReads = {
    hold() { held ||= new Promise((r) => { go = r; }); return open === 0; },
    free() { go?.(); held = go = null; },
  };
  window.fetch = async (...a) => { if (held) await held; open++; try { return await f(...a); } finally { open--; } }; }`

// restartable gives up and down for a Sode at addr. up starts it. down stops it as cmd/sode stops on a stop signal:
// Shutdown lets each reply that has started come to its end. An abrupt close cut the body of a reply that was on its
// way, such as the panel editor's read of names. The page then logged ERR_INCOMPLETE_CHUNKED_ENCODING, which a Sode
// that stops never gives. Shutdown closes each idle connection at once, so a read that the page sent on one at that
// moment got ERR_EMPTY_RESPONSE (the panel editor reads the tie lines after it is ready). So down first holds the
// page's new reads and waits for the open ones (holdReads); the held ones go when no Sode is there. A hijacked socket outlives both, so the page drops its own (keepSockets); its next try finds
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
		b.waitFor("the page's reads end", `!window.sodeReads || window.sodeReads.hold()`)
		// The same time limit as cmd/sode. Nothing that these pages open holds a reply open.
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = live.Config.Shutdown(ctx)
		live.CloseClientConnections()
		live.Close()
		b.eval(`(window.sodeSockets || []).forEach((s) => s.close()); window.sodeReads?.free(); true`)
	}
	up()
	t.Cleanup(func() { live.CloseClientConnections(); live.Close() })
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": keepSockets + holdReads})
	return up, down
}
