package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// histMenu opens the three dots menu of the first History row in root and runs item ("redo" or "save").
func histMenu(b *tab, root, item string) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`(() => { const m = document.querySelector(%q); m.scrollIntoView({ block: 'center', behavior: 'instant' }); m.click(); return true; })()`, root+" .sode__hist-more-btn"))
	b.waitFor("the row's menu", `!!document.activeElement?.closest('.sode-more__menu')`)
	b.eval(fmt.Sprintf(`document.querySelector('.sode-more__menu [data-item="%s"]').click(); true`, item))
}

// The three dots menu of a History row: Redo and Save as preset, by mouse and keyboard. A new entry does not move the
// row while the menu is open. Save as preset adds the routes to a preset that is there, or replaces its routes. Keyboard
// mode scrolls down to History and a focus on a box scrolls to the top. The Last chip of Levels has the color bar.
func TestChromeHistoryMenu(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	for d := 2; d < 14; d++ {
		if rec := apiPost(a, "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":%d,"dst":%d,"levels":[1,3]}]}`, d+3, d), nil); rec.Code != 200 {
			t.Fatalf("take: %d %s", rec.Code, rec.Body)
		}
	}
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 800, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("the rows", `document.querySelectorAll('#history .sode__hist-more-btn').length >= 10 && document.fonts.status === 'loaded'`)

	// Keyboard mode and back.
	top := `document.querySelector('.sode__history').getBoundingClientRect().top`
	b.eval(`document.getElementById('src').focus(); true`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc goes to Keyboard mode with History at the top, or as far as the page goes", `document.activeElement.id === 'history' && scrollY > 0 && (Math.abs(`+top+`) < 2 || scrollY + innerHeight >= document.documentElement.scrollHeight - 2)`)
	b.shot("keyboard")
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc goes back to Source at the top of the page", `document.activeElement.id === 'src' && scrollY === 0`)
	// The way back starts before the scroll down moved.
	for range 4 {
		realKey(b, "Escape", "Escape", 27)
		realKey(b, "Escape", "Escape", 27)
		b.eval(`new Promise((r) => setTimeout(() => r(true), 700))`)
		b.waitFor("two fast presses end at the top", `document.activeElement.id === 'src' && scrollY === 0`)
	}

	// The menu.
	first := `#history > tbody:nth-of-type(3)`
	b.eval(`document.querySelector('` + first + `').scrollIntoView({ block: 'end', behavior: 'instant' }); document.querySelector('` + first + ` .sode__hist-more-btn').focus(); true`)
	realKey(b, "ArrowDown", "ArrowDown", 40)
	b.waitFor("Down opens the menu on Redo", `document.activeElement?.dataset.item === 'redo'`)
	b.waitFor("the menu is whole in the window", `(() => { const r = document.querySelector('.sode-more__menu').getBoundingClientRect(); return r.top >= 0 && r.left >= 0 && r.right <= innerWidth && r.bottom <= innerHeight; })()`)
	b.shot("menu")
	newest := b.eval(`document.querySelector('#history .sode__hist-row').dataset.key`).(string)
	if rec := apiPost(a, "/api/v1/takes", ana, `{"routes":[{"src":3,"dst":20,"levels":[1]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d", rec.Code)
	}
	b.eval(`new Promise((r) => setTimeout(() => r(true), 400))`)
	if got := b.eval(`document.querySelector('#history .sode__hist-row').dataset.key`).(string); got != newest {
		t.Error("a new entry moved the rows under an open menu")
	}
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc closes it, the waiting entry shows and the focus is on the row's button", `!document.querySelector('.sode-more__menu') && document.querySelector('#history .sode__hist-row').dataset.key !== '`+newest+`' && document.activeElement.matches('.sode__hist-more-btn')`)
	// The new entry moved the row down by one.
	first = `#history > tbody:nth-of-type(4)`
	histMenu(b, first, "redo")
	b.waitFor("Redo asks", `!document.getElementById('confirm').hidden && /redo/i.test(document.getElementById('confirm-title').textContent)`)
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	b.waitFor("the confirm closes", `document.getElementById('confirm').hidden`)

	// A Failed row is red until a click on its badge, or until a Retry goes through.
	failed := `document.querySelector('#history .sode__failed')`
	redRow := failed + `.closest('tr').matches('.sode-role--failed')`
	b.eval(failed + `.scrollIntoView({ block: 'center', behavior: 'instant' }); ` + failed + `.focus({ preventScroll: true }); true`)
	// The page can still move from the close of the Confirm, so the place counts when it is still for 400 ms.
	at := b.eval(`(async () => { let y = -1, n = 0; for (let i = 0; i < 100 && n < 8; i++) { n = scrollY === y ? n + 1 : 0; y = scrollY; await new Promise((r) => setTimeout(r, 50)); } return y; })()`).(float64)
	b.shot("failed")
	if got := b.eval(redRow); got != true {
		t.Error("the Failed row has no red strip")
	}
	b.eval(failed + `.click(); true`)
	b.waitFor("the row is plain, and the badge stays with the focus", `!`+redRow+` && `+failed+`.matches('.bl-badge--error') && document.activeElement === `+failed)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 500))`)
	if now := b.eval(`scrollY`).(float64); now != at || at == 0 {
		t.Errorf("the page went from %v to %v at a click on the badge", at, now)
	}
	b.shot("failed-seen")
	b.eval(failed + `.click(); true`)
	b.waitFor("a second click brings the red back", redRow)
	b.eval(`Promise.all([import('./history.js'), import('./core.js')]).then(([h, c]) => {
		const e = c.S.hist.find((x) => !x.ok);
		h.putEntry({ ...e, id: 100000, ok: true, err: '', failed: undefined, retry: e.id });
		c.emit('history');
		return true;
	})`)
	b.waitFor("a Retry that went through makes it Resolved", `!`+failed+` && !document.querySelector('#history .sode-role--failed') && [...document.querySelectorAll('#history .sode__status-text')].some((n) => n.textContent === 'Resolved')`)
	b.eval(`Promise.all([import('./history.js'), import('./core.js')]).then(([h, c]) => { c.S.hist = c.S.hist.filter((x) => x.id !== 100000); c.emit('history'); return true; })`)
	b.waitFor("the Failed row is back", `!!`+failed)

	// Save as preset: a new one, then more routes in it, then other routes in place of them.
	set := func(id, value string) {
		b.eval(fmt.Sprintf(`(() => { const s = document.getElementById(%q); s.value = %s; s.dispatchEvent(new Event('change', { bubbles: true })); return true; })()`, id, value))
	}
	items := `JSON.parse(localStorage.getItem('sode-presets') || '[]').map((p) => p.name + ' ' + p.items.length).join('|')`
	histMenu(b, first, "save")
	b.waitFor("the dialog", `!!document.getElementById('preset-save-name')?.offsetParent && document.getElementById('preset-save-how').disabled`)
	b.eval(`document.getElementById('preset-save-name').select(); true`)
	b.call("Input.insertText", map[string]any{"text": "Show"})
	set("preset-save-scope", `'local'`)
	b.eval(`document.getElementById('preset-save-go').click(); true`)
	b.waitFor("a new preset", items+` === 'Show 1'`)
	into := func(row int, how string) {
		histMenu(b, fmt.Sprintf("#history > tbody:nth-of-type(%d)", row), "save")
		b.waitFor("the dialog again", `!!document.getElementById('preset-save-into')?.offsetParent`)
		set("preset-save-scope", `'local'`)
		set("preset-save-into", `document.getElementById('preset-save-into').options[1].value`)
		b.waitFor("the preset keeps its name", `document.getElementById('preset-save-name').disabled && document.getElementById('preset-save-name').value === 'Show'`)
		set("preset-save-how", "'"+how+"'")
	}
	into(6, "add")
	b.waitFor("the dialog's fields are two even rows", `(() => { const r = ['name', 'scope', 'into', 'how'].map((x) => document.getElementById('preset-save-' + x).getBoundingClientRect()); return Math.abs(r[0].top - r[1].top) < 1 && Math.abs(r[2].top - r[3].top) < 1 && r[2].top > r[0].bottom && r.every((q) => Math.abs(q.width - r[0].width) < 1); })()`)
	b.shot("into")
	b.eval(`document.getElementById('preset-save-go').click(); true`)
	b.waitFor("the routes are added", items+` === 'Show 2'`)
	into(6, "add")
	b.eval(`document.getElementById('preset-save-go').click(); true`)
	b.waitFor("the same routes again are refused", `document.getElementById('preset-save-note').textContent.includes('already')`)
	set("preset-save-how", `'replace'`)
	b.eval(`document.getElementById('preset-save-go').click(); true`)
	b.waitFor("the routes are replaced", items+` === 'Show 1'`)

	// Last levels.
	popTyped(b, "src", "CAM 2")
	popTyped(b, "dst", "DSM 1")
	b.eval(`document.getElementById('lvl').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "1,3"})
	realKey(b, "Enter", "Enter", 13)
	gridConfirm(b)
	b.waitFor("Last levels has the bar with two levels on", `document.querySelectorAll('#last-lvl .sode-level--on').length === 2 && document.querySelectorAll('#last-lvl .sode-level').length === 17`)
	b.eval(`scrollTo({ top: 0, behavior: 'instant' }); true`)
	b.noClip("the Last levels chip", "#last-lvl > .sode__last-text")
	if got := b.eval(`(() => { const c = document.getElementById('last-lvl'), r = c.getBoundingClientRect(); return [...c.querySelectorAll('.sode-level')].every((n) => { const q = n.getBoundingClientRect(); return q.width >= 3 && q.left >= r.left && q.right <= r.right && q.top > c.querySelector('.sode__last-text').getBoundingClientRect().top; }) && Math.abs(r.width - document.getElementById('last-src').getBoundingClientRect().width) < 1; })()`); got != true {
		t.Error("the bar is cut, or the chip is not as wide as the other Last chips")
	}
	b.shot("last")
	b.check()
}

