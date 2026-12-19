package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// histColumnsJS gives each fault in the desktop History table. No action button is cut or past the panel, and the
// table does not scroll sideways. A route goes to a second line only when the row has no room for its next item.
// That room is the space left on the route's first line plus the free width of the other columns. A column's free
// width is its width less its widest content. Each column head starts and ends within 2 px of its column's cells.
// The buttons stack only when the route has less free room than two names. The cells of a line share one centre, and
// a two-line row is no taller than its lines.
const histColumnsJS = `(() => {
	const out = [];
	const r = (n) => n.getBoundingClientRect();
	const shown = (e) => !!e && e.getClientRects().length > 0 && e.checkVisibility({ visibilityProperty: true });
	const panel = document.querySelector('.sode__hist-scroll');
	const table = document.getElementById('history');
	if (!shown(table)) return ['no History table'];
	if (panel.scrollWidth > panel.clientWidth + 1) out.push('the table scrolls sideways, ' + panel.scrollWidth + ' in ' + panel.clientWidth);
	const pr = r(panel);
	for (const b of table.querySelectorAll('.sode__hist-actions .bl-btn')) {
		if (!shown(b)) continue;
		const br = r(b);
		const t = b.textContent.trim();
		if (br.right > pr.right + 0.5 || br.left < pr.left - 0.5) out.push('"' + t + '" is past the panel: ' + br.left.toFixed(1) + '..' + br.right.toFixed(1) + ' in ' + pr.left.toFixed(1) + '..' + pr.right.toFixed(1));
		if (b.scrollWidth > b.clientWidth + 1) out.push('"' + t + '" is cut, ' + b.scrollWidth + ' in ' + b.clientWidth);
	}
	const rows = [...table.querySelectorAll('.sode__hist-row')].filter(shown);
	const pad = (td) => { const c = getComputedStyle(td); return parseFloat(c.paddingLeft) + parseFloat(c.paddingRight); };
	// The width of what a cell holds: the union of its words and its smallest boxes.
	const used = (td) => {
		let lo = Infinity, hi = -Infinity;
		const add = (b) => { if (b.width > 0) { lo = Math.min(lo, b.left); hi = Math.max(hi, b.right); } };
		const leaf = 'button, .bl-badge, .bl-status, svg, .sode__slot';
		for (const e of td.querySelectorAll('*')) {
			if (!shown(e) || e.closest(leaf) !== e && e.closest(leaf)) continue;
			if (e.matches(leaf) || !e.children.length) add(r(e));
		}
		const w = document.createTreeWalker(td, NodeFilter.SHOW_TEXT);
		const rg = document.createRange();
		for (let n = w.nextNode(); n; n = w.nextNode()) {
			if (!n.textContent.trim() || n.parentElement.closest('button, .bl-badge, .bl-status')) continue;
			rg.selectNodeContents(n);
			add(r(rg));
		}
		return hi > lo ? hi - lo : null;
	};
	const cols = rows[0] ? rows[0].children.length : 0;
	const routeCol = rows[0] ? [...rows[0].children].findIndex((td) => td.querySelector('.sode__hist-route')) : -1;
	const free = Array(cols).fill(Infinity);
	for (const row of rows) {
		[...row.children].forEach((td, i) => {
			if (i === routeCol) return;
			const u = used(td);
			if (u !== null) free[i] = Math.min(free[i], td.clientWidth - pad(td) - u);
		});
	}
	// Two lines a row (the narrowest step): the route has its whole line, so only the room left on it counts.
	const card = rows[0] && getComputedStyle(rows[0]).display === 'grid';
	const spare = card ? 0 : free.reduce((m, f, i) => m + (i === routeCol || f === Infinity ? 0 : Math.max(0, f)), 0);
	const meet = (a, b) => a.left < b.right - 0.5 && b.left < a.right - 0.5 && a.top < b.bottom - 0.5 && b.top < a.bottom - 0.5;
	for (const row of rows) {
		const parts = [...row.children].map((td) => td.querySelector(':scope > *') || (td.textContent.trim() ? td : null)).filter((e) => e && shown(e));
		for (const [k, a] of parts.entries()) for (const b of parts.slice(k + 1)) {
			if (meet(r(a), r(b))) out.push(row.dataset.key + ': ' + a.className + ' overlaps ' + b.className);
		}
		const span = row.querySelector('.sode__hist-route--boxes');
		if (!span) continue;
		const items = [...span.children].filter((e) => shown(e) && !e.matches('.sode__hist-by'));
		if (items.length < 2) continue;
		const top = r(items[0]).top, h = r(items[0]).height;
		for (const a of span.querySelectorAll('.sode__arrow')) {
			const prev = a.previousElementSibling;
			if (!prev || r(a).top > r(prev).bottom - 1) out.push(row.dataset.key + ': a line starts with the arrow');
		}
		if (r(span).right > r(span.parentElement).right + 0.5) out.push(row.dataset.key + ': the route runs past its cell');
		const next = items.find((e) => r(e).top > top + h / 2);
		if (!next) continue;
		const line1 = items.filter((e) => r(e).top <= top + h / 2);
		const left = r(span).right - Math.max(...line1.map((e) => r(e).right));
		const gap = parseFloat(getComputedStyle(span).columnGap) || 0;
		const need = r(next).width + gap;
		if (left + spare >= need + 0.5) out.push(row.dataset.key + ': the route wraps at "' + next.textContent.trim() + '" (' + need.toFixed(1) + ' px) with ' + left.toFixed(1) + ' px left on its line and ' + spare.toFixed(1) + ' px free in other columns');
	}
	// A one-line row's levels are the one swatch size, square, with their numbers shown (O2), and the first level is
	// two rows high. The size comes from a box sized by the root's --sode-level-size.
	if (rows[0] && !card) {
		const probe = document.body.appendChild(document.createElement('div'));
		probe.style.cssText = 'position: absolute; width: var(--sode-level-size); height: var(--sode-level-size)';
		const side = r(probe).width;
		probe.remove();
		for (const row of rows) {
			const bar = row.querySelector('.sode__hist-bar > .sode__bar:not(.sode__bar--all)');
			if (!bar) continue;
			const cells = [...bar.children].filter(shown);
			const bad = cells.slice(1).find((c) => Math.abs(r(c).width - side) > 0.5 || Math.abs(r(c).height - side) > 0.5);
			if (bad) out.push(row.dataset.key + ': a level swatch is ' + r(bad).width.toFixed(1) + ' by ' + r(bad).height.toFixed(1) + ', the one size is ' + side.toFixed(1));
			const num = cells.map((c) => c.querySelector('.sode-level__num')).find((n) => !shown(n));
			if (num !== undefined) out.push(row.dataset.key + ': a level number is hidden');
			if (cells.length % 2 && r(cells[0]).height < 2 * side) out.push(row.dataset.key + ': the first level is not two rows high');
		}
	}
	// What a cell shows: its first element, or its words.
	const content = (td) => {
		const e = td.querySelector(':scope > *');
		if (e && shown(e) && !td.querySelector(':scope > .sode__date')) return r(e);
		const rg = document.createRange();
		rg.selectNodeContents(td);
		const b = rg.getBoundingClientRect();
		return b.height ? b : null;
	};
	const mid = (b) => (b.top + b.bottom) / 2;
	// Buttons stack only when the route has less free room than two whole names and the arrow.
	const ends = [...table.querySelectorAll('.sode__hist-route--boxes > button, .sode__hist-from > button')].filter(shown).map((e) => r(e).width).sort((a, b) => b - a);
	const arrow = table.querySelector('.sode__arrow');
	const twoNames = (ends[0] || 0) + (ends[1] || 0) + (arrow ? r(arrow).width : 0);
	for (const row of rows) {
		const btns = [...row.querySelectorAll('.sode__hist-actions > .bl-btn')].filter(shown);
		if (btns.length < 2 || btns.every((b) => Math.abs(r(b).top - r(btns[0]).top) < 1)) continue;
		const td = row.children[routeCol];
		const span = td && td.querySelector('.sode__hist-route');
		if (!span) continue;
		const room = td.clientWidth - pad(td) - (used(td) || 0);
		if (room >= twoNames) out.push(row.dataset.key + ': the buttons stack with ' + room.toFixed(1) + ' px free beside the route (two names need ' + twoNames.toFixed(1) + ')');
	}
	// Each line of a row has one centre: the cells of a one-line row; in a two-line row the route, the status and Before
	// (line 1), and #, the time, the levels and the buttons (line 2).
	for (const row of rows) {
		const lines = card ? [[3, 4, 5], [0, 1, 2, 6]] : [[0, 1, 2, 3, 4, 5, 6]];
		for (const line of lines) {
			const bs = line.map((i) => row.children[i] && content(row.children[i])).filter(Boolean);
			const ms = bs.map(mid);
			if (ms.length > 1 && Math.max(...ms) - Math.min(...ms) > 2) out.push(row.dataset.key + ': the cells of a line are not on one centre: ' + ms.map((m) => m.toFixed(1)).join(', '));
		}
		// A two-line row is no taller than its two lines: no blank band.
		if (card) {
			const td = [...row.children];
			const s = getComputedStyle(td[0]);
			const one = Math.max(...[3, 4, 5].map((i) => content(td[i])?.height || 0));
			const two = Math.max(...[0, 1, 2, 6].map((i) => content(td[i])?.height || 0));
			const need = one + two + 2 * (parseFloat(s.paddingTop) + parseFloat(s.paddingBottom));
			const h = r(row).height;
			if (h > need + 2) out.push(row.dataset.key + ': a two-line row is ' + h.toFixed(1) + ' px high, its lines need ' + need.toFixed(1));
		}
	}
	// Each head starts at its first column's cells and ends at its last column's (Status spans Before).
	const head = table.querySelector('thead');
	if (rows[0] && shown(head)) {
		let col = 0;
		for (const th of head.querySelectorAll('th')) {
			const first = rows[0].children[col], last = rows[0].children[col + th.colSpan - 1];
			col += th.colSpan;
			if (!last) break;
			const a = r(th);
			if (Math.abs(a.left - r(first).left) > 2 || Math.abs(a.right - r(last).right) > 2) out.push('head "' + th.textContent + '" is ' + a.left.toFixed(1) + '..' + a.right.toFixed(1) + ', its cells ' + r(first).left.toFixed(1) + '..' + r(last).right.toFixed(1));
		}
		if (col !== cols) out.push('the heads cover ' + col + ' of ' + cols + ' columns');
	} else if (rows[0] && !card) out.push('no heads over the table');
	return out;
})()`

