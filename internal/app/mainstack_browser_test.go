package app

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/web"
)

func TestChromeMainStackedRow(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	key := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, key)

	for _, src := range []int{10, 11, 12} {
		body := fmt.Sprintf(`{"routes":[{"src":%d,"dst":2,"levels":[1]}]}`, src)
		if rec := apiPost(a, "/api/v1/takes", key, body, nil); rec.Code != 200 {
			t.Fatalf("take of source %d: %d %s", src, rec.Code, rec.Body)
		}
	}

	b.open(srv.URL + "/")
	row := `document.querySelector('#history > tbody > .sode__hist-row:first-child')`
	b.waitFor("one stacked row", `(() => { const r = `+row+`; return !!r && document.querySelectorAll('#history > tbody > .sode__hist-row:first-child').length === 1 && !!r.querySelector('.sode__end--before'); })()`)
	// Before is what DSM1 had before the first take (source 10), not that take's source.
	if got := b.eval(`(() => { const t = [...` + row + `.querySelectorAll('.sode__hist-route > *')].map((n) => n.textContent.trim()); return (t[0] !== '' && !t[0].startsWith('11 ') && t[1] === 'to' && t[2].startsWith('13 ') && t[3].startsWith('3 ')) || t.join('|'); })()`); got != true {
		t.Fatalf("stacked row reads %v, want the before source, to, source 13 and destination 3", got)
	}
	if got := b.eval(`(() => { const r = ` + row + `; const ends = [...r.querySelectorAll('.sode__hist-route > .sode__end, .sode__hist-from > .sode__end')]; return ends.length === 3 && ends[0].classList.contains('sode__end--before') && ends[1].classList.contains('sode__end--src') && ends[2].classList.contains('sode__end--dst') && r.querySelector('.sode__hist-id').textContent.includes('–'); })()`); got != true {
		t.Fatalf("stacked row does not show before, after and destination: %v", got)
	}
	// The status word has no dot beside it; the Server and Router status shows its state glyph. A badge keeps the
	// kit's square (ADR 0014, Kit wins everywhere).
	if got := b.eval(`(() => {
		const s = ` + row + `.querySelector(':scope > td > .bl-status');
		const shown = (n) => !!n && n.getClientRects().length > 0;
		return (!shown(s.querySelector('.bl-dot')) && s.textContent.trim() === 'OK' && shown(document.getElementById('conn-srv-dot'))) || s.textContent;
	})()`); got != true {
		t.Fatalf("status: %v, want no dot in the row's status and the Server glyph shown", got)
	}

	b.eval(row + `.querySelector('[aria-controls]').click(); true`)
	b.waitFor("three changes and the before step", `document.querySelectorAll('#history .sode__hist-before .sode__step').length === 4`)
	b.shot("steps")
	// Each step: its time, its level grid, its source, then Restore at the right.
	if got := b.eval(`(() => {
		const steps = [...document.querySelectorAll('#history .sode__hist-before .sode__step')];
		const x = (n) => n.getBoundingClientRect();
		const bars = steps.map((s) => s.querySelector('.sode__bar-pick'));
		if (bars.some((n) => !n)) return 'a step has no level grid button';
		if (new Set(bars.map((n) => Math.round(x(n).left))).size > 1) return 'the level grids do not line up';
		const label = x(document.querySelector('#history .sode__hist-before > .sode__label')).left, grid = x(bars[0].querySelector('.sode__bar')).left;
		if (Math.abs(label - grid) > 1) return 'the level grids start at ' + grid + ', their label at ' + label;
		return steps.filter((s, i) => {
			const what = x(s.querySelector('.sode__step-what')), btn = s.querySelector(':scope > button:not(.sode__bar-pick)');
			return x(bars[i]).right > what.left || (btn && x(btn).left < what.left);
		}).map((s) => s.textContent).join('|');
	})()`); got != "" {
		t.Errorf("the steps of a stacked row: %v", got)
	}

	b.eval(row + `.querySelector('.sode__hist-route .sode__end--dst').click(); true`)
	b.waitFor("chips of what is on it", `!!document.querySelector('#dst-under .sode__end--pick')`)
	if got := b.eval(`(() => {
		const st = (n) => { const c = getComputedStyle(n); return [c.fontSize, c.paddingTop, c.paddingLeft, c.borderTopWidth, n.getBoundingClientRect().height].join(' '); };
		const r = ` + row + `;
		const box = document.getElementById('dst-chips');
		const added = document.createElement('span');
		added.className = 'sode-chip sode-chip--dst sode__end sode__end--dst sode__dst-chip';
		const x = document.createElement('button');
		x.className = 'bl-chip__remove sode__chip-x';
		x.innerHTML = '<svg class="bl-icon bl-icon--sm" viewBox="0 0 24 24"></svg>';
		added.append('1 DSM1', x);
		box.hidden = false;
		box.append(added);
		const chips = {
			added,
			row: r.querySelector('.sode__hist-route .sode__end--dst'),
			before: r.querySelector('.sode__hist-route .sode__end--before'),
			step: document.querySelector('#history .sode__hist-before .sode__step .sode__end'),
			receiving: document.querySelector('#dst-under .sode__end--pick'),
		};
		// The added chip has the remove button, so it matches on text size and height only.
		const want = st(chips.row);
		const look = (k, n) => (k === 'added' ? [want.split(' ')[0], want.split(' ')[4]].join(' ') === [st(n).split(' ')[0], st(n).split(' ')[4]].join(' ') : st(n) === want);
		const off = Object.entries(chips).filter(([k, n]) => !look(k, n)).map(([k, n]) => k + ': ' + st(n));
		added.remove();
		box.hidden = true;
		return off.length === 0 || 'want ' + want + '; ' + off.join('; ');
	})()`); got != true {
		t.Fatalf("source and destination chips differ in size: %v", got)
	}

	b.eval(row + `.querySelector('.sode__hist-route .sode__end--before').click(); true`)
	b.waitFor("before chip fills Source", `document.getElementById('src').value !== ''`)

	b.check()
}

func TestChromeMainStackGapSetting(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	key := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, key)
	for _, src := range []int{10, 11, 12} {
		body := fmt.Sprintf(`{"routes":[{"src":%d,"dst":2,"levels":[1]}]}`, src)
		if rec := apiPost(a, "/api/v1/takes", key, body, nil); rec.Code != 200 {
			t.Fatalf("take of source %d: %d %s", src, rec.Code, rec.Body)
		}
	}
	b.open(srv.URL + "/")
	rows := `document.querySelectorAll('#history > tbody > .sode__hist-row:first-child').length`
	b.waitFor("one stacked row at the default gap", rows+` === 1`)
	if got := b.eval(`document.querySelector('#cfg-stack-gap option').textContent`); got != "Everyone's default (30 seconds)" {
		t.Fatalf("gap select offers %q, want a default of 30 seconds", got)
	}
	b.eval(`(() => { const s = document.getElementById('cfg-stack-gap'); s.value = '0'; s.dispatchEvent(new Event('change', {bubbles: true})); return true; })()`)
	b.waitFor("three rows with stacking off", rows+` === 3`)
	if got := b.eval(`localStorage.getItem('sode-stack-gap')`); got != "0" {
		t.Fatalf("sode-stack-gap is %v, want 0", got)
	}
	b.check()
}
