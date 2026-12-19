package app

import (
	"context"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// The wizard at 1920x1080. The fields keep a readable width, the sections have one rhythm, and Router salvo moves no
// button. The controls show the kit's own focus ring.
func TestChromeSetupWizardWidths(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	t.Setenv("SODE_ROUTER", sim) // for the Filled from hint under Address
	a := setupApp(t, func(c *config.Config) { c.Routers[0].Address = sim })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	type_ := func(id, text string) {
		b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + text + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	}
	next := `document.getElementById('setup-next')`
	width := func(id string) float64 { return b.boxes("#" + id)[0].Right - b.boxes("#" + id)[0].Left }
	near := func(x, y float64) bool { return x-y <= layoutTol && y-x <= layoutTol }

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Welcome", `document.getElementById('setup-title')?.textContent === 'Set up Sode'`)

	// One field width: half of a 48rem column, for the Router step's fields.
	half := (b.tokenPx("#setup-body", "48rem") - b.tokenPx("#setup-body", "--bl-space-6")) / 2
	if w := b.boxes("#setup-body .sode-setup__row--3")[0]; w.Right-w.Left > b.tokenPx("#setup-body", "48rem")+layoutTol {
		t.Errorf("the first user's row is %.1f px wide, want 48rem at most", w.Right-w.Left)
	}

	// Keyboard focus shows the kit's ring (3px accent, 2px out) on the step chip itself.
	ring := func(what, sel string) {
		b.waitFor(what, `(() => {
			const n = document.querySelector('`+sel+`');
			n.focus();
			const s = getComputedStyle(n);
			return n.matches(':focus-visible') && s.outlineStyle === 'solid' && s.outlineWidth === '3px' && s.outlineOffset === '2px'
				&& s.opacity === '1';
		})()`)
	}

	type_("setup-name", "Ada")
	type_("setup-pin", "2468")
	type_("setup-pin2", "2468")
	b.waitFor("Next", `!`+next+`.disabled`)
	b.eval(next + `.click(); true`)
	b.waitFor("Router", `/^Connected/.test(document.getElementById('setup-router-status')?.textContent || '')`)
	ring("a step chip shows the kit's ring", `#setup-steps [data-go]`)

	for _, id := range []string{"setup-routerTitle", "setup-router", "setup-levels"} {
		if w := width(id); !near(w, half) {
			t.Errorf("%s is %.1f px wide, want %.1f", id, w, half)
		}
	}
	b.gapY("Router: sections 24px apart", "--bl-space-9", "#setup-body > .sode-setup__section")
	// The status line is the Address field's last line, under its hint at the field's own gap.
	b.gapY("the status under the Address hint", "--bl-space-2", "#setup-router ~ .sode__hint", "#setup-router-status")

	// Router salvo adds its group under the choice. The button that the user pressed stays under the pointer.
	btn := func() string {
		x := b.boxes(`label[for="setup-fireMode-native"]`)[0]
		return strconv.FormatFloat(x.Top, 'f', 1, 64) + "," + strconv.FormatFloat(x.Left, 'f', 1, 64)
	}
	before := btn()
	b.eval(`document.getElementById('setup-fireMode-native').click(); true`)
	b.waitFor("Router salvo group", `!!document.getElementById('setup-group')`)
	if after := btn(); after != before {
		t.Errorf("Router salvo moved its button from %s to %s", before, after)
	}
	b.waitFor("the group is under the choice, with its rule as a hint", `(() => {
		const g = document.getElementById('setup-group').getBoundingClientRect();
		const c = document.querySelector('label[for="setup-fireMode-native"]').getBoundingClientRect();
		const f = document.getElementById('setup-group').closest('.sode__field');
		return g.top > c.bottom && f.querySelector('.sode__hint')?.textContent === 'Use a group that nothing else on the router uses.'
			&& !f.querySelector('label').closest('[data-sode-tip]');
	})()`)
	b.eval(`document.getElementById('setup-fireMode-sequential').click(); true`)
	b.eval(next + `.click(); true`)
	b.waitFor("Access", next+`.textContent === 'Finish'`)
	if w := b.boxes(".sode-setup__sheet")[0]; w.Right-w.Left > b.tokenPx("#setup-body", "64rem")+layoutTol {
		t.Errorf("the Access table is %.1f px wide, want 64rem at most", w.Right-w.Left)
	}
	b.check()
}
