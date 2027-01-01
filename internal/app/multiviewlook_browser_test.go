package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

const (
	mvLongSource = "STADIUM BEAUTY 1"
	mvLongDest   = "MV1 PIP 07 LOWER"
)

// mvLookPanel has a pip for each state, and at 3, 2 a Destination cell that is not a pip. %[1]q and %[2]q are the UIDs of
// router A and router B.
const mvLookPanel = `{"name":"Producer","rows":3,"cols":4,"settings":{"mode":"take","multiview":true,"askInstanceName":false},"pages":[
	{"id":"wall","name":"Wall","cells":[
		{"r":1,"c":1,"kind":"destination","router":%[1]q,"n":2,"page":"cams"},
		{"r":1,"c":2,"kind":"destination","router":%[1]q,"n":3,"page":"cams"},
		{"r":1,"c":3,"kind":"destination","router":%[1]q,"n":4,"page":"cams"},
		{"r":1,"c":4,"kind":"destination","router":%[1]q,"n":5,"page":"cams"},
		{"r":2,"c":1,"kind":"destination","router":%[1]q,"n":6,"page":"cams"},
		{"r":2,"c":2,"kind":"destination","router":%[1]q,"n":7,"page":"cams"},
		{"r":2,"c":3,"kind":"destination","router":%[1]q,"n":8,"page":"cams"},
		{"r":2,"c":4,"kind":"destination","router":%[1]q,"n":9,"page":"cams","hideText":true},
		{"r":3,"c":1,"kind":"destination","router":%[1]q,"n":11,"page":"gone"},
		{"r":3,"c":2,"kind":"destination","router":%[1]q,"n":10},
		{"r":3,"c":3,"kind":"destination","router":%[2]q,"n":2,"page":"cams"},
		{"r":3,"c":4,"kind":"take"}]},
	{"id":"cams","name":"Cameras","cells":[
		{"r":1,"c":1,"kind":"source","router":%[1]q,"n":2,"art":"icon:camera"},
		{"r":1,"c":2,"kind":"source","router":%[1]q,"n":10},
		{"r":1,"c":3,"kind":"source","router":%[1]q,"n":20},
		{"r":1,"c":4,"kind":"backToMultiview"},
		{"r":3,"c":4,"kind":"take"}]}]}`

// mvLowPanel has eight rows, so a phone gives each one its smallest height.
const mvLowPanel = `{"name":"Low","rows":8,"cols":4,"settings":{"mode":"take","multiview":true,"askInstanceName":false},"pages":[
	{"id":"wall","cells":[
		{"r":1,"c":1,"kind":"destination","router":%[1]q,"n":2,"page":"cams"},{"r":1,"c":2,"kind":"destination","router":%[1]q,"n":7,"page":"cams"},
		{"r":2,"c":1,"kind":"destination","router":%[1]q,"n":4,"page":"cams"},{"r":2,"c":2,"kind":"destination","router":%[1]q,"n":5,"page":"cams"},
		{"r":3,"c":1,"cs":4,"kind":"destination","router":%[1]q,"n":3,"page":"cams"},
		{"r":8,"c":4,"kind":"take"}]},
	{"id":"cams","cells":[
		{"r":1,"c":1,"kind":"source","router":%[1]q,"n":20},{"r":1,"c":2,"kind":"backToMultiview"},
		{"r":2,"c":1,"cs":3,"kind":"backToMultiview"},{"r":3,"c":3,"kind":"backToMultiview","art":"icon:tv","hideText":true},{"r":3,"c":1,"rs":3,"cs":2,"kind":"backToMultiview"},
		{"r":8,"c":4,"kind":"take"}]}]}`

// mvBigPanel is a 1 + 5 multiviewer of merged cells.
const mvBigPanel = `{"name":"One and five","rows":6,"cols":7,"settings":{"mode":"take","multiview":true,"askInstanceName":false},"pages":[
	{"id":"wall","cells":[
		{"r":1,"c":1,"rs":4,"cs":4,"kind":"destination","router":%[1]q,"n":7,"page":"cams"},
		{"r":1,"c":5,"rs":2,"cs":2,"kind":"destination","router":%[1]q,"n":2,"page":"cams"},
		{"r":3,"c":5,"rs":2,"cs":2,"kind":"destination","router":%[1]q,"n":3,"page":"cams"},
		{"r":5,"c":1,"rs":2,"cs":2,"kind":"destination","router":%[1]q,"n":4,"page":"cams"},
		{"r":5,"c":3,"rs":2,"cs":2,"kind":"destination","router":%[1]q,"n":5,"page":"cams"},
		{"r":5,"c":5,"rs":2,"cs":2,"kind":"destination","router":%[1]q,"n":9,"page":"cams"},
		{"r":6,"c":7,"kind":"take"}]},
	{"id":"cams","cells":[
		{"r":1,"c":1,"kind":"source","router":%[1]q,"n":20},{"r":2,"c":1,"kind":"source","router":%[1]q,"n":7,"art":"icon:camera"},
		{"r":1,"c":7,"kind":"backToMultiview"},{"r":6,"c":7,"kind":"take"}]}]}`

