package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// histDenseJS gives each fault in the History rows that make a row taller or wider than it must be. The two rows of
// level swatches are no taller than the row's Undo button, so the levels do not set the row height. Each swatch number
// shows in full inside its swatch. The Before control holds its chevron and its word with little room round them.
const histDenseJS = `(() => {
	const out = [];
	const r = (n) => n.getBoundingClientRect();
	const rows = [...document.querySelectorAll('#history .sode__hist-row')].filter((x) => x.getClientRects().length);
	if (!rows.length) return ['no History rows'];
	let bars = 0, befores = 0;
	for (const row of rows) {
		const key = row.dataset.key;
		const act = row.querySelector('.sode__hist-actions .bl-btn');
		const bar = row.querySelector('.sode__hist-bar > .sode__bar:not(.sode__bar--all)');
		if (act && bar) {
			bars++;
			if (r(bar).height > r(act).height + 0.5) out.push(key + ': levels ' + r(bar).height.toFixed(1) + ' px tall, the button ' + r(act).height.toFixed(1));
			for (const s of bar.querySelectorAll('.sode__slot')) {
				const n = s.querySelector('.sode-level__num');
				if (!n || !n.getClientRects().length) { out.push(key + ': a swatch has no number'); continue; }
				const rg = document.createRange();
				rg.selectNodeContents(n);
				const t = r(rg), b = r(s);
				if (t.top < b.top - 0.5 || t.bottom > b.bottom + 0.5 || t.left < b.left - 0.5 || t.right > b.right + 0.5) out.push(key + ': number ' + n.textContent + ' is out of its swatch');
			}
		}
		const tog = row.querySelector('.sode__hist-toggle');
		if (tog && tog.textContent.trim() === 'Before') {
			befores++;
			const rg = document.createRange();
			rg.selectNodeContents(tog.lastChild);
			const used = r(tog.querySelector('svg')).width + r(rg).width;
			if (r(tog).width - used > 8) out.push(key + ': Before is ' + r(tog).width.toFixed(1) + ' px wide for ' + used.toFixed(1) + ' px of content');
			if (act && r(tog).height > r(act).height) out.push(key + ': Before is taller than the button');
		}
	}
	if (!bars) out.push('no row with a level bar');
	if (!befores) out.push('no Before control');
	return out;
})()`

// History rows are dense at Density 1, 2 and 3. The level swatches do not make a row taller than its buttons. The
// Before control is not wider than its words need.
func TestChromeHistoryRowsDense(t *testing.T) {
	b := startBrowser(t)
	histColumnsSetup(t, b)
	for _, d := range []string{"1", "2", "3"} {
		setComposerPrefs(b, d, "100")
		sizeTo(b, 1920, 1000)
		laidOut(b)
		raw, _ := json.Marshal(b.eval(histDenseJS))
		var f []string
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatalf("History rows: %v", err)
		}
		if len(f) > 0 {
			b.shot(fmt.Sprintf("histdense-d%s", d))
			t.Errorf("Density %s: %d faults:\n  %s", d, len(f), strings.Join(f, "\n  "))
		}
	}
	b.check()
}
