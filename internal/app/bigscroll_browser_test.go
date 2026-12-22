package app

import (
	"context"
	"fmt"
	"math"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

func TestChromeBigScroll(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)

	// An install with users always has an Administrator; without one the recovery banner pushes the Source box down.
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))

	// The track press below is near the list's bottom edge, under 800 px. Some Chrome builds give a 1280,800 window
	// only 600 px of view, so the press lands outside the page and closes the list. The view size is set here.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 800, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Source box", `!!document.getElementById('src')`)
	b.waitFor("a long Source match list", `(() => { const t = document.getElementById('src'); t.focus(); t.value = 's'; t.dispatchEvent(new Event('input', {bubbles: true})); const m = document.getElementById('src-menu'); return !m.hidden && m.scrollHeight > 2 * m.clientHeight; })()`)
	menu := `document.getElementById('src-menu')`
	bar := menu + `.nextElementSibling`
	b.waitFor("the list's big bar shows", bar+`?.classList.contains('sode-bigscroll') && !`+bar+`.hidden && `+bar+`.offsetHeight > 0`)
	b.waitFor("no native bar beside it", menu+`.offsetWidth - `+menu+`.clientWidth === `+menu+`.clientLeft * 2`)

	num := func(expr string) float64 { return b.eval(expr).(float64) }
	// 1.4rem is 22.4 px at the 100% root. clientWidth is whole px, so the right gap can be less than a px either way.
	geo := b.eval(`(() => { const m = ` + menu + `, r = m.getBoundingClientRect(), g = ` + bar + `.getBoundingClientRect(); return [g.width, g.height, m.clientHeight, r.right - m.clientLeft - g.right, Math.round(g.top - r.top - m.clientTop)]; })()`).([]any)
	if math.Abs(geo[0].(float64)-22.4) > 0.1 || geo[1] != geo[2] || math.Abs(geo[3].(float64)) >= 1 || geo[4].(float64) != 0 {
		t.Fatalf("bar width, height, list height, right gap, top gap = %v, want 22.4 px, the list's height, 0 and 0", geo)
	}
	thumb := bar + `.firstElementChild`
	track := num(bar + `.clientHeight`)
	view, content := num(menu+`.clientHeight`), num(menu+`.scrollHeight`)
	want := math.Max(48, math.Round(track*view/content)) // min-height 3rem
	if got := num(thumb + `.offsetHeight`); math.Abs(got-want) > 1 {
		t.Fatalf("thumb %v px, want %v (track %v, view %v of %v)", got, want, track, view, content)
	}

	mouse := func(kind string, x, y float64) {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y, "button": "left", "buttons": 1, "clickCount": 1})
	}
	at := func(expr string) (float64, float64) {
		v := b.eval(`(() => { const r = ` + expr + `.getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`).([]any)
		return v[0].(float64), v[1].(float64)
	}
	x, y := at(thumb)
	mouse("mousePressed", x, y)
	mouse("mouseMoved", x, y+40)
	mouse("mouseMoved", x, y+80)
	mouse("mouseReleased", x, y+80)
	travel := track - num(thumb+`.offsetHeight`)
	moved := 80 * (content - view) / travel
	b.waitFor("the drag scrolls the list in step", fmt.Sprintf(`Math.abs(%s.scrollTop - %v) < 3`, menu, moved))
	b.waitFor("the list stays open with focus in Source", menu+`.hidden === false && document.activeElement.id === 'src'`)
	b.waitFor("the thumb follows", fmt.Sprintf(`Math.abs(new DOMMatrix(getComputedStyle(%s).transform).m42 - 80) <= 1`, thumb))

	from := num(menu + `.scrollTop`)
	r := b.eval(`(() => { const r = ` + bar + `.getBoundingClientRect(); return [r.left + r.width / 2, r.bottom - 4]; })()`).([]any)
	mouse("mousePressed", r[0].(float64), r[1].(float64))
	mouse("mouseReleased", r[0].(float64), r[1].(float64))
	b.waitFor("a track press pages down", fmt.Sprintf(`Math.abs(%s.scrollTop - %v) < 3`, menu, from+math.Round(view*0.9)))
	b.waitFor("the list is still open", menu+`.hidden === false && document.activeElement.id === 'src'`)

	b.eval(`document.getElementById('src').blur(); true`)
	b.waitFor("a long History Source filter list", `(() => { const t = document.querySelector('#history-search [data-search-src]'); t.focus(); t.value = 's'; t.dispatchEvent(new Event('input', {bubbles: true})); const m = t.parentElement.querySelector('.sode__menu'); return !m.hidden && m.scrollHeight > 2 * m.clientHeight; })()`)
	little := `document.querySelector('#history-search .sode__menu')`
	lbar := little + `.nextElementSibling`
	b.waitFor("its little bar shows", lbar+`.classList.contains('sode-bigscroll--little') && !`+lbar+`.hidden`)
	if w := num(lbar + `.getBoundingClientRect().width`); math.Abs(w-11.2) > 0.1 {
		t.Fatalf("little bar is %v px wide, want 11.2 (0.7rem at the 100%% root)", w)
	}
	b.eval(`document.querySelector('#history-search [data-search-src]').blur(); true`)

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 400, "deviceScaleFactor": 1, "mobile": false})
	b.eval(`document.getElementById('src').blur(); true`)
	page := `document.querySelector('.sode-bigscroll--page')`
	b.waitFor("the page's big bar shows", page+` && !`+page+`.hidden && document.documentElement.hasAttribute('data-bigscroll-on')`)
	b.waitFor("it sits at the right edge, from under the page header to the bottom", `(() => { const r = `+page+`.getBoundingClientRect(), h = document.querySelector('.sode-home-bar').getBoundingClientRect(); return h.height > 0 && r.right === innerWidth && r.bottom === innerHeight && Math.abs(r.top - h.bottom) < 0.5; })()`)
	// The window frame's outline is over the bar, so the bar keeps inside it while it shows.
	b.eval(`document.querySelector('.sode__frame').classList.add('bl-state-offline'); true`)
	b.waitFor("it keeps inside the offline frame", `(() => { const r = `+page+`.getBoundingClientRect(), w = parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--bl-state-border-w')); return w > 0 && Math.abs(innerWidth - r.right - w) < 0.5 && Math.abs(innerHeight - r.bottom - w) < 0.5; })()`)
	b.eval(`document.querySelector('.sode__frame').classList.remove('bl-state-offline'); true`)
	b.waitFor("it goes back to the window's edge", page+`.getBoundingClientRect().right === innerWidth`)
	b.waitFor("no native bar on the page", `innerWidth === document.documentElement.clientWidth`)
	// The bar re-measures on the next frame after the resize, so a press before it drags with the old thumb.
	b.waitFor("the thumb fits the 400 px window", `(() => { const p = `+page+`; return Math.abs(p.firstElementChild.offsetHeight - Math.max(48, Math.round(p.clientHeight * innerHeight / document.scrollingElement.scrollHeight))) <= 1; })()`)
	x, y = at(page + `.firstElementChild`)
	mouse("mousePressed", x, y)
	mouse("mouseMoved", x, y+100)
	mouse("mouseReleased", x, y+100)
	// 100 px of thumb moves more than 100 px of page. A short page moves to its end. The kit's controls make the
	// empty main page short.
	b.waitFor("the drag scrolls the page", `scrollY > 0 && scrollY >= Math.min(100, document.scrollingElement.scrollHeight - innerHeight - 1)`)

	// The bar shows only when the page is taller than the window, so a page that fits cannot pass with the bar broken.
	for _, path := range []string{"/log", "/panels/editor"} {
		b.open(srv.URL + path)
		b.waitFor(path+" draws its page bar", `(() => { const p = document.querySelector('.sode-bigscroll--page'); return !!p && (document.scrollingElement.scrollHeight > innerHeight) === !p.hidden; })()`)
	}
	b.check()
}
