package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// motionFrames counts the frames from the one in which from is true to the one in which until is true, and the ms between
// them. The caller starts it, acts, and then reads window.__motion.
const motionFrames = `((from, until) => {
	const f = new Function('return ' + from), u = new Function('return ' + until);
	const m = (window.__motion = { frames: -1, ms: 0, done: false });
	let t0 = 0;
	const tick = (t) => {
		if (window.__motion !== m) return;
		if (m.frames < 0 && f()) { m.frames = 0; t0 = t; }
		else if (m.frames >= 0) m.frames++;
		if (m.frames >= 0 && u()) { m.ms = t - t0; m.done = true; return; }
		requestAnimationFrame(tick);
	};
	requestAnimationFrame(tick);
	return true;
})`

func (b *tab) motion(what, from, until string, act func()) (frames, ms float64) {
	b.t.Helper()
	b.eval(fmt.Sprintf(motionFrames+`(%q, %q)`, from, until))
	act()
	b.waitFor(what, `window.__motion.done`)
	got := b.eval(`[window.__motion.frames, window.__motion.ms]`).([]any)
	b.t.Logf("%s: %v frames, %.0f ms", what, got[0], got[1])
	return got[0].(float64), got[1].(float64)
}

// The page takes a press and a key at once, and no motion holds them back (docs/agents/web-layout.md, Motion). The Lock
// comes first: a Cancel and a PIN. Then a change of the theme, and a jump to a far place in Settings and in a Grid panel.
// A look is counted in frames, so a slow machine does not fail it. A scroll has a time of its own.
func TestChromeInputWaitsForNoMotion(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t, "SIM_SOURCES=2500", "SIM_DESTS=20"), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	grid := makePanel(t, a, ana, `{"name":"Far grid","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"},"settings":{"mode":"takeOnly","askInstanceName":false}}`)
	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/")
	b.waitFor("Home", `document.documentElement.dataset.conn === 'up' && !!document.getElementById('lock-chip-signin')?.offsetParent && document.fonts.status === 'loaded'`)

	// The controls of the header with their places. Each one takes the press at its middle.
	b.eval(`window.barAt = () => [...document.querySelectorAll('#home-bar a, #home-bar button')].filter((n) => n.getClientRects().length && !n.closest('[hidden]')).map((n) => {
		const r = n.getBoundingClientRect(), hit = n.contains(document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2));
		return [n.id || n.getAttribute('aria-label'), Math.round(r.left), Math.round(r.top), hit].join(' ');
	}).join('; ');
	window.barRest = barAt();
	import('./modal.js').then((m) => { window.modalOpen = m.modalOpen; return true; })`)
	const (
		lockOff = `!!document.querySelector('.sode-lock') && !document.querySelector('.sode-lock.is-on')`
		// Home's keys and Ctrl+E look at these two.
		keysOn = `!modalOpen() && !document.documentElement.dataset.sodeLock`
	)
	few := func(what string, frames float64) {
		t.Helper()
		if frames > 2 {
			t.Errorf("%s: %v frames, want 2 or fewer", what, frames)
		}
	}
	pad := func() {
		t.Helper()
		realClick(b, "#lock-chip-signin")
		b.waitFor("the pad at rest", `document.querySelector('.sode-lock.is-on')?.getAnimations({ subtree: true }).length === 0`)
	}

	pad()
	n, _ := b.motion("the header at rest after Cancel", lockOff, keysOn+` && barAt() === barRest`, func() { realClick(b, ".sode-lock__cancel") })
	few("the header after Cancel", n)

	pad()
	b.padName("Ana")
	b.eval(`document.getElementById('lock-pin').focus(); true`)
	n, _ = b.motion("the page after the PIN", `document.querySelector('.sode-lock__dots').textContent === 'Welcome, Ana'`,
		keysOn+` && !!document.getElementById('lock-chip-more').closest('.sode-bar') && !document.getElementById('lock-chip-more').inert`, func() { b.typePin("1234") })
	few("the page after the PIN", n)
	realKeyMods(b, "e", "KeyE", 69, modCtrl)
	b.waitFor("Ctrl+E right after the PIN opens the Grid", stillGridShown)
	realKey(b, "Escape", "Escape", 27)

	// An Enter by habit after the PIN is not for the page. The next one is.
	b.eval(`window.enters = 0; document.addEventListener('keydown', (e) => e.key === 'Enter' && window.enters++); document.getElementById('lock-chip-more').click(); true`)
	realClick(b, "#lock-chip-signout")
	b.waitFor("signed out", `!!document.getElementById('lock-chip-signin')?.offsetParent`)
	pad()
	b.padName("Ana")
	b.eval(`document.getElementById('lock-pin').focus(); true`)
	b.typePin("1234")
	b.waitFor("the page after a second PIN", lockOff+` && `+keysOn)
	realKey(b, "Enter", "Enter", 13)
	if n := b.eval(`window.enters`).(float64); n != 0 {
		t.Errorf("the page got %v Enter right after the PIN, want 0", n)
	}
	realKey(b, "Enter", "Enter", 13)
	if n := b.eval(`window.enters`).(float64); n != 1 {
		t.Errorf("the page got %v Enter after the dropped one, want 1", n)
	}

	b.eval(`document.getElementById('settings-open').click(); true`)
	b.waitFor("Settings", `document.documentElement.dataset.view === 'settings'`)
	const find = `document.getElementById('settings-find')`
	n, _ = b.motion("a press after a change of the theme", `document.documentElement.dataset.theme === 'light'`,
		`(() => { const r = `+find+`.getBoundingClientRect(); return document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2) === `+find+`; })()`,
		func() { b.eval(`import('./device.js').then((m) => { m.setPref('theme', 'light'); return true; })`) })
	few("a press after a change of the theme", n)

	// A scroll to a place takes 1 s, so that a person can follow it (GLIDE_MS in web/glide.js). A slow machine adds to it.
	const quick, slow = 800, 1800
	b.eval(`window.lastTopic = [...document.querySelectorAll('.sode__toc-topic')].filter((n) => n.offsetParent).at(-1); true`)
	_, ms := b.motion("the last topic of Settings", `window.pressed`, `(() => { const n = document.querySelector('.sode__topic[data-topic="' + lastTopic.dataset.topic + '"]'); return n.getBoundingClientRect().top <= parseFloat(getComputedStyle(n).scrollMarginTop) + 1; })()`, func() {
		b.eval(`window.pressed = true; lastTopic.click(); true`)
	})
	if ms < quick || ms > slow {
		t.Errorf("the last topic of Settings: %.0f ms, want %d to %d", ms, quick, slow)
	}

	b.open(srv.URL + "/panels/" + grid)
	b.waitFor("the grid", gridXp(3, 2)+` !== null && !document.documentElement.dataset.sodeLock`)
	realKey(b, "s", "KeyS", 83)
	b.waitFor("the Find box", `document.activeElement === `+gridFindBox("srcs"))
	_, ms = b.motion("a far name in the Grid", gridFindBox("srcs")+`.value === 'src 2400'`, `!!document.querySelector('.sode-gridpanel__src[data-hit]')`, func() {
		b.call("Input.insertText", map[string]any{"text": "src 2400"})
	})
	if ms < quick || ms > slow {
		t.Errorf("a far name in the Grid: %.0f ms, want %d to %d", ms, quick, slow)
	}
	b.check()
}
