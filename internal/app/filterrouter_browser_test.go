package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

const (
	fltErr     = `(document.querySelector('#flt-dst .bl-note:not([data-slot-off])')?.textContent || '')`
	fltPreview = `document.querySelector('#flt-dst .sode__filters-preview').textContent`
	fltSpots   = `JSON.stringify([...document.querySelectorAll('#filters button, #filters input, #filters select')].filter((x) => x.offsetParent).map((x) => { const r = x.getBoundingClientRect(); return [x.id || x.textContent, r.x, r.y, r.width, r.height].join(' '); }))`
)

func pickFilterRouter(b *tab, uid string) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`(() => { const s = document.getElementById('flt-router'); s.value = %q; s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`, uid))
}

// The Filters dialog has the router of the number terms with two routers. The preview counts on that router, a term that
// needs a router blocks Save, and a pick moves no control.
func TestChromeFilterRouterPick(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t)}, func(c *config.Config) {
		c.Routers[1].NumberOffset = 0
		c.Users[0].Role = config.RoleAdministrator
		c.FilterSets = []config.FilterSet{{ID: "low", Name: "Low", Dst: "DSM"}}
	})
	srv := seamServer(t, a)
	key := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	for _, uid := range uids {
		waitRouterRead(t, a, key, uid, "DSM1")
	}
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	b.open(srv.URL + "/")
	b.waitFor("signed in, with the names", `document.documentElement.dataset.conn === 'up' && !document.documentElement.hasAttribute('data-sode-lock') && document.querySelectorAll('#lvl-pick > button').length > 0`)
	b.eval(`document.querySelector('#patch-view [data-filters]').click(); true`)
	b.waitFor("the dialog with the router select", `!!document.getElementById('flt-router').offsetParent && document.getElementById('flt-router').options.length === 3`)
	b.eval(`(() => { const s = document.getElementById('flt-set'); s.value = 'global:low'; s.dispatchEvent(new Event('change', { bubbles: true })); document.getElementById('flt-code').click(); return true; })()`)
	b.waitFor("the set", `document.querySelector('#flt-dst input')?.value === 'DSM'`)
	b.eval(`(() => { const i = document.querySelector('#flt-dst input'); i.value = '5'; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.waitFor("the error, and Save is off", fltErr+` === 'Number terms need a router.' && document.getElementById('flt-save').disabled`)
	before := b.eval(fltSpots).(string)
	pickFilterRouter(b, uids[1])
	b.waitFor("no error, and Save is on", fltErr+` === '' && !document.getElementById('flt-save').disabled`)
	if after := b.eval(fltSpots).(string); after != before {
		t.Errorf("the pick moved a control:\n%s\n%s", before, after)
	}
	// Router B shows number 5 as 5, so the preview names its item B.5.
	if p := b.eval(fltPreview).(string); !strings.HasPrefix(p, "1 of ") || !strings.Contains(p, "B.5") {
		t.Errorf("preview %q, want the one destination B.5", p)
	}
	pickFilterRouter(b, "")
	b.waitFor("the error again", fltErr+` !== '' && document.getElementById('flt-save').disabled`)
	pickFilterRouter(b, uids[1])
	b.eval(`queueMicrotask(() => document.getElementById('flt-save').click()); true`)
	b.waitFor("saved and closed", `document.getElementById('filters').hidden`)
	if s := a.r().cfg.FilterSets[0]; s.Router != uids[1] || s.Dst != "5" {
		t.Errorf("saved %+v, want router B and 5", s)
	}
	b.check()
}
