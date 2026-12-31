package app

import (
	"fmt"
	"math"
	"testing"

	"github.com/sethdotfm/sode/internal/swp08"
)

// Browser checks of what Home says before, during and after a take. Take gives the number of routes in each place:
// Home, the Confirm, the Presets dialog and the slider of the phone. The width of each button does not change.
func TestChromeTakeCountsRoutes(t *testing.T) {
	b, a := presetsDialogApp(t)
	b.eval(loadCore)
	word := func(id string) string {
		return fmt.Sprintf(`document.getElementById('%s').firstChild.textContent.trim()`, id)
	}
	width := func(id string) float64 { x := b.boxes("#" + id)[0]; return math.Round((x.Right-x.Left)*10) / 10 }
	one := width("patch")
	popTyped(b, "src", "CAM 2")
	for _, d := range []string{"DSM 1", "DSM 2"} {
		popTyped(b, "dst", d)
		b.eval(`document.getElementById('dst-add').click(); true`)
	}
	popTyped(b, "dst", "DSM 3")
	b.waitFor("Home counts the chips and the box", word("patch")+` === 'Take 3'`)
	if w := width("patch"); w != one {
		t.Errorf("Take is %v px wide with a count and %v px without", w, one)
	}
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the Confirm counts them", `!document.getElementById('confirm').hidden && `+word("confirm-ok")+` === 'Take 3'`)
	b.shot("confirm")
	wide := width("confirm-ok")
	holdDst(a, routerUIDs(a)[0], simDst, swp08.KindProtect, true)
	b.waitFor("a protected destination does not count", word("confirm-ok")+` === 'Take 2' && `+word("patch")+` === 'Take 2'`)
	if w := width("confirm-ok"); w != wide {
		t.Errorf("the Take of the Confirm is %v px wide with 2 routes and %v px with 3", w, wide)
	}
	for _, id := range []string{"patch", "confirm-ok"} {
		b.eval(fmt.Sprintf(`(() => { const n = document.getElementById('%s').firstChild; n.textContent = 'Take 999'; return true; })()`, id))
	}
	if p, c := width("patch"), width("confirm-ok"); p != one || c != wide {
		t.Errorf("no room for Take 999: Home %v px, want %v. Confirm %v px, want %v", p, one, c, wide)
	}
	b.eval(`document.getElementById('confirm-cancel').click(); true`)

	openPresetsMore(b)
	b.waitFor("a preset of one route", presetsName+` === 'Studio' && `+word("presets-take")+` === 'Take'`)
	narrow := width("presets-take")
	b.eval(`document.querySelector('#presets-list [data-ref="global:p2"]').click(); true`)
	b.waitFor("the preset counts its routes", presetsName+` === 'Wall' && `+word("presets-take")+` === 'Take 2'`)
	b.shot("presets")
	if w := width("presets-take"); w != narrow {
		t.Errorf("Take in the Presets dialog is %v px wide with a count and %v px without", w, narrow)
	}
	b.check()
}

func TestChromePhoneSliderCountsRoutes(t *testing.T) {
	b, _, url := phoneApp(t)
	for _, v := range []phoneView{phoneViews[0], phoneViews[3]} {
		b.phoneOpen(v, url)
		b.eval(`(async () => {
			const c = await import('/core.js'), h = await import('/presets.js'), p = await import('/plans.js');
			h.boxHost().confirm(p.patchPlan(c.srcItem(10), Array.from({ length: 12 }, (_, i) => c.dstItem(i)), [1]));
			return true;
		})()`)
		b.waitFor("the slider counts the routes", `!document.getElementById('m-sheet').hidden && document.getElementById('m-slide-label').textContent === 'Slide to take 12' && document.getElementById('m-slide-handle').getAttribute('aria-label') === 'Slide to take 12'`)
		b.shot("slider-" + v.scale)
		if over := b.eval(`(() => { const l = document.getElementById('m-slide-label').getBoundingClientRect(), h = document.getElementById('m-slide-handle').getBoundingClientRect(), s = document.getElementById('m-slide').getBoundingClientRect(); return l.left < h.right - 1 || l.right > s.right || l.height > s.height; })()`); over != false {
			t.Errorf("%s: the words of the slider do not fit", v)
		}
	}
	b.check()
}