// The Grid popup's band has the main page's Levels box: a change in one is in the other. A right-click on a destination
// steps through the sources of its breakaway, and the name stays under the pointer.
func TestChromeGridPopupLevels(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	if rec := apiPost(a, "/api/v1/takes", ana, `{"routes":[{"src":30,"dst":6,"levels":[1]},{"src":12,"dst":6,"levels":[2,3]},{"src":50,"dst":6,"levels":[4]}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1000, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("the page", `document.querySelectorAll('#lvl-pick > button').length === 17 && document.fonts.status === 'loaded'`)
	popTyped(b, "src", "CAM 2")
	b.eval(`document.getElementById('lvl').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "1-4"})
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("the popup's Levels box has the main page's levels", `!!document.getElementById('panel-lvl').offsetParent && document.getElementById('panel-lvl').value === '1-4' && document.querySelectorAll('#panel-lvl-pick > [aria-pressed="true"]').length === 4`)
	b.shot("1920")
	b.eval(`document.querySelector('#panel-lvl-pick > button:nth-child(4)').click(); true`)
	b.waitFor("a pick goes to the main page", `document.getElementById('lvl').value === '1-3'`)
	b.eval(gridXp(2, 2) + `.click(); true`)
	b.waitFor("a press stages at the picked levels", `document.getElementById('grid-staged-count').textContent === '1 route' && document.querySelectorAll('#grid-staged-list .sode-level--on').length === 3`)
	b.eval(`document.querySelector('.sode-gridpop__clear').click(); true`)
	b.waitFor("Clear empties both boxes", `document.getElementById('lvl').value === '' && document.getElementById('panel-lvl').value === ''`)
	// The band and every pick are in the window at each width, and a control never covers another.
	for _, c := range []struct {
		w              int
		scale, density string
	}{{1920, "100", "2"}, {1440, "100", "2"}, {1440, "150", "3"}, {1000, "130", "3"}, {1000, "100", "1"}} {
		sizeTo(b, c.w, 1000)
		b.eval(`import('./device.js').then((m) => { m.setPref('scale', '` + c.scale + `'); m.setPref('density', '` + c.density + `'); return true; })`)
		b.waitFor("the Scale", `document.documentElement.dataset.scale === '`+c.scale+`' && document.documentElement.dataset.density === '`+c.density+`'`)
		b.eval(`new Promise((r) => setTimeout(() => r(true), 300))`)
		b.shot(fmt.Sprintf("%d-%s-%s", c.w, c.scale, c.density))
		if got := b.eval(`(() => {
			const box = document.querySelector('.sode-gridpop__box').getBoundingClientRect(), out = [];
			const all = [...document.querySelectorAll('.sode-gridpop__band :is(button, input)')].filter((n) => n.offsetParent && !n.closest('.sode-gridpanel__finds'));
			const at = all.map((n) => n.getBoundingClientRect());
			at.forEach((r, i) => {
				const name = all[i].id || all[i].getAttribute('aria-label') || all[i].textContent;
				if (r.left < box.left || r.right > box.right + 1) out.push(name + ' is outside');
				if (all[i].classList.contains('sode-level') && (r.width < 24 * 0.99 || r.height < 24 * 0.99)) out.push(name + ' is small');
				at.forEach((q, j) => { if (j > i && r.left < q.right - 1 && q.left < r.right - 1 && r.top < q.bottom - 1 && q.top < r.bottom - 1) out.push(name + ' covers ' + (all[j].id || all[j].textContent)); });
			});
			const head = document.querySelector('.sode-gridpop__band .sode__box-head'), label = head.firstElementChild.getBoundingClientRect();
			if (label.right > document.getElementById('panel-lvl').getBoundingClientRect().left) out.push('the Levels label is covered');
			return out.join(', ');
		})()`).(string); got != "" {
			t.Errorf("%d px, Scale %s, Density %s: %s", c.w, c.scale, c.density, got)
		}
	}
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', ''); m.setPref('density', ''); return true; })`)
	sizeTo(b, 1440, 1000)
	b.eval(`(() => { const i = document.getElementById('lvl'); i.value = '1-4'; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	// The picks look the same in the popup and on the main page, and the number of a pick that is off reads (WCAG 1.4.3).
	for _, theme := range []string{"light", "dark"} {
		b.eval(`import('./device.js').then((m) => { m.setPref('theme', '` + theme + `'); return true; })`)
		b.waitFor("the theme", `document.documentElement.dataset.theme === '`+theme+`'`)
		b.eval(`new Promise((r) => setTimeout(() => r(true), 700))`)
		b.shot("picks-" + theme)
		if got := b.eval(`(() => {
			const px = (c) => { const x = Object.assign(document.createElement('canvas'), { width: 1, height: 1 }).getContext('2d'); x.fillStyle = c; x.fillRect(0, 0, 1, 1); return [...x.getImageData(0, 0, 1, 1).data].slice(0, 3); };
			const lum = (c) => { const [r, g, b] = px(c).map((v) => ((v /= 255) <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)); return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
			const out = [], home = [...document.querySelectorAll('#lvl-pick > button')];
			[...document.querySelectorAll('#panel-lvl-pick > button')].forEach((b, i) => {
				const a = getComputedStyle(b), h = getComputedStyle(home[i]);
				if (a.backgroundColor !== h.backgroundColor) out.push('pick ' + (i + 1) + ' differs');
				const [x, y] = [lum(a.color), lum(a.backgroundColor)].sort((p, q) => q - p);
				const ratio = (x + 0.05) / (y + 0.05);
				if (ratio < 4.5) out.push('pick ' + (i + 1) + ' has contrast ' + ratio.toFixed(2));
			});
			return out.join(', ');
		})()`).(string); got != "" {
			t.Errorf("%s: %s", theme, got)
		}
	}
	b.eval(`import('./device.js').then((m) => { m.setPref('theme', 'light'); return true; })`)
	// The kit changes the theme in a view transition, which takes the mouse until it ends.
	b.eval(`new Promise((r) => setTimeout(() => r(true), 700))`)
	sizeTo(b, 1440, 1000)

	// Real right-clicks at one place on the name.
	gridShow(b, 1, 5)
	name := `document.querySelector('#grid-pop .sode-gridpanel__dst[data-dst="6"]')`
	at := b.eval(`(() => { const r = ` + name + `.getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`).([]any)
	for k, src := range []int{30, 12, 50, 6, 30} {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": at[0].(float64) + float64(k), "y": at[1]})
		for _, typ := range []string{"mousePressed", "mouseReleased"} {
			b.call("Input.dispatchMouseEvent", map[string]any{"type": typ, "x": at[0].(float64) + float64(k), "y": at[1], "button": "right", "clickCount": 1})
		}
		b.waitFor(fmt.Sprintf("right-click %d goes to source %d", k+1, src), fmt.Sprintf(`!!document.querySelector('#grid-pop .sode-gridpanel__xp[data-hit][data-src="%d"][data-dst="6"]')`, src))
	}
	b.check()
}
