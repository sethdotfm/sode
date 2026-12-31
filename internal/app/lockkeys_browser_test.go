package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// No key of the page acts under the Lock, a sign-in pad or a Step in pad, and the browser keeps its own keys.
func TestChromeLockKeepsKeysFromThePage(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Users = append(c.Users, mkUser(t, "Bo", "567890"))
	})
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.waitFor("Home", `document.documentElement.dataset.conn === 'up' && !!document.getElementById('lock-chip-signin')?.offsetParent`)
	// __page: the keys that got past the Lock. __kept: the keys that the page took from the browser.
	b.eval(`(() => {
		window.__page = [];
		window.__kept = [];
		const name = (e) => [e.ctrlKey && 'ctrl', e.altKey && 'alt', e.metaKey && 'meta', e.shiftKey && 'shift', e.key].filter(Boolean).join('+');
		document.addEventListener('keydown', (e) => window.__page.push(name(e)), true);
		addEventListener('keydown', (e) => setTimeout(() => e.defaultPrevented && window.__kept.push(name(e))), true);
		return true;
	})()`)

	look := `[document.documentElement.dataset.view, document.documentElement.dataset.theme, document.querySelector('.sode-lock').classList.contains('is-on'), document.activeElement?.id || document.activeElement?.className].join()`
	keys := func(where string, plain ...string) {
		t.Helper()
		was := b.eval(look)
		b.eval(`new Promise((r) => setTimeout(() => { window.__page = []; window.__kept = []; r(true); }, 50))`)
		for _, k := range []struct {
			key, code string
			vk, mods  int
		}{
			{",", "Comma", 188, modCtrl},
			{"P", "KeyP", 80, modCtrl | modShift},
			{"L", "KeyL", 76, modCtrl | modShift},
			{"g", "KeyG", 71, modCtrl},
			{"g", "KeyG", 71, modMeta},
			{"z", "KeyZ", 90, modCtrl},
			{"T", "KeyT", 84, modAlt | modShift},
			{"H", "KeyH", 72, modAlt | modShift},
			{"c", "KeyC", 67, modCtrl},
		} {
			realKeyMods(b, k.key, k.code, k.vk, k.mods)
		}
		for _, k := range plain {
			realKey(b, k, k, map[string]int{"Escape": 27, "ArrowDown": 40}[k])
		}
		b.eval(`new Promise((r) => setTimeout(() => r(true), 50))`)
		if got := b.eval(`window.__page.join(' ')`); got != "" {
			t.Errorf("%s: the page got the keys %v", where, got)
		}
		if got := b.eval(`window.__kept.filter((k) => k.includes('+')).join(' ')`); got != "" {
			t.Errorf("%s: the browser did not get %v", where, got)
		}
		if now := b.eval(look); now != was {
			t.Errorf("%s: view, theme, Lock and focus are %v, were %v", where, now, was)
		}
	}
	const on = `document.querySelector('.sode-lock').classList.contains('is-on')`

	realKeyMods(b, "l", "KeyL", 76, modCtrl)
	b.waitFor("the Lock with a letter", on+` && !!document.querySelector('.sode__letter-go')?.offsetParent`)
	keys("the Dismiss letter")
	b.eval(`[...document.querySelectorAll('.sode-lock button')].find((n) => n.textContent === 'Sign in as…').click(); true`)
	b.waitFor("the Name box", `document.activeElement?.id === 'lock-name'`)
	keys("the Name box", "ArrowDown")
	signInOnPad(b)
	b.waitFor("signed in", `!document.documentElement.dataset.sodeLock`)

	b.eval(`import('./core.js').then((m) => { m.emit('stepInOpen'); return true; })`)
	b.waitFor("the Step in pad", on+` && document.activeElement?.id === 'lock-name'`)
	keys("the Step in pad", "ArrowDown")
	b.eval(`document.querySelector('.sode-lock__cancel').click(); true`)
	b.waitFor("Step in canceled", `!document.documentElement.dataset.sodeLock`)

	realKeyMods(b, "l", "KeyL", 76, modCtrl)
	b.waitFor("the held Lock", on+` && document.activeElement?.id === 'lock-pin'`)
	keys("the PIN pad", "Escape", "ArrowDown")
	b.typePin("1234")
	b.waitFor("the PIN ends the Lock", `!document.documentElement.dataset.sodeLock`)
	realKeyMods(b, ",", "Comma", 188, modCtrl)
	b.waitFor("the page has its keys again", `document.documentElement.dataset.view === 'settings'`)
	b.check()
}
