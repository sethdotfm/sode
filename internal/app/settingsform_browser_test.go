package app

import (
	"context"
	"fmt"
	"math"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// The base layout rules of the Settings form at 1920x1080, signed in as an Administrator. It checks check groups, the
// sidebar indent, half-width fields, section buttons and the wide Routers sections.
func TestChromeSettingsFormRules(t *testing.T) {
	b := startBrowser(t)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("Users shown", `!!document.getElementById('users-manage')?.offsetParent`)
	view := func(sel string) {
		b.t.Helper()
		b.eval(`document.querySelector('` + sel + `').scrollIntoView({ block: 'start', behavior: 'instant' }); true`)
	}

	// B2-05: My user's buttons are packed from the start with one gap, on every row.
	view(`[data-section="my-user"]`)
	b.shot("my-user")
	myUser := b.boxes("#account .sode__acct-btns > .bl-btn:not(.sode__lock-btn)")
	var row []box
	for _, x := range myUser {
		if len(row) > 0 && math.Abs(x.Top-row[0].Top) > layoutTol {
			b.layoutFail(gapErr("My user buttons, one row", row, 'x', b.tokenPx("#account .sode__acct-btns", "--bl-space-3")))
			row = nil
		}
		row = append(row, x)
	}
	if len(row) > 1 {
		b.layoutFail(gapErr("My user buttons, last row", row, 'x', b.tokenPx("#account .sode__acct-btns", "--bl-space-3")))
	}

	// B2-08: the This browser grid keeps its column gap between the label, the select and the third column.
	view(`[data-section="this-browser"]`)
	b.shot("this-browser")
	b.gapX("label to select", "--bl-space-5", "label[for=cfg-search-filters]", ".sode__field:has(#cfg-search-filters) > .bl-select-wrap")
	gridGap := b.eval(`(() => {
		const f = document.querySelector('.sode__prefgrid > .sode__field');
		return getComputedStyle(f).columnGap;
	})()`)
	if want := fmt.Sprintf("%gpx", b.tokenPx(".sode__prefgrid > .sode__field", "--bl-space-5")); gridGap != want {
		t.Errorf("This browser rows have a column gap of %v, want %s", gridGap, want)
	}

	// B2-06: a check group wraps on its left edge, with one gap between checks on a line.
	view(`[data-section="locks"]`)
	b.shot("locks")
	checkLines := func(what, group string) {
		t.Helper()
		g := b.boxes(group)
		checks := b.boxes(group + " > .bl-check")
		if len(g) != 1 || len(checks) < 2 {
			t.Errorf("%s: %d groups and %d checks shown", what, len(g), len(checks))
			return
		}
		var line []box
		lines := 0
		flush := func() {
			lines++
			b.layoutFail(sameLeftErr(what+": a line starts on the group's edge", []box{g[0], line[0]}))
			if len(line) > 1 {
				b.layoutFail(gapErr(what+": checks on one line", line, 'x', b.tokenPx(group, "--bl-space-5")))
			}
		}
		for _, x := range checks {
			if len(line) > 0 && x.Top > line[0].Bottom-layoutTol {
				flush()
				line = nil
			}
			line = append(line, x)
		}
		flush()
		if lines < 2 {
			t.Logf("%s: the checks fit on one line", what)
		}
	}
	checkLines("Page locks", `[data-find="lock-pages"] [role="group"]`)
	view(`[data-section="api"]`)
	checkLines("Keyless scopes", "#api-scopes")

	// B2-09: a half-width control ends on the edge of the grid's first column above it.
	half := b.boxes("#cfg-guest-role")
	col := b.boxes(`[data-section="locks"] .sode__fields > .sode__field:first-child`)
	if len(half) == 1 && len(col) == 1 {
		if d := half[0].Right - col[0].Right; math.Abs(d) > layoutTol {
			b.layoutFail(fmt.Sprintf("Guest role ends %.2f px past the Page locks column (%.2f, %.2f)", d, half[0].Right, col[0].Right))
		}
	} else {
		t.Errorf("Guest role %d, Page locks column %d", len(half), len(col))
	}

	// B2-16: a section button is as wide as its text, not as wide as its field.
	view(`[data-section="users"]`)
	b.shot("users")
	fit := b.eval(`(() => {
		const out = [];
		for (const id of ['users-manage', 'clear-history']) {
			const e = document.getElementById(id), w = e.getBoundingClientRect().width;
			const was = e.style.width;
			e.style.width = 'max-content';
			const fit = e.getBoundingClientRect().width;
			e.style.width = was;
			if (Math.abs(w - fit) > 0.5) out.push(id + ' ' + w.toFixed(1) + ' px, its text needs ' + fit.toFixed(1));
		}
		return out.join('; ');
	})()`)
	if fit != "" {
		b.layoutFail("buttons wider than their text: " + fit.(string))
	}

	// B2-15: a standalone button has the plain text size, the same as Manage users.
	view(`[data-section="level-colors"]`)
	b.shot("level-colors")
	sizes := b.eval(`(() => ['users-manage', 'cfg-colors-reset'].map((id) => getComputedStyle(document.getElementById(id)).fontSize).join())()`).(string)
	if s := strings.Split(sizes, ","); s[0] != s[1] {
		t.Errorf("Manage users and Reset to default font sizes %s, want one size", sizes)
	}

	// B2-10, C1-19: a section entry starts right of its topic, and a router entry right of its section. A topic has the
	// kit's own padding of a vertical tab (bl-tabs--vertical).
	ind := b.eval(`(() => {
		const toc = document.getElementById('settings-toc');
		const r = document.createElement('button');
		r.className = 'bl-tab sode__toc-router';
		r.textContent = 'Router B';
		toc.querySelector('.sode__toc-sec').after(r);
		const pad = (e) => parseFloat(getComputedStyle(e).paddingInlineStart);
		const out = [pad(toc.querySelector('.sode__toc-topic')), pad(toc.querySelector('.sode__toc-sec')), pad(r)];
		r.remove();
		return out.join();
	})()`).(string)
	want := fmt.Sprintf("%g,%g,%g", b.tokenPx("#settings-toc .bl-tab", "--bl-space-5"), b.tokenPx("#settings-toc .bl-tab", "--bl-space-9"), b.tokenPx("#settings-toc .bl-tab", "--bl-space-10"))
	if ind != want {
		t.Errorf("sidebar topic, section and router padding %s px, want %s", ind, want)
	}

	// Every section is one column, as the kit's settings page, and the Save bar spans that column. Routers, Tie lines
	// and Protects too, so no table row shows past the bar's right end. The column holds a kit table's floor, the big
	// scroll bar's room and the grid's edges (base.css .sode__settings).
	view(`[data-section="routers"]`)
	b.shot("routers")
	b.sameLeft("Settings sections", `[data-section="locks"]`, `[data-section="routers"]`, `[data-section="tie-lines"]`, `[data-section="protects"]`, `[data-section="history"]`, ".bl-savebar")
	widths := func() string {
		return b.eval(`[...['locks', 'history', 'routers', 'tie-lines', 'protects'].map((s) => '[data-section="' + s + '"]'), '.bl-savebar'].map((s) => document.querySelector(s).getBoundingClientRect().width).join()`).(string)
	}
	colW := b.tokenPx("#settings-view > .sode__group", "--sode-settings-w")
	if got, w := widths(), strings.TrimSuffix(strings.Repeat(fmt.Sprintf("%g,", colW), 6), ","); got != w {
		t.Errorf("section and Save bar widths %s, want %s", got, w)
	}
	// Nothing in a section goes past the column's right end.
	if over := evalText(b, `(() => {
		const end = document.querySelector('.bl-savebar').getBoundingClientRect().right + 0.5;
		return [...document.querySelectorAll('#settings-view > .sode__group *')].filter((n) => n.getClientRects().length && !n.closest('[aria-hidden="true"]') && n.getBoundingClientRect().right > end).slice(0, 3).map((n) => n.className || n.tagName).join('; ');
	})()`); over != "" {
		t.Errorf("past the Save bar's right end: %s", over)
	}

	// The sticky Save bar covers no control that has focus: Tab from the top of Settings stops each one above the bar.
	// Reduced motion, so each focus scroll ends before the next Tab (the kit scrolls smoothly).
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	b.eval(`scrollTo(0, 0); document.getElementById('settings-find').focus(); true`)
	var under []string
	for i := 0; i < 400; i++ {
		b.key("Tab", "Tab", 9, "")
		hit := evalText(b, `(() => {
			const e = document.activeElement, bar = document.querySelector('.bl-savebar');
			if (!e || bar.contains(e)) return 'bar';
			if (!e.closest('#settings-view > .sode__group') || !e.getClientRects().length) return '';
			const r = e.getBoundingClientRect(), top = bar.getBoundingClientRect().top;
			return r.bottom > top + 0.5 ? (e.id || e.className) + ' ends ' + (r.bottom - top).toFixed(1) + ' px under the bar' : '';
		})()`)
		if hit == "bar" {
			break
		}
		if hit != "" {
			under = append(under, hit)
		}
	}
	if len(under) > 0 {
		t.Errorf("controls under the Save bar when they take focus: %s", strings.Join(under, "; "))
	}
	// Also while the bar holds its two notes and is three lines high.
	b.eval(`(() => {
		const err = document.getElementById('settings-err');
		err.textContent = 'Not saved. User "Cy" has no valid PIN.';
		err.hidden = false;
		document.getElementById('settings-unsaved').hidden = false;
		scrollTo(0, document.body.scrollHeight);
		return true;
	})()`)
	b.waitFor("the bar grows", `parseFloat(document.documentElement.style.getPropertyValue('--sode-savebar-h')) > 2 * document.getElementById('settings-save').offsetHeight`)
	if hit := evalText(b, `(() => {
		const bar = document.querySelector('.bl-savebar'), out = [];
		for (const e of document.querySelectorAll('#account .sode__acct-btns > .bl-btn')) {
			if (!e.getClientRects().length) continue;
			e.focus();
			const r = e.getBoundingClientRect(), top = bar.getBoundingClientRect().top;
			if (r.bottom > top + 0.5) out.push(e.id + ' ends ' + (r.bottom - top).toFixed(1) + ' px under the bar');
		}
		return out.join('; ');
	})()`); hit != "" {
		t.Errorf("My user buttons under the three-line Save bar when they take focus: %s", hit)
	}
	b.check()
}
