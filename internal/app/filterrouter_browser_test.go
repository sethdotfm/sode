package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

const (
	fltErr     = `(document.querySelector('#flt-src .bl-note:not([data-slot-off])')?.textContent || '')`
	fltPreview = `document.querySelector('#flt-src .sode__filters-preview').textContent`
	fltSpots   = `JSON.stringify([...document.querySelectorAll('#filters button, #filters input, #filters select')].filter((x) => x.offsetParent).map((x) => { const r = x.getBoundingClientRect(); return [x.id || x.textContent, r.x, r.y, r.width, r.height].join(' '); }))`
)

func pickFilterRouter(b *tab, uid string) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`(() => { const s = document.getElementById('flt-router'); s.value = %q; s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`, uid))
}

// The Filters dialog has the router of the number terms with two routers. The preview counts on that router, a term that
// needs a router blocks Save, and a pick moves no control. The error is in Sources, so Destinations is below its note.
func TestChromeFilterRouterPick(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t)}, func(c *config.Config) {
		c.Routers[1].NumberOffset = 0
		c.Users[0].Role = config.RoleAdministrator
		c.FilterSets = []config.FilterSet{{ID: "low", Name: "Low", Src: "CAM"}}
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
	b.waitFor("the set", `document.querySelector('#flt-src input')?.value === 'CAM'`)
	b.eval(`(() => { const i = document.querySelector('#flt-src input'); i.value = '5'; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.waitFor("the error, and Save is off", fltErr+` === 'Number terms need a router.' && document.getElementById('flt-save').disabled`)
	before := b.eval(fltSpots).(string)
	pickFilterRouter(b, uids[1])
	b.waitFor("no error, and Save is on", fltErr+` === '' && !document.getElementById('flt-save').disabled`)
	if after := b.eval(fltSpots).(string); after != before {
		t.Errorf("the pick moved a control:\n%s\n%s", before, after)
	}
	// Router B shows number 5 as 5, so the preview names its item B.5.
	if p := b.eval(fltPreview).(string); !strings.HasPrefix(p, "1 of ") || !strings.Contains(p, "B.5") {
		t.Errorf("preview %q, want the one source B.5", p)
	}
	pickFilterRouter(b, "")
	b.waitFor("the error again", fltErr+` !== '' && document.getElementById('flt-save').disabled`)
	pickFilterRouter(b, uids[1])
	b.eval(`queueMicrotask(() => document.getElementById('flt-save').click()); true`)
	b.waitFor("saved and closed", `document.getElementById('filters').hidden`)
	if s := a.r().cfg.FilterSets[0]; s.Router != uids[1] || s.Src != "5" {
		t.Errorf("saved %+v, want router B and 5", s)
	}
	b.check()
}

// The note says when the storage of This browser did not take a filter set: after a rename, a move and a copy.
func TestChromeFiltersSaveNeedsStorage(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.GuestRole = config.RoleTrusted
		c.FilterSets = []config.FilterSet{{ID: "s1", Name: "Cams", Src: "CAM", Sode: true, Ext: true}}
	})
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.waitFor("the page", `document.readyState === 'complete' && localStorage.getItem('sode-format') === '2'`)
	b.eval(`localStorage.setItem('sode-filter-sets', JSON.stringify([{ id: 'l1', name: 'Mine', f: { src: 'MV', dst: '', sode: true, ext: true, hidden: false } }])); true`)
	b.open(srv.URL + "/?seeded")
	b.waitFor("the page", `document.documentElement.dataset.conn === 'up'`)
	b.eval(`document.querySelector('#patch-view [data-filters]').click(); true`)
	b.waitFor("the dialog", `!!document.getElementById('flt-set').offsetParent`)
	set := func(id, value, event string) string {
		return fmt.Sprintf(`(() => { const s = document.getElementById(%q); s.value = %q; s.dispatchEvent(new Event(%q, { bubbles: true })); })();`, id, value, event)
	}
	const told = `document.getElementById('flt-set-note').textContent.includes('full or blocked') && !document.getElementById('filters').hidden`
	for _, c := range []struct{ name, js, after string }{
		{"a rename", set("flt-set", "local:l1", "change") + set("flt-set-cur", "Mine 2", "input") + `document.getElementById('flt-save').click();`, `document.getElementById('flt-set-cur').value === 'Mine 2'`},
		{"a move from Everyone", set("flt-set", "global:s1", "change") + set("flt-set-cur-scope", "local", "change") + `document.getElementById('flt-save').click();`, `document.getElementById('flt-set-cur-scope').value === 'local'`},
		{"a copy", set("flt-set", "global:s1", "change") + `document.getElementById('flt-set-saveas').click();` + set("flt-set-name", "Copy", "input") + `document.getElementById('flt-set-name-ok').click();`, `!document.getElementById('flt-set-name-row').hasAttribute('data-slot-off')`},
	} {
		failStorage(b, "sode-filter-sets")
		b.eval(c.js + ` true`)
		b.waitFor(c.name+" is told and keeps the edit", told+` && `+c.after)
		failStorage(b, "")
	}
	if n := len(a.r().cfg.FilterSets); n != 1 {
		t.Errorf("Everyone has %d filter sets, want 1", n)
	}
	if got := b.eval(`JSON.parse(localStorage.getItem('sode-filter-sets')).map((s) => s.name).join()`); got != "Mine" {
		t.Errorf("This browser has %v, want Mine", got)
	}
	b.check()
}
