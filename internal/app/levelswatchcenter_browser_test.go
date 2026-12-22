package app

import (
	"math"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// textBoxJS defines textBox(n), the box of the text inside n, not of n itself.
const textBoxJS = `const textBox = (n) => { const rg = document.createRange(); rg.selectNodeContents(n); return rg.getBoundingClientRect(); };`

// The number of a level swatch sits in the middle of the square both ways and is bold. The check looks at the main
// page picks, the History Levels column, the take preview table and the Settings router chips. The preview table is in
// the Confirm and in the Save as preset dialog. The stripe of an off swatch is behind the number and does not push it up. A preview
// swatch is the one swatch size, and neither dialog draws a key cap in its body.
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

	// The preview table of the take Confirm and of the Save dialog, for the same boxes.
	popTyped(b, "src", "CAM 2")
	popTyped(b, "dst", "DSM 1")
	oneSize := func(where, sel string) {
		t.Helper()
		want := b.tokenPx(sel, "--sode-level-size")
		sides := b.eval(`[...document.querySelectorAll('` + sel + `')].map((s) => { const r = s.getBoundingClientRect(); return [r.width, r.height]; })`).([]any)
		if len(sides) == 0 {
			t.Fatalf("%s: no preview swatch", where)
		}
		for _, x := range sides {
			wh := x.([]any)
			if w, h := wh[0].(float64), wh[1].(float64); math.Abs(h-want) > 0.5 || w < want-0.5 {
				t.Errorf("%s: a preview swatch is %.1f x %.1f px, want the one size (%.1f px)", where, w, h, want)
				break
			}
		}
	}
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the confirm opens", `!document.getElementById('confirm').hidden`)
	b.waitFor("Confirm preview swatches centered", probe(`#confirm-body .sode-preview__levels .sode-level`))
	oneSize("Confirm", `#confirm-body .sode-preview__levels .sode-level`)
	if capped := b.eval(`!!document.querySelector('#confirm-body kbd, #confirm-body .sode__key')`).(bool); capped {
		t.Error("the Confirm body draws a key cap")
	}
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	b.waitFor("the confirm closes", `document.getElementById('confirm').hidden`)
	b.waitFor("Save as preset is on", `!document.getElementById('save-preset').disabled`)
	b.eval(`document.getElementById('save-preset').click(); true`)
	b.waitFor("Save dialog preview swatches centered", probe(`#preset-save .sode-preview__levels .sode-level`))
	oneSize("Save dialog", `#preset-save .sode-preview__levels .sode-level`)
	if capped := b.eval(`!!document.querySelector('#preset-save kbd, #preset-save .sode__key')`).(bool); capped {
		t.Error("the Save dialog draws a key cap")
	}
	b.eval(`document.getElementById('preset-save-cancel').click(); true`)
	b.waitFor("the Save dialog closes", `!document.getElementById('preset-save')`)
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("router level chips centered", probe(`#router-chips .sode-level`))
	b.check()
}
