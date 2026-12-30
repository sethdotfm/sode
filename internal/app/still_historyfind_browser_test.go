package app

import (
	"fmt"
	"strings"
	"testing"
)

// stillFindScrolls gives a search in Find mode with four matches far apart, so each step has to scroll. The search tools are in the middle of the window, not at its top, and at is the match to start from.
func stillFindScrolls(phone bool, scale string, at int) func(stillPage) {
	return func(p stillPage) {
		p.home(phone)
		p.eval(`localStorage.setItem('sode-scale', '` + scale + `'); true`)
		p.home(phone)
		p.waitFor("Scale "+scale, `document.documentElement.dataset.scale === '`+scale+`'`)
		p.eval(`Promise.all([import('/history.js'), import('/core.js')]).then(([h, c]) => {
			for (let i = 0; i < 45; i++) h.putEntry({ id: 99000 + i, time: new Date().toISOString(), src: (44 - i) % 14 ? 8 : 7, srcName: 'S', dst: 20 + i, dstName: 'D' + i, levels: [1], prev: [], ok: true });
			c.S.histMore = false;
			c.emit('history');
			if (h.searchMode() !== 'find') h.switchSearchMode();
			return true;
		})`)
		root, find, box := "#history-search", "#history-find", "document.scrollingElement"
		if phone {
			root, find, box = "#m-filterbox", "#m-history-find", "document.getElementById('m-thread')"
			p.click("#m-filters")
			p.wait(find)
		}
		p.eval(`(() => { const b = ` + box + `; b.scrollTop += document.querySelector('` + find + `').getBoundingClientRect().top - innerHeight * 0.35; return true; })()`)
		histType(p.tab, root, "src", "8-8")
		p.waitFor("the first match", stillFindAt(find, 1))
		p.eval(`document.activeElement.blur(); true`)
		p.settleScroll()
		for n := 2; n <= at; n++ {
			p.click(find + ` [data-dir="1"]`)
			p.waitFor("the match to start from", stillFindGone(phone, n))
		}
		p.settleScroll()
	}
}

// stillFindGone: the list is at match n. The match has its pulse, which starts when the scroll ends, and is all in view,
// not under the tools. A match that shows over held tools needs no scroll.
func stillFindGone(phone bool, n int) string {
	find, rows, tools := "#history-find", "#history", ".sode__recent-tools"
	if phone {
		find, rows, tools = "#m-history-find", "#m-recent-list", "#m-history-find"
	}
	return stillFindAt(find, n) + fmt.Sprintf(` && (() => {
		const r = document.querySelector('%s [aria-current][data-hit]')?.getBoundingClientRect();
		const box = document.querySelector('.sode-m__thread')?.getClientRects()[0] ?? { top: 0, bottom: innerHeight };
		const tools = document.querySelector('%s').getBoundingClientRect();
		return !!r && r.top >= box.top - 1 && r.bottom <= box.bottom + 1 && (r.bottom <= tools.top + 1 || r.top >= tools.bottom - 1);
	})()`, rows, tools)
}

// stillFromTop: the shorter list starts again under the tools, with its first row in view.
func stillFromTop(phone bool) string {
	rows, tools := "#history tr[data-key]", ".sode__recent-tools"
	if phone {
		rows, tools = "#m-recent-list > [data-key]", "#m-history-find"
	}
	return fmt.Sprintf(` && (() => {
		const r = document.querySelector('%s').getBoundingClientRect();
		return r.top >= document.querySelector('%s').getBoundingClientRect().bottom - 1 && r.top - document.querySelector('%s').getBoundingClientRect().bottom < innerHeight * 0.35;
	})()`, rows, tools, tools)
}

