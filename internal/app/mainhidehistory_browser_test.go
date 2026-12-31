package app

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// Hide History on the desktop main page (docs/agents/browser-checks.md lists each step). History is hidden from the
// first paint and the boxes are at the viewport's centre. A failed take and a match list do not move them. There is no
// keyboard mode. The Palette row turns it off and on. A pick from History shows it, and the nudge covers no banner.
func TestChromeMainHideHistory(t *testing.T) {
	b := startBrowser(t)
	// The simulator ACKs connects to DSM1 but never routes it, so a take there fails.
	t.Setenv("SIM_IGNORE_DSTS", fmt.Sprint(simDst))
	sim, _ := startSimStoppable(t)

	// An Administrator, so the No Administrator banner stays hidden until the banner check.
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})

	shown := func(sel string) string {
		return `(() => { const n = document.querySelector('` + sel + `'); return !!n && getComputedStyle(n).display !== 'none'; })()`
	}
	const history = "#patch-view > .sode__history"
	b.open(srv.URL + "/")
	b.waitFor("Source box", `!!document.getElementById('src')`)
	b.waitFor("History shown before Hide History", shown(history))
	b.eval(fmt.Sprintf(`localStorage.setItem('sode-hide-history', 'on'); localStorage.setItem('sode-last-take', JSON.stringify({src:[%d,'old'],dsts:[[%d,'old']],levels:[1]})); true`, simSrc, simDst))

	b.open(srv.URL + "/")
	b.waitFor("data-sode-hide-history set before the modules run", `document.documentElement.hasAttribute('data-sode-hide-history')`)
	b.waitFor("History hidden", `!(`+shown(history)+`)`)
	for _, sel := range []string{"#home-bar", "#patch-view .sode__boxes", "#patch-view [data-presets]", "#patch", "#conn"} {
		b.waitFor(sel+" still shown", shown(sel))
	}
	b.waitFor("the header stays at the top", `document.getElementById('home-bar').getBoundingClientRect().top < innerHeight / 4`)
	b.waitFor("no banner shows", `(() => { const l = [...document.querySelectorAll('#no-admin, #conn-degraded, [data-notsaved]')]; return l.length >= 3 && l.every((n) => n.hidden); })()`)
	b.waitFor("the status keeps its look", `getComputedStyle(document.getElementById('conn')).opacity === '1'`)

	// Centred: the composer, from the Grid button's left edge to Clear's right edge, at the height of the boxes, sit at the
	// viewport's centre.
	const boxes = `(() => { const g = document.getElementById('grid-open').getBoundingClientRect(), a = document.getElementById('src').getBoundingClientRect(), z = document.getElementById('clear-all').getBoundingClientRect(); return [(g.left + z.right) / 2 - innerWidth / 2, (a.top + a.bottom) / 2 - innerHeight / 2]; })()`
	const centred = `(() => { const [x, y] = ` + boxes + `; return Math.abs(x) <= 1 && Math.abs(y) <= 1; })()`
	b.waitFor("boxes at the viewport centre", centred)
	const presets = `(() => { const p = document.querySelector('#patch-view [data-presets]'), k = [...p.children].filter((c) => c.getBoundingClientRect().width > 0).map((c) => c.getBoundingClientRect()); return (Math.min(...k.map((r) => r.left)) + Math.max(...k.map((r) => r.right))) / 2 - innerWidth / 2; })()`
	b.waitFor("Presets centred under the boxes", `Math.abs(`+presets+`) <= 1`)
	b.shot("hide-history")
	const boxesTop = `Math.round(document.getElementById('patch').getBoundingClientRect().top)`
	top := b.eval(boxesTop)
	b.eval(`(() => { const s = document.getElementById('src'); s.focus(); s.value = 'a'; s.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	b.waitFor("match list open", `!document.getElementById('src-menu').hidden`)
	if got := b.eval(boxesTop); got != top {
		t.Fatalf("the match list moved the boxes: top %v, was %v", got, top)
	}
	b.eval(`(() => { const s = document.getElementById('src'); s.value = ''; s.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	b.waitFor("match list closed", `document.getElementById('src-menu').hidden`)
	b.waitFor("Last source chip after reload", `(document.querySelector('[data-last="src"] .sode__last .sode__last-text')?.textContent || '').includes('`+simSrcName+`')`)

	key := func(target, code, key, mods string) string {
		return `(() => { const t = document.getElementById('` + target + `'); t.focus(); const e = new KeyboardEvent('keydown', {code: '` + code + `', key: '` + key + `', ` + mods + `, bubbles: true, cancelable: true}); t.dispatchEvent(e); return e.defaultPrevented; })()`
	}
	for _, c := range []string{"s", "d", "f"} {
		b.eval(key("src", "Key"+strings.ToUpper(c), c, "ctrlKey: true"))
	}
	b.waitFor("boxes filled from Last", `document.getElementById('src').value.includes('`+simSrcName+`') && document.getElementById('lvl').value !== ''`)
	b.waitFor("routes under the boxes", `!!document.querySelector('.sode__below .sode__bar')`)
	laidOut(b)
	if got := b.eval(boxesTop); got != top {
		t.Fatalf("the routes under the boxes moved the boxes: top %v, was %v", got, top)
	}
	b.eval(`document.getElementById('lvl').focus(); document.getElementById('lvl').dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', code: 'Enter', bubbles: true, cancelable: true})); true`)
	b.waitFor("confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	b.waitFor("failed take shows", `[...document.querySelectorAll('#result .bl-alert--error')].some((n) => n.textContent.includes('Take failed'))`)
	b.waitFor("the result is under Presets", `document.querySelector('#result .sode__banner').getBoundingClientRect().top >= document.querySelector('#patch-view [data-presets]').getBoundingClientRect().bottom`)
	if got := b.eval(boxesTop); got != top {
		t.Fatalf("the failed take moved the boxes: top %v, was %v", got, top)
	}
	b.waitFor("the result's entry motion ended", `document.getAnimations().every((a) => a.animationName !== 'sode-banner-in')`)
	b.noClip("the failed take is whole", "#result .bl-alert")
	b.shot("hide-history-failed")

	// No keyboard mode: Esc with empty boxes only clears, and Alt+Shift+K does nothing.
	b.eval(`for (let i = 0; i < 6; i++) { const t = document.getElementById('src'); t.focus(); t.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', code: 'Escape', bubbles: true, cancelable: true})); } true`)
	b.waitFor("Esc cleared the boxes", `document.getElementById('src').value === '' && document.getElementById('lvl').value === '' && document.getElementById('dst-chips').hidden`)
	noKeys := `document.getElementById('history').classList.contains('sode__hist--keys') || document.activeElement.id`
	if got := b.eval(noKeys); got != "src" {
		t.Fatalf("Esc with empty boxes started keyboard mode with History hidden (%v)", got)
	}
	b.eval(key("src", "KeyK", "K", "altKey: true, shiftKey: true"))
	if got := b.eval(noKeys); got != "src" {
		t.Fatalf("Alt+Shift+K started keyboard mode with History hidden (%v)", got)
	}

	// The Palette row turns it off and on, and writes This browser.
	palette := func(label string) {
		b.eval(`document.getElementById('src').focus(); ` + ctrlShiftP)
		b.waitFor("Palette open", paletteShown)
		paletteFind(b, label, "action:hideHistory")
		b.waitFor("the row says "+label, `document.querySelector('#palette-list [aria-selected="true"]')?.textContent.includes('`+label+`')`)
		paletteKey(b, "Enter", false)
		b.waitFor("Palette closed", `document.getElementById('palette').hidden`)
	}
	palette("Show History")
	b.waitFor("Show History shows History", shown(history))
	b.waitFor("the row writes This browser off", `localStorage.getItem('sode-hide-history') === 'off'`)
	b.eval(key("src", "KeyK", "K", "altKey: true, shiftKey: true"))
	b.waitFor("keyboard mode starts with History shown", `document.activeElement.id === 'history'`)
	palette("Hide History")
	b.waitFor("Hide History hides History", `!(`+shown(history)+`)`)
	b.waitFor("the focus goes from History to Source", `document.activeElement.id === 'src' && !document.documentElement.hasAttribute('data-keys-on')`)
	b.waitFor("the row writes This browser on", `localStorage.getItem('sode-hide-history') === 'on'`)
	b.waitFor("boxes at the viewport centre again", centred)

	// A pick from History shows it, with the usual page.
	b.eval(`document.documentElement.dataset.sodePick = ''; true`)
	b.waitFor("History back while picking", shown(history))
	b.waitFor("not centred while picking", `getComputedStyle(document.getElementById('patch-view')).position !== 'relative' && getComputedStyle(document.getElementById('result')).position !== 'absolute'`)
	b.eval(`delete document.documentElement.dataset.sodePick; true`)
	b.waitFor("History hidden again", `!(`+shown(history)+`)`)

	// A banner above the block in a short window: the nudge stops under it.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 600, "deviceScaleFactor": 1, "mobile": false})
	b.waitFor("the page is 600 px high", `innerHeight === 600`)
	b.eval(`document.querySelector('[data-notsaved]').hidden = false; true`)
	b.waitFor("the banner shows", shown("[data-notsaved]"))
	b.waitFor("the boxes stay below the banner, and the banner is in view", `(() => {
		const n = document.querySelector('[data-notsaved]').getBoundingClientRect();
		const v = document.getElementById('patch-view').getBoundingClientRect();
		return n.top >= 0 && n.bottom <= innerHeight && v.top >= n.bottom;
	})()`)
	b.shot("hide-history-banner")
	b.eval(`document.querySelector('[data-notsaved]').hidden = true; true`)
	b.call("Emulation.clearDeviceMetricsOverride", map[string]any{})

	b.eval(key("src", "Comma", ",", "ctrlKey: true"))
	b.waitFor("Ctrl+, opens Settings", `document.documentElement.dataset.view === 'settings'`)
	b.waitFor("Hide History shown under This browser", `(() => { const s = document.getElementById('cfg-hide-history'); return s?.closest('fieldset')?.querySelector('legend')?.firstChild.textContent === 'This browser' && !!s.offsetParent; })()`)
	b.waitFor("Settings shows this browser's value", `document.getElementById('cfg-hide-history').value === 'on'`)
	b.waitFor("Everyone's defaults has it too", `!!document.querySelector('select[data-gpref="hideHistory"]')`)
	b.check()
}
