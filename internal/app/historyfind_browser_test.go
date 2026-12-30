package app

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

const (
	histMarked  = `[...document.querySelectorAll('#history tr.bl-selected')].length`
	histCurrent = `(document.querySelector('#history tr[aria-current]')?.dataset.key ?? '')`
	histFoundN  = `document.querySelector('#history-find .sode__find-count').textContent`
	histRowsN   = `document.querySelectorAll('#history tr[data-key]').length`
)

// histFindApp has 30 takes, newest first: each third one is from source 3 (n 2), the rest from source 9.
func histFindApp(t *testing.T) (*App, string) {
	t.Helper()
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	key := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, key)
	for i := range 30 {
		src := 8
		if i%3 == 0 {
			src = 2
		}
		body := fmt.Sprintf(`{"routes":[{"src":%d,"dst":%d,"levels":[1]}]}`, src, 20+i)
		if rec := apiPost(a, "/api/v1/takes", key, body, nil); rec.Code != http.StatusOK {
			t.Fatalf("take: %d %s", rec.Code, rec.Body)
		}
	}
	return a, srv.URL
}

func histType(b *tab, root, box, text string) {
	b.eval(fmt.Sprintf(`(() => { const i = document.querySelector('%s [data-search-%s]'); i.focus({ preventScroll: true }); i.value = %q; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`, root, box, text))
}

