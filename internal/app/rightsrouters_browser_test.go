package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The Rights editors with two routers: Manage users > Rights and the Access tab of the panel editor. Bo has an old list
// that names items of router A only. Each router has its own box, a change to one changes nothing of the other, and no
// control moves.
func TestChromeButtonsStayInPlaceRights(t *testing.T) {
	b := startBrowser(t)
	b.leave.Store(true)
	ua, ub := "aa11", "bb22"
	a, _ := twoNamedRouters(t, b, func(c *config.Config) {
		c.Routers[0].UID, c.Routers[1].UID = ua, ub
		bo := mkUser(t, "Bo", "4321")
		bo.Role, bo.Rights = config.RoleStandard, config.Rights{Sources: refsOn(ua, 0, 1, 2)}
		c.Users = append(c.Users, bo)
	})
	stillWindow(b)
	p := stillPage{tab: b}
	boRights := func() config.Rights { u, _ := a.r().cfg.FindUserByName("Bo"); return u.Rights }
	field := func(uid string) string { return fmt.Sprintf(`#rights-sources-mode-%s`, uid) }
	text := func(uid string) string {
		return fmt.Sprintf(`document.querySelector('%s').closest('.sode__rights-list').querySelector('input')`, field(uid))
	}
	setMode := func(uid, v string) string {
		return fmt.Sprintf(`(() => { const s = document.querySelector('%s'); s.value = '%s'; s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`, field(uid), v)
	}
	open := func() {
		t.Helper()
		b.waitFor("Manage users shown", `!!document.getElementById('users-manage')?.offsetParent`)
		p.click("#users-manage")
		b.waitFor("Bo's row", `[...document.querySelectorAll('.sode__users-dlg input[data-field="name"]')].some((i) => i.offsetParent && i.value === 'Bo')`)
		b.eval(`[...[...document.querySelectorAll('.sode__users-dlg .sode__users-row')].find((r) => r.querySelector('input[data-field="name"]').value === 'Bo').querySelectorAll('button')].find((x) => x.textContent === 'Edit rights').click(); true`)
		b.waitFor("Bo's Rights", fmt.Sprintf(`!!document.querySelector('%s')?.offsetParent`, field(ub)))
	}
	save := func() {
		t.Helper()
		b.eval(`[...document.querySelectorAll('.sode__users-dlg .bl-modal__footer button')].find((x) => x.textContent === 'Close').click(); true`)
		p.click("#settings-save")
		b.waitFor("the review", `!!document.getElementById('review-save')?.offsetParent`)
		p.click("#review-save")
		b.waitFor("the save is done", `(() => {
			const pin = document.getElementById('recheck-pin');
			if (pin?.offsetParent && !pin.value) { pin.value = '1234'; document.getElementById('recheck-go').click(); }
			return !document.getElementById('review')?.offsetParent && !document.getElementById('settings-path').textContent.includes('Unsaved changes');
		})()`)
	}

	// The line about a router added later that shows. later waits for it, and the still checks prove its room.
	later := func(root, want string) {
		t.Helper()
		b.waitFor(root+": "+want, fmt.Sprintf(`[...document.querySelectorAll('%s .sode__later > *')].filter((x) => x.checkVisibility({ visibilityProperty: true })).map((x) => x.textContent).join() === 'A router added later gets %s.'`, root, want))
	}

	open()
	later("#panel-rights", "no sources and all destinations")
	if got := evalText(b, `[...document.querySelectorAll('#panel-rights legend')].map((x) => x.textContent).join(',')`); got != "Router A Studio A,Router B Stage 2" {
		t.Errorf("router boxes %q", got)
	}
	if got := evalText(b, text(ua)+`.value + '|' + `+text(ub)+`.value + '|' + `+text(ub)+`.placeholder`); got != "1-3||None. Example: 1-8, 12" {
		t.Errorf("Bo's sources %q", got)
	}
	b.shot("rights-two-routers")
	p.stillAct("All on router B", ".sode__users-dlg", setMode(ub, "all"), text(ub)+`.value === 'All sources'`)
	later("#panel-rights", "no sources and all destinations")
	p.stillAct("All on router A too", ".sode__users-dlg", setMode(ua, "all"), text(ua)+`.value === 'All sources'`)
	if got := evalText(b, `(() => { const i = `+text(ua)+`; return i.getAttribute('aria-disabled') + ',' + i.readOnly + ',' + i.dataset.sodeTip; })()`); got != "true,true,Choose Only these to name them" {
		t.Errorf("Sources under All %q", got)
	}
	b.shot("C55-after")
	later("#panel-rights", "all sources and all destinations")
	p.stillAct("router A limited again", ".sode__users-dlg", setMode(ua, "only"), `!`+text(ua)+`.readOnly`)
	later("#panel-rights", "no sources and all destinations")
	if got := evalText(b, text(ua)+`.value`); got != "1-3" {
		t.Errorf("router A after a change of B: %q", got)
	}
	save()
	if r := boRights(); !refsAre(r.Sources, 0, 1, 2) || strings.Join(r.AllSourcesOn, ",") != ub || r.Dsts != nil {
		t.Fatalf("after All on B: %+v", r)
	}

	open()
	b.eval(setMode(ub, "only") + `; (() => { const f = ` + text(ub) + `; f.value = '5'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	p.stillAct("All on router A", ".sode__users-dlg", setMode(ua, "all"), text(ua)+`.value === 'All sources'`)
	save()
	r := boRights()
	if !refsAre(r.Sources, 4) || (*r.Sources)[0].Router != ub || strings.Join(r.AllSourcesOn, ",") != ua {
		t.Fatalf("after All on A, router B must keep its limit: %+v", r)
	}

	id := makePanel(t, a, userKey(t, a, "Ana"), `{"name":"Still wall","acts":"api","cells":[]}`)
	b.eval(`location.href = new URL('/panels/editor?panel=` + id + `', location.href).href; true`)
	b.waitFor("the loaded panel", `document.getElementById('ed-name')?.value === 'Still wall' && document.getElementById('ed-state').textContent === 'Saved' && !document.documentElement.dataset.sodeLock`)
	p.click("#tab-ed-access")
	b.waitFor("the client's Rights", `!!document.querySelector('#panel-ed-access .sode-side__kv dt')?.offsetParent`)
	p.click("#ed-limit")
	b.waitFor("the lists of router B", `!!document.getElementById('ed-rl-sources-`+ub+`')?.offsetParent`)
	later("#panel-ed-access", "all sources and all destinations")
	hintB := `document.getElementById('ed-rl-sources-` + ub + `').closest('.sode__field').querySelector('input.bl-input').placeholder`
	if got := evalText(b, hintB); got != "" {
		t.Errorf("All on router B shows the example %q", got)
	}
	b.pressHoldsStill("Only some Sources on router B", "#panel-ed-access", `label:has(#ed-rl-sources-`+ub+`)`, `document.getElementById('ed-rl-sources-`+ub+`').checked`)
	later("#panel-ed-access", "no sources and all destinations")
	if got := evalText(b, hintB); got != "None. Example: 1-8, 12" {
		t.Errorf("no source on router B shows %q", got)
	}
	b.shot("access-two-routers")
	if got := evalText(b, `document.querySelector('#panel-ed-access .sode-side__kv dd').textContent`); got != "A: All, B: None" {
		t.Errorf("the client's Sources row %q", got)
	}
	b.check()
}
