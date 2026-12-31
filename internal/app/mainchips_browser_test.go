package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/web"
)

func TestChromeMainChips(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))

	b.open(srv.URL + "/")
	b.waitFor("Source box", `!!document.getElementById('src')`)
	pick := func(id, text string) {
		b.waitFor(id+" match list", `(() => { const t = document.getElementById('`+id+`'); t.focus(); t.value = '`+text+`'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('`+id+`-opt-0'); })()`)
		b.eval(`document.getElementById('` + id + `').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
		b.waitFor(id+" picked", `document.activeElement.id !== '`+id+`'`)
	}
	pick("src", simSrcName)
	pick("dst", "DSM1")
	b.eval(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '1'; t.dispatchEvent(new Event('input', {bubbles: true})); t.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', code: 'Enter', bubbles: true, cancelable: true})); return true; })()`)
	b.waitFor("confirm unlocks", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	b.waitFor("History has the take", `!!document.querySelector('#history .sode__end--dst.sode__end--pick')`)
	b.waitFor("Last destination chip", `!!document.querySelector('[data-last="dst"] button.sode__last:not(.sode__next)')`)

	// Last is the small Sode chip (--bl-control-h-sm), so it is much smaller than the tall box under it. It is the
	// destination's Sode chip with its role strip (sodeparts.css) and no fill (ADR 0015, O3), as History's ends, with no key hint. Last and
	// Next end at the right edge of the Source box, and of the + button beside the Destination box. History's route ends are the kit's control height (Density 2 here).
	if got := b.eval(`(() => {
		const last = document.querySelector('[data-last="dst"] button.sode__last:not(.sode__next)');
		const c = getComputedStyle(last);
		const rem = parseFloat(getComputedStyle(document.documentElement).fontSize), r = last.getBoundingClientRect();
		const tint = Object.assign(document.createElement('i'), { style: 'color: var(--bl-dest)' });
		document.body.append(tint);
		const edge = last.matches('.bl-btn.sode-chip.sode-chip--dst') && c.backgroundImage.includes(getComputedStyle(tint).color) &&
			[...document.querySelectorAll('#history .sode__end--pick')].every((n) => n.matches('.bl-btn.sode-chip'));
		tint.remove();
		const ends = ['src', 'dst'].map((k) => {
			const slot = document.querySelector('[data-last="' + k + '"]').getBoundingClientRect();
			return Math.round(document.querySelector(k === 'dst' ? '.sode__group--dst' : '.sode__box--src').getBoundingClientRect().right - slot.right);
		});
		const hist = [...document.querySelectorAll('#history .sode__end')].map((n) => n.getBoundingClientRect().height);
		const kitH = (h) => Math.abs(h - 2.25 * rem) < 0.5;
		const probe = document.querySelector('.sode__boxes').appendChild(Object.assign(document.createElement('div'), { style: 'height: var(--bl-control-h-sm)' }));
		const small = probe.getBoundingClientRect().height;
		probe.remove();
		const ok = edge && Math.abs(r.height - small) < 0.5 && hist.length > 0 && hist.every(kitH) && !last.querySelector('kbd') && ends[0] === 0 && ends[1] === 0;
		return ok || [last.className, c.backgroundImage, r.height, hist.join('/'), !!last.querySelector('kbd'), ends].join(' ');
	})()`); got != true {
		t.Fatalf("Last chip is not the small destination Sode chip, or a History end not a Sode chip at the control height, or the boxes end Last apart: %v", got)
	}

	// Ctrl-click: a click with ctrlKey, or on a Mac the contextmenu that a Ctrl-click fires instead.
	ctrlClick := func(sel string) string {
		return `(() => { const n = ` + sel + `; const mac = /Mac|iPhone|iPad/.test(navigator.platform);
			n.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true, ctrlKey: true }));
			n.dispatchEvent(new MouseEvent(mac ? 'contextmenu' : 'click', { bubbles: true, cancelable: true, ctrlKey: true }));
			return true; })()`
	}
	chips := `[...document.querySelectorAll('#dst-chips > .sode__dst-chip')].map((c) => c.firstChild.textContent).join('|')`

	pick("dst", "DSM2")
	b.eval(ctrlClick(`document.querySelector('#history .sode__end--dst.sode__end--pick')`))
	b.waitFor("Ctrl-click on History adds DSM1 beside DSM2", chips+`.includes('DSM2') && `+chips+`.includes('DSM1')`)
	if got := b.eval(`document.getElementById('dst').value`); got != "" {
		t.Fatalf("Destination box holds %q after the Ctrl-click, want it empty", got)
	}

	b.waitFor("DSM3 match list", `(() => { const t = document.getElementById('dst'); t.focus(); t.value = 'DSM3'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('dst-opt-0'); })()`)
	b.eval(ctrlClick(`document.getElementById('dst-opt-0')`))
	b.waitFor("Ctrl-click on a match row adds DSM3", chips+`.includes('DSM3')`)

	b.eval(`document.querySelector('#history .sode__end--dst.sode__end--pick').click(); true`)
	b.waitFor("a plain click fills the box", `document.getElementById('dst').value.includes('DSM1')`)

	// A group's chip that names several adds every destination, with a plain click.
	pick("src", simSrcName)
	b.eval(`(() => { const t = document.getElementById('lvl'); t.focus(); t.value = '1'; t.dispatchEvent(new Event('input', {bubbles: true})); t.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', code: 'Enter', bubbles: true, cancelable: true})); return true; })()`)
	b.waitFor("confirm unlocks again", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	// The group's own chip, not an earlier row: History redraws one time per frame, so the chip can come a frame late.
	folderChip := `[...document.querySelectorAll('#history .sode__hist-route button.sode__end--dst')].find((n) => / \+1$/.test(n.textContent.trim()))`
	b.waitFor("History has the folder", `!!`+folderChip)
	b.eval(`document.querySelectorAll('#dst-chips .bl-chip__remove').forEach((x) => x.click()); true`)
	b.waitFor("chips empty", chips+` === ''`)
	b.eval(folderChip + `.click(); true`)
	b.waitFor("the folder chip adds all three", chips+`.includes('DSM1') && `+chips+`.includes('DSM2') && `+chips+`.includes('DSM3')`)

	b.check()
}