func histColumnFaults(b *tab) []string {
	b.t.Helper()
	raw, _ := json.Marshal(b.eval(histColumnsJS))
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		b.t.Fatalf("History columns: %v", err)
	}
	return out
}

// histColumnsSetup opens the main page on a History with 12-character names (the most a name has) and 17-level takes.
// It has an open Group, a stacked row ("Undo 3"), a tie take through TIE 1 and an open row's details. So each column
// has its widest content.
func histColumnsSetup(t *testing.T, b *tab) string {
	t.Helper()
	simA := startSim(t, simNames(t, "src 3 CAMERA 4 ISO", "src 4 GRAPHICS 2B", "src 10 REPLAY CH 3", "src 11 STUDIO B 11",
		"src 12 PLAYOUT SV 9", "dst 4 MULTIVIEW 4", "dst 5 MULTIVIEW 5", "dst 2 TRANSMIT PGM", "dst 8 RECORDER B2"))
	simB := startSim(t, simNames(t, "dst 3 STAGE MON LT"))
	a := simRoutersApp(t, []string{simA, simB})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "TRANSMIT PGM")
	waitRouterRead(t, a, ana, uids[1], "STAGE MON LT")
	const tie = "aaaaaaaaaaaaaaa1"
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{{ID: tie, Name: "TIE 1", From: config.Ref{Router: uids[0], N: 5}, To: config.Ref{Router: uids[1], N: 11}}}
	})
	ref := func(r, n int) string { return fmt.Sprintf(`{"router":%q,"n":%d}`, uids[r], n) }
	all := "[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17]"
	for _, body := range []string{
		`{"routes":[{"src":` + ref(0, 0) + `,"dst":` + ref(0, 5) + `,"levels":` + all + `}]}`,
		`{"routes":[{"src":` + ref(0, 3) + `,"dst":` + ref(0, 7) + `,"levels":` + all + `}]}`,
		`{"routes":[{"src":` + ref(0, 4) + `,"dst":` + ref(0, 4) + `,"levels":[1]},{"src":` + ref(0, 4) + `,"dst":` + ref(0, 6) + `,"levels":[1]}]}`,
		`{"routes":[{"src":` + ref(0, 10) + `,"dst":` + ref(0, 2) + `,"levels":[1]}]}`,
		`{"routes":[{"src":` + ref(0, 11) + `,"dst":` + ref(0, 2) + `,"levels":[1]}]}`,
		`{"routes":[{"src":` + ref(0, 12) + `,"dst":` + ref(0, 2) + `,"levels":[1]}]}`,
		fmt.Sprintf(`{"routes":[{"src":%s,"dst":%s,"levels":[1],"ties":[{"id":%q,"expect":%s}]}]}`, ref(0, 3), ref(1, 3), tie, ref(0, 0)),
	} {
		if rec := apiPost(a, "/api/v1/takes", ana, body, nil); rec.Code != http.StatusOK {
			t.Fatalf("take %s: %d %s", body, rec.Code, rec.Body)
		}
	}
	sizeTo(b, 1920, 1080)
	b.open(srv.URL + "/")
	b.waitFor("History rows with Undo 3, Undo all and the tie take", `(() => { const t = document.getElementById('history')?.textContent || '';
		return t.includes('Undo 3') && t.includes('Undo all') && t.includes('Via TIE 1') && t.includes('STAGE MON LT'); })()`)
	// An open Group's takes sit in from its row, and an open row's details span the table; both can widen a column.
	b.eval(`document.querySelector('#history [aria-controls^="hist-folder-"]').click(); true`)
	b.waitFor("the Group is open", `document.querySelectorAll('#history .sode__hist-row--kid').length === 2`)
	b.eval(`document.querySelector('#history > tbody:last-child .sode__hist-toggle').click(); true`)
	b.waitFor("the first take's details are open", `!!document.querySelector('#history .sode__hist-before')`)
	return srv.URL
}

// The History table fits its panel at each window from 900 to 1920 px, at Density 1, 2 and 3 and Scale 100 and 150.
// The route column takes the free room, so a route stays on one line where the row has room for it.
func TestChromeHistoryColumnsFit(t *testing.T) {
	b := startBrowser(t)
	histColumnsSetup(t, b)
	for _, s := range []string{"100", "150"} {
		for _, d := range []string{"1", "2", "3"} {
			setComposerPrefs(b, d, s)
			for w := 900; w <= 1920; w += 60 {
				sizeTo(b, w, 1000)
				b.waitFor(fmt.Sprint(w, " px, desktop layout"), fmt.Sprintf(`innerWidth === %d && document.documentElement.dataset.layout === 'desktop'`, w))
				laidOut(b)
				if f := histColumnFaults(b); len(f) > 0 {
					b.shot(fmt.Sprintf("histcols-d%s-s%s-%d", d, s, w))
					t.Errorf("Density %s, Scale %s, %d px: %d faults:\n  %s", d, s, w, len(f), strings.Join(f, "\n  "))
				}
			}
		}
	}
	b.check()
}
