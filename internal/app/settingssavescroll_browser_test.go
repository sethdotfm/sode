package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// A Save, its Review and its PIN recheck leave Settings where a person scrolled it.
func TestChromeButtonsStayInPlaceSettingsSave(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("Manage users shown", `!!document.getElementById('users-manage')?.offsetParent`)
	const top = `Math.round(document.getElementById('users-manage').getBoundingClientRect().top)`
	b.eval(`document.getElementById('users-manage').scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
	was := b.eval(top)
	b.eval(`document.getElementById('cfg-pin-waits').click(); true`)
	b.eval(`(() => { const s = document.getElementById('settings-save'); s.focus({ preventScroll: true }); s.click(); return true; })()`)
	b.waitFor("the review", `!!document.getElementById('review-save')?.offsetParent`)
	b.eval(`document.getElementById('review-save').click(); true`)
	b.waitFor("PIN recheck asked", `!!document.getElementById('recheck-pin')?.offsetParent`)
	b.eval(`document.getElementById('recheck-pin').value = '1234'; document.getElementById('recheck-go').click(); true`)
	b.waitFor("saved", `/^Saved/.test(document.getElementById('settings-path').textContent)`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 400))`)
	if got := b.eval(top); got != was {
		t.Errorf("Manage users was at %v and is at %v after the save", was, got)
	}
	b.check()
}
