package app

import (
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// histClearPage opens the main page on a History with the entries that add writes.
func histClearPage(t *testing.T, b *tab, add func(rec func(logstore.Entry))) stillPage {
	t.Helper()
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	now := time.Now().Add(-time.Hour)
	add(func(e logstore.Entry) {
		now = now.Add(time.Minute)
		e.Time, e.Client, e.Levels, e.OK = now, "Ana", []int{1}, e.Err == ""
		if e.Prev == nil {
			e.Prev = [][2]int{{1, 1}}
		}
		a.record(&e)
	})
	page := stillPage{tab: b, url: srv.URL}
	page.home(false)
	return page
}

// A take of three routes names two destinations and "+1". Its button says what it shows, and keeps its place and its
// width when the row opens. The width has room for 999 routes.
func TestChromeHistoryGroupNamesItsDestinations(t *testing.T) {
	b := startBrowser(t)
	page := histClearPage(t, b, func(rec func(logstore.Entry)) {
		for d := 4; d < 7; d++ {
			rec(logstore.Entry{Src: 3, Dst: d, Group: "g1", GroupN: 3})
		}
	})
	btn := `document.querySelector('#history [aria-controls^="hist-folder-"]')`
	box := `(() => { const r = ` + btn + `.getBoundingClientRect(); return [r.left, r.width].map(Math.round).join(); })()`
	b.waitFor("the row", `!!`+btn+` && document.fonts.status === 'loaded'`)
	dst := b.eval(`document.querySelector('#history .sode__end--dst').textContent`).(string)
	if want := b.eval(`import('./core.js').then((c) => c.dstItem(4).label + ', ' + c.dstItem(5).label + ' +1')`).(string); dst != want {
		t.Errorf("the row names %q, want %q", dst, want)
	}
	if got := b.eval(btn + `.textContent`).(string); got != "Show 3 routes" {
		t.Errorf("the button says %q", got)
	}
	b.shot("group")
	was := b.eval(box).(string)
	b.eval(`(() => { const b = ` + btn + `; b.lastChild.data = 'Show 999 routes'; return true; })()`)
	if got := b.eval(box).(string); got != was {
		t.Errorf("Show 999 routes is at %s, Show 3 routes at %s", got, was)
	}
	b.eval(btn + `.click(); true`)
	b.waitFor("the row is open", btn+`.textContent === 'Hide 3 routes' && document.querySelectorAll('#history .sode__hist-row--kid').length === 3`)
	if got := b.eval(box).(string); got != was {
		t.Errorf("the button is at %s when the row is open, was at %s", got, was)
	}
	page.home(true)
	b.waitFor("the phone's button", `[...document.querySelectorAll('#m-recent-list .sode__hist-toggle')].some((n) => n.offsetParent && n.textContent === '3 routes' && n.getAttribute('aria-label') === 'Show 3 routes')`)
	b.shot("group-phone")
	b.check()
}

// An undone take says it one time in the row and has the status Undone. Its Undo is off and says why. A Failed take keeps
// its status.
func TestChromeHistoryUndoneRow(t *testing.T) {
	b := startBrowser(t)
	undo := func(id int) *int { return &id }
	page := histClearPage(t, b, func(rec func(logstore.Entry)) {
		rec(logstore.Entry{Src: 3, Dst: 4})                                                                // 0
		rec(logstore.Entry{Src: 3, Dst: 5, Failed: []int{1}, Err: "no confirmation"})                      // 1
		rec(logstore.Entry{Src: 3, Dst: 6, Group: "g1", GroupN: 2})                                        // 2
		rec(logstore.Entry{Src: 3, Dst: 7, Group: "g1", GroupN: 2})                                        // 3
		rec(logstore.Entry{Src: 1, Dst: 4, Prev: [][2]int{{1, 3}}, Undo: undo(0)})                         // 4
		rec(logstore.Entry{Src: 1, Dst: 5, Prev: [][2]int{{1, 3}}, Undo: undo(1)})                         // 5
		rec(logstore.Entry{Src: 1, Dst: 6, Prev: [][2]int{{1, 3}}, Undo: undo(2), Group: "g2", GroupN: 2}) // 6
		rec(logstore.Entry{Src: 1, Dst: 7, Prev: [][2]int{{1, 3}}, Undo: undo(3), Group: "g2", GroupN: 2}) // 7
	})
	check := func(root, undoSel string, keys ...string) {
		t.Helper()
		row := func(key string) string {
			return `(() => { const r = document.querySelector('` + root + ` [data-key="` + key + `"]'); if (!r) return 'no row';
				const u = r.querySelector('` + undoSel + `');
				return [r.querySelector('.sode__status-text').textContent, (r.textContent.match(/undone/gi) || []).length, u.getAttribute('aria-disabled'), u.dataset.sodeTip].join('|'); })()`
		}
		want := map[string]string{
			"e0": "Undone|2|true|Already undone by #4", "e1": "Failed|1|true|Already undone by #5", "fg1": "Undone|2|true|Already undone by #6, #7",
		}
		for _, key := range keys {
			b.waitFor(root+" "+key, `!!document.querySelector('`+root+` [data-key="`+key+`"]')`)
			if got := b.eval(row(key)).(string); got != want[key] {
				t.Errorf("%s %s: %q, want %q", root, key, got, want[key])
			}
		}
	}
	check("#history", ".sode__hist-actions .bl-btn:not(.bl-btn--icon):nth-last-child(2)", "e0", "e1", "fg1")
	b.eval(`document.querySelector('#history [data-key="e0"] .sode__hist-actions .bl-btn[aria-disabled]').click(); true`)
	if b.eval(`document.getElementById('confirm').hidden`) != true {
		t.Error("a press of the off Undo opens the Confirm")
	}
	b.shot("undone")
	page.home(true)
	check("#m-recent-list", ".sode-m__undo", "e1", "fg1") // the phone starts with five rows
	b.shot("undone-phone")
	b.check()
}

// A search with no result says so one time. The words about filter sets show only while a filter is on, one time.
func TestChromeHistoryNoMatchWords(t *testing.T) {
	b := startBrowser(t)
	histClearPage(t, b, func(rec func(logstore.Entry)) { rec(logstore.Entry{Src: 3, Dst: 4}) })
	b.waitFor("the row", `!!document.querySelector('#history [data-key="e0"]')`)
	words := func(root, want string) {
		t.Helper()
		b.waitFor(root+": "+want, `[...document.querySelectorAll('`+root+` :is(.bl-empty p, .bl-empty button, [data-search-note])')].filter((n) => n.offsetParent && n.textContent).map((n) => n.textContent).join('|') === '`+want+`'`)
	}
	find := `(() => { const f = document.querySelector('#history-search [data-search-src]'); f.value = '999-999'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`
	b.eval(find)
	words(".sode__history", "No take matches|Clear the search to see all of History.")
	b.shot("no-match")
	b.eval(`import('./filterstore.js').then((m) => { m.setFilter({ src: '900', dst: '', sode: true, ext: true }); return true; })`)
	words(".sode__history", "Filter sets not applied|No take matches|Clear the search to see all of History.")
	b.eval(`document.querySelector('#history-search [data-search-clear]').click(); true`)
	words(".sode__history", "No take matches|Clear the filters to see all of History.|Clear filters")
	b.eval(`document.querySelector('.sode__history .bl-empty button').click(); true`)
	b.waitFor("the row is back", `!!document.querySelector('#history [data-key="e0"]')`)
	b.check()
}
