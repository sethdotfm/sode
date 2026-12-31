package app

import (
	"fmt"
	"strings"
	"testing"
)

const mvNextJS = `window.step = () => $id('ed-multiview-note').textContent;
	window.marks = () => [...document.querySelectorAll('#ed-grid .sode-ed__sq')].filter((n) => n.querySelector('.sode-ed__nopage')).map((n) => n.dataset.r + n.dataset.c).join();
	window.whyNo = (r, c) => { const n = document.querySelector('#ed-grid .sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]'); return n.querySelector('.bl-sr-only')?.textContent + '|' + (n.dataset.sodeTip || ''); };
	window.panelTab = () => $id('tab-ed-panel').click();
	true`

func (b *tab) mvNext(what, step, marks string) {
	b.t.Helper()
	b.waitFor(what, fmt.Sprintf(`step() === %q && marks() === %q`, step, marks))
}

// TestChromeMultiviewNextStep: the line under the switch and the mark on the cells that open no Page follow each edit.
// They also follow an undo, a Page turned on or off and a deleted Page.
func TestChromeMultiviewNextStep(t *testing.T) {
	b, _, _, _ := mvEditorTab(t, `{"mode":"take"}`)
	b.eval(mvNextJS)
	enable := func(n int) {
		b.eval(fmt.Sprintf(`page(%d).querySelector('[data-act="enable"]').click(); true`, n))
	}
	const off = "A Destination cell can open a Page of sources."
	b.mvNext("off: no step and no mark", off, "")
	b.eval(`$id('ed-set-multiview').click(); true`)
	b.mvNext("on: five cells open nothing and one opens a disabled Page", "Page 1: choose Opens Page for 5 cells.", "11,12,13,21,22,23")
	for at, want := range map[string]string{"1, 1": "The Page of this cell is disabled.", "1, 2": "This cell has no Page to open."} {
		want += " Choose Opens Page in its menu."
		if got := b.eval(fmt.Sprintf(`whyNo(%s)`, at)); got != want+"|"+want {
			t.Errorf("cell %s reads %q, want %q for a screen reader and in the tip", at, got, want)
		}
	}
	b.shot("marks")
	enable(3)
	b.mvNext("its Page is on", "Page 1: choose Opens Page for 5 cells.", "12,13,21,22,23")

	pressSquare(b, 1, 1, false)
	pressSquare(b, 2, 3, true)
	if got := b.eval(`document.querySelectorAll('#ed-grid [data-sode-tip]').length`); got != 0.0 {
		t.Errorf("%v cells have a tip while the smart menu shows", got)
	}
	b.eval(`opens('aaaa0003'); true`)
	b.mvNext("each cell opens Page 3, which has no sources", "Put the sources on Page 3.", "")
	b.eval(`key('z', 'KeyZ', { ctrlKey: true }); true`)
	b.mvNext("an undo", "Page 1: choose Opens Page for 5 cells.", "12,13,21,22,23")
	b.eval(`opens('aaaa0002'); true`)
	b.mvNext("Page 2 has a source", "Each Destination cell opens a Page.", "")

	enable(2)
	b.mvNext("Page 2 off", "Turn on Page 2. 6 cells open it.", "11,12,13,21,22,23")
	enable(2)
	b.mvNext("and on", "Each Destination cell opens a Page.", "")
	b.eval(`page(2).querySelector('[data-act="delete"]').click(); true`)
	ok := `document.querySelector('#ed-pages .sode-ov__keyconfirm .sode__confirm-ok')`
	b.waitFor("the lockout is over", `!!`+ok+` && !`+ok+`.disabled`)
	b.eval(ok + `.click(); true`)
	b.mvNext("Page 2 deleted", "Page 1: choose Opens Page for 6 cells.", "11,12,13,21,22,23")
	b.eval(`$id('ed-set-multiview').click(); true`)
	b.mvNext("off again", off, "")
	b.check()
}

