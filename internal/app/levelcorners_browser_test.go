package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// levelCorners checks each block of level swatches that sel finds. A square's corner is round when no square is beside it,
// and none is over or under it there. Each other corner is square. It gives "ok: <blocks>" or what is wrong.
const levelCorners = `((sel) => {
	const bad = [];
	const blocks = [...document.querySelectorAll(sel)].filter((b) => b.getClientRects().length);
	for (const b of blocks) {
		const kids = [...b.children], at = kids.map((n) => n.getBoundingClientRect());
		const near = (x, y) => at.some((r) => x > r.left && x < r.right && y > r.top && y < r.bottom);
		kids.forEach((n, i) => {
			const r = at[i], s = getComputedStyle(n), far = 8;
			for (const [name, x, dx, y, dy] of [['TopLeft', r.left, 1, r.top, 1], ['TopRight', r.right, -1, r.top, 1], ['BottomLeft', r.left, 1, r.bottom, -1], ['BottomRight', r.right, -1, r.bottom, -1]]) {
				const free = !near(x - dx * far, y + dy * 3) && !near(x + dx * 3, y - dy * far);
				const got = s['border' + name + 'Radius'];
				if (got !== (free ? '8px' : '0px')) bad.push((b.id || b.className) + ' ' + (i + 1) + ' of ' + kids.length + ' ' + name + ' ' + got);
			}
		});
	}
	return bad.length ? bad.join('; ') : 'ok: ' + blocks.length;
})`

// The level block of the main page has four round corners, whatever its number of levels and however it wraps.
// A router with one level has no picks: its strips are words.
func TestChromeLevelCorners(t *testing.T) {
	b := startBrowser(t)
	for _, n := range []int{17, 5, 8, 16} {
		sim := startSim(t, fmt.Sprintf("SIM_LEVELS=%d", n))
		a := simApp(t, sim, func(c *config.Config) {
			c.Users[0].Role = config.RoleAdministrator
			c.Routers[0].Levels = n
		})
		srv := seamServer(t, a)
		waitNamesAndTally(t, a, userKey(t, a, "Ana"))
		check := func(at, sel string, blocks int) {
			b.t.Helper()
			want := fmt.Sprintf("ok: %d", blocks)
			b.waitFor(at, `(globalThis.sodeCorners = `+levelCorners+`(`+fmt.Sprintf("%q", sel)+`)) === '`+want+`' || !(globalThis.sodeCornersAt ??= performance.now()) || performance.now() - globalThis.sodeCornersAt > 5000`)
			if got := b.eval(`(() => { delete globalThis.sodeCornersAt; return globalThis.sodeCorners; })()`); got != want {
				t.Errorf("%d levels, %s: %v, want %s", n, at, got, want)
			}
		}
		view := func(w, h int, phone bool, density, scale string) string {
			b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 2, "mobile": phone})
			b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": phone, "maxTouchPoints": 5})
			b.open(srv.URL + "/")
			b.eval(fmt.Sprintf(`localStorage.setItem('sode-density', '%s'); localStorage.setItem('sode-scale', '%s'); true`, density, scale))
			b.open(srv.URL + "/")
			return fmt.Sprintf("%dx%d phone %v density %s scale %s", w, h, phone, density, scale)
		}
		for _, c := range []struct {
			w              int
			density, scale string
		}{{1440, "2", "100"}, {1440, "1", "100"}, {1440, "3", "100"}, {1440, "2", "150"}, {390, "2", "100"}, {320, "2", "150"}} {
			if n != 17 && (c.density != "2" || c.scale != "100") {
				continue
			}
			at := view(c.w, 1000, false, c.density, c.scale)
			b.waitFor("the page at "+at, fmt.Sprintf(`document.querySelectorAll('#lvl-pick > button').length === %d && document.fonts.status === 'loaded'`, n))
			popTyped(b, "src", "CAM 1")
			popTyped(b, "dst", "DSM1")
			b.eval(`document.getElementById('lvl').focus(); true`)
			b.call("Input.insertText", map[string]any{"text": "1"})
			b.waitFor("the strip under Destination at "+at, `!!document.querySelector('#dst-under .sode__bar')`)
			check("the picks at "+at, "#lvl-pick", 1)
			strips := int(b.eval(`document.querySelectorAll('#src-under .sode__bar, #dst-under .sode__bar').length`).(float64))
			check("the strips at "+at, "#src-under .sode__bar:not(.sode__bar--all), #dst-under .sode__bar:not(.sode__bar--all)", strips)
			b.eval(`document.getElementById('lvl-pick').scrollIntoView({ block: 'center' }); true`)
			if c.w == 1440 && n != 17 {
				b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "dark"}}})
			}
			b.shot(fmt.Sprintf("%d-%d-d%s-s%s", n, c.w, c.density, c.scale))
		}
		b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{}})
		for _, c := range []struct {
			w     int
			scale string
		}{{390, "100"}, {320, "150"}} {
			if n != 17 && c.scale != "100" {
				continue
			}
			at := view(c.w, 800, true, "2", c.scale)
			b.waitFor("the phone at "+at, `document.documentElement.dataset.layout === 'phone' && document.getElementById('m-ws-dot').dataset.state === 'ok'`)
			b.eval(`document.querySelector('#m-picker').hidden = false; true`)
			b.waitFor("the phone picks at "+at, fmt.Sprintf(`document.querySelectorAll('#m-picks > button').length === %d`, n))
			check("the phone picks at "+at, "#m-picks", 1)
			b.shot(fmt.Sprintf("%d-phone-%d-s%s", n, c.w, c.scale))
		}
	}
	b.check()
}
