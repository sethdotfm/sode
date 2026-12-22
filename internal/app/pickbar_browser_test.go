package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

const longPreset = "Studio A gallery monitors backup" // 32 characters, the most a name can have

// The pick bar uses the width of the page: the title and its status start at the content's left edge. The controls
// end at its right edge. Text of any length keeps the controls in place and in view.
func TestChromePickBarLayout(t *testing.T) {
	b := startBrowser(t)
	b.leave.Store(true)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		for i, name := range []string{"New preset", longPreset} {
			c.Presets = append(c.Presets, config.Preset{ID: fmt.Sprint("p", i), Name: name, Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}})
		}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	for d := 1; d <= 6; d++ {
		if rec := apiPost(a, "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":%d,"dst":%d,"levels":[1]}]}`, d+3, d), nil); rec.Code != 200 {
			t.Fatalf("take %d: %d %s", d, rec.Code, rec.Body)
		}
	}
	p := stillPage{tab: b, url: srv.URL}
	p.home(false)
	p.click("#settings-open")
	signInSettings(b)

	// The controls that show, in order, are whole, in one line and in the window.
	const controls = `(() => { const r = [...document.querySelectorAll('.sode__pickbar-controls > *')].filter((x) => x.getClientRects().length).map((x) => x.getBoundingClientRect());
		return r.map((x) => Math.round(x.left) + ',' + Math.round(x.top) + ',' + Math.round(x.width)).join(' '); })()`
	const whole = `(() => { const bar = document.querySelector('.sode__pickbar'), c = [...bar.querySelectorAll('.sode__pickbar-controls > *')].filter((x) => x.getClientRects().length).map((x) => x.getBoundingClientRect());
		const s = bar.querySelector('.sode__pickbar-status').getBoundingClientRect(), box = bar.getBoundingClientRect();
		return bar.scrollWidth <= bar.clientWidth && document.documentElement.scrollWidth <= innerWidth && s.right <= innerWidth && s.bottom <= box.bottom + 1 &&
			c.every((x, i) => x.left >= 0 && x.right <= innerWidth && x.bottom <= box.bottom && (!i || x.left >= c[i - 1].right || x.top > c[i - 1].top)); })()`
	const edges = `(() => { const page = document.getElementById('patch-view').getBoundingClientRect(), t = document.querySelector('.sode__pickbar-title').getBoundingClientRect();
		const last = [...document.querySelectorAll('.sode__pickbar-controls > *')].filter((x) => x.getClientRects().length).at(-1).getBoundingClientRect();
		return Math.abs(t.left - page.left) <= 1 && Math.abs(last.right - page.right) <= 1; })()`

	open := func(phone bool, w, h int, scale, name, item string) {
		p.home(phone)
		if !phone {
			sizeTo(b, w, h)
		}
		setComposerPrefs(b, "2", scale)
		b.eval(fmt.Sprintf(`import('/presetdialog.js').then((m) => { m.openPresets('global', %q); return true; })`, name))
		b.waitFor("the Presets dialog", `!!document.getElementById('presets-name').offsetParent`)
		p.click("#presets-add")
		p.click(fmt.Sprintf(`#presets [data-item="%s"]`, item))
		p.wait(".sode__pickbar")
		settle(b)
	}
	for _, c := range []struct {
		w     int
		scale string
	}{{1000, "100"}, {1000, "130"}, {1440, "100"}, {2000, "100"}, {2000, "130"}, {375, "100"}, {375, "130"}} {
		for _, name := range []string{"New preset", longPreset} {
			for _, mode := range []string{"boxes", "history"} {
				phone := c.w < 500
				what := fmt.Sprintf("%s-%d-%s-%d", mode, c.w, c.scale, len(name))
				open(phone, c.w, 900, c.scale, name, mode)
				b.waitFor(what+": the bar is whole", whole)
				if !phone {
					b.waitFor(what+": the bar uses the content's width", edges)
				}
				b.shot(what + "-before")
				was := b.eval(controls)
				if mode == "boxes" {
					b.eval(`import('/presetadd.js').then((m) => { m.presetAdd.say('Added 128 rows. 12 are already in the preset.'); return true; })`)
				} else {
					list := "#history"
					if phone {
						list = ".sode-m"
					}
					b.waitFor(what+": check boxes", fmt.Sprintf(`document.querySelectorAll('%s .sode__pickbox').length > 1`, list))
					b.eval(fmt.Sprintf(`document.querySelectorAll('%s .sode__pickbox').forEach((x, i) => i < 4 && document.querySelectorAll('%s .sode__pickbox')[i].click()); true`, list, list))
				}
				b.waitFor(what+": the note", `document.querySelector('.sode__pickbar-note').textContent !== '' && !/^0 /.test(document.querySelector('.sode__pickbar-note').textContent)`)
				settle(b)
				if now := b.eval(controls); now != was {
					t.Errorf("%s: the controls moved from %v to %v", what, was, now)
				}
				b.waitFor(what+": the bar is still whole", whole)
				b.shot(what)
				if name == "New preset" && c.scale == "100" && !phone {
					b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "light"}}})
					settle(b)
					b.shot(what + "-light")
					b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "dark"}}})
				}
			}
		}
	}
	b.check()
}
