package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// With two or more routers, the server refuses a number or a level list with no router. The editor must give one
// after the corner grip, a change of Type, levels before the item, Find and Fixed destination.
func TestChromeEditorTwoRoutersSave(t *testing.T) {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 10 Stage 10", "src 11 Stage 11", "src 12 Stage 12", "src 13 Stage 13", "dst 3 Stage Mon"))
	a := simRoutersApp(t, []string{simA, simB}, twoLevelRouterB)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Two routers","rows":4,"cols":8,"cells":[
		{"r":1,"c":1,"kind":"source","router":%[2]q,"n":10},
		{"r":1,"c":2,"kind":"source","router":%[2]q,"n":11},
		{"r":2,"c":1,"kind":"source","router":%[1]q,"n":%[3]d,"levels":[1]}]}`, uids[0], uids[1], simSrc))

	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": holdPuts})
	b.open(srv.URL + "/panels/editor?panel=" + id)
	signInOnPad(b)
	b.waitFor("panel loaded", `!document.documentElement.dataset.sodeLock && document.getElementById('ed-name').value === 'Two routers'`)
	b.eval(`window.sq = (r, c) => document.querySelector('.sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]');
		window.mid = (n) => { const r = n.getBoundingClientRect(); return { clientX: r.left + r.width / 2, clientY: r.top + r.height / 2 }; };
		window.ptr = (el, type, at) => el.dispatchEvent(new PointerEvent(type, { bubbles: true, button: 0, pointerId: 1, ...at }));
		// The menu of the last selection can lie over the square, so Escape closes it first, as a person does.
		window.pick = (r, c, c2 = c) => {
			document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
			ptr(sq(r, c), 'pointerdown', mid(sq(r, c)));
			ptr(sq(r, c2), 'pointermove', mid(sq(r, c2)));
			ptr(document, 'pointerup', mid(sq(r, c2)));
		};
		window.type = (label) => [...document.querySelectorAll('.sode-ed__menu .bl-menu__sub .bl-menu__item')].find((x) => x.querySelector('span')?.textContent === label).click();
		window.levels = () => [...document.querySelectorAll('#panel-ed-cell .sode__pick')];
		window.on = () => levels().filter((x) => x.getAttribute('aria-pressed') === 'true').map((x) => x.dataset.ui).join();
		true`)
	b.waitFor("router B's names in the grid", `sq(1, 1).textContent.includes('Stage 10')`)

	b.eval(`pick(1, 1, 2); true`)
	b.waitFor("two cells selected, with the grip", `document.querySelectorAll('.is-sel').length === 2 && !!document.querySelector('.sode-ed__grip')`)
	b.waitFor("the picker has router B's levels", `levels().length === 2`)
	b.eval(`(() => { const g = document.querySelector('.sode-ed__grip'); ptr(g, 'pointerdown', mid(g)); ptr(document, 'pointermove', mid(sq(1, 4))); })()`)
	b.waitFor("the tip names router B's sources", `(document.querySelector('.sode-ed__tip')?.textContent || '').includes('Stage 12') && document.querySelector('.sode-ed__tip').textContent.includes('Stage 13')`)
	b.shot("grip")
	b.eval(`ptr(document, 'pointerup', mid(sq(1, 4))); true`)
	b.waitFor("the new cells show router B's names", `sq(1, 4).textContent.includes('Stage 13') && !document.querySelector('.is-preview')`)

	b.eval(`pick(2, 1); type('Take'); true`)
	b.waitFor("a Take cell", `sq(2, 1).textContent.includes('Take')`)

	// A Source cell with levels and no item yet.
	b.eval(`pick(3, 1); type('Source'); true`)
	b.waitFor("the first router's levels", `levels().length === 17`)
	b.eval(`levels()[0].click(); true`)
	b.waitFor("level 1 off", `on().startsWith('2,3')`)

	// The same, and then an item of router B, which has two levels.
	b.eval(`pick(4, 1); type('Source'); true`)
	b.waitFor("a new Source cell", `on().startsWith('1,2')`)
	b.eval(`levels()[0].click(); document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'S', bubbles: true, cancelable: true })); true`)
	b.waitFor("Find open", `document.querySelector('.sode-find input') === document.activeElement`)
	b.eval(`(() => { const i = document.activeElement; i.value = 'B.13'; i.dispatchEvent(new Event('input', { bubbles: true })); })()`)
	b.waitFor("the preview", `sq(4, 1).textContent.includes('Stage 12')`)
	b.eval(`document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })); true`)
	b.waitFor("the fill steps to the next square", `sq(4, 2).classList.contains('is-sel')`)
	b.eval(`document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft', bubbles: true, cancelable: true })); true`)
	b.waitFor("only the levels that router B has", `levels().length === 2 && on() === '2'`)
	b.shot("levels")

	// Router B has levels 1 and 2 only. The editor says so when the chosen levels leave none of them.
	// Find is still open over the square, so Esc closes it and drops the selection first.
	for range 2 {
		if b.eval(`!!document.querySelector('.is-sel')`) == true {
			realKey(b, "Escape", "Escape", 27)
		}
	}
	b.waitFor("Esc cleared the way to the square", `!document.querySelector('.is-sel') && !!document.elementFromPoint(mid(sq(4, 6)).clientX, mid(sq(4, 6)).clientY)?.closest('.sode-ed__sq')`)
	b.eval(`pick(4, 6); type('Source'); true`)
	b.waitFor("one more Source cell", `sq(4, 6).classList.contains('has-cell') && on().startsWith('1,2')`)
	b.eval(`levels()[0].click(); true`)
	b.waitFor("level 1 off there", `on().startsWith('2,3')`)
	b.eval(`levels().find((x) => x.dataset.ui === '2').click(); document.getElementById('ed-grid').dispatchEvent(new KeyboardEvent('keydown', { key: 'S', bubbles: true, cancelable: true })); true`)
	b.waitFor("Find open again", `document.querySelector('.sode-find input') === document.activeElement`)
	b.eval(`(() => { const i = document.activeElement; i.value = 'B.13'; i.dispatchEvent(new Event('input', { bubbles: true })); })()`)
	b.waitFor("the preview there", `sq(4, 6).textContent.includes('Stage 12')`)
	b.eval(`document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })); true`)
	b.waitFor("the status line says that the cell uses all levels", `document.getElementById('ed-status').textContent === '1 cell now uses all levels: the router has none of the levels that you chose.'`)
	b.shot("levels-lost")

	b.eval(`document.getElementById('tab-ed-panel').click();
		(() => { const i = document.getElementById('ed-fixed-find'); i.focus(); i.value = 'DSM1'; i.dispatchEvent(new Event('input', { bubbles: true })); })()`)
	b.waitFor("DSM1 to add", `!!document.querySelector('#ed-fixed-results .sode-fixed__row')?.textContent.includes('DSM1')`)
	b.eval(`document.querySelector('#ed-fixed-results .sode-fixed__row').click(); document.getElementById('ed-save').click(); true`)
	b.waitSaved("saved with two routers")

	var stored struct {
		Pages []struct {
			Cells []struct {
				R, C   int
				Kind   string
				Router string
				N      *int
				Levels []int
			}
		}
		Settings struct{ FixedDests []config.Ref }
	}
	raw := apiDo(a, "GET", "/api/v1/panels/"+id, ana, nil).Body.Bytes()
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range stored.Pages[0].Cells {
		n := -1
		if c.N != nil {
			n = *c.N
		}
		at := fmt.Sprintf("%d,%d", c.R, c.C)
		seen[at] = true
		ok := true
		switch at {
		case "1,1", "1,2", "1,3", "1,4":
			ok = c.Router == uids[1] && n == 9+c.C
		case "2,1":
			ok = c.Kind == "take" && c.Router == "" && c.Levels == nil
		case "3,1":
			ok = c.Router == uids[0] && n == -1 && len(c.Levels) == 16
		case "4,1":
			ok = c.Router == uids[1] && n == 12 && slices.Equal(c.Levels, []int{2})
		case "4,6":
			ok = c.Router == uids[1] && n == 12 && c.Levels == nil
		}
		if !ok {
			t.Errorf("cell %s stored as %+v", at, c)
		}
	}
	if len(seen) != 8 {
		t.Errorf("stored cells %v, want 8", seen)
	}
	if f := stored.Settings.FixedDests; len(f) != 1 || f[0].Router != uids[0] {
		t.Errorf("fixed destinations stored as %v", f)
	}

	// While a save is out, someone else changes the panel, and a cell with no router is pasted. The save joins the two and
	// tries again, so it must look at the cells again.
	b.eval(`window.puts = 0; window.hold = new Promise((ok) => (window.release = () => { window.hold = null; ok(); }));
		pick(3, 5); type('Take'); document.getElementById('ed-save').click(); true`)
	b.waitFor("the save is out", `window.puts === 1`)
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, strings.Replace(string(raw), `"Two routers"`, `"Changed elsewhere"`, 1)); rec.Code != 200 {
		t.Fatalf("a change made elsewhere: %d %s", rec.Code, rec.Body.String())
	}
	b.eval(`pick(1, 6); (() => { const d = new DataTransfer(); d.setData('text/plain', JSON.stringify({ sode: 'sode-panel-cells', version: 1, panel: '', rows: 1, cols: 1, cells: [{ r: 1, c: 1, rs: 1, cs: 1, kind: 'source', n: 4 }] }));
		const g = document.getElementById('ed-grid'); g.focus(); g.dispatchEvent(new ClipboardEvent('paste', { bubbles: true, cancelable: true, clipboardData: d })); })(); true`)
	b.waitFor("a bare cell", `sq(1, 6).classList.contains('has-cell')`)
	b.eval(`window.release(); true`)
	b.waitFor("the second try names the cell and is not sent", `window.puts === 1 && document.getElementById('ed-state').textContent === 'Not saved' && sq(1, 6).classList.contains('is-sel') && !sq(3, 5).classList.contains('is-sel')`)
	b.shot("joined-bare")
	for _, e := range b.problems() {
		if !strings.Contains(e, "status of 409") { // the refusal that this check makes
			t.Errorf("page error: %s", e)
		}
	}
}