// mvCutLines names each shown line of a tile that is not whole inside its cell from top to bottom. It also names a line
// that goes into the room of the state. A name that is cut with an ellipsis is correct.
const mvCutLines = `(() => {
	const bad = [];
	for (const c of document.querySelectorAll('.sode-tile')) {
		const box = c.getBoundingClientRect(), strip = c.querySelector('.sode-tile__state')?.getBoundingClientRect();
		for (const n of c.querySelectorAll('.sode-tile__main, .sode-tile__name, .sode-tile__say')) {
			const r = n.getBoundingClientRect(), end = strip && !n.matches('.sode-tile__say') ? strip.top : box.bottom;
			if (r.height > 1 && (r.top < box.top - 0.5 || r.bottom > end + 0.5)) bad.push(n.textContent);
		}
	}
	return bad.join(' | ');
})()`

// Each state of a pip is in its words and in its label. No state changes the size of a cell. The artwork is the source's.
func TestChromeMultiviewPipLook(t *testing.T) {
	b := startBrowser(t)
	file := filepath.Join(t.TempDir(), "names.txt")
	if err := os.WriteFile(file, []byte("src 20 "+mvLongSource+"\ndst 7 "+mvLongDest+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	simA := startSim(t, "SIM_NAMES_FILE="+file, "SIM_EMPTY_DSTS=6", "SIM_PROTECTS=4:1:112", "SIM_IGNORE_DSTS=8")
	simB, stopB := startSimStoppable(t)
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) {
		c.Routers[0].NameLength = 16
		c.Presets = append(c.Presets, config.Preset{ID: "same", Name: "Same", Items: []config.PresetItem{presetItem(10, []int{1}, 2)}})
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "DSM1")
	// Source 9 has no cell on the panel. Router B's default for the same number must not show on a pip of router A.
	for uid, art := range map[string]string{uids[0]: "icon:mic", uids[1]: "icon:tv"} {
		n := 9
		if _, err := a.artDefaults.set(ArtDefault{Kind: artKindSource, Router: uid, N: &n, Name: "x", Art: art, ArtB: "9"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	take := func(src, dst int, levels string) {
		t.Helper()
		body := fmt.Sprintf(`{"routes":[{"src":{"router":%[1]q,"n":%[2]d},"dst":{"router":%[1]q,"n":%[3]d},"levels":[%[4]s]}]}`, uids[0], src, dst, levels)
		if rec := apiSend(a, "POST", "/api/v1/takes", ana, body); rec.Code != 200 {
			t.Fatalf("take %s: %d %s", body, rec.Code, rec.Body.String())
		}
	}
	take(11, 5, "2")
	id := makePanel(t, a, ana, fmt.Sprintf(mvLookPanel, uids[0], uids[1]))
	// The pulse of a staged cell never ends, so the page would never hold still.
	motion := func(v string) {
		b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": v}}})
	}
	motion("reduce")
	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.querySelector('.sode-lock')?.getClientRects().length`)
	b.eval(mvCellJS)
	b.waitFor("names", `!!cell(1, 1) && cell(1, 1).textContent.includes('DSM1') && cell(3, 3).textContent.includes('CG1 Fill')`)
	press := func(cells ...[2]int) {
		for _, c := range cells {
			b.eval(fmt.Sprintf(`cell(%d, %d).click(); true`, c[0], c[1]))
		}
	}
	label := func(r, c int, want string) {
		t.Helper()
		b.waitFor(fmt.Sprintf("the label %q", want), fmt.Sprintf(`cell(%d, %d).getAttribute('aria-label') === %q`, r, c, want))
	}
	places := func() string {
		return evalText(b, `[...document.querySelectorAll('.sode-panel__cell')].map((x) => { const r = x.getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round).join(' '); }).join(', ')`)
	}
	pref := func(k, v string) {
		b.eval(fmt.Sprintf(`import('/device.js').then((m) => { m.setPref(%q, %q); return true; })`, k, v))
		time.Sleep(300 * time.Millisecond)
	}
	whole := func(what string) {
		t.Helper()
		b.shot(what)
		if cut := evalText(b, mvCutLines); cut != "" {
			t.Errorf("%s: these lines are not whole in their cells: %s", what, cut)
		}
	}

	label(1, 1, "DSM1, current source CG1 Fill, opens Page Cameras")
	label(1, 3, "DSM3, current source CG2 Fill, protected, opens Page Cameras")
	label(1, 4, "DSM4, mixed sources CG2 Key and Zoom 2, opens Page Cameras")
	label(2, 1, "DSM5, no source, opens Page Cameras")
	label(3, 1, "Rec A, current source Zoom 2")
	b.waitFor("the source is the large line", `(() => { const px = (n) => parseFloat(getComputedStyle(n).fontSize); const [s, n] = ['source', 'name'].map((x) => cell(1, 1).querySelector('.sode-tile__' + (x === 'source' ? 'main' : x))); return s.textContent === 'CG1 Fill' && n.textContent === 'DSM1' && px(s) > 1.5 * px(n) && n.getBoundingClientRect().bottom <= s.getBoundingClientRect().top + 1; })()`)
	b.waitFor("a plain Destination cell has its name large", `cell(3, 2).firstChild !== null && cell(3, 2).getAttribute('aria-label') === 'TX 2, current source Zoom 1' && !cell(3, 2).classList.contains('sode-pip') && /^TX 2Zoom 1$/.test(cell(3, 2).textContent)`)
	b.waitFor("words for Protected, no source and mixed", `cell(1, 3).textContent.includes('Protected') && cell(2, 1).textContent.includes('No source') && cell(1, 4).textContent.includes('Mixed sources')`)
	art := func(r, c int) string {
		return evalText(b, fmt.Sprintf(`cell(%d, %d).querySelector('.sode-panel__art use')?.getAttribute('href').split('#bl-i-')[1] || ''`, r, c))
	}
	if got := art(1, 1); got != "camera" {
		t.Errorf("DSM1 shows the artwork %q, want the Source cell's camera", got)
	}
	if got := art(2, 4); got != "mic" {
		t.Errorf("TX 1 shows the artwork %q, want the Default artwork mic of a source with no cell", got)
	}
	b.waitFor("Hide text keeps the pip's name", `(() => { const [s, n] = ['source', 'name'].map((x) => cell(2, 4).querySelector('.sode-tile__' + (x === 'source' ? 'main' : x))); return s.getBoundingClientRect().width <= 1 && n.getBoundingClientRect().width > 20; })()`)
	whole("1-idle-light")
	was := places()

	press([2]int{1, 2}, [2]int{1, 3}, [2]int{1, 4})
	label(1, 2, "DSM2, current source CG1 Key, Staged: "+mvLongSource+", opens Page Cameras")
	press([2]int{2, 3}, [2]int{1, 3}, [2]int{1, 4}, [2]int{3, 4})
	b.waitFor("connected", `cell(1, 2).getAttribute('aria-label').includes('connected')`)
	b.waitFor("failed", `/failed: /.test(cell(2, 3).getAttribute('aria-label')) && cell(2, 3).textContent.includes('Failed')`)
	whole("2-connected-and-failed-light")
	if now := places(); now != was {
		t.Errorf("a state moved a cell: %s, was %s", now, was)
	}
	stopB()
	b.waitFor("router B is down", `cell(3, 3).getAttribute('aria-label').includes('router down') && !!cell(3, 3).querySelector('.sode-tile__state .bl-icon')`)
	press([2]int{2, 2}, [2]int{1, 3}, [2]int{1, 4}, [2]int{1, 1}, [2]int{1, 2}, [2]int{1, 4})
	label(1, 1, "DSM1, current source CG1 Fill, Staged: Zoom 1, opens Page Cameras")
	if now := places(); now != was {
		t.Errorf("a staged route moved a cell: %s, was %s", now, was)
	}
	for _, th := range []string{"light", "dark"} {
		pref("theme", th)
		whole("3-staged-" + th)
	}
	motion("no-preference")
	time.Sleep(time.Second)
	whole("3-staged-dark-with-motion")
	motion("reduce")
	for _, d := range []string{"1", "2", "3"} {
		pref("density", d)
		whole("4-density-" + d)
	}
	pref("density", "")
	pref("scale", "130")
	whole("5-scale-130")
	pref("scale", "100")
	sizeTo(b, 700, 500)
	whole("6-small-window")
	for _, v := range []struct {
		w, h  int
		scale string
	}{{390, 844, "100"}, {320, 568, "150"}} {
		b.phoneSize(v.w, v.h)
		pref("scale", v.scale)
		whole(fmt.Sprintf("7-phone-%d-scale-%s", v.w, v.scale))
		b.eval(`document.querySelector('.sode-panel__grid').scrollLeft = 9999; true`)
		b.shot(fmt.Sprintf("7-phone-%d-scale-%s-right", v.w, v.scale))
	}

	sizeTo(b, 1440, 900)
	b.waitFor("the desktop layout", `document.documentElement.dataset.layout !== 'phone'`)
	allLevels := "1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17"
	take(9, 2, allLevels)
	label(1, 1, "DSM1, current source Replay B, Staged: Zoom 1, opens Page Cameras")
	if got := art(1, 1); got != "mic" {
		t.Errorf("DSM1 shows the artwork %q after another client moved it, want mic", got)
	}
	take(10, 2, allLevels)
	label(1, 1, "DSM1, current source Zoom 1, opens Page Cameras")
	if got := art(1, 1); got != "" {
		t.Errorf("DSM1 shows the artwork %q of a source that it does not have", got)
	}

	// The preset's route is on the router now, so its take answers Already.
	instant := makePanel(t, a, ana, strings.NewReplacer(`"mode":"take"`, `"mode":"instant"`, `"kind":"take"`, `"kind":"preset","scope":"everyone","id":"same","name":"Same"`).Replace(fmt.Sprintf(mvLookPanel, uids[0], uids[1])))
	b.open(srv.URL + "/panels/" + instant)
	b.waitFor("names", `document.querySelector('.sode-pip')?.textContent.includes('DSM1')`)
	b.eval(mvCellJS)
	b.waitFor("the preset", `!cell(3, 4).disabled`)
	press([2]int{3, 4})
	label(1, 1, "DSM1, current source Zoom 1, already, opens Page Cameras")
	whole("7-already")

	low := makePanel(t, a, ana, fmt.Sprintf(mvLowPanel, uids[0]))
	b.open(srv.URL + "/panels/" + low)
	b.waitFor("names", `document.querySelector('.sode-pip')?.textContent.includes('DSM1')`)
	b.eval(mvCellJS)
	press([2]int{1, 2}, [2]int{1, 1})
	label(1, 2, "Back to Multiview")
	for _, v := range []struct {
		w, h           int
		scale, density string
	}{{320, 568, "150", "1"}, {320, 568, "150", "2"}, {320, 568, "150", "3"}, {390, 844, "100", ""}} {
		b.phoneSize(v.w, v.h)
		pref("density", v.density)
		pref("scale", v.scale)
		at := fmt.Sprintf("%d-scale-%s-density-%s", v.w, v.scale, v.density)
		whole("8-low-back-" + at)
		b.waitFor("the Back in the bar says Back, and Hide text hides it beside artwork", `document.querySelector('.sode-panel__ends .sode-panel__cell--backToMultiview')?.textContent === 'Back' && document.querySelector('.sode-panel__cell--backToMultiview[data-hide-text] .sode-tile__main').getBoundingClientRect().width <= 1`)
		b.eval(`document.querySelector('.sode-panel__ends .sode-panel__cell--backToMultiview').click(); true`)
		b.waitFor("the wall", `!!document.querySelector('.sode-pip')`)
		whole("8-low-pips-" + at)
		press([2]int{1, 2})
		b.waitFor("the sources", `!!document.querySelector('.sode-panel__cell--backToMultiview')`)
	}
	pref("density", "")
	sizeTo(b, 1440, 900)
	whole("9-low-back-desktop")

	big := makePanel(t, a, ana, fmt.Sprintf(mvBigPanel, uids[0]))
	b.open(srv.URL + "/panels/" + big)
	b.waitFor("names", `document.querySelectorAll('.sode-pip').length === 6 && document.querySelector('.sode-pip').textContent.includes('LOWER')`)
	b.eval(mvCellJS)
	press([2]int{1, 1}, [2]int{1, 1}, [2]int{1, 7})
	b.waitFor("the large pip is staged", `cell(1, 1).dataset.state === 'next'`)
	whole("9-one-plus-five")
	b.check()
}
