package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// textBoxJS defines textBox(n), the box of the text inside n, not of n itself.
const textBoxJS = `const textBox = (n) => { const rg = document.createRange(); rg.selectNodeContents(n); return rg.getBoundingClientRect(); };`

// The number of a level swatch sits in the middle of the square both ways and is bold. The check looks at the main
// page picks, the History Levels column and the Settings router chips. The stripe of an off swatch is behind the number and does not
// push it up.
func TestChromeLevelSwatchNumberCentered(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	if rec := apiPost(a, "/api/v1/takes", ana, `{"routes":[{"src":5,"dst":3,"levels":[1,2,12]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	probe := func(sel string) string {
		return `(() => {
			` + textBoxJS + `
			const sw = [...document.querySelectorAll('` + sel + `')].filter((s) => s.offsetParent);
			if (!sw.length) return false;
			for (const s of sw) {
				const n = s.querySelector('.sode-level__num');
				if (!n || !n.offsetParent) continue;
				const t = textBox(n), r = s.getBoundingClientRect();
				const dx = (t.left + t.right) / 2 - (r.left + r.right) / 2;
				const dy = (t.top + t.bottom) / 2 - (r.top + r.bottom) / 2;
				if (Math.abs(dx) > 1 || Math.abs(dy) > 1) throw new Error('number ' + n.textContent + ' off center by ' + dx.toFixed(1) + ', ' + dy.toFixed(1) + ' in ' + s.className);
				if (parseInt(getComputedStyle(n).fontWeight, 10) < 600) throw new Error('number not bold: ' + getComputedStyle(n).fontWeight);
			}
			return true;
		})()`
	}

	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/")
	b.waitFor("main page level picks centered", probe(`#lvl-pick > .sode-level`))
	b.waitFor("History level swatches centered", probe(`#history .sode__hist-bar .sode-level`))
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("router level chips centered", probe(`#router-chips .sode-level`))
	b.check()
}
