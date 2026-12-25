package app

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sethdotfm/sode/web"
)

// An Administrator reads where a sign-in came from on the row, one time, with a remark when it is a proxy. With no
// users each page acts as an Administrator.
func TestChromeLogSignInAddress(t *testing.T) {
	b := startBrowser(t)
	a := newTestApp(t)
	defer startLog(t, a)()
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	a.signInRow("Ana", "ok", "", nil, "10.0.0.21", false)
	a.signInRow("10.0.0.22", "refused", "as Bo", nil, "10.0.0.22", false)
	a.signInRow("Cy", "ok", "", nil, "10.0.0.2", true)
	for deadline := time.Now().Add(5 * time.Second); a.sent.Total() < 3; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("no rows")
		}
	}
	b.open(srv.URL + "/log")
	rows := `[...document.querySelectorAll('#log-rows tr')].map((r) => [...r.querySelectorAll('.sode-log__why-text, .sode-log__why-part')].map((x) => x.textContent).join('|')).filter((x) => x.startsWith('Sign in')).join(' / ')`
	want := "Sign in|Cy|from 10.0.0.2, the address of the proxy / Sign in|10.0.0.22|as Bo / Sign in|Ana|from 10.0.0.21"
	b.waitFor("the sign-in rows", `document.querySelectorAll('#log-rows tr').length >= 3`)
	if got := b.eval(rows); got != want {
		t.Fatalf("rows\n got %v\nwant %s", got, want)
	}
	b.shot("desktop")
	b.eval(`document.documentElement.dataset.theme = 'light'`)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 800, "deviceScaleFactor": 1, "mobile": true})
	b.eval(`document.getElementById('log-rows').scrollIntoView()`)
	b.eval(`document.querySelector('.sode-log__scroll').scrollLeft = 400`) // the table scrolls sideways on a phone
	b.shot("phone-light")
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 800, "deviceScaleFactor": 1, "mobile": false})
	for _, p := range [][2]string{{"130", "1"}, {"100", "3"}} {
		b.eval(`(window.blPrefs.set('scale', '` + p[0] + `'), window.blPrefs.set('density', '` + p[1] + `'))`)
		b.noClip("sign-in reasons", "#log-rows .sode-log__why-part")
		b.waitFor("the end of the fade", `document.getAnimations().length === 0`)
		b.shot("scale" + p[0] + "-density" + p[1])
	}
}
