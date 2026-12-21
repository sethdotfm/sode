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
	` + textBoxJS + `
	const out = [];
	const box = (n) => n.getBoundingClientRect();
	const rows = [...document.querySelectorAll('#history .sode__hist-row')].filter((x) => x.getClientRects().length);
	if (!rows.length) return ['no History rows'];
	let bars = 0, befores = 0;
	for (const row of rows) {
		const key = row.dataset.key;
		const button = row.querySelector('.sode__hist-actions .bl-btn');
		const bar = row.querySelector('.sode__hist-bar > .sode__bar:not(.sode__bar--all)');
		if (button && bar) {
			bars++;
			if (box(bar).height > box(button).height + 0.5) out.push(key + ': levels ' + box(bar).height.toFixed(1) + ' px tall, the button ' + box(button).height.toFixed(1));
			for (const slot of bar.querySelectorAll('.sode__slot')) {
				const n = slot.querySelector('.sode-level__num');
				if (!n || !n.getClientRects().length) { out.push(key + ': a swatch has no number'); continue; }
				const text = textBox(n), square = box(slot);
				if (text.top < square.top - 0.5 || text.bottom > square.bottom + 0.5 || text.left < square.left - 0.5 || text.right > square.right + 0.5) out.push(key + ': number ' + n.textContent + ' is out of its swatch');
			}
		}
		const before = row.querySelector('.sode__hist-toggle');
		if (before && before.textContent.trim() === 'Before') {
			befores++;
			const used = box(before.querySelector('svg')).width + textBox(before.lastChild).width;
			if (box(before).width - used > 8) out.push(key + ': Before is ' + box(before).width.toFixed(1) + ' px wide for ' + used.toFixed(1) + ' px of content');
			if (button && box(before).height > box(button).height) out.push(key + ': Before is taller than the button');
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