// With the Server link down, Enter says that nothing was sent and names the link that is down. Each block of routes says
// that they are the last known ones, until the link is back. The same words head the routes on both sides.
func TestChromeHomeSaysServerLinkDown(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	stillPage{tab: b, url: srv.URL}.home(false)
	popTyped(b, "src", simSrcName)
	popTyped(b, "dst", "DSM 1")
	heads := func(root string) string {
		return `[...document.querySelectorAll('` + root + ` .sode__under-head')].map((n) => [...n.querySelectorAll('span')].map((x) => x.textContent).join(' / ')).join('|')`
	}
	b.waitFor("one heading on each side", heads("#src-under")+` === 'Currently on 1 destination' && `+heads("#dst-under")+` === 'Currently on 3 DSM1'`)
	b.eval(loadCore)
	// The next sockets do not open until the page has its own WebSocket back.
	b.eval(`(() => { window.__ws = WebSocket; window.WebSocket = class { close() {} }; const { ws } = window.__core.S; ws.onmessage = null; ws.onclose(); return true; })()`)
	b.waitFor("the routes are the last known ones", heads("#src-under")+` === 'Currently on 1 destination / Last known' && `+heads("#dst-under")+` === 'Currently on 3 DSM1 / Last known'`)
	b.eval(`document.getElementById('lvl').focus(); true`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("nothing was sent", `document.getElementById('result').textContent.includes('This browser is not connected to Sode. Nothing was sent. The boxes keep the route.')`)
	b.shot("down")
	b.waitFor("the page tries again", `!!window.__core.S.ws`)
	b.eval(`window.WebSocket = window.__ws; window.__core.S.ws.onclose(); true`)
	b.waitFor("the link is back", heads("#dst-under")+` === 'Currently on 3 DSM1'`)
	b.check()
}

// Text that matches nothing says so in the list, and Enter says it one time and marks the box. A protected destination
// has its badge in the list. An empty Source has the error edge only after a press on Take or Enter.
func TestChromeMatchListSays(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t, "SIM_PROTECTS=2:1:99"))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	stillPage{tab: b, url: srv.URL}.home(false)
	typeIn := func(id, text string) {
		b.eval(`(() => { const t = document.getElementById('` + id + `'); t.focus(); t.value = '` + text + `'; t.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	}
	marked := func(id string) string {
		return `document.getElementById('` + id + `').getAttribute('aria-invalid') === 'true'`
	}
	b.waitFor("the names", `import('/core.js').then((m) => m.routerData('').dsts.length > 1 && m.routerData('').srcs.length > 1)`)

	typeIn("src", "zzzz")
	b.waitFor("the list says it", `document.getElementById('src-menu').textContent === 'No source matches "zzzz".'`)
	b.shot("nomatch")
	b.eval(`window.__said = 0; new MutationObserver(() => { if (document.getElementById('box-say').textContent) window.__said++; }).observe(document.getElementById('box-say'), { childList: true }); true`)
	realKey(b, "Enter", "Enter", 13)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter marks the box and keeps the row", marked("src")+` && !document.getElementById('src-menu').hidden && window.__said === 1 && document.getElementById('box-say').textContent === 'No source matches "zzzz".'`)
	typeIn("src", "")
	b.waitFor("a change takes the edge away", `!(`+marked("src")+`)`)
	typeIn("dst", "zzzz")
	b.waitFor("the Destination list says it", `document.getElementById('dst-menu').textContent === 'No destination matches "zzzz".'`)

	typeIn("dst", "DSM")
	b.waitFor("the protected row", `/DSM1.*Protected$/.test(document.querySelector('#dst-menu [role="option"]').innerText.replace(/\s+/g, ' ').trim()) && document.querySelectorAll('#dst-menu .bl-badge').length === 1`)
	b.shot("protected")
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter picks the destination", `document.getElementById('dst').value === 'DSM1' && document.activeElement.id === 'src'`)
	b.eval(`document.getElementById('lvl').focus(); true`)
	if b.eval(marked("src")).(bool) {
		t.Error("the empty Source has the error edge with no take")
	}
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("Take marks the empty Source", marked("src")+` && document.activeElement.id === 'src'`)
	b.eval(`document.getElementById('lvl').focus(); document.getElementById('src').focus(); true`)
	b.waitFor("a focus takes the edge away", `!(`+marked("src")+`)`)
	popTyped(b, "src", simSrcName)
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the refusal says that nothing was sent", `document.querySelector('#result .sode__banner').textContent.includes('Nothing was sent.')`)
	b.check()
}

// The phone's list gives the same words and the same badge.
func TestChromePhoneMatchListSays(t *testing.T) {
	b, a, url := phoneApp(t)
	holdDst(a, routerUIDs(a)[0], 2, swp08.KindProtect, true)
	b.phoneOpen(phoneViews[0], url)
	b.eval(`document.getElementById('m-src').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "zzzz"})
	b.waitFor("the list says it", `document.getElementById('m-matches').textContent === 'No source matches "zzzz".'`)
	b.shot("nomatch")
	b.eval(`document.getElementById('m-cancel').click(); document.getElementById('m-src').focus(); document.getElementById('m-go').click(); true`)
	b.waitFor("the Destination step", `document.getElementById('m-bar').dataset.step === 'dst'`)
	b.call("Input.insertText", map[string]any{"text": "DSM"})
	b.waitFor("the protected row", `[...document.querySelectorAll('#m-matches [role="option"]')].filter((r) => /DSM1.*Protected/s.test(r.innerText)).length === 1`)
	b.waitFor("each row has its + in the window", `document.querySelectorAll('#m-matches .sode__menu-add').length > 1 && [...document.querySelectorAll('#m-matches .sode__menu-add')].every((n) => n.getBoundingClientRect().right <= innerWidth)`)
	b.shot("protected")
	b.check()
}

