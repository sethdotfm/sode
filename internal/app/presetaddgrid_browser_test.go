package app

import (
	"fmt"
	"strings"
	"testing"
)

// The Presets dialog's Add routes from patch boxes at 1440 by 900, signed in. The bar's controls sit on the accent with no box
// behind them, and its title starts at the content's left edge. Take reads Add at the same width, adds the boxes'
// patch and sends nothing. The Grid popup says it adds: a crosspoint click adds that route and a destination name adds
// the source it has now. No take reaches the router.
func TestChromePresetAddFromGrid(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	// Source 3 on destination 5 at the default levels, for the name click.
	if rec := apiPost(a, "/api/v1/takes", ana, `{"routes":[{"src":3,"dst":5}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
	}
	tallyHas(t, a, ana, 5, 3)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("17 level picks", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	realClick(b, "#lock-chip-signin")
	b.waitFor("the pad", `document.activeElement?.id === 'lock-name'`)
	typeNameThenPin(b)
	b.waitFor("Signed in as Ana, the Lock gone", `document.querySelector('.sode-lock__who-name')?.textContent === 'Signed in as Ana' && !document.documentElement.hasAttribute('data-sode-lock') && !document.documentElement.hasAttribute('data-sode-lock-on')`)

	// Every take message the page sends from here on.
	b.eval(`(() => {
		window.sentTakes = [];
		const send = WebSocket.prototype.send;
		WebSocket.prototype.send = function (d) {
			if (typeof d === 'string' && /"t":"(take|undo|redo|retry|salvo|protect)\w*"/.test(d)) window.sentTakes.push(d);
			return send.call(this, d);
		};
		return true;
	})()`)
	tallyBefore := apiDo(a, "GET", "/api/v1/tally", ana, nil).Body.String()
	takeW := b.eval(`document.getElementById('patch').getBoundingClientRect().width`).(float64)

	b.eval(`import('/presetdialog.js').then((m) => (m.openPresets(), true))`)
	b.waitFor("the Presets dialog", `!!document.getElementById('presets-new')?.offsetParent`)
	// New opens the Add routes menu.
	b.eval(`document.getElementById('presets-new').click(); true`)
	b.waitFor("the Add routes menu", `!!document.querySelector('#presets [data-item="boxes"]')?.offsetParent`)
	b.eval(`document.querySelector('#presets [data-item="boxes"]').click(); true`)
	b.waitFor("the add bar", `document.documentElement.dataset.sodePick === 'boxes' && !document.querySelector('.sode__pickbar').hidden`)

	b.waitFor("the bar's controls have no box behind them, and Done is an outline on the accent", `(() => {
		const clear = (n) => getComputedStyle(n).backgroundColor === 'rgba(0, 0, 0, 0)';
		const done = [...document.querySelectorAll('.sode__pickbar .bl-btn')].find((x) => !x.hidden && x.textContent === 'Done');
		const add = [...document.querySelectorAll('.sode__pickbar .bl-btn')].find((x) => x.textContent === 'Add');
		return clear(document.querySelector('.sode__pickbar-controls')) && !!done && clear(done) && !!add && !add.offsetParent;
	})()`)
	// The lock chip is a group of the page header, which the bar covers as it covers the header's Grid button. So the
	// title does not move for it: it starts at the content's left edge.
	b.waitFor("the lock chip is in the page header, and the title starts at the content's left edge", `(() => {
		const who = document.querySelector('.sode-lock__who'), t = document.querySelector('.sode__pickbar-title').getBoundingClientRect();
		const page = document.getElementById('patch-view').getBoundingClientRect();
		return !!who.closest('.sode-bar') && Math.abs(t.left - page.left) <= 1;
	})()`)
	b.waitFor("Take reads Add at the same width, in the add colour", `(() => {
		const p = document.getElementById('patch');
		return p.textContent === 'Add' && p.classList.contains('bl-btn--ok') && !p.classList.contains('bl-btn--commit') && !!p.offsetParent && Math.abs(p.getBoundingClientRect().width - `+fmt.Sprint(takeW)+`) < 1;
	})()`)
	b.waitFor("the bar covers the page header edge to edge, at its height", `(() => {
		const p = document.querySelector('.sode__pickbar').getBoundingClientRect(), h = document.querySelector('.sode-bar').getBoundingClientRect();
		return p.left === 0 && Math.abs(p.right - innerWidth) < 1 && Math.abs(p.height - h.height) < 1;
	})()`)
	doneAt := `(() => { const r = [...document.querySelectorAll('.sode__pickbar .bl-btn')].find((x) => x.textContent === 'Done').getBoundingClientRect(); return Math.round(r.left) + ' ' + Math.round(r.top); })()`
	doneWas := b.eval(doneAt)
	settle(b)
	b.shot("bar-light")
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "dark"}}})
	settle(b)
	b.shot("bar-dark")
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{}})
	settle(b)

	// Enter in Source goes to the Destination, as on Home. An empty box that stops Add has the reason under it, and the
	// line has its room from the start.
	high := `document.querySelector('.sode__below').getBoundingClientRect().height`
	b.eval(`document.getElementById('src').focus(); true`)
	room := evalNum(b, high)
	b.call("Input.insertText", map[string]any{"text": "CAM 1"})
	b.waitFor("the matches", `!document.getElementById('src-menu').hidden`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter picks the source and goes to Destination", `!!document.getElementById('src-id').textContent && document.activeElement.id === 'dst' && !document.getElementById('dst').hasAttribute('aria-invalid')`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the reason under Destination", `document.querySelector('#dst-under > .bl-note--error:not([data-slot-off])')?.textContent === 'Choose a destination.' && !document.querySelector('#src-under > .bl-note--error:not([data-slot-off])')`)
	b.shot("needs-destination")
	b.eval(`document.getElementById('clear-all').click(); true`)
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the reason under Source", `document.querySelector('#src-under > .bl-note--error:not([data-slot-off])')?.textContent === 'Choose a source.'`)
	if got := evalNum(b, high); got != room {
		t.Errorf("the reason changed the height under the boxes from %v to %v", room, got)
	}
	// Add adds the boxes' patch to the preset and clears the boxes.
	popTyped(b, "src", "CAM 1")
	popTyped(b, "dst", "DSM1")
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("Add adds a row", `document.querySelector('.sode__pickbar [role=status]').textContent === 'Added 1 route. The preset has 1.' && document.getElementById('src').value === ''`)

	if got := b.eval(doneAt); got != doneWas {
		t.Errorf("Done moved from %v to %v when the note came", doneWas, got)
	}

	// The page's Grid button hides while the bar shows, so the bar has its own: Switch to grid view opens the popup. It says it adds to
	// the preset; its Take is Add and Done ends the mode.
	b.waitFor("Switch to grid view on the bar, before Done", `(() => {
		const g = document.querySelector('.sode__pickbar .sode__pickbar-grid'), d = [...document.querySelectorAll('.sode__pickbar .bl-btn')].find((x) => x.textContent === 'Done');
		return !!g?.offsetParent && g.textContent === 'Switch to grid view' && !!g.querySelector('use[href$="sode-grid"]') && g.getBoundingClientRect().right <= d.getBoundingClientRect().left;
	})()`)
	b.eval(`document.querySelector('.sode__pickbar .sode__pickbar-grid').click(); true`)
	b.waitFor("the popup", `!document.getElementById('grid-pop').hidden && !!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	b.waitFor("the popup says it adds, Take reads Add, Clear goes and Done shows", `(() => {
		const q = (s) => document.querySelector('#grid-pop ' + s);
		return q('.sode-gridpop__adding')?.offsetParent && /^Add routes to /.test(q('.sode-gridpop__adding-msg').textContent) &&
			q('.sode-gridpop__take').textContent === 'Add' && q('.sode-gridpop__take').classList.contains('bl-btn--ok') &&
			!q('.sode-gridpop__clear').offsetParent && !!q('.sode-gridpop__done').offsetParent && !q('.sode-gridpop__shield:not([hidden])')?.offsetParent;
	})()`)
	count := `(document.querySelector('#grid-pop .sode-gridpop__rows')?.textContent ?? '')`
	b.waitFor("the band counts the preset's rows", count+` === '1 route in the preset' && !!document.querySelector('#grid-pop .sode-gridpop__rows').offsetParent`)

	note := `(document.querySelector('#grid-pop .sode-panel__status')?.textContent ?? '')`
	// A crosspoint adds its route and stages nothing.
	gridShow(b, 4, 7)
	b.eval(gridXp(4, 7) + `.click(); true`)
	b.waitFor("the crosspoint adds its route", note+`.startsWith('Added ') && document.querySelector('.sode__pickbar [role=status]').textContent === 'Added 2 routes. The preset has 2.'`)
	if b.eval(gridXp(4, 7) + `.dataset.s === 'staged'`).(bool) {
		t.Fatal("the click staged the route")
	}
	b.waitFor("the added route shows as in the preset, and the count goes up", gridXp(4, 7)+`.dataset.mark === '' && `+count+` === '2 routes in the preset' && /in the preset$/.test(`+gridXp(4, 7)+`.getAttribute('aria-label'))`)
	b.waitFor("its names show that they have a row", `document.querySelector('#grid-pop .sode-gridpanel__src[data-src="4"]')?.dataset.mark === '' && document.querySelector('#grid-pop .sode-gridpanel__dst[data-dst="7"]')?.dataset.mark === ''`)
	if b.eval(gridXp(5, 7) + `?.dataset.mark === ''`).(bool) {
		t.Fatal("a route not in the preset shows as in it")
	}
	// A click on a route already in the preset adds nothing and says so; the bar keeps its count.
	b.eval(gridXp(4, 7) + `.click(); true`)
	b.waitFor("a click on a marked route says it is there", note+` === 'Already in the preset.' && `+count+` === '2 routes in the preset' && document.querySelector('.sode__pickbar [role=status]').textContent === 'Added 2 routes. The preset has 2.'`)
	// Enter on the cursor's crosspoint adds as a click does, and confirms nothing. A second Enter finds it there.
	b.eval(`document.querySelector('#grid-pop .sode-gridpanel__scroll').focus(); true`)
	realKey(b, "ArrowRight", "ArrowRight", 39)
	realKey(b, "ArrowDown", "ArrowDown", 40)
	b.waitFor("the cursor on a crosspoint", `(() => { const c = document.querySelector('#grid-pop .sode-gridpanel__cursor'); return !!c && c.dataset.i === '0' && c.dataset.j === '0'; })()`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter adds the cursor's route", `document.querySelector('.sode__pickbar [role=status]').textContent === 'Added 3 routes. The preset has 3.'`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("a second Enter adds nothing", note+` === 'Already in the preset.'`)
	// The name of destination 5 adds the source it has now.
	b.eval(`document.querySelector('#grid-pop .sode-gridpanel__dst[data-dst="5"]').click(); true`)
	b.waitFor("the destination's name adds its current route", note+`.includes(' from ') && document.querySelector('.sode__pickbar [role=status]').textContent === 'Added 4 routes. The preset has 4.'`)
	b.waitFor("its name says in preset, and the count is 4", `document.querySelector('#grid-pop .sode-gridpanel__dst[data-dst="5"] .sode-gridpanel__held')?.textContent === 'in preset' && `+count+` === '4 routes in the preset'`)
	gridShow(b, 3, 5)
	b.waitFor("its current route shows as in the preset", gridXp(3, 5)+`.dataset.mark === ''`)
	b.shot("popup-light")
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "dark"}}})
	settle(b)
	b.shot("popup-dark")
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{}})
	settle(b)

	// Esc closes the popup only; the add mode stays.
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc closes the popup", `document.getElementById('grid-pop').hidden && document.documentElement.dataset.sodePick === 'boxes'`)
	realKeyMods(b, "e", "KeyE", 69, modCtrl)
	b.waitFor("the popup again", `!document.getElementById('grid-pop').hidden`)
	b.eval(`document.querySelector('#grid-pop .sode-gridpop__done').click(); true`)
	b.waitFor("Done closes the popup and ends the mode", `document.getElementById('grid-pop').hidden && !document.documentElement.dataset.sodePick && document.getElementById('patch').textContent === 'Take'`)

	b.waitFor("the dialog is back", `!!document.getElementById('presets-name')?.offsetParent`)
	// Each row of the table edits its item in place: its text, then Esc reverts it.
	rows := b.eval(`(() => {
		const out = [];
		const parts = [...new Set([...document.querySelectorAll('#presets .sode-presets__row')].map((r) => r.dataset.part))];
		for (const p of parts) {
			document.querySelector('#presets .sode-presets__row[data-part="' + p + '"]').click();
			const ins = [...document.querySelectorAll('#presets [data-editing] input')];
			out.push(ins.map((i) => i.value).join(' | '));
			ins[0].dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		}
		return out.join('\n');
	})()`).(string)
	// Display numbers (router number + 1). A crosspoint stores no levels, as the boxes' Add does with an empty Levels
	// box; a name stores the levels its route has now.
	if want := "5 | 8 | \n1 | 1 | \n4 | 6 | 1-17"; !strings.HasSuffix(rows, "\n"+want) || strings.Count(rows, "\n") != 3 {
		t.Fatalf("the rows are %q, want the boxes' row, then %q", rows, want)
	}
	if got := b.eval(`window.sentTakes.length`).(float64); got != 0 {
		t.Fatalf("the page sent %v take messages: %v", got, b.eval(`window.sentTakes`))
	}
	if now := apiDo(a, "GET", "/api/v1/tally", ana, nil).Body.String(); now != tallyBefore {
		t.Fatal("the router's tally changed while adding to the preset")
	}
	// The spy sees a real take: Take again takes.
	// The rows are unsaved, so Close warns once and closes on the second press.
	b.eval(`document.getElementById('presets-close').click(); document.getElementById('presets-close').click(); true`)
	b.waitFor("the dialog closes", `document.getElementById('presets').hidden`)
	popTyped(b, "src", "CAM 1")
	popTyped(b, "dst", "DSM1")
	b.eval(`document.getElementById('patch').click(); true`)
	gridConfirm(b)
	b.waitFor("the spy sees the take", `window.sentTakes.length === 1`)
	b.check()
}

// settle waits for the theme's colour transitions to end before a shot.
func settle(b *tab) {
	b.eval(`new Promise((r) => setTimeout(() => requestAnimationFrame(() => r(true)), 600))`)
}
