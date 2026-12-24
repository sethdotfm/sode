package app

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// The Lock button bar floats top left over a panel page. Its removal moves nothing, and it covers no cell, no title and no
// header control, in normal and full width. A sign-out and a sign-in leave the header row in place. A kiosk panel hides
// the bar with the header. The phone layout gives the header no room for it.
func TestChromePanelLockBarFloats(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleTrusted })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	t.Cleanup(srv.CloseClientConnections)

	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"take"},{"r":1,"c":2,"kind":"take"},{"r":2,"c":1,"kind":"take"}]}`)
	kiosk := makePanel(t, a, ana, `{"name":"Kiosk bar","rows":2,"cols":2,"cells":[{"r":1,"c":1,"kind":"take"}],"settings":{"kiosk":true}}`)

	const geo = `(() => {
		const r = (s) => { const e = document.querySelector(s); const x = e.getBoundingClientRect(); return [x.left, x.top, x.width, x.height].map(Math.round).join(','); };
		return [document.documentElement.scrollHeight, innerHeight, r('#panel-grid'), r('#panel-foot')].join('|');
	})()`

	b.open(srv.URL + "/panels/" + id)
	b.waitFor("the plain link asks for a sign-in", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	b.padName("Ana")
	for _, d := range "1234" {
		b.eval(fmt.Sprintf(`document.querySelector('.sode-lock__key[data-key="%c"]').click()`, d))
	}
	b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]').click()`)
	b.waitFor("signed in with the Lock bar", `document.documentElement.hasAttribute('data-sode-chip') && !document.querySelector('.sode-lock__who').hidden && document.querySelectorAll('.sode-panel__cell').length >= 3 && !document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	with := b.eval(geo).(string)
	b.eval(`document.documentElement.removeAttribute('data-sode-chip'); document.querySelector('.sode-lock__who').hidden = true`)
	if got := b.eval(geo); got != with {
		t.Fatalf("the Lock bar moved the page: with %v, without %v", with, got)
	}
	b.eval(`document.documentElement.setAttribute('data-sode-chip', ''); document.querySelector('.sode-lock__who').hidden = false`)

	b.waitFor("the Lock bar covers no cell or header control", `(() => {
		const w = document.querySelector('.sode-lock__who').getBoundingClientRect();
		if (!w.width) return false;
		const hit = (e) => { const x = e.getBoundingClientRect(); return x.width && x.left < w.right && x.right > w.left && x.top < w.bottom && x.bottom > w.top; };
		return ![...document.querySelectorAll('.sode-panel__cell, .sode-panels__head > *:not(.sode-panels__spacer, .sode-lock__who):not([hidden])')].some(hit);
	})()`)
	b.shot("lockbar")

	// A real sign-out and sign-in leave the header row where it was. Signing out ends the page's session key, so it is
	// possible that the page's own note pushes the grid down. That is the page, not the bar.
	const head = `(() => { const x = document.querySelector('.sode-panels__head').getBoundingClientRect(); return [x.top, x.height].map(Math.round).join(','); })()`
	headIn := b.eval(head).(string)
	b.eval(`import('./core.js').then((m) => m.emit('logout')), 0`)
	b.waitFor("signed out to the PIN pad", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	if got := b.eval(head); got != headIn {
		t.Fatalf("signing out moved the header: signed in %v, signed out %v", headIn, got)
	}
	b.padName("Ana")
	for _, d := range "1234" {
		b.eval(fmt.Sprintf(`document.querySelector('.sode-lock__key[data-key="%c"]').click()`, d))
	}
	b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]').click()`)
	b.waitFor("signed in again", `!document.querySelector('.sode-lock__who').hidden && !document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	if got := b.eval(head); got != headIn {
		t.Fatalf("signing in again moved the header: first %v, again %v", headIn, got)
	}

	// Null-safe: right after a reload the elements are not drawn yet, and a throw would fail the check instead of trying again.
	const shown = `(() => { const w = document.querySelector('.sode-lock__who'); return !!w && getComputedStyle(w).display !== 'none' && !w.hidden; })()`
	// Overlap of the Lock bar with the title and the grid.
	const covers = `(() => {
		const bar = document.querySelector('.sode-lock__who-bar').getBoundingClientRect();
		return [document.querySelector('.sode-panels__head .sode-panels__title'), document.getElementById('panel-grid')].some((n) => { const r = n.getBoundingClientRect(); return r.left < bar.right && r.right > bar.left && r.top < bar.bottom && r.bottom > bar.top; });
	})()`
	b.eval(`localStorage.setItem('sode-panel-full', '1'); location.reload(); true`)
	b.waitFor("full width, with the Lock bar", `document.querySelector('.sode-panels--full') !== null && document.querySelectorAll('.sode-panel__cell').length > 0 && `+shown)
	b.waitFor("nothing sits under the Lock bar in full width", `!`+covers)
	b.shot("lockbar-full")
	b.eval(`document.getElementById('panel-full').click(); true`)
	b.waitFor("nothing sits under the Lock bar in normal width", `!document.querySelector('.sode-panels--full') && !`+covers)

	b.open(srv.URL + "/panels/" + id + "#kiosk=1")
	b.eval(`location.reload(); true`)
	b.waitFor("kiosk by link hides the header and the Lock bar", `document.querySelector('.sode-panels__head')?.hidden === true && !(`+shown+`)`)
	b.open(srv.URL + "/panels/" + kiosk)
	b.waitFor("kiosk by setting hides the header and the Lock bar", `document.querySelector('.sode-panels__head')?.hidden === true && !(`+shown+`)`)
	b.open(srv.URL + "/panels/" + id)
	b.waitFor("the plain link shows the header and the Lock bar again", `document.querySelector('.sode-panels__head')?.hidden === false && `+shown)

	// The phone layout leaves the header alone: the bar shows only under a lock screen there.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 400, "height": 800, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.waitFor("the phone layout", `document.documentElement.dataset.layout === 'phone'`)
	// The header keeps the kit toolbar's own padding there, with no room for the Lock bar.
	if pad := b.eval(`(() => {
		const h = getComputedStyle(document.querySelector('.sode-panels__head')).paddingInlineStart;
		const k = document.createElement('div');
		k.className = 'bl-toolbar';
		document.body.append(k);
		const want = getComputedStyle(k).paddingInlineStart;
		k.remove();
		return h === want ? 'kit' : h + ', kit ' + want;
	})()`); pad != "kit" {
		t.Fatalf("the phone header clears the Lock bar: padding %v", pad)
	}
	b.check()
}
