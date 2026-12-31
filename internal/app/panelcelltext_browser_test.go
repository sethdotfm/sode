package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The text of a cell (web/namefit.js) has two lines at the most and breaks at a space only. It is 12 px or more, and then its
// middle goes. So two long names that differ at the end never read the same, on the panel page, in the editor and on a phone.
func TestChromePanelCellText(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t, simNames(t,
		"src 0 MV BOT LEFT W 11", "src 1 MV BOT LEFT W 12", "src 2 ENGINEERING-DESK", "src 3 CAM 1", "dst 0 DSM"))},
		func(c *config.Config) { c.Routers[0].NameLength = 16 })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitRouterRead(t, a, ana, routerUIDs(a)[0], "CAM 1")
	long := []string{`,"caption":"DIRECTOR MULTIVIEW BOTTOM LEFT 11"`, `,"caption":"DIRECTOR MULTIVIEW BOTTOM LEFT 12"`, "", ""}
	cells := func(from int) string {
		out := ""
		for i := range 4 {
			out += fmt.Sprintf(`{"r":%d,"c":%d,"kind":"source"%s,"n":%d},`, from, i+1, long[i], i)
		}
		return out
	}
	plain := makePanel(t, a, ana, `{"name":"Names","rows":4,"cols":8,"settings":{"mode":"take","cellShape":"16:9","askInstanceName":false},"cells":[`+cells(1)+
		`{"r":2,"c":1,"kind":"destination","n":0},{"r":4,"c":1,"kind":"clear"},{"r":4,"c":8,"kind":"take"}]}`)
	page := makePanel(t, a, ana, `{"name":"Pages","rows":4,"cols":5,"settings":{"mode":"take","multiview":true,"cellShape":"16:9","askInstanceName":false},"pages":[
		{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":0,"page":"cams"},{"r":4,"c":5,"kind":"take"}]},
		{"id":"cams","cells":[`+cells(1)+`{"r":1,"c":5,"kind":"source","n":3},{"r":4,"c":1,"kind":"backToMultiview"},{"r":4,"c":4,"kind":"clear"},{"r":4,"c":5,"kind":"take"}]}]}`)

	// text and cell are selectors. The shown lines are the .sode-name__line of each text.
	told := func(what, cell string) {
		t.Helper()
		b.waitFor(what+": two long names stay different, on two lines of 12 px or more, with no word broken and no line cut", fmt.Sprintf(`(() => {
			const cells = [...document.querySelectorAll(%q)].slice(0, 4);
			const lines = (c) => [...c.querySelectorAll('.sode-name__line')];
			if (cells.length !== 4 || !cells.every((c) => lines(c).length)) return false;
			const said = cells.map((c) => lines(c).map((l) => l.textContent.trim()).join(' '));
			const inside = (c) => { const k = c.getBoundingClientRect(); return lines(c).every((l) => { const r = document.createRange(); r.selectNodeContents(l); const q = r.getBoundingClientRect(); return q.left >= k.left - 0.5 && q.right <= k.right + 0.5 && q.top >= k.top - 0.5 && q.bottom <= k.bottom + 0.5; }); };
			return said[0] !== said[1] && said[0].endsWith('1') && said[1].endsWith('2') && said[3] === 'CAM 1' && (said[2] === 'ENGINEERING-DESK' || said[2].includes('…')) &&
				(!said[0].includes('…') || cells[0].dataset.sodeTip === 'DIRECTOR MULTIVIEW BOTTOM LEFT 11') &&
				cells.length === 4 && cells.every((c) => lines(c).length <= 2 && parseFloat(getComputedStyle(lines(c)[0]).fontSize) >= 12 && inside(c)); })()`, cell))
	}

	sizeTo(b, 1000, 700)
	b.open(srv.URL + "/panels/" + plain)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.documentElement.dataset.sodeLock`)
	told("the panel page", ".sode-panel__cell--source")
	b.shot("panel")
	sizeTo(b, 1920, 1080)
	told("a larger window", ".sode-panel__cell--source")
	b.shot("panel-1920")

	sizeTo(b, 1280, 800)
	b.open(srv.URL + "/panels/editor?panel=" + plain)
	told("the editor", "#ed-grid .sode-ed__sq--source")
	b.shot("editor")

	for _, z := range [][2]int{{320, 640}, {390, 844}} {
		b.phoneSize(z[0], z[1])
		for _, scale := range []string{"100", "150"} {
			at := fmt.Sprintf("phone %dx%d scale %s", z[0], z[1], scale)
			b.open(srv.URL + "/panels/" + plain)
			b.waitFor(at+": the cells", `document.documentElement.dataset.layout === 'phone' && document.querySelectorAll('.sode-panel__cell--source').length === 4`)
			b.eval(`import('./device.js').then((m) => { m.setPref('scale', '` + scale + `'); return true; })`)
			told(at, ".sode-panel__cell--source")
			b.waitFor(at+": each cell is 44 px high or more", `[...document.querySelectorAll('.sode-panel__cell')].length > 0 && [...document.querySelectorAll('.sode-panel__cell')].every((c) => c.offsetHeight >= 44)`)
			b.waitFor(at+": Clear and Take have one text size", `new Set([...document.querySelectorAll('.sode-panel__ends .sode-panel__text')].map((n) => getComputedStyle(n).fontSize)).size === 1`)
			b.shot(fmt.Sprintf("phone-%dx%d-%s", z[0], z[1], scale))

			b.open(srv.URL + "/panels/" + page)
			b.waitFor(at+": the Multiview Page", `!!document.querySelector('.sode-pip')?.textContent.includes('LEFT W 11')`)
			b.eval(`document.querySelector('.sode-pip').click(); true`)
			told(at+", the source Page", ".sode-panel__grid > .sode-panel__cell--source")
			b.waitFor(at+": the source Page has no sideways scroll, and Back is beside Clear and Take", `(() => {
				const g = document.getElementById('panel-grid'), e = [...document.querySelectorAll('.sode-panel__ends .sode-panel__cell')];
				return g.scrollWidth <= g.clientWidth + 1 && e.length === 3 && e[0].matches('.sode-panel__cell--backToMultiview') && e.every((n) => { const r = n.getBoundingClientRect(); return r.left >= 0 && r.right <= innerWidth && r.bottom <= innerHeight; }); })()`)
			b.waitFor(at+": Back, Clear and Take have one text size", `(() => { const n = [...document.querySelectorAll('.sode-panel__ends :is(.sode-panel__text, .sode-tile__cut)')]; return n.length === 3 && new Set(n.map((x) => getComputedStyle(x).fontSize)).size === 1; })()`)
			b.shot(fmt.Sprintf("phone-%dx%d-%s-source-page", z[0], z[1], scale))
		}
	}
	b.check()
}