// TestChromeMultiviewMarkKeepsTheWords: the mark takes the place of the kind's icon and shows in a small square too. It never lies on the ID or the name, and
// it is the same color as they are. A descender's room, 2 px, is not a word.
func TestChromeMultiviewMarkKeepsTheWords(t *testing.T) {
	b, _, _, _ := mvEditorTab(t, `{"mode":"take","multiview":true}`)
	b.eval(mvNextJS)
	for _, size := range [][2]int{{4, 2}, {8, 4}, {12, 8}} {
		for _, look := range [][2]string{{"100", "1"}, {"100", "2"}, {"100", "3"}, {"130", "2"}} {
			b.eval(fmt.Sprintf(`import('/device.js').then((m) => { m.setPref('scale', %q); m.setPref('density', %q); return true; })`, look[0], look[1]))
			b.eval(fmt.Sprintf(`for (const [id, v] of [['ed-cols', %d], ['ed-rows', %d]]) { $id(id).value = v; $id(id).dispatchEvent(new Event('change', { bubbles: true })); } true`, size[0], size[1]))
			at := fmt.Sprintf("%d x %d at Scale %s and Density %s", size[0], size[1], look[0], look[1])
			b.waitFor(at, fmt.Sprintf(`document.documentElement.dataset.scale === %q && document.documentElement.dataset.density === %q && document.querySelectorAll('#ed-grid .sode-ed__sq').length === %d && marks() === '11,12,13,21,22,23'`, look[0], look[1], size[0]*size[1]))
			b.stillBoxes("#ed-grid")
			b.shot(strings.ReplaceAll(at, " ", "-"))
			if bad := b.eval(`(() => {
				const bad = [];
				for (const m of document.querySelectorAll('#ed-grid .sode-ed__nopage')) {
					const sq = m.closest('.sode-ed__sq'), r = m.getBoundingClientRect(), s = sq.getBoundingClientRect(), name = sq.dataset.r + sq.dataset.c + ' ';
					if (sq.classList.contains('bl-state-standby')) bad.push(name + 'has a dashed edge, which lies on the words of a low square');
					if (r.width < 3) { bad.push(name + 'shows no mark'); continue; }
					if (r.left < s.left || r.right > s.right || r.top < s.top || r.bottom > s.bottom) bad.push(name + 'the mark is cut');
					for (const words of sq.querySelectorAll('.sode-ed__id, .sode-ed__text')) {
						const w = document.createTreeWalker(words, NodeFilter.SHOW_TEXT);
						for (let n = w.nextNode(); n; n = w.nextNode()) {
							const g = document.createRange();
							g.selectNodeContents(n);
							for (const q of g.getClientRects()) if (q.left < r.right - 0.5 && q.right > r.left + 0.5 && q.top < r.bottom - 2 && q.bottom > r.top + 2) bad.push(name + 'the mark covers ' + n.data);
						}
					}
					if (getComputedStyle(m).color !== getComputedStyle(sq).color) bad.push(name + 'the mark has a color of its own');
				}
				return bad.join('; ');
			})()`); bad != "" {
				t.Errorf("%s: %v", at, bad)
			}
			words := `JSON.stringify([...document.querySelectorAll('#ed-grid .sode-ed__sq--destination :is(.sode-ed__id, .sode-ed__text)')].map((n) => { const r = n.getBoundingClientRect(); return [n.textContent, r.y, r.height].join(' '); }))`
			with := b.eval(words)
			pressSquare(b, 1, 1, false)
			pressSquare(b, 2, 3, true)
			b.eval(`opens('aaaa0002'); true`)
			b.waitFor("no marks", `marks() === ''`)
			if without := b.eval(words); with != without {
				t.Errorf("%s: the mark moves the words up or down\nwith %v\nwithout %v", at, with, without)
			}
			b.eval(`key('z', 'KeyZ', { ctrlKey: true }); key('Escape', 'Escape'); panelTab(); true`)
		}
	}
	b.check()
}

// TestChromeButtonsStayInPlaceMultiviewNext: the line changes its words, and the marks come and go. No control moves.
func TestChromeButtonsStayInPlaceMultiviewNext(t *testing.T) {
	b, _, _, _ := mvEditorTab(t, `{"mode":"instant"}`)
	b.eval(mvNextJS)
	enable := func(n int) string { return fmt.Sprintf(`page(%d).querySelector('[data-act="enable"]').click()`, n) }
	for _, v := range []struct {
		w     int
		scale string
	}{{1440, "100"}, {1280, "130"}, {1000, "100"}, {740, "100"}} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": 900, "deviceScaleFactor": 1, "mobile": false})
		b.eval(fmt.Sprintf(`import('/device.js').then((m) => { m.setPref('scale', %q); return true; })`, v.scale))
		b.eval(`key('Escape', 'Escape'); panelTab(); true`)
		b.waitFor(fmt.Sprint(v.w, " px"), fmt.Sprintf(`innerWidth === %d && document.documentElement.dataset.scale === %q`, v.w, v.scale))
		b.stillBoxes("#ed-layouts")
		for _, s := range []struct{ what, run, step string }{
			{"Multiview on", `$id('ed-set-multiview').click()`, "Page 1: choose Opens Page for 5 cells."},
			{"an edit", `pressAll(); opens('aaaa0002'); panelTab()`, "Each Destination cell opens a Page."},
			{"Page 2 off", enable(2), "Turn on Page 2. 6 cells open it."},
			{"Page 2 on", enable(2), "Each Destination cell opens a Page."},
			{"no targets", `pressAll(); opens(''); panelTab()`, "Choose Destination cells, or use a ready layout."},
			{"no Destination cells", `pressAll(); key('Delete', 'Delete'); panelTab()`, "Add Destination cells, or use a ready layout."},
			{"three undos", `for (let i = 0; i < 3; i++) key('z', 'KeyZ', { ctrlKey: true }); panelTab()`, "Page 1: choose Opens Page for 5 cells."},
			{"Multiview off", `$id('ed-set-multiview').click()`, "A Destination cell can open a Page of sources."},
		} {
			b.eval(`window.pressAll = () => { for (const [r, c, more] of [[1, 1, false], [2, 3, true]]) { const q = document.querySelector('#ed-grid .sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]'), x = q.getBoundingClientRect(); q.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, shiftKey: more, clientX: x.x + 4, clientY: x.y + 4 })); } document.dispatchEvent(new PointerEvent('pointerup', { bubbles: true })); }; $id('ed-grid').scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
			b.stillBoxes("#ed-layouts")
			b.stillStart("#ed-side", "#ed-layouts")
			b.eval(s.run + `; true`)
			b.waitFor(s.what, fmt.Sprintf(`step() === %q`, s.step))
			if bad := b.stillStop(`''`); len(bad) > 0 {
				t.Errorf("%d wide at Scale %s, %s changed %d controls:\n  %s", v.w, v.scale, s.what, len(bad), strings.Join(bad, "\n  "))
			}
			b.eval(`key('Escape', 'Escape'); panelTab(); true`)
		}
	}
	b.check()
}
