package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// The kit's window state on the window frame (windowstate.js). Unsaved Settings are bl-state-commit with "Unsaved
// changes" and an amber Save. A Save takes the commit frame off. It shows bl-state-busy with "Saving…" until the
// server answers. Then no frame shows.
func TestChromeSettingsWindowState(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("Confirm lockout shown", `!!document.getElementById('cfg-lockout')?.offsetParent`)

	// state is the frame's state classes, the Save's look and the save bar's words.
	const state = `(() => {
		const f = document.querySelector('.sode__frame');
		const s = [...f.classList].filter((c) => c.startsWith('bl-state-')).join(',') || 'none';
		const save = document.getElementById('settings-save');
		const look = save.classList.contains('bl-btn--commit') ? 'commit' : save.classList.contains('sode-btn--primary') ? 'primary' : 'other';
		return s + ' | ' + look + ' | ' + document.getElementById('settings-path').textContent;
	})()`
	b.waitFor("clean Settings: no frame, the main action Save", state+`.startsWith('none | primary | ')`)
	b.waitFor("the save bar is the kit's", `!!document.querySelector('.bl-savebar > .bl-savebar__row > #settings-save')`)

	b.eval(`(() => { const f = document.getElementById('cfg-lockout'); f.value = '900'; f.dispatchEvent(new Event('input', { bubbles: true })); f.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`)
	b.waitFor("an edit: the commit frame, an amber Save and the words", state+` === 'bl-state-commit | commit | Unsaved changes'`)
	b.waitFor("the commit frame is the kit's commit outline over the window", `(() => {
		const f = document.querySelector('.sode__frame');
		const p = document.createElement('i'); p.style.color = 'var(--bl-commit)'; document.body.append(p);
		const want = getComputedStyle(p).color; p.remove();
		const s = getComputedStyle(f), r = f.getBoundingClientRect();
		return s.outlineColor === want && parseFloat(s.outlineWidth) > 0 && s.position === 'fixed' && r.width === innerWidth && r.height === innerHeight;
	})()`)

	// Record each frame change with the words beside it, so the short busy state is seen however fast the answer comes.
	b.eval(`(() => {
		window.seen = [];
		const f = document.querySelector('.sode__frame');
		new MutationObserver(() => seen.push(` + state + `)).observe(f, { attributes: true, attributeFilter: ['class'] });
		return true;
	})()`)
	b.eval(`document.getElementById('settings-save').click(); true`)
	b.waitFor("review of one", `document.getElementById('review')?.offsetParent && document.getElementById('review-save').textContent === 'Save 1 change'`)
	b.eval(`document.getElementById('review-save').click(); true`)
	b.waitFor("saved: no frame", state+`.startsWith('none | primary | ') && !document.getElementById('settings-path').textContent.includes('Unsaved')`)
	b.waitFor("the Save showed busy with its words, and no commit frame", `seen.includes('bl-state-busy | commit | Saving…')`)
	if got := a.r().cfg.ConfirmLockoutMs; got != 900 {
		t.Fatalf("lockout %d after the save, want 900", got)
	}

	// Closed Settings frames nothing, even with edits left.
	b.eval(`(() => { const f = document.getElementById('cfg-lockout'); f.value = '800'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.waitFor("edited again", state+`.startsWith('bl-state-commit')`)
	b.eval(`document.getElementById('settings-exit').click(); true`)
	b.eval(`document.getElementById('settings-exit').click(); true`)
	b.waitFor("Settings closed with no frame", `document.documentElement.dataset.view !== 'settings' && document.querySelector('.sode__frame').className === 'sode__frame'`)
	b.check()
}
