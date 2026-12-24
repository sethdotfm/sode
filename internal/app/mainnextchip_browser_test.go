package app

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// mainWithLast opens the desktop main page at 1920 by 1080 after one take from Zoom 1 to DSM1. Then Last and Next
// show in the Source and Destination boxes. Before the take there is no chip.
func mainWithLast(t *testing.T, env ...string) *tab {
	t.Helper()
	b := startBrowser(t, mouseFlags...)
	sim := startSim(t, env...)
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
	b.waitFor("no Last before any take", `document.querySelector('[data-last="src"]').childElementCount === 0`)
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

// longSrcName is the source after simSrcName, the one that Next offers: 12 characters, all that the router sends.
const longSrcName = "WMWMWMWMWMWM"

// The Last and Next chips show no key hint: the key is in the tooltip and the keys list. Each has a fixed slot (owner,
// 2026-12-22). A hover, Shift, a press and an empty value move and resize neither. A chip with nothing to fill is
// disabled in its place. A cut name shows whole in a tip. Last and Next come back after a reload, and Ctrl+S and
// Ctrl+Shift+S fill Source from them.
func TestChromeMainNextChipKeepsItsPlace(t *testing.T) {
	names := filepath.Join(t.TempDir(), "names")
	if err := os.WriteFile(names, []byte("src 11 "+longSrcName+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	b := mainWithLast(t, "SIM_NAMES_FILE="+names)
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
	if got := b.eval(`new Set([...document.querySelectorAll('[data-last] button')].map((n) => Math.round(n.getBoundingClientRect().width * 10))).size + ' ' + document.querySelectorAll('[data-last] button').length`); got != "1 5" {
		t.Errorf("widths and chips are %v, want 1 width for 5 chips", got)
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

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1300, "height": 1000, "deviceScaleFactor": 1, "mobile": false})
	b.waitFor("the narrower window", `innerWidth === 1300`)
	laidOut(b)
	// The name is the router's own, so a chip that is drawn again keeps it.
	if got := b.eval(`(() => {
		const n = document.querySelector('#next-src .sode__last-text'), r = n.getBoundingClientRect();
		const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
		return JSON.stringify({ cut: n.scrollWidth > n.clientWidth + 1, off: n.closest('button').disabled, free: n.contains(top), text: n.textContent });
	})()`).(string); !strings.Contains(got, `"cut":true,"off":false,"free":true`) || !strings.Contains(got, longSrcName) {
		t.Fatalf("the Next chip with a long name: %s", got)
	}
	mouseTo(b, "#next-src .sode__last-text")
	b.waitFor("the whole name in a tip", `[...document.querySelectorAll('.bl-tip')].some((n) => !n.hidden && n.textContent.includes('`+longSrcName+`'))`)

	b.reload()
	text := func(id string) string {
		return `(document.querySelector('#` + id + ` .sode__last-text')?.textContent || '')`
	}
	b.waitFor("Last after a reload", text("last-src")+`.includes('`+simSrcName+`') && `+text("last-dst")+`.includes('DSM1')`)
	b.waitFor("Next steps from Last after a reload", text("next-src")+`.includes('`+longSrcName+`') && `+text("next-dst")+`.includes('DSM2')`)
	b.eval(`document.getElementById('src').focus(); true`)
	realKeyMods(b, "s", "KeyS", 83, modCtrl)
	b.waitFor("Ctrl+S fills Source from Last", `document.getElementById('src').value.includes('`+simSrcName+`')`)
	b.eval(`document.getElementById('src').focus(); true`)
	realKeyMods(b, "S", "KeyS", 83, modCtrl|modShift)
	b.waitFor("Ctrl+Shift+S fills Source from Next", `document.getElementById('src').value.includes('`+longSrcName+`')`)
	b.eval(`localStorage.setItem('sode-last-take', '{broken'); true`)
	b.reload()
	b.waitFor("a corrupt value is no Last", `document.documentElement.dataset.conn === 'up' && !!document.getElementById('src') && document.querySelector('[data-last="src"]').childElementCount === 0`)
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
