package app

import (
	"context"
	"fmt"
	"math"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// userDialogsApp starts Settings at 1920x1080, signed in as Ana (Administrator), with Bo (Trusted user) beside her.
func userDialogsApp(t *testing.T) *tab {
	t.Helper()
	return userDialogsAppAt(t, 1920, 1080, 0)
}

// userDialogsAppAt is userDialogsApp at w x h, with more Operators after Bo.
func userDialogsAppAt(t *testing.T, w, h, more int) *tab {
	t.Helper()
	b := startBrowser(t)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": false})
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		bo := mkUser(t, "Bo", "5678")
		bo.Role = config.RoleTrusted
		c.Users = append(c.Users, bo)
		for i := range more {
			c.Users = append(c.Users, mkUser(t, fmt.Sprintf("Operator %d", i+1), "1111"))
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("Manage users shown", `!!document.getElementById('users-manage')?.offsetParent`)
	return b
}

func evalText(b *tab, js string) string {
	b.t.Helper()
	s, _ := b.eval(js).(string)
	return s
}

func evalNum(b *tab, js string) float64 {
	b.t.Helper()
	n, _ := b.eval(js).(float64)
	return n
}

// Manage users, its Rights tab, the profile names in Settings and the Profile dialog.
func TestChromeManageUsersDialog(t *testing.T) {
	b := userDialogsApp(t)
	const dlg = ".sode__users-dlg"
	b.eval(`document.getElementById('users-manage').click(); true`)
	b.waitFor("Users dialog open with Bo", `[...document.querySelectorAll('.sode__users-dlg input[data-field="name"]')].some((i) => i.value === 'Bo')`)
	b.eval(`[...document.querySelectorAll('.sode__users-dlg button')].find((x) => x.textContent === 'Add user').click(); true`)
	b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
	b.shot("users")

	// B2-26: every column with words has a head, in the kit's caption type (bl-label).
	if got := evalText(b, `[...document.querySelectorAll('.sode__users-head > span')].map((s) => s.textContent).join(',')`); got != "Name,PIN,Role" {
		t.Errorf("column heads %q, want Name,PIN,Role", got)
	}
	if got := evalText(b, `(() => {
		const head = document.querySelector('.sode__users-head');
		const probe = document.createElement('span');
		probe.className = 'bl-label';
		head.after(probe);
		const type = (e) => {
			const s = getComputedStyle(e);
			return [s.fontSize, s.fontWeight, s.letterSpacing, s.textTransform, s.color].join(' ');
		};
		const want = type(probe);
		probe.remove();
		const bad = [...head.children].map(type).filter((got) => got !== want);
		return bad.length === 0 ? 'ok' : bad.join('; ') + ' want ' + want;
	})()`); got != "ok" {
		t.Errorf("column head type: %s", got)
	}
	b.sameLeft("Role head on the role column", ".sode__users-head > span:nth-child(3)", dlg+" .sode__users-row .bl-select-wrap")

	// B2-03: the buttons and the role select show their whole text, and Remove keeps its column.
	b.noClip("users row buttons", dlg+" .sode__users-row .bl-btn")
	if got := evalText(b, `(() => {
		const bad = [];
		for (const s of document.querySelectorAll('.sode__users-dlg select[data-field="role"]')) {
			const cs = getComputedStyle(s);
			const c = document.createElement('canvas').getContext('2d');
			c.font = cs.font;
			const need = Math.max(...[...s.options].map((o) => c.measureText(o.text).width)) + parseFloat(cs.paddingLeft) + parseFloat(cs.paddingRight);
			if (need > s.clientWidth + 0.5) bad.push(s.clientWidth.toFixed(1) + ' < ' + need.toFixed(1));
		}
		return bad.join('; ');
	})()`); got != "" {
		t.Errorf("role select cuts its text: %s", got)
	}
	b.sameLeft("Remove in one column, also on a new row", dlg+" .sode__users-row > .bl-btn:last-child")
	before := evalNum(b, `[...document.querySelectorAll('.sode__users-dlg .sode__users-row:nth-child(2) .bl-btn')].at(-1).getBoundingClientRect().width`)
	b.eval(`document.querySelector('.sode__users-dlg .sode__users-row:nth-child(2) > .bl-btn:last-child').click(); true`)
	b.shot("users-remove")
	b.noClip("armed Remove", dlg+" .sode__users-row .bl-btn")
	if after := evalNum(b, `[...document.querySelectorAll('.sode__users-dlg .sode__users-row:nth-child(2) .bl-btn')].at(-1).getBoundingClientRect().width`); math.Abs(after-before) > layoutTol {
		b.layoutFail(fmt.Sprintf("Remove grows from %.2f to %.2f when armed", before, after))
	}
	// B2-30: dialog texts.
	if got := evalText(b, `document.querySelector('.sode__users-dlg .bl-modal__footer .sode__hint').textContent`); got != `Save removes "Bo", their PIN and their Profile.` {
		t.Errorf("remove note %q", got)
	}
	if got := evalText(b, `[...document.querySelectorAll('.sode__users-dlg .sode__users-row:first-child .bl-btn:not(.sode__pinshow-btn)')].map((x) => x.textContent).join(',')`); got != "Edit profile,Edit rights,Sign out all,Remove" {
		t.Errorf("row buttons %q", got)
	}
	if got := evalText(b, `[...document.querySelectorAll('.sode__users-dlg .sode__users-row:first-child .bl-btn:not(.sode__pinshow-btn)')].at(-2).dataset.sodeTip || ''`); got != "Signs this user out of every browser" {
		t.Errorf("Sign out all tip %q", got)
	}
	b.eval(`document.querySelector('.sode__users-dlg .sode__users-row:nth-child(2) input[data-field="name"]').focus(); true`)

	// B2-17: the tab strip stays put when the tab changes.
	top := func() float64 {
		return evalNum(b, `document.querySelector('.sode__users-dlg [role=tablist]').getBoundingClientRect().top`)
	}
	tops := []float64{top()}
	for _, id := range []string{"clients", "rights"} {
		b.eval(`document.getElementById('tab-` + id + `').click(); true`)
		b.waitFor(id+" tab shown", `!document.getElementById('panel-`+id+`').hidden`)
		tops = append(tops, top())
	}
	if math.Abs(tops[1]-tops[0]) > layoutTol || math.Abs(tops[2]-tops[0]) > layoutTol {
		b.layoutFail(fmt.Sprintf("tab strip tops %v, want one", tops))
	}
	b.shot("rights")
	// B2-12: the Rights fields are one column with one gap, with no heading that repeats the select.
	b.gapY("Rights fields", "--bl-space-4", ".sode__rights-body > *")
	if n := evalNum(b, `document.querySelectorAll('#panel-rights h3').length`); n != 0 {
		t.Errorf("Rights tab has %v headings, want none", n)
	}
	if got := evalText(b, `(() => { const i = document.querySelector('#panel-rights input[aria-label="Sources allowed"]'); return i.readOnly ? i.value : 'open'; })()`); got != "All sources" {
		t.Errorf("a list under All shows the example %q", got)
	}
	// B2-30: the API clients text is three short lines.
	if n := evalNum(b, `document.querySelectorAll('#panel-clients > .sode__hint').length`); n != 3 {
		t.Errorf("API clients intro in %v lines, want 3", n)
	}
	b.eval(`[...document.querySelectorAll('.sode__users-dlg .bl-modal__footer button')].find((x) => x.offsetParent).click(); true`)
	b.waitFor("Users dialog closed", `!document.querySelector('.sode__users-dlg')?.offsetParent`)

	// B2-31: a user's name in Settings is plain text, not a micro label.
	b.waitFor("profile names shown", `!document.getElementById('users-people').hidden`)
	if n := evalNum(b, `document.querySelectorAll('#users-people .sode__label').length`); n != 0 {
		t.Errorf("%v user names drawn as micro labels", n)
	}
	if got := evalText(b, `[...document.querySelectorAll('#users-people .bl-btn')].map((x) => x.textContent).join(',')`); got != "Edit profile,Edit profile" {
		t.Errorf("profile buttons %q", got)
	}

	// B2-04: the Profile dialog has no empty blocks; B2-31: User defaults are fields as in Everyone's defaults.
	b.eval(`document.getElementById('account-profile').click(); true`)
	b.waitFor("Profile open", `!!document.querySelector('.sode__profiles-dlg .sode__profiles-sec--prefs')?.offsetParent`)
	b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
	b.shot("profile")
	b.sameLeft("Presets, Filter sets and Broken in column 1", ".sode__profiles-body > .sode__profiles-sec:not(.sode__profiles-sec--prefs)")
	b.gapY("Presets, Filter sets and Broken stack", "--bl-space-3", ".sode__profiles-body > .sode__profiles-sec:not(.sode__profiles-sec--prefs)")
	if got := evalText(b, `(() => {
		const note = document.querySelector('.sode__profiles-body > .bl-note').getBoundingClientRect();
		const prefs = document.querySelector('.sode__profiles-sec--prefs').getBoundingClientRect();
		const n = document.querySelector('.sode__profiles-body > .bl-note');
		const cs = getComputedStyle(n);
		const extra = parseFloat(cs.paddingTop) + parseFloat(cs.paddingBottom) + parseFloat(cs.borderTopWidth) + parseFloat(cs.borderBottomWidth);
		const oneLine = parseFloat(cs.lineHeight) + extra;
		return note.bottom < prefs.top && note.height <= oneLine + 0.5 ? '' : 'note ' + note.height.toFixed(1) + ' tall, one line is ' + oneLine.toFixed(1);
	})()`); got != "" {
		t.Errorf("the note is not one line above the sections: %s", got)
	}
	if n := evalNum(b, `document.querySelectorAll('.sode__profiles-sec--prefs .sode__profiles-row, .sode__profiles-sec--prefs .sode__label').length`); n != 0 {
		t.Errorf("User defaults keep %v boxed rows or micro labels", n)
	}
	b.sameLeft("User defaults labels", ".sode__profiles-sec--prefs .sode__field:nth-child(odd) > label")
	if got := evalText(b, `document.querySelector('.sode__profiles-sec--prefs > .sode__hint').textContent`); got != "Not set: Everyone's default applies." {
		t.Errorf("User defaults hint %q", got)
	}
	b.gapY("Swap clears the Broken line", "--bl-space-3", "#account-broken", ".sode__profiles-swap")
	// B2-15: a standalone button has the text size of the others.
	if n := evalNum(b, `document.querySelectorAll('.sode__profiles-swap .bl-btn--sm').length`); n != 0 {
		t.Errorf("Swap keeps bl-btn--sm")
	}
	b.check()
}

// At 1366x768 with many users, all of Manage users stays on the screen on each tab. Its body scrolls, and the footer
// stays in view.
func TestChromeManageUsersFitsSmallScreen(t *testing.T) {
	b := userDialogsAppAt(t, 1366, 768, 20)
	b.eval(`document.getElementById('users-manage').click(); true`)
	b.waitFor("Users dialog open with all users", `document.querySelectorAll('.sode__users-dlg input[data-field="name"]').length >= 22`)
	fits := func(tab string) {
		b.t.Helper()
		if got := evalText(b, `(() => {
			const d = document.querySelector('.sode__users-dlg').getBoundingClientRect();
			const f = document.querySelector('.sode__users-dlg .bl-modal__footer').getBoundingClientRect();
			return f.bottom <= innerHeight && d.top >= 0 ? '' : 'footer bottom ' + f.bottom.toFixed(1) + ', dialog top ' + d.top.toFixed(1) + ', screen ' + innerHeight;
		})()`); got != "" {
			b.layoutFail(tab + " tab: " + got)
		}
	}
	fits("Users")
	top := evalNum(b, `document.querySelector('.sode__users-dlg [role=tablist]').getBoundingClientRect().top`)
	for _, id := range []string{"clients", "rights"} {
		b.eval(`document.getElementById('tab-` + id + `').click(); true`)
		b.waitFor(id+" tab shown", `!document.getElementById('panel-`+id+`').hidden`)
		fits(id)
		if got := evalNum(b, `document.querySelector('.sode__users-dlg [role=tablist]').getBoundingClientRect().top`); math.Abs(got-top) > layoutTol {
			b.layoutFail(fmt.Sprintf("%s tab: tab strip top %.1f, want %.1f", id, got, top))
		}
	}
	b.shot("users-1366-rights")
	b.check()
}

// Every control of a user row is in view with no sideways scroll, from the widest dialog to the narrowest window with a
// desktop layout.
func TestChromeManageUsersRowsFitTheDialog(t *testing.T) {
	b := userDialogsAppAt(t, 1920, 900, 0)
	b.eval(`document.getElementById('users-manage').click(); true`)
	b.waitFor("Users dialog open with Bo", `[...document.querySelectorAll('.sode__users-dlg input[data-field="name"]')].some((i) => i.value === 'Bo')`)
	for _, w := range []int{1920, 1366, 1280, 1180, 1160, 1140, 1024, 900, 820} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": 900, "deviceScaleFactor": 1, "mobile": false})
		b.eval(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`)
		if got := evalText(b, `(() => {
			const dlg = document.querySelector('.sode__users-dlg').getBoundingClientRect();
			if (dlg.left < 0 || dlg.right > innerWidth) return 'the dialog is ' + dlg.width + ' wide';
			const body = document.querySelector('.sode__users-dlg .bl-modal__body');
			const box = body.getBoundingClientRect();
			const out = [...document.querySelectorAll('.sode__users-row :is(input, select, button)')].filter((e) => {
				const r = e.getBoundingClientRect();
				return r.width && (r.left < box.left - 1 || r.right > box.left + body.clientWidth + 1);
			});
			const need = document.querySelector('.sode__users-table').scrollWidth;
			return out.length ? out.length + ' controls are out of view, first ' + (out[0].textContent || out[0].type) + '; the table needs ' + need + ' of ' + body.clientWidth : '';
		})()`); got != "" {
			b.layoutFail(fmt.Sprintf("at %d px: %s", w, got))
		}
		b.shot(fmt.Sprintf("users-rows-%d", w))
	}
	b.check()
}

// Each field of a user has a visible name. The wide table has its column heads, and a row that wraps has a label at each
// field.
func TestChromeManageUsersFieldsHaveNames(t *testing.T) {
	b := userDialogsAppAt(t, 1920, 900, 0)
	for _, theme := range []string{"dark", "light"} {
		for _, c := range []struct {
			w     int
			scale string
		}{{1920, "100"}, {1440, "100"}, {1440, "130"}, {1024, "100"}, {820, "100"}, {1024, "150"}} {
			sizeTo(b, c.w, 900)
			b.eval(`import('/device.js').then((m) => { m.setPref('theme', '` + theme + `'); m.setPref('scale', '` + c.scale + `'); return true; })`)
			b.eval(`(() => { if (!document.querySelector('.sode__users-dlg')?.offsetParent) document.getElementById('users-manage').click(); return true; })()`)
			b.waitFor("Users dialog open with Bo", `[...document.querySelectorAll('.sode__users-dlg input[data-field="name"]')].some((i) => i.value === 'Bo' && i.offsetParent)`)
			laidOut(b)
			if got := evalText(b, `(() => {
				const shown = (e) => !!e?.getClientRects().length;
				const wide = shown(document.querySelector('.sode__users-head'));
				const bad = [];
				for (const row of document.querySelectorAll('.sode__users-row')) {
					for (const [k, want] of [['name', 'Name'], ['pin', 'PIN'], ['role', 'Role']]) {
						const f = row.querySelector('[data-field="' + k + '"]'), l = [...f.labels].find(shown);
						if (wide && l) bad.push(want + ' has two names in the wide table');
						if (wide) continue;
						if (l?.textContent.trim() !== want) { bad.push(want + ' has no label'); continue; }
						const a = l.getBoundingClientRect(), r = f.getBoundingClientRect();
						if (a.bottom > r.top + 1 || r.top - a.bottom > 16 || Math.abs(a.left - r.left) > 2) bad.push(want + ' is not over its field');
					}
				}
				return bad.join('; ');
			})()`); got != "" {
				t.Errorf("%s, %d px at Scale %s: %s", theme, c.w, c.scale, got)
			}
			b.shot(fmt.Sprintf("%s-%d-%s", theme, c.w, c.scale))
		}
	}
	b.check()
}

// Apply an Access preset, My API clients, Export & Import and Copy this browser to My user.
func TestChromeSettingsSmallDialogs(t *testing.T) {
	b := userDialogsApp(t)

	// B2-07: the preset dialog's checks and fields have gaps; B2-30: its texts.
	b.eval(`document.getElementById('cfg-apply-preset').click(); true`)
	b.waitFor("preset dialog open", `!!document.querySelector('.sode__preset-users .bl-check')?.offsetParent`)
	b.shot("preset")
	b.gapX("preset user checks", "--bl-space-5", ".sode__preset-users > .bl-check")
	b.gapY("preset fields", "--bl-space-4", ".sode__preset-body > *")
	if got := evalText(b, `document.getElementById('preset-apply-title').textContent`); got != "Apply an Access preset" {
		t.Errorf("title %q", got)
	}
	if got := evalText(b, `(() => { const f = document.querySelector('.sode__preset-users').closest('.sode__field'); return f.querySelector('.sode__field-label').textContent + ' / ' + f.querySelector('.sode__hint').textContent; })()`); got != "Also change these users / The preset sets their Never sign out and No auto-lock." {
		t.Errorf("users field %q", got)
	}
	if got := evalText(b, `(() => {
		const x = [...document.querySelectorAll('.bl-modal button')].find((x) => x.textContent === 'Tick all' && x.offsetParent);
		const cs = getComputedStyle(x);
		const r = document.createRange();
		r.selectNodeContents(x);
		const want = r.getBoundingClientRect().width + parseFloat(cs.paddingLeft) + parseFloat(cs.paddingRight) + parseFloat(cs.borderLeftWidth) + parseFloat(cs.borderRightWidth);
		const w = x.getBoundingClientRect().width;
		return w <= want + 0.5 ? '' : w.toFixed(1) + ' px wide, its text and padding ' + want.toFixed(1);
	})()`); got != "" {
		t.Errorf("Tick all is %s", got)
	}
	b.eval(`[...document.querySelectorAll('.bl-modal button')].find((x) => x.textContent === 'Cancel' && x.offsetParent).click(); true`)
	b.waitFor("preset dialog closed", `!document.querySelector('.sode__preset-users')?.offsetParent`)

	// B2-19: the scopes come before the button that uses them, and Make a key waits for a client.
	b.eval(`document.getElementById('account-clients').click(); true`)
	b.waitFor("My API clients open", `!!document.getElementById('myclient-name')?.offsetParent && !!document.getElementById('myclient-name').closest('.sode__keys-dlg').querySelector('.sode__key-list .bl-empty')`)
	b.shot("clients")
	if got := evalText(b, `(() => {
		const d = document.getElementById('myclient-name').closest('.sode__keys-dlg');
		const scopes = d.querySelector('[data-scope]').closest('.sode__field');
		const add = [...d.querySelectorAll('button')].find((x) => x.textContent === 'Make API client');
		const label = scopes?.querySelector('.sode__field-label')?.textContent;
		return (scopes && scopes.compareDocumentPosition(add) & Node.DOCUMENT_POSITION_FOLLOWING ? 'before' : 'after') + ', ' + label;
	})()`); got != "before, API scopes" {
		t.Errorf("scopes %q, want before the button with the label API scopes", got)
	}
	if got := evalText(b, `(() => {
		const k = document.getElementById('myclient-key-name');
		const n = document.querySelector('.sode__keys-first');
		return (k.offsetParent ? 'key shown' : 'key hidden') + ', ' + (n && n.offsetParent ? n.textContent : '');
	})()`); got != "key hidden, Make an API client first." {
		t.Errorf("Make a key block with no client: %q", got)
	}
	b.eval(`[...document.getElementById('myclient-name').closest('.sode__keys-dlg').querySelectorAll('.bl-modal__footer button')].find((x) => x.offsetParent).click(); true`)
	b.waitFor("My API clients closed", `!document.getElementById('myclient-name')?.offsetParent`)

	// B2-13: Export names each Settings section by its legend only.
	b.eval(`document.getElementById('xi-open').click(); true`)
	b.waitFor("export categories", `!!document.querySelector('.sode__xi [data-key="caret:settings"]')`)
	b.eval(`document.querySelector('.sode__xi [data-key="caret:settings"]').click(); true`)
	b.waitFor("Settings sections listed", `!!document.querySelector('.sode__xi [data-key="item:settings:everyone-defaults"]')`)
	xiTop := evalNum(b, `document.querySelector('.sode__xi [role=tablist]').getBoundingClientRect().top`)
	xiBottom := evalNum(b, `innerHeight`)
	if got := evalNum(b, `document.querySelector('.sode__xi .bl-modal__footer').getBoundingClientRect().bottom`); got > xiBottom {
		b.layoutFail(fmt.Sprintf("Export & Import footer ends at %.1f on Export, under the screen (%.1f)", got, xiBottom))
	}
	b.eval(`document.querySelector('.sode__xi [data-key="item:settings:everyone-defaults"]').scrollIntoView({ block: 'center' }); true`)
	b.shot("export")
	if got := evalText(b, `document.querySelector('.sode__xi [data-key="item:settings:everyone-defaults"]').closest('label').textContent`); got != "Everyone's defaults" {
		t.Errorf("export section label %q", got)
	}
	// B2-21: the Import tab says what to do first.
	b.eval(`document.getElementById('tab-xi-import-tab').click(); true`)
	b.waitFor("Import tab shown", `!document.getElementById('panel-xi-import-tab').hidden`)
	b.shot("import")
	// B2-17: the tab strip keeps its place when the tab changes.
	if got := evalNum(b, `document.querySelector('.sode__xi [role=tablist]').getBoundingClientRect().top`); math.Abs(got-xiTop) > layoutTol {
		b.layoutFail(fmt.Sprintf("Export & Import tab strip top %.1f on Import, %.1f on Export", got, xiTop))
	}
	if got := evalNum(b, `(() => { const r = document.querySelector('.sode__xi .bl-modal__footer').getBoundingClientRect(); return r.bottom; })()`); got > xiBottom {
		b.layoutFail(fmt.Sprintf("Export & Import footer ends at %.1f, under the screen (%.1f)", got, xiBottom))
	}
	if got := evalText(b, `document.querySelector('#panel-xi-import-tab .bl-empty__msg')?.textContent || ''`); got != "Choose a Sode export file. You see what it holds before anything changes." {
		t.Errorf("Import tab text %q", got)
	}
	b.eval(`[...document.querySelectorAll('.sode__xi .bl-modal__footer button')].find((x) => x.textContent === 'Close').click(); true`)
	b.waitFor("Export & Import closed", `!document.querySelector('.sode__xi')?.offsetParent`)

	// B2-20: Copy this browser copies by default, and an empty browser says so in one line.
	b.eval(`document.getElementById('account-copy').click(); true`)
	b.waitFor("copy review open", `!!document.querySelector('.sode__rv')?.offsetParent`)
	b.shot("copy")
	if got := evalText(b, `(() => {
		const d = document.querySelector('.sode__rv');
		const go = [...d.querySelectorAll('.bl-modal__footer button')].filter((x) => x.offsetParent).map((x) => x.textContent).join(',');
		const hints = [...d.querySelectorAll('.bl-modal__body .sode__hint, .bl-modal__body .bl-note, .bl-modal__footer .sode__hint')].filter((x) => x.offsetParent && x.textContent.trim()).map((x) => x.textContent.trim());
		return document.getElementById('rv-keep').checked + ' | ' + go + ' | ' + hints.join(' / ');
	})()`); got != "true | Cancel,Copy | This browser has no filter sets, presets or settings to copy." {
		t.Errorf("empty copy review %q", got)
	}
	b.check()
}
