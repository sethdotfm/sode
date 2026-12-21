package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The number of a level swatch sits in the middle of the square both ways and is bold. The stripe of an off swatch
// is behind the number and does not push it up.
func TestChromeLevelSwatchNumberCentered(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	probe := func(sel string) string {
		return `(() => {
			const sw = [...document.querySelectorAll('` + sel + `')].filter((s) => s.offsetParent);
			if (!sw.length) return false;
			for (const s of sw) {
				const n = s.querySelector('.sode-level__num');
				if (!n || !n.offsetParent) continue;
				const rg = document.createRange();
				rg.selectNodeContents(n);
				const t = rg.getBoundingClientRect(), r = s.getBoundingClientRect();
				const dx = (t.left + t.right) / 2 - (r.left + r.right) / 2;
				const dy = (t.top + t.bottom) / 2 - (r.top + r.bottom) / 2;
				if (Math.abs(dx) > 1 || Math.abs(dy) > 1) throw new Error('number off center by ' + dx.toFixed(1) + ', ' + dy.toFixed(1) + ' in ' + s.className);
				if (parseInt(getComputedStyle(n).fontWeight, 10) < 600) throw new Error('number not bold: ' + getComputedStyle(n).fontWeight);
			}
			return true;
		})()`
	}

	b.open(srv.URL + "/")
	b.waitFor("main page level picks centered", probe(`#lvl-pick > .sode-level`))
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("router level chips centered", probe(`#router-chips .sode-level`))
	b.check()
}
