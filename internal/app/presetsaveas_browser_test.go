package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// savePresetOpen opens the Save as preset dialog on what the boxes hold. The Grid popup has the button; the dialog opens
// over it, and the popup stays open under it.
func savePresetOpen(b *tab) {
	b.t.Helper()
	b.eval(`(() => { const p = document.getElementById('grid-pop'); if (!p || p.hidden) document.getElementById('grid-open').click(); return true; })()`)
	b.waitFor("the popup's Save as preset is on", `(() => { const s = document.querySelector('#grid-pop .sode-gridpop__save'); return !!s?.offsetParent && !s.disabled; })()`)
	b.eval(`document.querySelector('#grid-pop .sode-gridpop__save').click(); true`)
	b.waitFor("the dialog opens", `!!document.getElementById('preset-save-name')?.offsetParent`)
}

// savePresetHome closes the popup under a closed Save as preset dialog.
func savePresetHome(b *tab) {
	b.t.Helper()
	b.eval(`document.querySelector('#grid-pop .sode-gridpop__close').click(); true`)
	b.waitFor("the popup closes", `document.getElementById('grid-pop').hidden`)
}

// Save as preset in the Grid popup: from full patch boxes, a click and Enter save the boxes' routes as a preset in Me. It has
// the suggested name. The dialog shows the preview table, the boxes keep their plan and nothing goes to the router. A
// name in use is refused with a hint and saves nothing. The dialog fits at 1000 px, Density 3 and Scale 150. On a 390 px and a 320 px phone the button sits beside Go and hides no other control. The dialog's table
// is the take Confirm's table, and Enter saves from anywhere in the dialog.
func TestChromePresetSaveAs(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role, c.Routers[0].ProtectDevice = config.RoleAdministrator, 126 })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Sign in offered", `!document.getElementById('account-login').hidden`)
	b.eval(`document.getElementById('settings-open').click(); document.getElementById('account-login').click(); true`)
	signInAs(b, "Ana", "1234")
	b.eval(`document.getElementById('settings-back').click(); true`)
	b.waitFor("Home", `document.documentElement.dataset.view !== 'settings'`)
	b.waitFor("17 level picks", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("Save as preset is off with empty boxes", `document.querySelector('#grid-pop .sode-gridpop__save')?.disabled`)
	if tip := b.eval(`document.querySelector('#grid-pop .sode-gridpop__save').dataset.sodeTip`).(string); !strings.HasPrefix(tip, "Nothing to save") {
		t.Errorf("the tip of the off button is %q", tip)
	}
	savePresetHome(b)

	popTyped(b, "src", "CAM 2")
	popTyped(b, "dst", "DSM 1")
	savePresetOpen(b)
	if cls := b.eval(`document.querySelector('#grid-pop .sode-gridpop__save').className`).(string); strings.Contains(cls, "bl-btn--commit") {
		t.Errorf("Save as preset sends nothing, so it is not a Take: %q", cls)
	}
	name := b.eval(`document.getElementById('preset-save-name').value`).(string)
	if name != "CAM 2 to DSM1" {
		t.Errorf("the suggested name is %q", name)
	}
	if sel := b.eval(`(() => { const i = document.getElementById('preset-save-name'); return document.activeElement === i && i.selectionStart === 0 && i.selectionEnd === i.value.length; })()`).(bool); !sel {
		t.Error("the suggested name is not focused and selected")
	}
	if scope := b.eval(`document.getElementById('preset-save-scope').value`).(string); scope != "user" {
		t.Errorf("Save for starts on %q, want Me", scope)
	}
	if h := b.eval(`document.querySelector('#preset-save .sode-preview__head')?.textContent || ''`).(string); !strings.HasPrefix(h, "1 route") {
		t.Errorf("the preview head is %q", h)
	}
	if rows := b.eval(`document.querySelectorAll('#preset-save .sode-preview tbody tr').length`).(float64); rows != 1 {
		t.Errorf("the preview has %v rows", rows)
	}
	if !b.eval(`(() => { const g = document.getElementById('preset-save-go'); return g.classList.contains('bl-btn--commit') && g.classList.contains('bl-btn--async') && !g.disabled; })()`).(bool) {
		t.Error("the dialog's Save is not a live commit button with the async look")
	}
	// The Save dialog's table is the take Confirm's table for the same boxes, and opening it changed nothing in them.
	saveTable := b.eval(`document.querySelector('#preset-save .sode-preview__head').outerHTML + document.querySelector('#preset-save .sode-preview__table').outerHTML`).(string)
	b.eval(`document.getElementById('preset-save-cancel').click(); true`)
	b.waitFor("Cancel closes the dialog", `!document.getElementById('preset-save')`)
	savePresetHome(b)
	if bad := b.eval(`[...document.querySelectorAll('#patch-view .bl-input--invalid')].map((i) => i.id).join(' ')`).(string); bad != "" {
		t.Errorf("Save as preset marked a box: %s", bad)
	}
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the confirm opens", `!document.getElementById('confirm').hidden`)
	if got := b.eval(`document.querySelector('#confirm-body .sode-preview__head').outerHTML + document.querySelector('#confirm-body .sode-preview__table').outerHTML`).(string); got != saveTable {
		t.Errorf("the Save table is\n%s\nthe Confirm table is\n%s", saveTable, got)
	}
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	b.waitFor("the confirm closes", `document.getElementById('confirm').hidden`)
	savePresetOpen(b)
	// Enter saves from anywhere in the dialog, Save for too.
	b.eval(`document.getElementById('preset-save-scope').focus(); true`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the dialog closes", `!document.getElementById('preset-save')`)
	savePresetHome(b)
	b.waitFor("the result names the preset", `document.getElementById('result').textContent.includes('CAM 2 to DSM1')`)
	var presets []string
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		presets = nil
		for _, p := range a.r().cfg.Users[0].Profile.Presets {
			presets = append(presets, fmt.Sprintf("%s %d>%d %v", p.Name, p.Items[0].Src.N, p.Items[0].Dsts[0].N, p.Items[0].Levels))
		}
		if len(presets) > 0 {
			break
		}
	}
	if len(presets) != 1 || !strings.HasPrefix(presets[0], "CAM 2 to DSM1 13>2 ") {
		t.Fatalf("Ana's presets are %q", presets)
	}
	if v := b.eval(`document.getElementById('src').value`).(string); !strings.Contains(v, "CAM 2") {
		t.Errorf("the boxes lost their plan: Source is %q", v)
	}
	if rec := apiDo(a, "GET", "/api/v1/history/groups/last", userKey(t, a, "Ana"), nil); rec.Code == 200 {
		t.Errorf("a take was sent: %s", rec.Body.String())
	}

	// A name in use in Me is refused with the editor's hint, and nothing is saved.
	savePresetOpen(b)
	if n := b.eval(`document.getElementById('preset-save-name').value`).(string); n != "CAM 2 to DSM1 2" {
		t.Errorf("the second suggested name is %q", n)
	}
	b.call("Input.insertText", map[string]any{"text": "cam 2 to dsm1"})
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the hint", `document.getElementById('preset-save-note').textContent.includes('already a preset named')`)
	if !b.eval(`document.getElementById('preset-save-name').classList.contains('bl-input--invalid') && !!document.getElementById('preset-save')`).(bool) {
		t.Error("the refused name is not marked, or the dialog closed")
	}
	if n := len(a.r().cfg.Users[0].Profile.Presets); n != 1 {
		t.Errorf("Ana has %d presets after a refused name", n)
	}

	b.eval(`document.getElementById('preset-save-cancel').click(); true`)
	b.waitFor("Cancel closes the dialog", `!document.getElementById('preset-save')`)
	savePresetHome(b)

	// With more than one route and one left out (DSM 2 is Protected), the two tables are still the same.
	ana := userKey(t, a, "Ana")
	if rec := apiSend(a, "POST", "/api/v1/protected/3", ana, ""); rec.Code != 200 {
		t.Fatalf("protect: %d %s", rec.Code, rec.Body)
	}
	b.waitFor("the page sees the Protect", `import('./protects.js').then((m) => m.holdsAt(3, [1], '').levels.length > 0)`)
	b.eval(`document.getElementById('src').focus(); true`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc clears the boxes", `!document.getElementById('src').value`)
	popTyped(b, "src", "CAM 2")
	b.eval(`document.getElementById('dst').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "DSM 1-3"})
	b.waitFor("three DSM rows", `document.querySelectorAll('#dst-menu [role="option"]').length === 3`)
	realKey(b, "Tab", "Tab", 9)
	b.waitFor("Take is on", `document.getElementById('patch').classList.contains('bl-btn--commit')`)
	table := func(root string) string {
		return b.eval(`[...document.querySelectorAll('` + root + ` .sode-preview__head, ` + root + ` .sode-preview__table')].map((n) => n.outerHTML).join('')`).(string)
	}
	savePresetOpen(b)
	several := table("#preset-save")
	if rows := b.eval(`[...document.querySelectorAll('#preset-save .sode-preview tbody tr')].map((r) => r.dataset.state).join()`).(string); rows != "out,change,change" {
		t.Errorf("the preview rows are %q, want the left-out row and two routes", rows)
	}
	b.eval(`document.getElementById('preset-save-cancel').click(); true`)
	b.waitFor("Cancel closes the dialog", `!document.getElementById('preset-save')`)
	savePresetHome(b)
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the confirm opens", `!document.getElementById('confirm').hidden`)
	if got := table("#confirm-body"); got != several {
		t.Errorf("with a left-out row, the Save table is\n%s\nthe Confirm table is\n%s", several, got)
	}
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	b.waitFor("the confirm closes", `document.getElementById('confirm').hidden`)
	if rec := apiDo(a, "DELETE", "/api/v1/protected/3", ana, nil); rec.Code != 200 {
		t.Fatalf("unprotect: %d %s", rec.Code, rec.Body)
	}
	b.waitFor("the page sees the Protect go", `import('./protects.js').then((m) => !m.holdsAt(3, [1], '').levels.length)`)
	b.eval(`document.getElementById('src').focus(); true`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc clears the boxes", `!document.getElementById('src').value`)
	popTyped(b, "src", "CAM 2")
	popTyped(b, "dst", "DSM 1")
	b.waitFor("Take is on", `document.getElementById('patch').classList.contains('bl-btn--commit')`)

	// The Grid popup's Save as preset, beside its Take, opens the dialog over the popup on what Take would take.
	b.eval(`document.getElementById('src').focus(); true`)
	realKeyMods(b, "e", "KeyE", 69, modCtrl)
	b.waitFor("Ctrl+e opens the Grid popup", `!!document.getElementById('grid-pop') && !document.getElementById('grid-pop').hidden`)
	b.waitFor("the popup's Save as preset is on", `(() => { const s = document.querySelector('#grid-pop .sode-gridpop__save'); return !!s?.offsetParent && !s.disabled; })()`)
	b.shot("grid")
	b.eval(`document.querySelector('#grid-pop .sode-gridpop__save').click(); true`)
	b.waitFor("the dialog is over the popup", `(() => {
		const i = document.getElementById('preset-save-name');
		if (!i?.offsetParent) return false;
		const r = i.getBoundingClientRect();
		return document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2) === i && document.activeElement === i;
	})()`)
	if rows := b.eval(`document.querySelectorAll('#preset-save .sode-preview tbody tr').length`).(float64); rows != 1 {
		t.Errorf("the popup's preview has %v rows", rows)
	}
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc closes the dialog, not the popup", `!document.getElementById('preset-save') && !document.getElementById('grid-pop').hidden`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc closes the popup", `document.getElementById('grid-pop').hidden`)

	// The dialog fits at 1000 px, Density 3 and Scale 150.
	savePresetOpen(b)
	fits := `(() => {
		const out = [];
		const w = document.documentElement.clientWidth;
		const box = (id) => document.getElementById(id).getBoundingClientRect();
		const d = document.querySelector('#preset-save .bl-modal').getBoundingClientRect();
		if (d.left < -1 || d.right > w + 1) out.push('the dialog goes past the window');
		for (const id of ['preset-save-name', 'preset-save-scope', 'preset-save-go', 'preset-save-cancel'])
			if (box(id).right > d.right + 1) out.push(id + ' goes past the dialog');
		if (document.documentElement.scrollWidth > w + 1) out.push('the page scrolls sideways');
		return out.join('; ');
	})()`
	for _, s := range []struct{ scale, density string }{{"100", "3"}, {"150", "3"}, {"150", "1"}} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1000, "height": 900, "deviceScaleFactor": 1, "mobile": false})
		b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); m.setPref('density', '%s'); return true; })`, s.scale, s.density))
		b.waitFor("the page takes the Scale", `document.documentElement.dataset.scale === '`+s.scale+`'`)
		got := ""
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			if got = b.eval(fits).(string); got == "" || time.Now().After(deadline) {
				break
			}
		}
		if got != "" {
			t.Errorf("at 1000 px, Scale %s, Density %s: %s", s.scale, s.density, got)
		}
		b.shot("save-as-" + s.scale + "-" + s.density)
	}
	b.eval(`document.getElementById('preset-save-cancel').click(); true`)
	b.waitFor("Cancel closes the dialog", `!document.getElementById('preset-save')`)
	savePresetHome(b)
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', ''); m.setPref('density', ''); return true; })`)

	// A History Group's Save as preset saves the routes its Redo takes.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.eval(`document.getElementById('src').focus(); true`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc clears the boxes", `!document.getElementById('src').value`)
	popTyped(b, "src", "CAM 2")
	b.eval(`document.getElementById('dst').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "DSM 1-3"})
	b.waitFor("three DSM rows", `document.querySelectorAll('#dst-menu [role="option"]').length === 3`)
	realKey(b, "Enter", "Enter", 13)
	gridConfirm(b)
	b.waitFor("the Group's menu button", `!!document.querySelector('.sode__hist-group .sode__hist-more-btn:not([disabled])')?.offsetParent`)
	// Each route comes into the Group with its own answer from the router.
	b.waitFor("the Group has its three routes", `document.querySelector('.sode__hist-group [aria-expanded]:not([aria-haspopup])')?.textContent.trim() === '3'`)
	b.eval(`document.querySelector(".sode__hist-group").scrollIntoView({ block: "center" }); true`)
	b.shot("history")
	histMenu(b, ".sode__hist-group", "save")
	b.waitFor("the dialog opens on the Group", `!!document.getElementById('preset-save-name')?.offsetParent`)
	if n := b.eval(`document.getElementById('preset-save-name').value`).(string); n != "CAM 2 to 3 destinations" {
		t.Errorf("the Group's suggested name is %q", n)
	}
	if rows := b.eval(`document.querySelectorAll('#preset-save .sode-preview tbody tr').length`).(float64); rows != 3 {
		t.Errorf("the Group's preview has %v rows", rows)
	}
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the Group's preset is in Me", `!document.getElementById('preset-save')`)
	for deadline := time.Now().Add(5 * time.Second); len(a.r().cfg.Users[0].Profile.Presets) < 2 && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
	}
	if p := a.r().cfg.Users[0].Profile.Presets; len(p) != 2 || p[1].Name != "CAM 2 to 3 destinations" || len(p[1].Items) != 1 || len(p[1].Items[0].Dsts) != 3 {
		t.Errorf("Ana's presets after the Group's save are %+v", p)
	}
	b.check()

	// The phone: Save as preset beside Go on the Levels step, and Go and Cancel stay on the screen.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/")
	b.waitFor("the phone layout", `document.documentElement.dataset.blLayout === 'phone'`)
	b.waitFor("names", `document.getElementById('m-ws-dot').dataset.state === 'ok'`)
	b.waitFor("Save is off on the Source step", `(() => { const s = document.getElementById('m-save'); return !s.hidden && s.disabled && (s.dataset.sodeTip || '').startsWith('Nothing to save'); })()`)
	if cls := b.eval(`document.getElementById('m-save').className`).(string); strings.Contains(cls, "bl-btn--ghost") || !strings.Contains(cls, "bl-btn--icon") {
		t.Errorf("the phone's Save as preset is not the kit's default icon button: %q", cls)
	}
	step := func(id, text string) {
		b.eval(`document.getElementById('` + id + `').focus(); true`)
		b.call("Input.insertText", map[string]any{"text": text})
		b.eval(`document.getElementById('m-go').click(); true`)
	}
	step("m-src", "CAM 2")
	step("m-dst", "DSM 1")
	b.waitFor("the Levels step has Save on", `!document.getElementById('m-save').disabled`)
	for _, c := range []struct {
		w     int
		scale string
	}{{390, "100"}, {390, "150"}, {320, "150"}} {
		scale := c.scale
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": c.w, "height": 844, "deviceScaleFactor": 1, "mobile": true})
		b.eval(`import('./device.js').then((m) => { m.setPref('scale', '` + scale + `'); return true; })`)
		b.waitFor("the page takes the Scale", `document.documentElement.dataset.scale === '`+scale+`'`)
		phone := `(() => {
			const w = document.documentElement.clientWidth;
			const out = [];
			for (const id of ['m-save', 'm-go', 'm-cancel', 'm-lvl']) {
				const r = document.getElementById(id).getBoundingClientRect();
				if (!r.width || r.left < -1 || r.right > w + 1) out.push(id + ' is not on the screen');
			}
			const s = document.getElementById('m-save').getBoundingClientRect(), g = document.getElementById('m-go').getBoundingClientRect();
			if (s.right > g.left + 1 && g.right > s.left + 1 && s.bottom > g.top + 1 && g.bottom > s.top + 1) out.push('Save covers Go');
			return out.join('; ');
		})()`
		if got := b.eval(phone).(string); got != "" {
			t.Errorf("phone at %d px, Scale %s: %s", c.w, scale, got)
		}
	}
	// The dialog stays in the window at 390 px and Scale 150: the table's rows wrap.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.eval(`document.getElementById('m-save').click(); true`)
	b.waitFor("the dialog opens on the phone", `!!document.getElementById('preset-save-name')?.offsetParent`)
	if n := b.eval(`document.getElementById('preset-save-name').value`).(string); !strings.HasPrefix(n, "CAM 2 to DSM1") {
		t.Errorf("the phone's suggested name is %q", n)
	}
	b.waitFor("the dialog fits the phone", `(() => {
		const w = document.documentElement.clientWidth;
		const d = document.querySelector('#preset-save .bl-modal').getBoundingClientRect();
		const s = document.querySelector('#preset-save .sode-preview__scroll');
		return d.left >= -1 && d.right <= w + 1 && document.getElementById('preset-save-go').getBoundingClientRect().right <= w + 1 && s.scrollWidth <= s.clientWidth + 1;
	})()`)
	b.shot("phone-dialog")
	b.eval(`document.getElementById('preset-save-cancel').click(); true`)
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', ''); return true; })`)
	b.check()
}