// Find or Filter over History on the desktop: the switch, the keys, the steps, and that no control moves.
func TestChromeHistoryFind(t *testing.T) {
	b := startBrowser(t)
	a, url := histFindApp(t)
	key := userKey(t, a, "Ana")
	b.open(url + "/")
	b.waitFor("the first rows", histRowsN+` === 10`)
	b.waitFor("the mode starts as Filter", `document.querySelector('#history-find [role="switch"]').checked && document.querySelector('#history-search [data-search-src]').placeholder === 'Filter by Source'`)
	b.shot("rest")

	// A Filter as before, with a count that keeps to what is loaded.
	histType(b, "#history-search", "src", `"no such name"`)
	b.waitFor("no match", histFoundN+` === 'No match' && `+histRowsN+` === 0`)
	b.pressHoldsStill("Clear the search", "#patch-view", "#history-search [data-search-clear]", histRowsN+` === 10`)
	b.pressHoldsStill("The Find word", "#patch-view", `#history-find [data-side="find"]`, `document.querySelector('#history-search [data-search-src]').placeholder === 'Find a Source'`)
	b.waitFor("both boxes name the mode, and the box has the focus", `document.querySelector('#history-search [data-search-dst]').getAttribute('aria-label') === 'Find a Destination in History' && document.activeElement === document.querySelector('#history-search [data-search-src]')`)

	// A number term, so the source is the only match.
	histType(b, "#history-search", "src", "3-3")
	b.waitFor("Find keeps the rows and marks the matches", histRowsN+` === 10 && `+histMarked+` === 3`)
	b.waitFor("the count", histFoundN+` === '1 of 10'`)
	first := b.eval(histCurrent).(string)
	b.shot("find")
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter goes to the next match", histFoundN+` === '2 of 10' && `+histCurrent+` !== '`+first+`'`)
	b.waitFor("the current match pulses, as a Grid name does", `document.querySelector('#history tr[data-hit]')?.dataset.key === `+histCurrent)
	b.shot("pulse")
	b.waitFor("the pulse ends", `!!document.querySelector('#history tr[aria-current]') && !document.querySelector('#history [data-hit]')`)
	if n := b.eval(`document.querySelectorAll('#history .sode-cursor').length`); n != 0.0 {
		t.Fatalf("a search shows the keyboard cursor's look on %v rows", n)
	}
	if ok := b.eval(`document.querySelector('#history-find [data-dir="1"]').classList.contains('bl-btn--async')`); ok != true {
		t.Fatal("Next can show the loading look, but it does not have bl-btn--async")
	}
	realKeyMods(b, "Enter", "Enter", 13, 8)
	b.waitFor("Shift+Enter goes back", histFoundN+` === '1 of 10' && `+histCurrent+` === '`+first+`'`)
	b.pressHoldsStill("Next match", ".sode__recent-tools", `#history-find [data-dir="1"]`, histFoundN+` === '2 of 10'`)

	// A new take at the top is a match, and the current one stays.
	cur := b.eval(histCurrent).(string)
	if rec := apiPost(a, "/api/v1/takes", key, `{"routes":[{"src":2,"dst":60,"levels":[1]}]}`, nil); rec.Code != http.StatusOK {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	b.waitFor("the count follows and the current match stays", histFoundN+` === '3 of 11' && `+histCurrent+` === '`+cur+`'`)

	// Past the shown rows: the list opens down to the match and scrolls, and the tools stay in view.
	for i := range 5 {
		realKey(b, "Enter", "Enter", 13)
		b.waitFor("the next step", fmt.Sprintf(histFoundN+` === '%d of 11'`, 4+i))
	}
	b.waitFor("the match and the tools are in view", `(() => {
		const row = document.querySelector('#history tr[aria-current]').getBoundingClientRect();
		const bar = document.querySelector('.sode__recent-tools').getBoundingClientRect();
		return bar.top >= 0 && bar.bottom <= innerHeight && row.top >= 0 && row.bottom <= innerHeight + 1 && (row.top >= bar.bottom - 1 || row.bottom <= bar.top + 1);
	})()`)
	b.shot("scrolled")

	realKeyMods(b, "/", "Slash", 191, modCtrl)
	b.waitFor("Ctrl+/ gives Filter: only the matches, with no mark, and the same current one", histMarked+` === 0 && document.querySelectorAll('#history tr[data-key]').length > 8 && ![...document.querySelectorAll('#history tr[data-key]')].some((r) => !r.textContent.includes('3 CG1 Fill')) && `+histFoundN+` === '8 of 11'`)
	realKeyMods(b, "/", "Slash", 191, modCtrl)
	b.waitFor("back in Find, the current match is drawn and in view", histFoundN+` === '8 of 11' && (() => {
		const row = document.querySelector('#history tr[aria-current]')?.getBoundingClientRect();
		const bar = document.querySelector('.sode__recent-tools').getBoundingClientRect();
		return !!row && row.top >= 0 && row.bottom <= innerHeight + 1 && (row.top >= bar.bottom - 1 || row.bottom <= bar.top + 1);
	})()`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc clears the box", histFoundN+` === '' && !document.querySelector('#history tr[aria-current]')`)

	// With an open list Enter still picks.
	histType(b, "#history-search", "dst", "21")
	b.waitFor("the list", `document.querySelector('#history-search [data-search-dst]').getAttribute('aria-expanded') === 'true'`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter picks", `document.querySelectorAll('#history-search .sode__search-chip').length === 1`)
	b.check()
}

// No control over History moves or is cut off, at each width and Scale, with and without a search.
func TestChromeHistoryFindFits(t *testing.T) {
	b := startBrowser(t)
	_, url := histFindApp(t)
	for _, c := range []struct {
		w, h  int
		scale string
		phone bool
	}{
		{1920, 1080, "100", false}, {1440, 900, "100", false}, {1024, 768, "100", false}, {1024, 768, "150", false}, {390, 844, "100", false}, {390, 844, "100", true}, {320, 640, "100", true}, {320, 640, "150", true},
	} {
		at := fmt.Sprintf("%dx%d-%s-phone-%v", c.w, c.h, c.scale, c.phone)
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": c.w, "height": c.h, "deviceScaleFactor": 1, "mobile": c.phone})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": c.phone, "maxTouchPoints": 5})
		b.open(url + "/")
		b.eval(`localStorage.setItem('sode-scale', '` + c.scale + `'); true`)
		b.open(url + "/")
		root, find, rows := "#history-search", "#history-find", "#history tr[data-key]"
		if c.phone {
			root, find, rows = "#m-recent .sode__search", "#m-history-find", "#m-recent-list > [data-key]"
		}
		b.waitFor("the rows at "+at, `document.querySelectorAll('`+rows+`').length > 0 && document.fonts.status === 'loaded' && document.documentElement.dataset.scale === '`+c.scale+`'`)
		if c.phone {
			b.eval(`document.getElementById('m-filters').click(); true`)
			b.waitFor("the search boxes open", `!!document.querySelector('`+find+`').getClientRects().length`)
		}
		where := `(() => { const box = document.querySelector('` + find + `').closest('.sode__recent-tools, .sode-m__recent').getBoundingClientRect();
			return [...document.querySelectorAll('` + root + ` .bl-input, ` + root + ` [data-search-clear], ` + find + ` :is(button, label, .sode__find-count, .bl-switch__input), .sode__sets-bar [data-filters], .sode-m__filtersets [data-filters]')].filter((n) => n.getClientRects().length).map((n) => { const r = n.getBoundingClientRect(); return [r.left - box.left, r.top - box.top, r.width, r.height].map(Math.round).join(); }).join(' '); })()`
		rest := b.eval(where).(string)
		b.shot(at + "-rest")
		b.eval(`document.querySelector('` + find + ` :is([data-side="find"], input[value="find"])').click(); true`)
		if c.phone {
			b.eval(`document.querySelector('` + find + ` input[value="find"]').click(); true`)
		}
		histType(b, root, "src", "3-3")
		b.waitFor("a match at "+at, `document.querySelector('`+find+` .sode__find-count').textContent.startsWith('1 of ')`)
		b.waitFor("each control keeps its place at "+at+": "+rest, where+` === '`+rest+`'`)
		b.waitFor("nothing past the edge at "+at, `document.documentElement.scrollWidth <= innerWidth && ![...document.querySelectorAll('`+find+` *')].some((n) => n.getClientRects().length && n.getBoundingClientRect().right > innerWidth + 0.5)`)
		b.waitFor("the tools stay in the History column at "+at, `(() => {
			const edge = document.querySelector('`+find+`').parentElement.getBoundingClientRect().right;
			const parts = [...document.querySelectorAll('`+find+` *')];
			return parts.length > 5 && parts.every((n) => !n.getClientRects().length || n.getBoundingClientRect().right <= edge + 0.5);
		})()`)
		b.noClip("the count and the boxes at "+at, find+" .sode__find-count")
		b.settleScroll()
		b.waitFor("the box in use stays in view and uncovered at "+at, `(() => {
			const n = document.querySelector('`+root+` [data-search-src]'), r = n.getBoundingClientRect();
			return [r.top + 3, r.bottom - 3].every((y) => document.elementFromPoint(r.left + r.width / 2, y) === n);
		})()`)
		b.shot(at + "-find")
		b.eval(`document.querySelector('` + find + ` [data-dir="1"]').click(); true`)
		b.waitFor("a step at "+at, `document.querySelector('`+find+` .sode__find-count').textContent.startsWith('2 of ')`)
		b.waitFor("the match is under the tools at "+at, `(() => {
			const r = document.querySelector('`+rows+`[aria-current]').getBoundingClientRect();
			const seen = (y) => document.querySelector('`+rows+`[aria-current]').contains(document.elementFromPoint(r.left + r.width / 2, y));
			const f = document.querySelector('`+find+`').getBoundingClientRect();
			return seen(r.top + 2) && seen(r.bottom - 2) && f.top >= 0 && f.bottom <= innerHeight;
		})()`)
		b.shot(at + "-step")
		// With no step, a scroll by hand takes the tools to the top.
		if c.phone {
			histType(b, root, "src", "")
			b.settleScroll()
			histType(b, root, "src", "3-3")
			b.waitFor("the search again at "+at, `document.querySelector('`+find+` .sode__find-count').textContent.startsWith('1 of ')`)
			b.settleScroll()
			b.eval(`document.getElementById('m-recent-list').style.minHeight = '200vh'; true`)
			b.eval(`document.getElementById('m-thread').scrollTo({ top: 1e6, behavior: 'instant' }); true`)
			b.waitFor("no row shows over the tools at "+at, `document.querySelector('`+find+`').getBoundingClientRect().top - document.getElementById('m-thread').getBoundingClientRect().top < 2`)
		}
	}
	b.check()
}

// Waits until a smooth scroll has ended: no scroll event for 300 ms.
func (b *tab) settleScroll() {
	b.t.Helper()
	b.eval(`new Promise((done) => {
		let t = setTimeout(end, 300);
		const again = () => { clearTimeout(t); t = setTimeout(end, 300); };
		function end() { document.removeEventListener('scroll', again, true); done(true); }
		document.addEventListener('scroll', again, true);
	})`)
}
