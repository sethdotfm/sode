package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// mainWithLast opens the desktop main page at 1920 by 1080 after one take from Zoom 1 to DSM1. Then Last and Next
// show in the Source and Destination boxes.
func mainWithLast(t *testing.T) *tab {
	t.Helper()
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Source box", `!!document.getElementById('src')`)
	pick := func(id, text string) {
		b.waitFor(id+" match list", `(() => { const t = document.getElementById('`+id+`'); t.focus(); t.value = '`+text+`'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('`+id+`-opt-0'); })()`)
		b.eval(`document.getElementById('` + id + `').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
		b.waitFor(id+" picked", `document.activeElement.id !== '`+id+`'`)
	}
	pick("src", simSrcName)
	pick("dst", "DSM1")
	b.eval(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '1'; t.dispatchEvent(new Event('input', {bubbles: true})); t.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', code: 'Enter', bubbles: true, cancelable: true})); return true; })()`)
	b.waitFor("confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	b.waitFor("Next destination chip", `!!document.querySelector('[data-last="dst"] .sode__next')`)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	b.eval(`document.activeElement.blur(); true`)
	return b
}

// The Last and Next chips show no key hint: the key is in the tooltip and the keys list. Each has a fixed slot (owner,
// 2026-12-22): a hover, Shift, a press and an empty value move and resize neither, and a chip with nothing to fill is
// disabled in its place. A cut name shows whole in a tip.
func TestChromeMainNextChipKeepsItsPlace(t *testing.T) {
	b := mainWithLast(t)
	if got := b.eval(`document.querySelectorAll('[data-last] kbd').length`); got != float64(0) {
		t.Fatalf("Last and Next chips hold %v kbd, want none", got)
	}
	if got := b.eval(`[...document.querySelectorAll('[data-last] button')].every((n) => /\((Ctrl|⌃)/.test(n.dataset.sodeTip || ''))`); got != true {
		t.Fatal("a Last or Next chip has no key in its tooltip")
	}
	rects := `[...document.querySelectorAll('[data-last] button')].map((n) => { const r = n.getBoundingClientRect(); return [n.id, r.left, r.top, r.width, r.height].join(' '); }).join('|')`
	want := b.eval(rects)
	same := func(when string) {
		t.Helper()
		if got := b.eval(rects); got != want {
			t.Errorf("%s: the chips are at %v, want %v", when, got, want)
		}
	}
	mouseTo(b, "#next-dst")
	b.eval(`document.documentElement.dataset.shift = ''; new Promise((r) => setTimeout(() => r(true), 400))`)
	same("hover and Shift")
	b.eval(`delete document.documentElement.dataset.shift; true`)
	for range 3 {
		realClick(b, "#next-dst")
		same("a press on Next")
	}
	realClick(b, "#last-src")
	b.waitFor("Last has nothing more to fill", `document.getElementById('last-src').disabled`)
	same("a press on Last")

	b.eval(`document.querySelector('#next-src .sode__last-text').textContent = 'A very long source name that has no room in the slot'; true`)
	same("a long name")
	mouseTo(b, "#next-src .sode__last-text")
	b.waitFor("the whole name in a tip", `[...document.querySelectorAll('.bl-tip')].some((n) => !n.hidden && n.textContent.includes('no room in the slot'))`)
	b.check()
}

// The Last chip of the Levels box shows "Last 0–10" whole with two routers, also on a narrow window. It never goes over
// the Levels label or past Clear, and a press at its end reaches it.
func TestChromeMainLevelsLastFits(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t)}, func(c *config.Config) { c.Routers[0].LevelNumbering = "0" })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitRouterRead(t, a, ana, routerUIDs(a)[0], "DSM1")

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Source box", `!!document.getElementById('src')`)
	pick := func(id, text string) {
		b.waitFor(id+" match list", `(() => { const t = document.getElementById('`+id+`'); t.focus(); t.value = '`+text+`'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('`+id+`-opt-0'); })()`)
		b.eval(`document.getElementById('` + id + `').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
		b.waitFor(id+" picked", `document.activeElement.id !== '`+id+`'`)
	}
	pick("src", simSrcName)
	pick("dst", "DSM1")
	b.eval(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '0-10'; t.dispatchEvent(new Event('input', {bubbles: true})); t.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', code: 'Enter', bubbles: true, cancelable: true})); return true; })()`)
	b.waitFor("confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	b.waitFor("the Levels box's Last chip says 0–10", `document.querySelector('[data-last="lvl"] .sode__last-text')?.textContent === '0–10'`)
	b.waitFor("fonts loaded", `document.fonts.status === 'loaded'`)
	b.eval(`document.activeElement.blur(); true`)

	for _, w := range []int{1920, 1100, 900} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
		b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
		if got := b.eval(`(() => {
			const chip = document.querySelector('[data-last="lvl"] .sode__last:not(.sode__next)');
			const text = chip.querySelector('.sode__last-text');
			const c = chip.getBoundingClientRect();
			const label = document.querySelector('.sode__box--levels .sode__label').getBoundingClientRect();
			// The Levels box ends at Clear in a row; stacked (a narrow window), it is the column's width.
			const box = document.querySelector('.sode__box--levels').getBoundingClientRect();
			const bad = [];
			if (text.scrollWidth > text.clientWidth) bad.push('the text is cut: ' + text.clientWidth + ' of ' + text.scrollWidth + ' px');
			if (c.left < label.right && c.top < label.bottom && label.top < c.bottom) bad.push('the chip is over the Levels label');
			if (c.right > box.right + 0.5) bad.push('the chip runs past the Levels box');
			const at = document.elementFromPoint(c.right - 4, (c.top + c.bottom) / 2);
			if (!chip.contains(at)) bad.push('a press at its right end reaches ' + (at?.className || at?.tagName));
			return bad.length === 0 || bad.join('; ');
		})()`); got != true {
			t.Fatalf("at %d px the Levels box's Last chip does not fit: %v", w, got)
		}
	}
	b.check()
}
