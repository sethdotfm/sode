package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// One chain on the main page with two routers of the same numbers and names. It takes, stacks History rows, saves
// presets, does Undo, fires, and moves the presets to My user. Then it signs in a user with a limit on router A only.
// The routes of both routers are read after each step, so a step that lands on the other router fails there.
func TestChromeTwoRoutersChain(t *testing.T) {
	b := startBrowser(t)
	const ua, ub = "aa11", "bb22"
	a := simRoutersApp(t, []string{startSim(t), startSim(t)}, func(c *config.Config) {
		c.Routers[0].UID, c.Routers[1].UID = ua, ub
		c.Users[0].Role = config.RoleAdministrator
		bo := mkUser(t, "Bo", "4321")
		bo.Role = config.RoleStandard
		bo.Rights = config.Rights{Dsts: refsOn(ua, 7), AllDstsOn: []string{ub}}
		c.Users = append(c.Users, bo)
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	for _, uid := range []string{ua, ub} {
		waitRouterRead(t, a, ana, uid, "DSM1")
	}
	const dst = 3 // A.4 and B.4; each has source 3 at the start
	routes := func(what string, srcA, srcB int) {
		t.Helper()
		t.Log(what)
		routerTallyHas(t, a, ana, ua, dst, srcA)
		routerTallyHas(t, a, ana, ub, dst, srcB)
	}
	pick := func(id, label string) {
		t.Helper()
		b.waitFor(id+" match for "+label, fmt.Sprintf(`(() => { const t = document.getElementById(%[1]q); t.focus(); t.value = %[2]q; t.dispatchEvent(new Event('input', { bubbles: true }));
			return (document.getElementById(%[1]q + '-opt-0')?.textContent || '').trim().startsWith(%[2]q); })()`, id, label))
		realKey(b, "Tab", "Tab", 9)
		b.waitFor(id+" picked", fmt.Sprintf(`document.activeElement.id !== %q`, id))
	}
	confirm := func() {
		t.Helper()
		b.waitFor("the Confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
		b.eval(`document.getElementById('confirm-ok').click(); true`)
		b.waitFor("the Confirm closes", `document.getElementById('confirm').hidden`)
	}
	take := func(src, to string) {
		t.Helper()
		pick("src", src)
		pick("dst", to)
		b.eval(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '1'; t.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
		realKey(b, "Enter", "Enter", 13)
		confirm()
	}
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 1500, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("the page", `!!document.getElementById('src') && localStorage.getItem('sode-format') === '2'`)

	take("A.11", "A.4")
	routes("a take on A", 10, 3)
	take("B.12", "B.4")
	routes("a take on B", 10, 11)
	take("A.13", "A.4")
	routes("a second take on A", 12, 11)
	take("B.13", "B.4")
	routes("a second take on B", 12, 12)

	// Two stacked rows, one for each router.
	row := func(label string) string {
		return fmt.Sprintf(`[...document.querySelectorAll('#history > tbody')].find((r) => [...r.querySelectorAll('.sode__lbl-n')].some((n) => n.textContent === %q))`, label)
	}
	undoOf := func(label string) string {
		return row(label) + `.querySelector('.sode__hist-actions > :nth-last-child(2)')`
	}
	b.waitFor("one stacked row for each router", `document.querySelectorAll('#history .sode__hist-row').length === 2 && `+undoOf("A.4")+`.textContent.trim() === 'Undo 2' && `+undoOf("B.4")+`.textContent.trim() === 'Undo 2'`)
	b.shot("chain-stacked")
	// Save as preset from the row of each router.
	stored := func(uid string) string {
		return fmt.Sprintf(`JSON.parse(localStorage.getItem('sode-presets') || '[]').find((p) => p.items.every((x) => x.src.router === %[1]q && x.src.n === 12 && x.dsts.length === 1 && x.dsts[0].router === %[1]q && x.dsts[0].n === %[2]d))`, uid, dst)
	}
	names := map[string]string{}
	for _, r := range []struct{ uid, label string }{{ua, "A.4"}, {ub, "B.4"}} {
		b.waitFor("the row of "+r.label, fmt.Sprintf(`(() => { const x = [...document.querySelectorAll('#history > tbody')].find((n) => [...n.querySelectorAll('.sode__lbl-n')].some((l) => l.textContent === %q));
			document.querySelectorAll('[data-chain]').forEach((n) => n.removeAttribute('data-chain')); x?.setAttribute('data-chain', ''); return !!x; })()`, r.label))
		histMenu(b, "#history [data-chain]", "save")
		b.waitFor("the Save as preset dialog", `!!document.getElementById('preset-save-name')?.offsetParent`)
		realKey(b, "Enter", "Enter", 13)
		b.waitFor("the preset of "+r.label+" is stored with its router", `!document.getElementById('preset-save') && !!`+stored(r.uid))
		names[r.uid] = evalText(b, stored(r.uid)+`.name`)
	}

	b.eval(undoOf("B.4") + `.click(); true`)
	confirm()
	routes("Undo of the row of B", 12, 3)
	b.eval(undoOf("A.4") + `.click(); true`)
	confirm()
	routes("Undo of the row of A", 3, 3)

	fire := func(uid string) {
		t.Helper()
		chip := fmt.Sprintf(presetChips+`.find((x) => x.textContent.slice(1).trim() === %q)`, names[uid])
		b.waitFor("the preset's chip", `!!`+chip)
		b.eval(chip + `.click(); true`)
		confirm()
	}
	fire(ub)
	routes("a fire of the preset of B", 3, 12)

	// Copy this browser to My user: the presets keep their router.
	b.eval(`document.getElementById('settings-open').click(); true`)
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings' && !document.getElementById('account-login').hidden`)
	copySignIn(b)
	b.eval(`document.getElementById('account-copy').click(); true`)
	b.waitFor("the review", `document.querySelectorAll('.sode__rv .sode__rv-row').length > 0`)
	b.eval(`(() => { const k = document.getElementById('rv-keep'); k.checked = false; k.dispatchEvent(new Event('change')); return true; })()`)
	b.eval(`[...document.querySelectorAll('.sode__rv .bl-modal__footer button')].find((x) => x.textContent === 'Move').click(); true`)
	b.waitFor("this browser let go", `!document.querySelector('.sode__rv')?.offsetParent && localStorage.getItem('sode-presets') === null`)
	if n := len(anasProfile(t, a).Presets); n != 2 {
		t.Fatalf("Ana has %d presets, want 2", n)
	}
	b.eval(`document.getElementById('settings-back').click(); true`)
	b.waitFor("Home", `document.documentElement.dataset.view !== 'settings'`)
	fire(ua)
	routes("a fire of the preset of A from My user", 12, 12)

	// Bo has destination 8 of router A only, and each destination of router B.
	b.eval(`document.getElementById('settings-open').click(); document.getElementById('account-logout').click(); true`)
	b.waitFor("signed out", `!document.getElementById('account-login').hidden`)
	b.eval(`document.getElementById('account-login').click(); true`)
	signInAs(b, "Bo", "4321")
	b.eval(`document.getElementById('settings-back').click(); true`)
	b.waitFor("Home", `document.documentElement.dataset.view !== 'settings'`)
	take("B.14", "B.4")
	routes("Bo's take on B", 12, 13)
	take("A.15", "A.8")
	routerTallyHas(t, a, ana, ua, 7, 14)
	pick("src", "A.15")
	b.waitFor("A.4 is outside Bo's Rights", `(() => { const t = document.getElementById('dst'); t.focus(); t.value = 'A.4'; t.dispatchEvent(new Event('input', { bubbles: true }));
		return /^A\.4\s*DSM2\s*Outside rights$/.test(document.getElementById('dst-opt-0')?.textContent.trim() || ''); })()`)
	realKey(b, "Tab", "Tab", 9)
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the page refuses it with no Confirm", `document.getElementById('confirm').hidden && document.getElementById('result').textContent.includes('Outside your Rights')`)
	b.shot("chain-bo")
	routes("a take that Bo has no right for", 12, 13)
	b.check()
}
