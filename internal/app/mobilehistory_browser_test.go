package app

import (
	"testing"
	"time"
)

// A swipe left on a phone History card shows Undo at the card's right end, as tall as the card. The card has no blank
// strip and no line over it, since the swipe buttons sit against the card itself.
func TestChromePhoneHistorySwipe(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	a.take(&client{ip: "10.0.0.1"}, []routeReq{{ID: 1, Src: simSrc, Dst: 7, Levels: []int{1}}})

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 375, "height": 812, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/")
	row := `document.querySelector('#m-recent .sode-m__recent-row')`
	b.waitFor("a History card", `document.documentElement.dataset.blLayout === 'phone' && !!`+row+`?.offsetParent`)
	b.waitFor("the card is as tall as its face, with Undo in it", `(() => {
		const r = `+row+`, f = r.querySelector('.sode-m__recent-face');
		return r.offsetHeight === f.offsetHeight && !!r.querySelector(':scope > .sode-m__undo');
	})()`)

	x, y := touchAt(b, row+`.querySelector('.sode-m__recent-face')`)
	b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []map[string]any{{"x": x, "y": y}}})
	for i := 1; i <= 8; i++ {
		time.Sleep(16 * time.Millisecond)
		b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchMove", "touchPoints": []map[string]any{{"x": x - float64(i)*20, "y": y}}})
	}
	b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []map[string]any{}})
	// The kit panel of the card has round corners; Undo stops short of them, so it does not show at the corners.
	b.waitFor("Undo at the card's right end, as tall as the card less its corners", `(() => {
		const r = `+row+`, u = r.querySelector('.sode-m__undo'), rr = r.getBoundingClientRect(), ur = u.getBoundingClientRect();
		const corner = parseFloat(getComputedStyle(r.querySelector('.sode-m__recent-face')).borderTopRightRadius);
		return Math.abs(ur.right - rr.right) < 1 && Math.abs(ur.height - (rr.height - 2 * corner)) < 1 && ur.width > 80 && ur.right <= innerWidth
			&& r.querySelector('.sode-m__recent-face').getBoundingClientRect().right <= ur.left + 1;
	})()`)
	b.shot("phone-history-swipe")
	b.check()
}

// At 1440 px a History row shows the whole source and destination names. Each name has its own width cap, so the
// cap does not apply two times.
func TestChromeHistoryNamesWhole(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	a.take(&client{ip: "10.0.0.1"}, []routeReq{{ID: 1, Src: simSrc, Dst: 7, Levels: []int{1}}})
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	ends := `[...document.querySelectorAll('#history .sode__hist-route--boxes .sode__end')]`
	b.waitFor("the History row's two names, whole", ends+`.length === 2 && `+ends+`.every((n) => n.scrollWidth <= n.clientWidth + 1)`)
	b.check()
}
