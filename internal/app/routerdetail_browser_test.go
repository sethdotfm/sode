package app

import (
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// Settings > Routers: the list and the detail view. Every router has the same settings in the same place, and each one
// saves through the one Save. Search finds a setting once for each router and selects that router.
func TestChromeSettingsRouterDetail(t *testing.T) {
	b := startBrowser(t)
	simA, simB, simC := startSim(t), startSim(t), startSim(t)
	a := simRoutersApp(t, []string{simA, simB, simC}, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Routers[0].Title, c.Routers[1].Title, c.Routers[2].Title = "Studio A", "Stage 2", "MCR"
	})
	srv := seamServer(t, a)
	uids := routerUIDs(a)
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)

	b.waitFor("three rows of two lines, Default on the first, a count line and an entry for each router in the sidebar", `(() => {
		const rows = [...document.querySelectorAll('#routers-list .sode__rrow')];
		const toc = [...document.querySelectorAll('#settings-toc .sode__toc-router')].map((x) => x.textContent);
		return rows.length === 3 && rows[0].textContent.includes('Default') && !rows[1].textContent.includes('Default')
			&& rows.every((r) => r.querySelectorAll('.sode__rrow-line').length === 2)
			&& document.getElementById('routers-count').textContent === '3 routers. 3 connected.'
			&& toc.join('|') === 'A Studio A|B Stage 2|C MCR' && !!document.getElementById('cfg-rt-prefix').offsetParent;
	})()`)

	// Down on the list moves the selection to router B.
	b.eval(`document.querySelector('#routers-list [data-router="` + uids[0] + `"]').focus();
		document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true })); true`)
	b.waitFor("router B selected and focused", `document.activeElement?.dataset.router === '`+uids[1]+`'
		&& document.getElementById('router-detail-name').textContent === 'B Stage 2' && document.getElementById('cfg-rt-prefix').value === 'B'`)

	typeField(b, "cfg-rt-title", "Stage 9")
	typeField(b, "cfg-rt-protectDevice", "321")
	b.eval(`(() => { const f = document.getElementById('cfg-rt-fireMode'); f.value = 'native'; f.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`)
	b.waitFor("router B's row is Edited and shows the new title", `(() => {
		const r = document.querySelector('#routers-list [data-router="`+uids[1]+`"]');
		return r.textContent.includes('Stage 9') && r.textContent.includes('Edited') && document.getElementById('router-detail-name').textContent === 'B Stage 9';
	})()`)
	// Router A keeps its own values: one set of inputs shows the router in view.
	pickRouter(b, uids[0])
	b.waitFor("router A's values", `document.getElementById('cfg-rt-title').value === 'Studio A' && document.getElementById('cfg-rt-fireMode').value === 'sequential'`)
	pickRouter(b, uids[1])
	b.waitFor("router B keeps its edits", `document.getElementById('cfg-rt-title').value === 'Stage 9' && document.getElementById('cfg-rt-protectDevice').value === '321'`)

	b.eval(`document.getElementById('settings-save').click(); true`)
	b.waitFor("the review names router B in each row", `(() => {
		const d = document.getElementById('review');
		if (!d?.offsetParent) return false;
		const rows = [...d.querySelectorAll('tbody tr')].map((r) => r.cells[0]?.textContent || '');
		return rows.includes('B Stage 2: Router title') && rows.includes("B Stage 2: Sode's device number") && rows.includes('B Stage 2: Multi destination')
			&& d.textContent.includes('Router salvo') && document.getElementById('review-save').textContent === 'Save 3 changes';
	})()`)
	b.eval(`document.getElementById('review-save').click(); true`)
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		rb := a.r().cfg.Routers[1]
		if rb.Title == "Stage 9" && rb.ProtectDevice == 321 && rb.FireMode == "native" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("router B %+v", rb)
		}
	}
	if ra := a.r().cfg.Routers[0]; ra.Title != "Studio A" || ra.FireMode != "sequential" {
		t.Errorf("router A changed: %+v", ra)
	}
	b.waitFor("nothing left unsaved, B not Edited", `!document.querySelector('#routers-list [data-router="`+uids[1]+`"]').textContent.includes('Edited') && document.getElementById('settings-unsaved').hidden`)

	// The page checks Matrix against Name requests when a person leaves the field.
	typeField(b, "cfg-rt-matrix", "20")
	b.eval(`document.getElementById('cfg-rt-matrix').dispatchEvent(new FocusEvent('focusout', { bubbles: true })); true`)
	b.waitFor("Matrix's error beside its group's heading", `document.getElementById('cfg-rt-matrix').closest('.sode__rgroup').querySelector('.sode__field-err')?.textContent.startsWith('Standard name requests allow matrix 0 to 15')`)
	typeField(b, "cfg-rt-matrix", "0")
	b.eval(`document.getElementById('cfg-rt-matrix').dispatchEvent(new FocusEvent('focusout', { bubbles: true })); true`)
	b.waitFor("the error goes", `!document.querySelector('#router-detail .sode__field-err')`)

	// Search: a hit for each router names it, and a pick selects that router and focuses the field.
	b.waitFor("Address found once for each router", `(() => {
		const f = document.getElementById('settings-find');
		f.value = 'address'; f.dispatchEvent(new Event('input'));
		const hits = [...document.querySelectorAll('#settings-found li')].filter((li) => li.firstChild.textContent === 'Address').map((li) => li.lastChild.textContent);
		return hits.join('|') === 'in Routers › A Studio A › Routers|in Routers › B Stage 9 › Routers|in Routers › C MCR › Routers';
	})()`)
	b.eval(`[...document.querySelectorAll('#settings-found li')].find((li) => li.lastChild.textContent.includes('C MCR')).click(); true`)
	b.waitFor("router C selected, its Address focused", `document.querySelector('#routers-list [aria-selected="true"]')?.dataset.router === '`+uids[2]+`'
		&& document.activeElement?.id === 'cfg-rt-address' && document.activeElement.value === '`+simC+`'`)
	b.check()
}