// A step that has to scroll holds the search tools where they are (historystick.js). So does a press that ends the
// search or changes its mode, when the list gets shorter.
func TestChromeButtonsStayInPlaceHistoryFind(t *testing.T) {
	const next, prev = ` [data-dir="1"]`, ` [data-dir="-1"]`
	var cases []stillCase
	for _, scale := range []string{"100", "150"} {
		for _, phone := range []bool{false, true} {
			on, root, find := "desktop", ".sode__recent-tools", "#history-find"
			filter := "#history-find .bl-switch__input"
			if phone {
				on, root, find = "phone", "#m-history-find", "#m-history-find"
				filter = `#m-history-find label[for="m-history-find-mode-filter"]`
			}
			name := func(s string) string { return fmt.Sprintf("%s, %s at Scale %s", s, on, scale) }
			cases = append(cases,
				stillCase{name("Next scrolls"), stillFindScrolls(phone, scale, 1), root, find + next, stillFindGone(phone, 2)},
				stillCase{name("Next scrolls again"), stillFindScrolls(phone, scale, 2), root, find + next, stillFindGone(phone, 3)},
				stillCase{name("Next goes round to the first"), stillFindScrolls(phone, scale, 4), root, find + next, stillFindGone(phone, 1)},
				stillCase{name("Previous scrolls"), stillFindScrolls(phone, scale, 3), root, find + prev, stillFindGone(phone, 2)},
				stillCase{name("Previous goes round to the last"), stillFindScrolls(phone, scale, 1), root, find + prev, stillFindGone(phone, 4)},
				stillCase{name("Filter after a scroll"), stillFindScrolls(phone, scale, 4), root, filter, stillFindAt(find, 4) + stillFromTop(phone)},
			)
			// The phone's Clear is in the list's scroller, so it is not in view after a scroll.
			if !phone {
				cases = append(cases, stillCase{name("Clear after a scroll"), stillFindScrolls(phone, scale, 4), root, "#history-search [data-search-clear]", `document.querySelector('#history-find .sode__find-count').textContent === ''` + stillFromTop(phone)})
			}
		}
	}
	stillRun(t, cases)
}

// The sides of the phone's thread are one size, while a person types and on a small phone too. Only its top and bottom
// get smaller there. Presets and History hide while a composer field has the focus, so the side is also measured on a part
// that the check adds.
func TestChromeButtonsStayInPlacePhoneThreadSides(t *testing.T) {
	b := startBrowser(t)
	_, url := histFindApp(t)
	const side = `(() => {
		const th = document.getElementById('m-thread'), n = th.appendChild(document.createElement('button'));
		const left = n.getBoundingClientRect().left - th.getBoundingClientRect().left, c = getComputedStyle(th);
		n.remove();
		return [left, parseFloat(c.paddingLeft), parseFloat(c.paddingRight)].join();
	})()`
	at := func(w, h int, scale string) (rest string) {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": true})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
		b.open(url + "/")
		b.eval(`localStorage.setItem('sode-scale', '` + scale + `'); true`)
		b.open(url + "/")
		b.waitFor("the phone at Scale "+scale, `document.documentElement.dataset.layout === 'phone' && document.documentElement.dataset.scale === '`+scale+`' && document.querySelectorAll('#m-recent-list > [data-key]').length > 0`)
		rest = b.eval(side).(string)
		if left := b.eval(`document.getElementById('m-filters').closest('.sode__recent-head').getBoundingClientRect().left - document.getElementById('m-thread').getBoundingClientRect().left`); fmt.Sprint(left) != strings.Split(rest, ",")[0] {
			t.Errorf("%dx%d at Scale %s: the History head is %v px from the side, want %s", w, h, scale, left, rest)
		}
		b.eval(`document.getElementById('m-src').focus(); true`)
		b.waitFor("typing", `!!document.querySelector('.sode-m--typing')`)
		if got := b.eval(side); got != rest {
			t.Errorf("%dx%d at Scale %s: a focus in Source moved the thread's sides: %v, want %s", w, h, scale, got, rest)
		}
		return rest
	}
	at(390, 844, "100")
	wide := at(390, 844, "150")
	if small := at(320, 568, "150"); small != wide {
		t.Errorf("the thread's sides at 320 px, Scale 150: %s, want %s as on a wider phone", small, wide)
	}
	b.check()
}
