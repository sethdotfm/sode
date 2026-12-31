package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The take Confirm's preview table: one row for each destination with its levels, what it has now (Currently) and the
// source it will get. A route already there is grey and says so, and the take still sends it. A take of 40 routes
// with a long name scrolls inside the table and nothing goes past the dialog at any width, Density or Scale.
func TestChromeTakePreview(t *testing.T) {
	b := startBrowser(t)
	long := "Studio Program Return Feed With A Very Long Router Name"
	names := filepath.Join(t.TempDir(), "names")
	if err := os.WriteFile(names, []byte("dst 40 "+long+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sim := startSim(t, "SIM_NAMES_FILE="+names)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("17 level picks", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	typed := func(id, text string) {
		b.eval(`document.getElementById('` + id + `').focus(); true`)
		b.call("Input.insertText", map[string]any{"text": text})
		b.waitFor(id+" lists matches", `!document.getElementById('`+id+`-menu').hidden`)
	}
	cancel := func() {
		b.eval(`document.getElementById('confirm-cancel').click(); true`)
		b.waitFor("the confirm closes", `document.getElementById('confirm').hidden`)
		b.eval(`document.getElementById('src').focus(); true`)
		realKey(b, "Escape", "Escape", 27)
		b.waitFor("Esc clears the boxes", `!document.getElementById('src').value && document.getElementById('dst-chips').hidden`)
	}

	// DSM2 gets CAM 2 first, so the next take finds it already there.
	popTyped(b, "src", "CAM 2")
	typed("dst", "DSM 2")
	realKey(b, "Enter", "Enter", 13)
	gridConfirm(b)
	b.eval(`import('./core.js').then((m) => { window.__core = m; return true; })`)
	b.waitFor("the page has DSM2 on CAM 2", `(() => {
		const r = window.__core.routerData('');
		const cam = [...r.srcBy.values()].find((i) => i.name === 'CAM 2');
		const dsm = [...r.dstBy.values()].find((i) => i.name === 'DSM2');
		const t = r.tally.get(dsm.n);
		return !!t && t.size > 0 && [...t.values()].every((s) => s === cam.n);
	})()`)
	b.waitFor("the boxes are clear after the take", `!document.getElementById('src').value`)

	popTyped(b, "src", "CAM 2")
	typed("dst", "DSM 1-3")
	b.waitFor("three DSM rows", `document.querySelectorAll('#dst-menu [role="option"]').length === 3`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the confirm opens", `!document.getElementById('confirm').hidden`)
	if h := b.eval(`document.querySelector('#confirm-body .sode-preview__head').textContent`).(string); h != "3 routes, 2 changes, 1 already there" {
		t.Errorf("the head line is %q", h)
	}
	if heads := b.eval(`[...document.querySelectorAll('#confirm-body .sode-preview thead th')].map((h) => h.textContent).join('|')`).(string); heads != "Destination|Currently|Will get" {
		t.Errorf("the column heads are %q", heads)
	}
	if n := b.eval(`document.querySelectorAll('#confirm-body .sode-preview__head .bl-num').length`).(float64); n != 3 {
		t.Errorf("the head line has %v numbers in bl-num, want 3", n)
	}
	if !b.eval(`(() => { const s = document.querySelector('#confirm-body .sode-preview__scroll'); return s.tabIndex === 0 && s.getAttribute('role') === 'region'; })()`).(bool) {
		t.Error("the table's scroll region takes no focus")
	}
	// A cell's text without its phone head (sode-preview__cellhead, hidden on the desktop).
	rows := b.eval(`(() => {
		const text = (c) => [...c.childNodes].filter((n) => !n.classList?.contains('sode-preview__cellhead')).map((n) => n.textContent).join('');
		return JSON.stringify([...document.querySelectorAll('#confirm-body .sode-preview tbody tr')].map((r) => ({
			dst: r.querySelector('.sode-preview__name').textContent, state: r.dataset.state, grey: r.classList.contains('bl-text-muted'),
			bar: !!r.cells[0].querySelector('.sode-preview__levels'), now: text(r.cells[1]), will: text(r.cells[2]),
		})));
	})()`).(string)
	for _, want := range []string{
		`{"dst":"3 DSM1","state":"change","grey":false,"bar":true,`,
		`{"dst":"4 DSM2","state":"there","grey":true,"bar":true,"now":"14 CAM 2","will":"14 CAM 2Already there"}`,
		`{"dst":"5 DSM3","state":"change","grey":false,"bar":true,`,
	} {
		if !strings.Contains(rows, want) {
			t.Errorf("the preview rows are %s, want %s", rows, want)
		}
	}
	b.shot("preview")
	// The row already there is still sent: the Group has all three routes.
	gridConfirm(b)
	lastGroup(t, a, ana, 3)

	// 40 routes with a long name: the table scrolls inside its panel and nothing goes past the dialog or the window.
	popTyped(b, "src", "CAM 2")
	typed("dst", "20-59")
	b.waitFor("40 rows", `document.querySelectorAll('#dst-menu [role="option"]').length === 40`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the confirm opens", `!document.getElementById('confirm').hidden`)
	b.waitFor("40 rows", `document.querySelectorAll('#confirm-body .sode-preview tbody tr').length === 40`)
	// The router keeps 12 characters of a name.
	if body := b.eval(`document.getElementById('confirm-body').textContent`).(string); !strings.Contains(body, long[:12]) {
		t.Fatalf("the preview has no %q", long[:12])
	}
	fits := `(() => {
		const s = document.querySelector('#confirm-body .sode-preview__scroll');
		const d = document.getElementById('confirm-dialog').getBoundingClientRect();
		const out = [];
		if (s.scrollHeight <= s.clientHeight) out.push('the table does not scroll');
		if (s.dataset.bigscroll !== 'xy') out.push('no big scroll bar');
		if (s.scrollWidth > s.clientWidth + 1) out.push('the table scrolls sideways: ' + s.scrollWidth + ' > ' + s.clientWidth);
		if (d.right > innerWidth + 1 || d.left < -1) out.push('the dialog goes past the window');
		for (const c of document.querySelectorAll('#confirm-body .sode-preview td')) {
			const r = c.getBoundingClientRect();
			if (r.right > d.right + 1) { out.push('a cell goes past the dialog'); break; }
		}
		return out.join('; ');
	})()`
	for _, w := range []int{1920, 1280, 1000} {
		for _, s := range []struct{ scale, density string }{{"100", "1"}, {"100", "2"}, {"100", "3"}, {"150", "2"}} {
			b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": 900, "deviceScaleFactor": 1, "mobile": false})
			b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); m.setPref('density', '%s'); return true; })`, s.scale, s.density))
			b.waitFor("the page takes the Scale", `document.documentElement.dataset.scale === '`+s.scale+`'`)
			got := ""
			for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(50 * time.Millisecond) {
				if got = b.eval(fits).(string); got == "" || time.Now().After(deadline) {
					break
				}
			}
			if got != "" {
				t.Errorf("at %d px, Scale %s, Density %s: %s", w, s.scale, s.density, got)
			}
		}
	}
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', ''); m.setPref('density', ''); return true; })`)
	cancel()
	b.check()

	// The phone's Confirm sheet shows the same table at 320 px and 390 px. Each row is a stack of its cells, so rows
	// wrap at Scale 150 too and nothing scrolls sideways (WCAG 1.4.10).
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	for _, w := range []int{390, 320} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": 844, "deviceScaleFactor": 1, "mobile": true})
		b.open(srv.URL + "/")
		b.waitFor("the phone layout", `document.documentElement.dataset.blLayout === 'phone'`)
		b.waitFor("names", `document.getElementById('m-ws-dot').dataset.state === 'ok'`)
		for _, scale := range []string{"100", "150"} {
			b.eval(`import('./device.js').then((m) => { m.setPref('scale', '` + scale + `'); return true; })`)
			b.waitFor("the page takes the Scale", `document.documentElement.dataset.scale === '`+scale+`'`)
			// The sheet's own module draws it, with a plan as the phone's Take gives it.
			b.eval(`Promise.all([import('./core.js'), import('./plans.js'), import('./mobileconfirm.js')]).then(([c, p, m]) => {
				const r = c.routerData('');
				const src = [...r.srcBy.values()].find((i) => i.name === 'CAM 2');
				m.mobileConfirm(() => {}).open(p.patchPlan(src, [...r.dstBy.values()].slice(19, 59), r.levels.map((l) => l.ui)));
				return true;
			})`)
			b.waitFor("the sheet shows 40 rows", `!document.getElementById('m-sheet').hidden && document.querySelectorAll('#m-sheet-body .sode-preview tbody tr').length === 40`)
			phone := `(() => {
				const s = document.querySelector('#m-sheet-body .sode-preview__scroll');
				const w = document.documentElement.clientWidth;
				const out = [];
				if (s.scrollWidth > s.clientWidth + 1) out.push('the table scrolls sideways: ' + s.scrollWidth + ' > ' + s.clientWidth);
				if (s.getBoundingClientRect().right > w + 1) out.push('the table panel goes past the window');
				if (document.getElementById('m-sheet-body').getBoundingClientRect().right > w + 1) out.push('the sheet goes past the window');
				const p = s.getBoundingClientRect();
				for (const c of s.querySelectorAll('td')) {
					const r = c.getBoundingClientRect();
					if (r.right > p.right + 1) { out.push('a cell goes past the panel'); break; }
				}
				const head = s.querySelector('tbody tr .sode-preview__cellhead');
				if (!head?.offsetParent) out.push('a cell has no head');
				return out.join('; ');
			})()`
			if got := b.eval(phone).(string); got != "" {
				t.Errorf("phone at %d px, Scale %s: %s", w, scale, got)
			}
			b.shot(fmt.Sprintf("phone-%d-%s", w, scale))
			b.eval(`document.getElementById('m-sheet-cancel').click(); true`)
			b.waitFor("the sheet closes", `document.getElementById('m-sheet').hidden`)
		}
	}
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', ''); return true; })`)
	b.check()
}