// With one router the list hides and the detail view fills the section, with no Prefix. The count line stays, so Add
// router is not alone on the bar. Search names no router.
func TestChromeSettingsRouterDetailOne(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator; c.Routers[0].Title = "Studio A" })
	srv := seamServer(t, a)
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("no list, no Prefix, a count line, the detail view named by its title", `!document.getElementById('routers-list-wrap').offsetParent
		&& !document.getElementById('cfg-rt-prefix').offsetParent && document.getElementById('routers-count').textContent === '1 router. 1 connected.'
		&& document.getElementById('router-detail-name').textContent === 'Studio A' && !document.getElementById('router-ties-group').offsetParent
		&& !document.querySelector('#settings-toc .sode__toc-router')`)
	routersShot(b, "B1-15", ".sode__rbar", ".sode__rhead")
	b.waitFor("Address found once, with no router name", `(() => {
		const f = document.getElementById('settings-find');
		f.value = 'address'; f.dispatchEvent(new Event('input'));
		const hits = [...document.querySelectorAll('#settings-found li')].filter((li) => li.firstChild.textContent === 'Address').map((li) => li.lastChild.textContent);
		return hits.join('|') === 'in Routers › Routers';
	})()`)
	b.check()
}

// A router in Router salvo mode with Sode's device number 0 shows its Router salvo group there, with a hint. The filled
// number alone is not an edit: no Edited mark and nothing unsaved, and the server keeps 0. A save with another change to
// that router writes the number. A typed 0 stays 0. A router that sends one route after another shows 0.
func TestChromeSettingsRouterProtectFill(t *testing.T) {
	b := startBrowser(t)
	simA, simB := startSim(t), startSim(t)
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Routers[0].FireMode, c.Routers[0].SalvoGroup, c.Routers[0].ProtectDevice = "native", 12, 0
		c.Routers[1].FireMode, c.Routers[1].ProtectDevice = "sequential", 0
	})
	srv := seamServer(t, a)
	uids := routerUIDs(a)
	edited := func(uid string) string {
		return `document.querySelector('#routers-list [data-router="` + uid + `"]').textContent.includes('Edited')`
	}
	setFire := func(v string) {
		b.eval(`(() => { const f = document.getElementById('cfg-rt-fireMode'); f.value = '` + v + `'; f.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`)
	}
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	pickRouter(b, uids[0])
	b.waitFor("router A shows 12 with the hint, not Edited and nothing unsaved", `(() => {
		const n = document.getElementById('cfg-rt-protect-note');
		return document.getElementById('cfg-rt-protectDevice').value === '12' && !n.hidden && n.textContent.includes('Router salvo group')
			&& !`+edited(uids[0])+` && document.getElementById('settings-unsaved').hidden;
	})()`)
	if p := a.r().cfg.Routers[0].ProtectDevice; p != 0 {
		t.Fatalf("server protectDevice %d before a save, want 0", p)
	}
	pickRouter(b, uids[1])
	b.waitFor("router B shows 0 and no hint", `document.getElementById('cfg-rt-protectDevice').value === '0' && document.getElementById('cfg-rt-protect-note').hidden`)
	// The number changes with Multi destination until a person types one.
	setFire("native")
	b.waitFor("router B takes its group 127", `document.getElementById('cfg-rt-protectDevice').value === '127' && !document.getElementById('cfg-rt-protect-note').hidden`)
	setFire("sequential")
	b.waitFor("router B back to 0", `document.getElementById('cfg-rt-protectDevice').value === '0' && !`+edited(uids[1]))
	// A typed 0 stays 0 when the group shows again, and its hint goes.
	setFire("native")
	typeField(b, "cfg-rt-protectDevice", "0")
	setFire("sequential")
	setFire("native")
	b.waitFor("router B keeps the typed 0 with no hint", `document.getElementById('cfg-rt-protectDevice').value === '0' && document.getElementById('cfg-rt-protect-note').hidden && `+edited(uids[1]))
	// Another change to router A: the filled number is saved with it.
	pickRouter(b, uids[0])
	typeField(b, "cfg-rt-title", "Studio")
	b.waitFor("router A Edited", edited(uids[0]))

	b.eval(`document.getElementById('settings-save').click(); true`)
	b.waitFor("the review has router A's device number and not router B's", `(() => {
		const d = document.getElementById('review');
		if (!d?.offsetParent) return false;
		const rows = [...d.querySelectorAll('tbody tr')].map((r) => r.cells[0]?.textContent || '');
		return rows.filter((t) => t.endsWith(": Sode's device number")).join('|') === "Router A: Sode's device number";
	})()`)
	b.eval(`document.getElementById('review-save').click(); true`)
	for deadline := time.Now().Add(10 * time.Second); a.r().cfg.Routers[0].ProtectDevice != 12 || a.r().cfg.Routers[1].FireMode != "native"; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("router A %+v, router B %+v", a.r().cfg.Routers[0], a.r().cfg.Routers[1])
		}
	}
	if p := a.r().cfg.Routers[1].ProtectDevice; p != 0 {
		t.Errorf("router B protectDevice %d, want the typed 0", p)
	}
	b.waitFor("nothing left unsaved", `document.getElementById('settings-unsaved').hidden`)
	b.waitFor("router A shows its saved 12 with no hint", `document.getElementById('cfg-rt-protectDevice').value === '12' && document.getElementById('cfg-rt-protect-note').hidden`)
	pickRouter(b, uids[1])
	b.waitFor("router B still shows its typed 0", `document.getElementById('cfg-rt-protectDevice').value === '0' && document.getElementById('cfg-rt-protect-note').hidden`)
	b.check()
}