// An Undo shows the same table as a take. With three routes, the key sentence is in the window, out of the part that
// scrolls, and no swatch touches a row line.
func TestChromeUndoShowsTheTable(t *testing.T) {
	b, a := confirmPage(t, false)
	if rec := apiPost(a, "/api/v1/takes", userKey(t, a, "Ana"), `{"routes":[{"src":20,"dst":60},{"src":20,"dst":61},{"src":20,"dst":62}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	undo := `[...document.querySelectorAll('#history button')].find((n) => n.textContent.trim() === 'Undo all' && !n.disabled)`
	// Each route comes into the Group with its own answer from the router.
	b.waitFor("the take in History with its three routes", `!!`+undo+` && document.querySelector('.sode__hist-group [aria-expanded]:not([aria-haspopup])')?.textContent.includes('3')`)
	b.eval(undo + `.click(); true`)
	b.waitFor("the Undo Confirm", `!document.getElementById('confirm').hidden && document.getElementById('confirm-title').textContent === 'Confirm undo'`)
	b.shot("undo")
	b.waitFor("the table of a take", `[...document.querySelectorAll('#confirm-body thead th')].map((n) => n.textContent).join() === 'Destination,Currently,Will get' && document.querySelectorAll('#confirm-body tbody tr').length === 3`)
	if bad := evalText(b, `(() => {
		const p = document.getElementById('confirm-prompt'), r = p.getBoundingClientRect(), bad = [];
		if (!/^Press [A-Z]/.test(p.textContent)) bad.push('the key sentence is ' + p.textContent);
		if (r.height < 10 || r.bottom > innerHeight || r.top < document.getElementById('confirm-body').getBoundingClientRect().bottom - 1) bad.push('the key sentence is not under the body and in the window');
		for (const s of document.querySelectorAll('#confirm-body .sode-preview__levels')) if (s.closest('td').getBoundingClientRect().bottom - s.getBoundingClientRect().bottom < 4) bad.push('swatches touch the row line');
		return bad.join(', ');
	})()`); bad != "" {
		t.Error(bad)
	}
	b.check()
}

// With the match list of the phone open, the heading over it says what is on the destination now.
func TestChromePhoneSourceOverTheList(t *testing.T) {
	b, _, url := phoneApp(t)
	for _, v := range phoneViews {
		b.phoneOpen(v, url)
		b.eval(`document.getElementById('m-src').focus(); true`)
		b.call("Input.insertText", map[string]any{"text": "CAM 2"})
		b.waitFor("the matches", `!document.getElementById('m-matches').hidden`)
		b.eval(`document.getElementById('m-go').click(); true`)
		b.waitFor("the Destination step", `document.getElementById('m-bar').dataset.step === 'dst'`)
		b.phoneSize(v.w, v.kbd)
		b.call("Input.insertText", map[string]any{"text": "DSM"})
		b.waitFor("the heading", `/^Currently on 3 DSM1: ?3 CG1 Fill ?all levels$/.test(document.querySelector('#m-now .sode-m__now-head')?.textContent)`)
		b.shot(fmt.Sprintf("%d-%s", v.w, v.scale))
		if bad := b.eval(phoneInView("#m-now .sode-chip--src")).(string); bad != "" {
			t.Errorf("%v: %s", v, bad)
		}
	}
	b.check()
}

// The phone says Take with the number of routes, and Clear for the button that empties the boxes. No number changes the
// width of Take. In History the person has a line of their own.
func TestChromePhoneTakeAndClear(t *testing.T) {
	b, a, url := phoneApp(t)
	if rec := apiPost(a, "/api/v1/takes", userKey(t, a, "Ana"), `{"routes":[{"src":20,"dst":60}]}`, nil); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	for _, v := range phoneViews {
		b.phoneOpen(v, url)
		b.waitFor("the person under the levels", `(() => { const f = document.querySelector('#m-recent-list .sode-m__recent-face'), by = f?.querySelector('.sode-m__recent-by'); return !!by && by.textContent.includes('Ana') && by.getBoundingClientRect().top >= f.querySelector('.sode-m__recent-levels').getBoundingClientRect().bottom; })()`)
		b.shot(fmt.Sprintf("history-%d-%s", v.w, v.scale))
		b.phoneType(v, "src", "CAM 2")
		b.waitFor("the matches", `!document.getElementById('m-matches').hidden`)
		b.eval(`document.getElementById('m-go').click(); true`)
		for _, n := range []string{"DSM1", "DSM2", "DSM3"} {
			b.call("Input.insertText", map[string]any{"text": n})
			b.waitFor("the match "+n, `document.querySelector('#m-matches [role="option"]')?.textContent.includes('`+n+`')`)
			b.eval(`document.getElementById('m-add').click(); true`)
		}
		b.eval(`document.getElementById('m-go').click(); true`)
		b.waitFor("Take 3 and Clear", `document.getElementById('m-go').textContent === 'Take 3' && document.getElementById('m-cancel').textContent === 'Clear'`)
		b.shot(fmt.Sprintf("take-%d-%s", v.w, v.scale))
		if got := evalText(b, `(() => { const g = document.getElementById('m-go'), w = g.getBoundingClientRect().width; g.textContent = 'Take 999'; const r = g.getBoundingClientRect(); return Math.abs(r.width - w) < 0.1 && g.scrollWidth <= g.clientWidth && r.right <= innerWidth ? '' : w + ' to ' + r.width + ', ' + g.scrollWidth + ' in ' + g.clientWidth; })()`); got != "" {
			t.Errorf("%v: Take 999 has no room: %s", v, got)
		}
	}
	b.check()
}

// In a narrow window, Last and Next cut the name and keep the number and the count, and the tip has it all. The strip of
// the presets shows the whole focus ring of a preset.
func TestChromeChipsKeepTheCount(t *testing.T) {
	b, a := presetsDialogApp(t)
	_ = a
	b.eval(`localStorage.setItem('sode-last-take', JSON.stringify({ src: [10, ''], dsts: [[60, ''], [61, ''], [62, '']], levels: [1, 2] })); true`)
	b.call("Page.reload", nil)
	sizeTo(b, 1024, 768)
	chip := `document.getElementById('last-dst')`
	b.waitFor("the Last chip", `!!`+chip+`?.querySelector('.sode__last-more')`)
	if got := evalText(b, `(() => {
		const c = `+chip+`, m = c.querySelector('.sode__last-more').getBoundingClientRect(), r = c.getBoundingClientRect(), n = c.querySelector('.sode__last-name').getBoundingClientRect(), bad = [];
		if (!c.textContent.endsWith(' +2')) bad.push('the text is ' + c.textContent);
		if (m.width < 8 || m.right > r.right || m.left < n.right - 0.5) bad.push('the count is cut or covered');
		if (n.width < 16) bad.push('the number has ' + n.width + ' px');
		if (!/^Last destination: 63 .+ \+2 \(/.test(c.dataset.sodeTip)) bad.push('the tip is ' + c.dataset.sodeTip);
		return bad.join(', ');
	})()`); got != "" {
		t.Error(got)
	}
	b.shot("chips")
	b.waitFor("the presets", `!!document.querySelector('#patch-view .sode__presets .sode__sets-run .sode__set')`)
	b.eval(`document.querySelector('#patch-view .sode__presets .sode__sets-run .sode__set').focus({ focusVisible: true }); document.activeElement.scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
	b.shot("ring")
	if got := evalText(b, `(() => {
		const c = document.activeElement, r = c.getBoundingClientRect(), p = c.closest('.sode__sets-run').getBoundingClientRect(), s = getComputedStyle(c);
		const ring = parseFloat(s.outlineWidth) + parseFloat(s.outlineOffset);
		return ring >= 4 && r.left - p.left >= ring && r.top - p.top >= ring && p.bottom - r.bottom >= ring ? '' : 'a ring of ' + ring + ' px has ' + [r.left - p.left, r.top - p.top, p.bottom - r.bottom].join(', ');
	})()`); got != "" {
		t.Error(got)
	}
	b.check()
}
